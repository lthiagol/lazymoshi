package gui

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/task"
)

// enqueue queues the write t and starts it when none is running. It returns the
// command that runs the write, or nil. A write refused by a full queue is
// logged as failed.
func (m *Model) enqueue(t task.Task) tea.Cmd {
	if err := m.tasks.Enqueue(t); err != nil {
		m.cmdLog.add(t.Title, logFailed, []string{err.Error()})
		return nil
	}
	return m.startNext()
}

// startNext starts the oldest queued write when none is running. It adds the
// write's Log row, and returns the command that runs the write, with the
// spinner's first tick. It returns nil when nothing starts.
func (m *Model) startNext() tea.Cmd {
	t, ok := m.tasks.Next()
	if !ok {
		return nil
	}
	id := m.cmdLog.add(t.Title, logRunning, nil)
	run := func() tea.Msg {
		res, err := t.Run(context.Background())
		return taskDoneMsg{id: id, result: res, err: err}
	}
	return tea.Batch(run, m.spinStart())
}

// finishTask frees the queue for the next write and settles the write's Log
// row: its command line, and on failure the last lines of its output. It returns
// the finished write's target.
func (m *Model) finishTask(d taskDoneMsg) string {
	done := m.tasks.Done()
	failed := d.err != nil || d.result.ExitCode != 0
	var out []string
	if failed {
		// A non-zero exit comes back with its output and with an error that
		// repeats the output's last line, so the error only stands in for
		// missing output.
		out = outputLines(d.result.Output)
		if len(out) == 0 && d.err != nil {
			out = []string{oneLine(d.err.Error())}
		}
		out = tail(out, logOutputLines)
	}
	text := ""
	if len(d.result.Args) > 0 {
		text = strings.Join(d.result.Args, " ")
	}
	m.cmdLog.settle(d.id, text, failed, out)
	return done.Target
}
