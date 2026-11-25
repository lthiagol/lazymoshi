// Package task is the write queue: moshi-hook writes run one at a time, in the
// order they were queued.
package task

import (
	"context"
	"errors"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// MaxQueued is how many tasks may wait behind the running one.
const MaxQueued = 10

// ErrQueueFull is what Enqueue returns when MaxQueued tasks already wait.
var ErrQueueFull = errors.New("task queue is full")

// Task is one write. Title names it until it runs; Run does the write.
type Task struct {
	Title string
	Run   func(ctx context.Context) (moshi.WriteResult, error)
}

// Manager is a FIFO of tasks that runs one at a time. It holds no locks: the
// GUI calls it only from Update.
type Manager struct {
	queue   []Task
	running bool
}

// Enqueue appends t to the queue. It fails with ErrQueueFull when MaxQueued
// tasks already wait.
func (m *Manager) Enqueue(t Task) error {
	if len(m.queue) >= MaxQueued {
		return ErrQueueFull
	}
	m.queue = append(m.queue, t)
	return nil
}

// Next takes the oldest waiting task to run. It reports false when a task is
// still running or none waits. The caller calls Done when the task finishes.
func (m *Manager) Next() (Task, bool) {
	if m.running || len(m.queue) == 0 {
		return Task{}, false
	}
	t := m.queue[0]
	m.queue[0] = Task{}
	m.queue = m.queue[1:]
	m.running = true
	return t, true
}

// Done marks the running task finished.
func (m *Manager) Done() {
	m.running = false
}

// Running reports whether a task is running.
func (m *Manager) Running() bool {
	return m.running
}

// Queued is how many tasks wait behind the running one.
func (m *Manager) Queued() int {
	return len(m.queue)
}
