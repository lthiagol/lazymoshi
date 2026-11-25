package task

import (
	"errors"
	"testing"
)

func named(title string) Task {
	return Task{Title: title}
}

func TestNextRunsTasksInFIFOOrder(t *testing.T) {
	var m Manager
	for _, title := range []string{"a", "b", "c"} {
		if err := m.Enqueue(named(title)); err != nil {
			t.Fatalf("Enqueue %q: %v", title, err)
		}
	}

	for _, want := range []string{"a", "b", "c"} {
		got, ok := m.Next()
		if !ok {
			t.Fatalf("Next: no task, want %q", want)
		}
		if got.Title != want {
			t.Errorf("Next = %q, want %q", got.Title, want)
		}
		m.Done()
	}
	if _, ok := m.Next(); ok {
		t.Errorf("Next after the queue drained returned a task")
	}
}

func TestOneTaskRunsAtATime(t *testing.T) {
	var m Manager
	_ = m.Enqueue(named("a"))
	_ = m.Enqueue(named("b"))

	if _, ok := m.Next(); !ok {
		t.Fatal("Next: no task for an idle queue")
	}
	if !m.Running() {
		t.Errorf("Running = false while a task runs")
	}
	if _, ok := m.Next(); ok {
		t.Errorf("Next started a second task while one runs")
	}
	if m.Queued() != 1 {
		t.Errorf("Queued = %d, want 1 waiting", m.Queued())
	}

	m.Done()
	if m.Running() {
		t.Errorf("Running = true after Done")
	}
	if got, ok := m.Next(); !ok || got.Title != "b" {
		t.Errorf("Next after Done = %q, %v; want b", got.Title, ok)
	}
}

func TestEnqueueFailsWhenTenTasksWait(t *testing.T) {
	var m Manager
	for i := range MaxQueued {
		if err := m.Enqueue(named(string(rune('a' + i)))); err != nil {
			t.Fatalf("Enqueue %d: %v", i, err)
		}
	}

	err := m.Enqueue(named("overflow"))
	if !errors.Is(err, ErrQueueFull) {
		t.Fatalf("Enqueue on a full queue = %v, want ErrQueueFull", err)
	}
	if m.Queued() != MaxQueued {
		t.Errorf("Queued = %d, want %d", m.Queued(), MaxQueued)
	}

	// Starting one task frees a place in the queue.
	if _, ok := m.Next(); !ok {
		t.Fatal("Next: no task")
	}
	if err := m.Enqueue(named("late")); err != nil {
		t.Errorf("Enqueue after Next freed a place: %v", err)
	}
}

func TestPendingReportsAWaitingOrRunningTargetUntilItIsDone(t *testing.T) {
	var m Manager
	_ = m.Enqueue(Task{Title: "a", Target: "x"})
	_ = m.Enqueue(Task{Title: "b", Target: "y"})
	if !m.Pending("x") || !m.Pending("y") {
		t.Fatal("Pending is false for queued targets")
	}
	if m.Pending("z") || m.Pending("") {
		t.Errorf("Pending matched a target nothing queued")
	}

	if _, ok := m.Next(); !ok {
		t.Fatal("Next: no task")
	}
	if !m.Pending("x") {
		t.Errorf("Pending(x) is false while its task runs")
	}
	if done := m.Done(); done.Title != "a" || done.Target != "x" {
		t.Errorf("Done = %+v, want the finished task a", done)
	}
	if m.Pending("x") {
		t.Errorf("Pending(x) is true after its task finished")
	}
	if !m.Pending("y") {
		t.Errorf("Pending(y) is false while its task still waits")
	}
}
