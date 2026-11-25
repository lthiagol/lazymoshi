package gui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// usageNow is the fixed clock the Usage fixture is checked at: 13:00 UTC, so
// the 5h window resets in 4h40m, the 7d and Fable windows in 5d4h, and the
// snapshot, captured at 12:49 UTC, is 10m old.
var usageNow = time.Date(2026, 11, 25, 13, 0, 0, 0, time.UTC)

// atTime returns m with its clock fixed at now.
func atTime(m tea.Model, now time.Time) Model {
	mm := m.(Model)
	mm.now = func() time.Time { return now }
	return mm
}

func TestUsageDetailShowsBarsPercentAndResetTimes(t *testing.T) {
	c, _ := fixtureClient(t)
	m := atTime(press(start(t, c, 120, 40), "5"), usageNow)

	v := view(m)
	pane := detailPane(v, 120)
	if !strings.Contains(pane, "Usage › claude-code Max (u•••@e•••.io)") {
		t.Fatalf("detail title lacks the agent and account label:\n%s", pane)
	}
	want := []string{
		// The bar is 20 cells, then the percentage in four cells, two spaces, the reset.
		strings.Repeat("░", 20) + "   0%  resets in 4h40m",
		strings.Repeat("█", 3) + strings.Repeat("░", 17) + "  13%  resets in 5d4h",
		strings.Repeat("░", 20) + "   0%  resets in 5d4h",
		"captured 10m ago",
	}
	for _, w := range want {
		if !strings.Contains(pane, w) {
			t.Errorf("detail lacks %q:\n%s", w, pane)
		}
	}
}

func TestUsageBarColorsByShare(t *testing.T) {
	cases := []struct {
		pct    float64
		filled int
		fill   lipgloss.Style
	}{
		{0, 0, style.Good},
		{49, 10, style.Good},
		{50, 10, style.Warn},
		{79, 16, style.Warn},
		{80, 16, style.Bad},
		{100, 20, style.Bad},
	}
	for _, c := range cases {
		want := c.fill.Render(strings.Repeat("█", c.filled)) + style.Muted.Render(strings.Repeat("░", 20-c.filled))
		if got := usageBar(c.pct, 20); got != want {
			t.Errorf("usageBar(%v, 20) = %q, want %q", c.pct, got, want)
		}
	}
}

func TestUsageDetailShortensItsBarBeforeCuttingTheReset(t *testing.T) {
	c, _ := fixtureClient(t)
	m := atTime(press(start(t, c, 80, 40), "5"), usageNow)

	// At 80 columns the pane's body is 43 cells: the bar takes 16 of them, so 13%
	// fills two cells.
	pane := detailPane(view(m), 80)
	if !strings.Contains(pane, "resets in 5d4h") {
		t.Errorf("80 columns cut the reset time:\n%s", pane)
	}
	if !strings.Contains(pane, strings.Repeat("█", 2)+strings.Repeat("░", 14)+"  13%") {
		t.Errorf("80 columns did not shorten the 7d bar to 16 cells:\n%s", pane)
	}
}

func TestUsageDurationText(t *testing.T) {
	cases := map[time.Duration]string{
		-time.Minute:                       "0m",
		9 * time.Minute:                    "9m",
		3*time.Hour + 12*time.Minute:       "3h12m",
		5*24*time.Hour + 4*time.Hour:       "5d4h",
		24*time.Hour + 59*time.Minute + 30: "1d0h",
	}
	for d, want := range cases {
		if got := durText(d); got != want {
			t.Errorf("durText(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestUsageSKeyQueuesUsageSyncWithoutConfirm(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("usage --sync", moshi.Result{})
	m := press(start(t, c, 120, 40), "5")

	after := press(m, "s").(Model)
	if after.dlg.kind != noDialog {
		t.Errorf("s opened a confirm")
	}
	if n := callCount(f, "usage --sync"); n != 1 {
		t.Errorf("s ran usage --sync %d times, want 1", n)
	}
}

func TestUsageFooterShowsSync(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(press(start(t, c, 160, 40), "5"))
	if !strings.Contains(v, "s sync") {
		t.Errorf("footer lacks %q:\n%s", "s sync", v)
	}
}
