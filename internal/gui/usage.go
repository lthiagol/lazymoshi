package gui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// usageBarCells is the width of a window's bar in the detail pane. A narrower
// pane shortens the bar before it cuts the reset time.
const usageBarCells = 20

// usageKeyHints are the keys the Usage panel answers to, as the footer and help
// show them.
func usageKeyHints() []keyHint {
	return []keyHint{{"s", "sync"}}
}

// usageKey answers the keys the Usage panel takes: s runs usage --sync through
// the write queue, with no confirm. It reports false for any other key.
func (m *Model) usageKey(key string) (tea.Cmd, bool) {
	if key != "s" {
		return nil, false
	}
	return m.queueWrite("usage --sync", (*moshi.Client).UsageSync), true
}

// usageName is an account's row and detail title: its agent and label.
func usageName(u moshi.UsageSnapshot) string {
	return u.Agent + " " + u.AccountLabel
}

// selectedSnapshot is the Usage panel's selected account. It reports false when
// no row is selected or the read has not landed.
func (m Model) selectedSnapshot() (moshi.UsageSnapshot, bool) {
	c := m.content(panelUsage)
	if len(c.items) == 0 || !m.usage.good() {
		return moshi.UsageSnapshot{}, false
	}
	name := c.items[m.selected(panelUsage, len(c.items))].name
	for _, u := range m.usage.val {
		if usageName(u) == name {
			return u, true
		}
	}
	return moshi.UsageSnapshot{}, false
}

// usageBody is the Usage detail for account u, w cells wide: one line per window
// with its label, a bar of its used share, its percentage and when it resets,
// then how long ago the snapshot was captured.
func (m Model) usageBody(u moshi.UsageSnapshot, w int) []string {
	now := m.clock()
	labelW := 0
	for _, win := range u.Windows {
		labelW = max(labelW, lipgloss.Width(win.Label))
	}
	var lines []string
	for _, win := range u.Windows {
		reset := "resets —"
		if !unset(win.ResetsAt) {
			reset = "resets in " + durText(win.ResetsAt.Sub(now))
		}
		// The line is the label, a space, the bar, a space, the percentage in four
		// cells, two spaces, then the reset.
		barW := max(5, min(usageBarCells, w-labelW-8-lipgloss.Width(reset)))
		pct := fmt.Sprintf("%.0f%%", win.UsedPercentage)
		lines = append(lines, style.Plain.Render(padRight(win.Label, labelW))+" "+
			usageBar(win.UsedPercentage, barW)+" "+
			style.Subtle.Render(padLeft(pct, 4))+"  "+
			style.Muted.Render(reset))
	}
	if !unset(u.CapturedAt) {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, style.Muted.Render("captured "+ageText(now.Sub(u.CapturedAt))+" ago"))
	}
	return lines
}

// usageBar is a bar n cells wide with the used share of pct filled: green under
// 50%, yellow from 50% to under 80%, red from 80%.
func usageBar(pct float64, n int) string {
	filled := max(0, min(int(math.Round(pct/100*float64(n))), n))
	fill := style.Good
	switch {
	case pct >= 80:
		fill = style.Bad
	case pct >= 50:
		fill = style.Warn
	}
	return fill.Render(strings.Repeat("█", filled)) + style.Muted.Render(strings.Repeat("░", n-filled))
}

// durText is a duration as hours and minutes, or days and hours, e.g. "3h12m"
// or "5d4h". A negative duration reads as zero.
func durText(d time.Duration) string {
	d = max(0, d)
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd%dh", int(d.Hours())/24, int(d.Hours())%24)
	case d >= time.Hour:
		return fmt.Sprintf("%dh%dm", int(d.Hours()), int(d.Minutes())%60)
	}
	return fmt.Sprintf("%dm", int(d.Minutes()))
}
