package gui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// helpView is the help overlay's box: the global keys, then the focused
// panel's keys.
func (m Model) helpView() string {
	lines := []string{style.AppName.Render("Keys"), "", style.Muted.Render("Global")}
	lines = append(lines, keyRows(slices.Concat(globalKeys, scrollKeys, altKeys))...)
	lines = append(lines, "", style.Muted.Render(panelNames[m.focus]))
	if own := m.panelKeyHints(); len(own) > 0 {
		lines = append(lines, keyRows(own)...)
	} else {
		lines = append(lines, style.Muted.Render("no keys yet"))
	}
	lines = append(lines, "", style.Muted.Render("mouse: click focuses, selects, switches tab · wheel scrolls"))
	lines = append(lines, "", style.Subtle.Render("esc or ? closes"))
	return modalBox(strings.Join(lines, "\n"), "", "")
}

// keyRows lays hints out as key and description columns, one row each.
func keyRows(hints []keyHint) []string {
	w := 0
	for _, h := range hints {
		w = max(w, lipgloss.Width(h.key))
	}
	rows := make([]string, len(hints))
	for i, h := range hints {
		rows[i] = style.Accent.Render(padRight(h.key, w)) + "  " + style.Subtle.Render(h.desc)
	}
	return rows
}

// overlayBox is the box drawn over the screen: the open modal, or the help
// overlay. It is "" when neither is open.
func (m Model) overlayBox() string {
	if m.help {
		return m.helpView()
	}
	return m.modalView()
}
