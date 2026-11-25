package gui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// logCap is how many command rows the Log keeps; the pane shows the newest.
const logCap = 100

// logOutputLines is how many lines of a failed write's output its row shows.
const logOutputLines = 3

// logStatus is where a command is in its run.
type logStatus int

const (
	logRunning logStatus = iota
	logOK
	logFailed
)

// logRow is one command in the Log pane.
type logRow struct {
	id     int
	text   string // the command line
	status logStatus
	output []string // a failed write's last lines of output

	// A batch row stands for reads fired together, named label. pending counts
	// the reads not yet landed, and failed names the ones that failed.
	batch   bool
	label   string
	pending int
	failed  []string
}

// commandLog is the Log pane's rows, oldest first. Only Update touches it.
type commandLog struct {
	rows []logRow
	seq  int
}

// push appends r as a new row, gives it the next id, and returns the id. Rows
// past logCap are dropped, oldest first.
func (l *commandLog) push(r logRow) int {
	l.seq++
	r.id = l.seq
	l.rows = append(l.rows, r)
	if over := len(l.rows) - logCap; over > 0 {
		l.rows = l.rows[over:]
	}
	return l.seq
}

// add appends a row and returns its id.
func (l *commandLog) add(text string, status logStatus, output []string) int {
	return l.push(logRow{text: text, status: status, output: output})
}

// addRead appends the row of one read fired alone, and returns its id.
func (l *commandLog) addRead(text string) int {
	return l.push(logRow{text: text, status: logRunning, pending: 1})
}

// addBatch appends the row of a batch of reads fired together, and returns its
// id. expect sets how many reads the row waits for.
func (l *commandLog) addBatch(label string) int {
	return l.push(logRow{text: label, status: logRunning, batch: true, label: label})
}

// row is the row with id, or nil when it has been dropped.
func (l *commandLog) row(id int) *logRow {
	for i := range l.rows {
		if l.rows[i].id == id {
			return &l.rows[i]
		}
	}
	return nil
}

// expect sets how many reads batch row id waits for, and shows the count.
func (l *commandLog) expect(id, n int) {
	if r := l.row(id); r != nil {
		r.pending = n
		r.text = fmt.Sprintf("%s · %d reads", r.label, n)
	}
}

// landRead records that read args of row id finished, with err when it failed.
// When the row's last read has landed, the row is ✔, or ✗ and, for a batch,
// its text names the failed reads.
func (l *commandLog) landRead(id int, args string, err error) {
	r := l.row(id)
	if r == nil {
		return
	}
	if err != nil {
		r.failed = append(r.failed, args)
		slices.Sort(r.failed)
	}
	r.pending--
	if r.pending > 0 {
		return
	}
	r.status = logOK
	if len(r.failed) > 0 {
		r.status = logFailed
		if r.batch {
			r.text = fmt.Sprintf("%s · %d failed: %s", r.label, len(r.failed), strings.Join(r.failed, ", "))
		}
	}
}

// settle marks row id done, failed or not, with its output. A non-empty text
// replaces the row's command line. A row that has already been dropped is
// ignored.
func (l *commandLog) settle(id int, text string, failed bool, output []string) {
	r := l.row(id)
	if r == nil {
		return
	}
	if text != "" {
		r.text = text
	}
	r.status = logOK
	if failed {
		r.status = logFailed
	}
	r.output = output
}

// running reports whether a row is still running.
func (l commandLog) running() bool {
	for _, r := range l.rows {
		if r.status == logRunning {
			return true
		}
	}
	return false
}

// lines draws every row as pane lines, output under its row. frame is the
// spinner's current frame, shown on running rows.
func (l commandLog) lines(frame string) []string {
	var out []string
	for _, r := range l.rows {
		var icon string
		switch r.status {
		case logRunning:
			icon = frame
		case logOK:
			icon = style.Good.Render("✔")
		case logFailed:
			icon = style.Bad.Render("✗")
		}
		out = append(out, "  "+icon+" "+style.Plain.Render(r.text))
		for _, line := range r.output {
			out = append(out, "      "+style.Subtle.Render(line))
		}
	}
	return out
}

// renderLog draws the Log pane, w by h cells. When the rows do not fit, the
// newest show, so the newest row is always on the bottom line.
func (m Model) renderLog(w, h int) []string {
	lines := m.cmdLog.lines(m.spin.View())
	if inner := max(0, h-2); len(lines) > inner {
		lines = lines[len(lines)-inner:]
	}
	return box("Log", "", lines, w, h, false)
}

// startRead adds the Log row of a read fired alone, and returns its id.
func (m *Model) startRead(args string) int {
	return m.cmdLog.addRead("moshi-hook " + args)
}

// fireRead fires the read of args alone on its own Log row. It returns the
// command that runs the read, with the spinner's ticks while the row waits.
func fireRead[T any](m *Model, args string, read func() (T, error)) tea.Cmd {
	id := m.startRead(args)
	return tea.Batch(fetch(id, args, read), m.spinStart())
}

// spinStart starts the spinner's ticks unless they already run, so one tick
// loop runs at a time. Update stops the loop when nothing is busy.
func (m *Model) spinStart() tea.Cmd {
	if m.ticking {
		return nil
	}
	m.ticking = true
	return m.spin.Tick
}

// busy reports whether a write runs or a row is still waiting for a read, so
// the spinner has something to show.
func (m Model) busy() bool {
	return m.tasks.Running() || m.cmdLog.running()
}

// outputLines splits a command's output into its non-blank lines.
func outputLines(b []byte) []string {
	var lines []string
	for _, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimRight(line, " \t\r"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// tail is the last n of lines.
func tail(lines []string, n int) []string {
	if len(lines) > n {
		return lines[len(lines)-n:]
	}
	return lines
}
