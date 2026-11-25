package gui

import (
	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// renderFooter draws the one-row key bar: the focused panel's own keys, then
// the global keys. While a modal, the help overlay or a filter is open, the bar
// shows that mode's keys instead.
func (m Model) renderFooter() string {
	if mode := m.modeKeys(); mode != nil {
		return fitLine(" "+hintLine(mode), m.width)
	}
	bar := style.Muted.Render("│")
	line := " " + bar + " " + hintLine(globalKeys)
	if own := panelKeys[m.focus]; len(own) > 0 {
		line = " " + hintLine(own) + " " + bar + " " + hintLine(globalKeys)
	}
	return fitLine(line, m.width)
}
