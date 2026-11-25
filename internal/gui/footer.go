package gui

import (
	"strings"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// keyHint is one key and what it does, as the footer shows it.
type keyHint struct {
	key  string
	desc string
}

// globalKeys are the keys every panel answers to. The footer lists them after
// the focused panel's own keys.
var globalKeys = []keyHint{
	{"↑↓", "move"},
	{"tab", "next"},
	{"1–6", "jump"},
	{"[ ]", "tabs"},
	{"R", "refresh"},
	{"q", "quit"},
}

// renderFooter draws the one-row key bar. The left part holds the focused
// panel's own keys; no panel binds any yet.
func (m Model) renderFooter() string {
	hints := make([]string, len(globalKeys))
	for i, h := range globalKeys {
		hints[i] = style.Accent.Render(h.key) + " " + style.Subtle.Render(h.desc)
	}
	line := " " + style.Muted.Render("│") + " " + strings.Join(hints, style.Muted.Render(" · "))
	return fitLine(line, m.width)
}
