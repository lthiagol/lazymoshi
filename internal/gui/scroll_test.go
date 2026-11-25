package gui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// ctrlKey sends the ctrl chord of r.
func ctrlKey(m tea.Model, r rune) tea.Model {
	return send(m, tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl})
}

// checksAt80x24 is the Doctor panel at 80x24 on its Checks tab, where the 19
// body lines overflow the 10 rows the detail pane has.
func checksAt80x24(t *testing.T) Model {
	t.Helper()
	c, _ := fixtureClient(t)
	m := start(t, c, 80, 24)
	return press(m, "2").(Model)
}

func TestCtrlDAndCtrlUScrollTheDetailBody(t *testing.T) {
	m := checksAt80x24(t)
	pane := detailPane(view(m), 80)
	if !strings.Contains(pane, "✓ daemon") || paneLine(pane, "↓ 9 more") == "" {
		t.Fatalf("Checks at 80x24 does not open on its top with ↓ 9 more:\n%s", pane)
	}

	m = ctrlKey(m, 'd').(Model)
	pane = detailPane(view(m), 80)
	if strings.Contains(pane, "✓ daemon") || !strings.Contains(pane, "✗ claude") {
		t.Errorf("ctrl+d did not move the body half a pane down:\n%s", pane)
	}
	if paneLine(pane, "↑ 5 above · ↓ 4 more") == "" {
		t.Errorf("ctrl+d lacks the position hint ↑ 5 above · ↓ 4 more:\n%s", pane)
	}
	if paneLine(pane, "Doctor › Agent inbox") == "" || paneLine(pane, "Checks  Features") == "" {
		t.Errorf("scrolling moved the title or the tab row:\n%s", pane)
	}

	m = ctrlKey(m, 'u').(Model)
	pane = detailPane(view(m), 80)
	if !strings.Contains(pane, "✓ daemon") || paneLine(pane, "↓ 9 more") == "" {
		t.Errorf("ctrl+u did not scroll back to the top:\n%s", pane)
	}

	m = ctrlKey(m, 'e').(Model)
	pane = detailPane(view(m), 80)
	if strings.Contains(pane, "Host          ✓ daemon") || paneLine(pane, "↑ 1 above · ↓ 8 more") == "" {
		t.Errorf("ctrl+e did not move the body one line:\n%s", pane)
	}
	m = ctrlKey(m, 'y').(Model)
	if m.detailOff != 0 {
		t.Errorf("ctrl+y left the offset at %d, want 0", m.detailOff)
	}
}

func TestScrollClampsAtEitherEnd(t *testing.T) {
	m := checksAt80x24(t)
	for range 10 {
		m = ctrlKey(m, 'd').(Model)
	}
	pane := detailPane(view(m), 80)
	if m.detailOff != 9 {
		t.Errorf("ctrl+d past the end left the offset at %d, want 9", m.detailOff)
	}
	if paneLine(pane, "↑ 9 above") == "" || strings.Contains(pane, "more") {
		t.Errorf("the last line shows a hint other than ↑ 9 above:\n%s", pane)
	}
	if !strings.Contains(pane, "[4] moshi-hook install --target cursor") {
		t.Errorf("the body does not end on its last line:\n%s", pane)
	}

	for range 10 {
		m = ctrlKey(m, 'u').(Model)
	}
	if m.detailOff != 0 {
		t.Errorf("ctrl+u past the top left the offset at %d, want 0", m.detailOff)
	}
}

func TestScrollOffsetResetsOnSelectionPanelAndTabChange(t *testing.T) {
	cases := []struct {
		name string
		pre  []string // pressed before the body is scrolled
		keys []string // pressed after it
	}{
		{"j", nil, []string{"j"}},
		{"k", []string{"j"}, []string{"k"}},
		{"]", nil, []string{"]"}},
		{"[", nil, []string{"["}},
		{"focus away and back", nil, []string{"1", "2"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := checksAt80x24(t)
			for _, k := range tc.pre {
				m = press(m, k).(Model)
			}
			m = ctrlKey(m, 'd').(Model)
			if m.detailOff == 0 {
				t.Fatal("ctrl+d did not scroll before the change")
			}
			for _, k := range tc.keys {
				m = press(m, k).(Model)
			}
			if m.detailOff != 0 {
				t.Errorf("offset after %v is %d, want 0", tc.keys, m.detailOff)
			}
			if pane := detailPane(view(m), 80); tc.name == "j" && !strings.Contains(pane, "✓ daemon") {
				t.Errorf("the body after j does not start at its top:\n%s", pane)
			}
		})
	}
}

func TestResizeClampsTheDetailBody(t *testing.T) {
	m := checksAt80x24(t)
	for range 10 {
		m = ctrlKey(m, 'd').(Model)
	}

	// A taller window gives the body more rows, so the offset must come back
	// from the end to the last line that still fills the pane.
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 30}).(Model)
	if m.detailOff != 3 {
		t.Errorf("offset after growing to 80x30 is %d, want 3", m.detailOff)
	}
	pane := detailPane(view(m), 80)
	if paneLine(pane, "↑ 3 above") == "" || !strings.Contains(pane, "[4] moshi-hook install --target cursor") {
		t.Errorf("80x30 does not show the body's last lines with ↑ 3 above:\n%s", pane)
	}

	// Tall enough for the whole body: nothing is above or below it.
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 40}).(Model)
	pane = detailPane(view(m), 80)
	if m.detailOff != 0 || strings.Contains(pane, "↑") || strings.Contains(pane, "↓") {
		t.Errorf("80x40 fits the body but the offset is %d with a hint:\n%s", m.detailOff, pane)
	}
}

func TestContentThatShrinksClampsTheDetailBody(t *testing.T) {
	m := checksAt80x24(t)
	for range 10 {
		m = ctrlKey(m, 'd').(Model)
	}

	// A refresh that reads a shorter doctor: the body now fits, so the offset
	// goes back to the top and the hint goes.
	d := m.doctor.val
	d.Checks = d.Checks[:2]
	d.Fixes = nil
	m = send(m, readDone[moshi.Doctor]{val: d}).(Model)
	if m.detailOff != 0 {
		t.Errorf("offset after the body shrank to fit is %d, want 0", m.detailOff)
	}
	if pane := detailPane(view(m), 80); strings.Contains(pane, "more") || strings.Contains(pane, "above") {
		t.Errorf("a body that fits still shows a hint:\n%s", pane)
	}
}

func TestScrollKeysAreIgnoredWhileAModalIsOpen(t *testing.T) {
	cases := []struct {
		name   string
		open   string
		shown  string // on screen while the mode is open
		closer string
	}{
		{"confirm", "F", "Run moshi-hook doctor -y", "n"},
		{"help", "?", "esc or ? closes", "?"},
		{"filter", "/", "/▏", "enter"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := checksAt80x24(t)
			m = ctrlKey(m, 'd').(Model)
			before := m.detailOff

			m = press(m, tc.open).(Model)
			m = ctrlKey(m, 'd').(Model)
			m = ctrlKey(m, 'e').(Model)
			if m.detailOff != before {
				t.Errorf("scroll keys moved the body from %d to %d while %s was open", before, m.detailOff, tc.name)
			}
			if !strings.Contains(view(m), tc.shown) {
				t.Errorf("%s is no longer open after the scroll keys:\n%s", tc.name, view(m))
			}

			m = press(m, tc.closer).(Model)
			m = ctrlKey(m, 'u').(Model)
			if m.detailOff == before {
				t.Errorf("ctrl+u did nothing once %s closed", tc.name)
			}
		})
	}
}

func TestHelpListsTheScrollKeysButTheFooterDoesNot(t *testing.T) {
	m := checksAt80x24(t)
	if got := lastLine(view(m)); strings.Contains(got, "scroll") {
		t.Errorf("footer lists the scroll keys: %q", got)
	}

	m = press(m, "?").(Model)
	if !strings.Contains(view(m), "ctrl+d/u ctrl+e/y") || !strings.Contains(view(m), "scroll detail") {
		t.Errorf("help lacks the scroll keys:\n%s", view(m))
	}

	// The longest tab, E2EE on Host, has the most keys: its help still fits 80x24.
	c, _ := fixtureClient(t)
	h := start(t, c, 80, 24)
	for range 3 {
		h = press(h, "]")
	}
	h = press(h, "?")
	if !strings.Contains(view(h), "esc or ? closes") {
		t.Errorf("help on Host E2EE at 80x24 is cut off:\n%s", view(h))
	}
}

func TestLogsTabPinsToItsNewestLineUntilScrolledUp(t *testing.T) {
	c, _ := hostClient(t)
	m := start(t, c, 80, 24).(Model)
	for range hostLogs {
		m = press(m, "]").(Model)
	}

	pane := detailPane(view(m), 80)
	if !strings.Contains(pane, "09:54:05.335") || paneLine(pane, "↑ 10 above") == "" {
		t.Fatalf("Logs at 80x24 is not pinned to its newest line:\n%s", pane)
	}

	m = ctrlKey(m, 'u').(Model)
	pane = detailPane(view(m), 80)
	if strings.Contains(pane, "09:54:05.335") || paneLine(pane, "↑ 5 above · ↓ 5 more") == "" {
		t.Fatalf("ctrl+u did not scroll Logs up from its newest line:\n%s", pane)
	}
	first := paneLine(pane, "time=")

	// A streamed line arrives while the user reads older lines: the view holds.
	m.follow = &logFollow{}
	next, _ := m.Update(followLineMsg{f: m.follow, line: "streamed-new"})
	m = next.(Model)
	pane = detailPane(view(m), 80)
	if paneLine(pane, "time=") != first || strings.Contains(pane, "streamed-new") {
		t.Errorf("a streamed line moved the scrolled Logs view:\n%s", pane)
	}
	if paneLine(pane, "↑ 5 above · ↓ 6 more") == "" {
		t.Errorf("Logs hint after a streamed line is wrong:\n%s", pane)
	}

	// Scrolling back down to the newest line pins it again, streamed line and all.
	for range 2 {
		m = ctrlKey(m, 'd').(Model)
	}
	if m.detailOff != detailBottom {
		t.Errorf("scrolling to the bottom did not re-pin Logs, offset %d", m.detailOff)
	}
	if pane = detailPane(view(m), 80); !strings.Contains(pane, "streamed-new") {
		t.Errorf("re-pinned Logs lacks the newest line:\n%s", pane)
	}
}

func TestLogsResizeToTheNewestLineStillPins(t *testing.T) {
	c, _ := hostClient(t)
	m := start(t, c, 80, 24).(Model)
	for range hostLogs {
		m = press(m, "]").(Model)
	}
	m = ctrlKey(m, 'y').(Model)
	if m.detailOff == detailBottom {
		t.Fatal("ctrl+y did not scroll Logs up from its newest line")
	}

	// The taller pane fits the held line as the newest: Logs pins again.
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 26}).(Model)
	if m.detailOff != detailBottom {
		t.Errorf("resize to the newest line left Logs at offset %d, want it pinned", m.detailOff)
	}

	m.follow = &logFollow{}
	next, _ := m.Update(followLineMsg{f: m.follow, line: "streamed-new"})
	m = next.(Model)
	if pane := detailPane(view(m), 80); !strings.Contains(pane, "streamed-new") {
		t.Errorf("a streamed line after the resize is not shown:\n%s", pane)
	}
}

func TestDetailBorderKeepsItsWidthWithAHint(t *testing.T) {
	const hint = "↑ 5 above · ↓ 4 more"
	for w := 4; w <= 50; w++ {
		rows := boxFoot("Doctor › Agent inbox & alerts", "", hint, nil, w, 4, false)
		bottom := ansi.Strip(rows[len(rows)-1])
		if got := lipgloss.Width(bottom); got != w {
			t.Errorf("width %d: bottom border %q is %d cells wide", w, bottom, got)
		}
	}
	if bottom := ansi.Strip(boxFoot("t", "", hint, nil, 46, 4, false)[3]); !strings.Contains(bottom, hint) {
		t.Errorf("a wide border lacks the hint: %q", bottom)
	}
}
