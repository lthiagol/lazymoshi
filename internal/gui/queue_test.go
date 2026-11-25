package gui

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/gui/task"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// writeTask is a write that runs `set key value` through the client, so the
// fake runner answers it.
func writeTask(c *moshi.Client, title, key, value string) task.Task {
	return task.Task{
		Title: title,
		Run: func(context.Context) (moshi.WriteResult, error) {
			return c.Set(key, value)
		},
	}
}

// logLines is every row of the Log pane, drawn tall enough to hold them all.
// The pane itself shows only its newest rows.
func logLines(m Model) string {
	return ansi.Strip(strings.Join(m.renderLog(60, 40), "\n"))
}

// model returns the model after Init's reads have landed, as a Model.
func model(t *testing.T, c *moshi.Client) Model {
	t.Helper()
	return start(t, c, 120, 40).(Model)
}

// lineWith is the index of the first line of s that holds substr, or -1.
func lineWith(s, substr string) int {
	for i, line := range strings.Split(s, "\n") {
		if strings.Contains(line, substr) {
			return i
		}
	}
	return -1
}

func TestReadBatchRowWaitsForEveryReadThenMarksDone(t *testing.T) {
	c, _ := fixtureClient(t)
	m := New(c).(Model)

	next, cmd := m.Update(startReadsMsg{})
	pending := next.(Model)
	if got := logLines(pending); !strings.Contains(got, "refresh · 10 reads") {
		t.Fatalf("Log lacks the refresh batch's row once fired:\n%s", got)
	}
	if got := logLines(pending); strings.Contains(got, "✔") || strings.Contains(got, "✗") {
		t.Errorf("a batch shows ✔ or ✗ before its reads land:\n%s", got)
	}
	if !pending.ticking {
		t.Errorf("spinner is not ticking while the batch's reads are pending")
	}

	landed := run(pending, cmd).(Model)
	if got := logLines(landed); !strings.Contains(got, "✔ refresh · 10 reads") {
		t.Errorf("landed batch is not marked ✔:\n%s", got)
	}
	if landed.ticking {
		t.Errorf("spinner keeps ticking after every read landed")
	}
}

func TestInitShowsOneBatchRow(t *testing.T) {
	c, _ := fixtureClient(t)
	got := logLines(model(t, c))

	if n := strings.Count(got, "refresh · 10 reads"); n != 1 {
		t.Errorf("Init logs %d refresh rows, want 1:\n%s", n, got)
	}
	if strings.Contains(got, "moshi-hook status --json") {
		t.Errorf("a read inside the batch has its own row:\n%s", got)
	}
}

func TestFailedReadsNameTheBatchRow(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRunErr("probe --json", errTest("no daemon"))
	f.SetRunErr("doctor --json", errTest("boom"))
	got := logLines(start(t, c, 120, 40).(Model))

	if !strings.Contains(got, "✗ refresh · 2 failed: doctor --json, probe --json") {
		t.Errorf("batch with two failed reads is not ✗ with both named, in fire order:\n%s", got)
	}
	if strings.Contains(got, "✔ refresh") {
		t.Errorf("batch with failed reads still shows ✔:\n%s", got)
	}
}

func TestLoneReadKeepsItsOwnRow(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)

	cmd := fireRead(&m, "version", c.Version)
	if got := logLines(m); !strings.Contains(got, "moshi-hook version") || strings.Contains(got, "✔ moshi-hook version") {
		t.Fatalf("lone read lacks its running row:\n%s", got)
	}
	if !m.ticking {
		t.Errorf("spinner is not ticking while a lone read is pending")
	}

	done := run(m, cmd).(Model)
	if got := logLines(done); !strings.Contains(got, "✔ moshi-hook version") {
		t.Errorf("lone read is not marked ✔ on its own row:\n%s", got)
	}
}

// logPane is the Log pane's rows in the screen v, from its top border down.
func logPane(t *testing.T, v string) string {
	t.Helper()
	lines := strings.Split(v, "\n")
	for i, line := range lines {
		if !strings.Contains(line, "╭─ Log ") {
			continue
		}
		if i+logRows > len(lines) {
			break
		}
		pane := lines[i : i+logRows]
		if !strings.Contains(pane[logRows-1], "╰") {
			t.Fatalf("Log pane is not %d rows tall at its top border:\n%s", logRows, v)
		}
		return strings.Join(pane, "\n")
	}
	t.Fatalf("screen has no Log pane:\n%s", v)
	return ""
}

func TestFailedWriteAndItsRefreshFitTheDefaultLogPane(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{
		Stdout:   []byte("out-one\nout-two\nout-three\nout-four\n"),
		ExitCode: 2,
	})
	m := model(t, c)

	cmd := m.enqueue(writeTask(c, "set auto-update ask", "auto-update", "ask"))
	pane := logPane(t, view(run(m, cmd)))

	for _, want := range []string{"✗ moshi-hook set auto-update ask", "out-two", "out-three", "out-four", "✔ refresh · 10 reads"} {
		if !strings.Contains(pane, want) {
			t.Errorf("Log pane at 120x40 lacks %q:\n%s", want, pane)
		}
	}
	if strings.Contains(pane, "out-one") {
		t.Errorf("Log pane shows more than the failed write's last three output lines:\n%s", pane)
	}
}

func TestWriteShowsRunningRowThenDone(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{})
	m := model(t, c)

	cmd := m.enqueue(writeTask(c, "set auto-update ask", "auto-update", "ask"))
	if cmd == nil {
		t.Fatal("enqueue on an idle queue returned no command")
	}
	if !m.tasks.Running() {
		t.Fatal("the write is not marked running")
	}
	if v := view(m); lineWith(v, "set auto-update ask") < 0 {
		t.Fatalf("running write has no Log row in the view")
	}
	if strings.Contains(logLines(m), "✔ moshi-hook set auto-update ask") {
		t.Errorf("running write already shows ✔")
	}

	done := run(m, cmd).(Model)
	if done.tasks.Running() {
		t.Errorf("write still marked running after it finished")
	}
	got := logLines(done)
	if !strings.Contains(got, "✔ moshi-hook set auto-update ask") {
		t.Errorf("finished write is not ✔ with its command line:\n%s", got)
	}
}

func TestFailedWriteShowsCrossAndTheLastOutputLines(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{
		Stdout:   []byte("one\ntwo\n\nthree\nfour\n"),
		ExitCode: 2,
	})
	m := model(t, c)

	cmd := m.enqueue(writeTask(c, "set auto-update ask", "auto-update", "ask"))
	got := logLines(run(m, cmd).(Model))

	if !strings.Contains(got, "✗ moshi-hook set auto-update ask") {
		t.Errorf("failed write is not ✗:\n%s", got)
	}
	for _, line := range []string{"two", "three", "four"} {
		if !strings.Contains(got, "      "+line) {
			t.Errorf("failed write lacks its output line %q:\n%s", line, got)
		}
	}
	if strings.Contains(got, "      one") {
		t.Errorf("failed write shows more than its last three output lines:\n%s", got)
	}
}

func TestFailedWriteWithoutOutputShowsItsError(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRunErr("set auto-update ask", errTest("moshi-hook is gone"))
	m := model(t, c)

	cmd := m.enqueue(writeTask(c, "set auto-update ask", "auto-update", "ask"))
	got := logLines(run(m, cmd).(Model))

	if !strings.Contains(got, "✗ moshi-hook set auto-update ask") || !strings.Contains(got, "      moshi-hook is gone") {
		t.Errorf("write that could not run lacks ✗ and its error:\n%s", got)
	}
}

// errTest is an error with a fixed message.
type errTest string

func (e errTest) Error() string { return string(e) }

func TestCompletedWriteReRunsEveryRead(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{})
	m := model(t, c)
	before := len(f.Calls())

	cmd := m.enqueue(writeTask(c, "set auto-update ask", "auto-update", "ask"))
	run(m, cmd)

	if got := len(f.Calls()) - before; got != 11 {
		t.Errorf("a write ran %d commands, want 11: the write and the 10 reads", got)
	}
}

func TestWritesRunOneAtATimeInQueueOrder(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{})
	f.SetRun("set proxy off", moshi.Result{})
	m := model(t, c)

	first := m.enqueue(writeTask(c, "first", "auto-update", "ask"))
	second := m.enqueue(writeTask(c, "second", "proxy", "off"))
	if second != nil {
		t.Errorf("a write queued behind a running one started at once")
	}
	if strings.Contains(logLines(m), "second") {
		t.Errorf("a queued write has a Log row before it runs")
	}

	done := run(m, first).(Model)
	got := logLines(done)
	i, j := lineWith(got, "✔ moshi-hook set auto-update ask"), lineWith(got, "✔ moshi-hook set proxy off")
	if i < 0 || j < 0 || i > j {
		t.Errorf("queued writes did not finish in order:\n%s", got)
	}
	if done.tasks.Queued() != 0 || done.tasks.Running() {
		t.Errorf("queue not drained: queued %d, running %v", done.tasks.Queued(), done.tasks.Running())
	}
}

func TestFullQueueLogsTheRefusedWrite(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)

	// The first write runs, and task.MaxQueued more wait behind it.
	m.enqueue(writeTask(c, "running", "auto-update", "ask"))
	for i := range task.MaxQueued {
		if cmd := m.enqueue(writeTask(c, "waiting", "auto-update", "ask")); cmd != nil {
			t.Fatalf("waiting write %d started", i)
		}
	}
	if cmd := m.enqueue(writeTask(c, "refused", "auto-update", "ask")); cmd != nil {
		t.Fatal("a write past the queue's limit started")
	}

	got := logLines(m)
	if !strings.Contains(got, "✗ refused") || !strings.Contains(got, "      task queue is full") {
		t.Errorf("refused write is not logged as ✗ with the reason:\n%s", got)
	}
}

func TestLogKeepsTheNewestRowsAndPaneShowsTheBottom(t *testing.T) {
	var l commandLog
	for i := range logCap + 5 {
		l.add(fmt.Sprintf("row %d", i), logOK, nil)
	}
	if len(l.rows) != logCap {
		t.Fatalf("log holds %d rows, want %d", len(l.rows), logCap)
	}
	if first := l.rows[0].text; first != "row 5" {
		t.Errorf("oldest kept row is %q, want %q", first, "row 5")
	}

	c, _ := fixtureClient(t)
	m := model(t, c)
	m.cmdLog = l
	pane := ansi.Strip(strings.Join(m.renderLog(60, logRows), "\n"))
	if got := lipgloss.Height(pane); got != logRows {
		t.Errorf("pane is %d rows, want %d", got, logRows)
	}
	if !strings.Contains(pane, "row 104") || strings.Contains(pane, "row 5\n") {
		t.Errorf("pane does not show the newest rows:\n%s", pane)
	}
}
