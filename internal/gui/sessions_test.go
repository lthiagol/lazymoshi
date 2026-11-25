package gui

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// sessionsNow is the fixed clock the cwd-list fixture is checked at: five
// minutes after lazymoshi was last used, the newest entry.
var sessionsNow = time.Unix(1795611613, 0).Add(5 * time.Minute)

// leftColumn is each screen line cut to the panel column.
func leftColumn(screen string, w int) []string {
	lines := strings.Split(screen, "\n")
	for i, line := range lines {
		lines[i] = ansi.Cut(line, 0, leftWidth(w))
	}
	return lines
}

// rowWith is the first line of lines that holds substr, or "".
func rowWith(lines []string, substr string) string {
	for _, line := range lines {
		if strings.Contains(line, substr) {
			return line
		}
	}
	return ""
}

func TestSessionsRowsAreColumnAligned(t *testing.T) {
	useHome(t)
	// Each row is found by the last part of its path, which is what a path cut
	// from the left keeps at 80 columns. Its sources must start in one column, and
	// its age must end in one.
	sources := map[string]string{
		"/tmp":     "claude,cursor",
		"lazybrew": "claude,cursor",
		"widget":   "claude",
		"kettle":   "claude",
		"Frond":    "claude,cursor",
		"ledger":   "claude",
	}
	for _, w := range []int{120, 80} {
		c, _ := fixtureClient(t)
		m := atTime(press(start(t, c, w, 40), "6"), sessionsNow)
		lines := leftColumn(view(m), w)

		sourcesCol, ageEnd := -1, -1
		for name, src := range sources {
			row := rowWith(lines, name+" ")
			if row == "" {
				t.Errorf("%d columns: no Sessions row for %s:\n%s", w, name, strings.Join(lines, "\n"))
				continue
			}
			col := lipgloss.Width(row[:strings.Index(row, src)])
			end := lipgloss.Width(strings.TrimRight(row, " │"))
			if sourcesCol < 0 {
				sourcesCol, ageEnd = col, end
			}
			if col != sourcesCol {
				t.Errorf("%d columns: sources of %s start at %d, others at %d: %q", w, name, col, sourcesCol, row)
			}
			if end != ageEnd {
				t.Errorf("%d columns: age of %s ends at %d, others at %d: %q", w, name, end, ageEnd, row)
			}
		}
	}
}

func TestSessionsAgeStaysVisibleForALongPath(t *testing.T) {
	useHome(t)
	for _, w := range []int{120, 80} {
		c, _ := fixtureClient(t)
		m := atTime(press(start(t, c, w, 40), "6"), sessionsNow)
		row := rowWith(leftColumn(view(m), w), "-prod")
		if row == "" {
			t.Fatalf("%d columns: no row for frontend-prod", w)
		}
		if !strings.Contains(row, "…") {
			t.Errorf("%d columns: long path is not cut with …: %q", w, row)
		}
		if !strings.Contains(row, "32m") {
			t.Errorf("%d columns: the age of frontend-prod is cut off: %q", w, row)
		}
	}
}

func TestSessionsDetailShowsPathSourcesLastUsedAndTheEnterHint(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := atTime(press(start(t, c, 120, 40), "6"), sessionsNow)

	pane := detailPane(view(m), 120)
	if !strings.Contains(pane, "Sessions › ~/coding/lazymoshi") {
		t.Fatalf("detail title lacks the selected directory:\n%s", pane)
	}
	for _, want := range []string{
		"path: /home/devel/coding/lazymoshi",
		"sources: claude",
		"last used: ",
		"(5m ago)",
		"enter open in moshi (tmux)",
	} {
		if !strings.Contains(pane, want) {
			t.Errorf("detail lacks %q:\n%s", want, pane)
		}
	}
}

func TestSessionsFooterShowsEnter(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(press(start(t, c, 160, 40), "6"))
	if !strings.Contains(v, "enter open") {
		t.Errorf("footer lacks %q:\n%s", "enter open", v)
	}
}

func TestOpenCommandIsMoshiWithTheDirectory(t *testing.T) {
	got := openCmd("/home/devel/coding/lazymoshi").Args
	want := []string{"moshi", "/home/devel/coding/lazymoshi"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("openCmd args = %q, want %q", got, want)
	}
}

func TestEnterBuildsTheOpenCommandForTheSelectedDirectoryWithoutRunningIt(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6").(Model)

	var built []string
	m.open = func(dir string) *exec.Cmd {
		built = append(built, dir)
		return exec.Command("moshi-lazymoshi-test-open-not-run", dir)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter returned no command")
	}
	if len(built) != 1 || built[0] != "/home/devel/coding/lazymoshi" {
		t.Errorf("enter built moshi for %q, want [/home/devel/coding/lazymoshi]", built)
	}
}

func TestOpenDoneRereadsEveryPanel(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	before := len(f.Calls())

	send(m, openDoneMsg{dir: "/home/devel/coding/lazymoshi"})
	if got := len(f.Calls()) - before; got != 10 {
		t.Errorf("moshi exiting ran %d reads, want 10", got)
	}
}

func TestFailedOpenIsLogged(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")

	next := send(m, openDoneMsg{dir: "/home/devel/coding/lazymoshi", err: errors.New("exec: moshi: not found")})
	if got := logLines(next.(Model)); !strings.Contains(got, "✗ moshi /home/devel/coding/lazymoshi") {
		t.Errorf("failed open is not logged as ✗:\n%s", got)
	}
}

func TestSessionRowsTruncatePathFromTheLeft(t *testing.T) {
	entries := []moshi.CwdEntry{{Cwd: "/home/devel/coding/example-service-troubleshoot/frontend-prod", Sources: []string{"claude"}, LastUsed: sessionsNow.Add(-32 * time.Minute)}}
	rows := sessionRows(entries, 22, sessionsNow)
	if got := ansi.Strip(rows[0]); lipgloss.Width(got) != 22 || !strings.HasPrefix(got, "…") || !strings.HasSuffix(strings.TrimRight(got, " "), "32m") {
		t.Errorf("row %q: want 22 cells, cut from the left, ending in its age", got)
	}
}
