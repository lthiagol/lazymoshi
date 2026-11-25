package gui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// readDone is a finished read, sent back to Update. id is the Log row the read
// belongs to, and args is the read's command line.
type readDone[T any] struct {
	id   int
	args string
	val  T
	err  error
}

// readLanded is a readDone of any type, as Update sees it before the switch.
type readLanded interface {
	landedOn() (id int, args string, err error)
}

func (d readDone[T]) landedOn() (int, string, error) {
	return d.id, d.args, d.err
}

// startReadsMsg asks Update to fire every read. Init sends it, so the reads'
// Log rows are added to the model Update keeps.
type startReadsMsg struct{}

// taskDoneMsg is a finished write. id is its Log row.
type taskDoneMsg struct {
	id     int
	result moshi.WriteResult
	err    error
}

// result is the latest outcome of one read. ok is false until the first read
// lands.
type result[T any] struct {
	val T
	err error
	ok  bool
}

// good reports whether the read has landed without an error.
func (r result[T]) good() bool {
	return r.ok && r.err == nil
}

// fetch returns a command that runs read, the read of args, and sends its
// result as a readDone for the Log row id.
func fetch[T any](id int, args string, read func() (T, error)) tea.Cmd {
	return func() tea.Msg {
		val, err := read()
		return readDone[T]{id: id, args: args, val: val, err: err}
	}
}

// landed is the state of a read that has just finished.
func landed[T any](d readDone[T]) result[T] {
	return result[T]{val: d.val, err: d.err, ok: true}
}

// loadNote is what a row or panel shows in place of its data while the read is
// pending or after it failed. Call it only when the read is not good.
func loadNote[T any](r result[T]) string {
	if r.err != nil {
		return style.Bad.Render("✗ " + oneLine(r.err.Error()))
	}
	return style.Muted.Render("loading…")
}

// valueOf is a row's value: the read's note while the read is pending or has
// failed, else show applied to the read's value.
func valueOf[T any](r result[T], show func(T) string) string {
	if !r.good() {
		return loadNote(r)
	}
	return show(r.val)
}

// oneLine joins the words of s with single spaces, so an error that spans
// lines fits one row.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
