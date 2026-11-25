package gui

import (
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

const (
	// sessionGapW is the cells between a Sessions row's columns.
	sessionGapW = 2
	// sessionPathMinW is the fewest cells the path column keeps. The sources
	// column gives way first.
	sessionPathMinW = 10
)

// openDoneMsg is the end of the moshi that opened dir. err is its exit error, if
// it failed.
type openDoneMsg struct {
	dir string
	err error
}

// sessionsKeyHints are the keys the Sessions panel answers to, as the footer and
// help show them.
func sessionsKeyHints() []keyHint {
	return []keyHint{{"enter", "open"}}
}

// sessionsKey answers the keys the Sessions panel takes: enter opens the selected
// directory in moshi. It reports false for any other key.
func (m *Model) sessionsKey(key string) (tea.Cmd, bool) {
	if key != "enter" {
		return nil, false
	}
	e, ok := m.selectedSession()
	if !ok {
		return nil, true
	}
	return m.openSession(e.Cwd), true
}

// selectedSession is the Sessions panel's selected directory, as its cwd-list
// entry. It reports false when no row is selected or the read has not landed.
func (m Model) selectedSession() (moshi.CwdEntry, bool) {
	c := m.content(panelSessions)
	if len(c.items) == 0 || !m.cwd.good() {
		return moshi.CwdEntry{}, false
	}
	name := c.items[m.selected(panelSessions, len(c.items))].name
	for _, e := range m.cwd.val {
		if homeRelative(e.Cwd) == name {
			return e, true
		}
	}
	return moshi.CwdEntry{}, false
}

// openCmd is the command that opens dir in moshi. It builds the command and does
// not run it.
func openCmd(dir string) *exec.Cmd {
	return exec.Command("moshi", dir)
}

// openSession runs moshi on dir through tea.ExecProcess, which suspends the TUI
// while moshi runs.
func (m *Model) openSession(dir string) tea.Cmd {
	build := m.open
	if build == nil {
		build = openCmd
	}
	return tea.ExecProcess(build(dir), func(err error) tea.Msg {
		return openDoneMsg{dir: dir, err: err}
	})
}

// openDone runs when moshi exits. A failed one is logged, then every read fires
// again, so the panels show what the session changed.
func (m *Model) openDone(d openDoneMsg) tea.Cmd {
	if d.err != nil {
		m.cmdLog.add("moshi "+d.dir, logFailed, []string{oneLine(d.err.Error())})
	}
	return m.refresh()
}

// sessionRows is the text of each cwd-list entry's row, rowW cells wide, in three
// columns: the path, the sources, and the age, right-aligned. A path too long for
// its column is cut from the left with "…", so its end and the age stay visible.
// The sources column is as wide as its longest list, but gives way to the path
// before the path drops under sessionPathMinW.
func sessionRows(entries []moshi.CwdEntry, rowW int, now time.Time) []string {
	paths := make([]string, len(entries))
	sources := make([]string, len(entries))
	ages := make([]string, len(entries))
	ageW, sourcesW := 0, 0
	for i, e := range entries {
		paths[i] = homeRelative(e.Cwd)
		sources[i] = strings.Join(e.Sources, ",")
		ages[i] = sessionAge(e.LastUsed, now)
		ageW = max(ageW, lipgloss.Width(ages[i]))
		sourcesW = max(sourcesW, lipgloss.Width(sources[i]))
	}
	sourcesW = max(0, min(sourcesW, rowW-ageW-2*sessionGapW-sessionPathMinW))
	pathW := max(0, rowW-sourcesW-ageW-2*sessionGapW)

	gap := strings.Repeat(" ", sessionGapW)
	rows := make([]string, len(entries))
	for i := range entries {
		rows[i] = style.Plain.Render(padRight(truncateLeft(paths[i], pathW), pathW)) + gap +
			style.Subtle.Render(padRight(ansi.Truncate(sources[i], sourcesW, "…"), sourcesW)) + gap +
			style.Muted.Render(padLeft(ages[i], ageW))
	}
	return rows
}

// truncateLeft cuts s from the left to fit w cells, with "…" in front, so the
// end of s stays visible. A s that fits is left as it is.
func truncateLeft(s string, w int) string {
	if lipgloss.Width(s) <= w {
		return s
	}
	runes := []rune(s)
	keep := max(0, w-1) // the "…" takes a cell
	from, used := len(runes), 0
	for from > 0 {
		cw := lipgloss.Width(string(runes[from-1]))
		if used+cw > keep {
			break
		}
		used += cw
		from--
	}
	return "…" + string(runes[from:])
}

// sessionAge is how long ago a directory was last used, or a dash when unset.
func sessionAge(t, now time.Time) string {
	if unset(t) {
		return "—"
	}
	return ageText(now.Sub(t))
}

// lastUsedText is when a directory was last used: local time, then how long ago.
func lastUsedText(t, now time.Time) string {
	if unset(t) {
		return "—"
	}
	return timeText(t) + " (" + ageText(now.Sub(t)) + " ago)"
}
