package gui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// renderHeader draws the one-row bar across the top: the app name, the host's
// name, the installed version and pairing on the left, and the alerts flush
// right. A value that has not landed is left out.
func (m Model) renderHeader() string {
	left := style.AppName.Render("◆ lazymoshi")
	var parts []string
	if m.status.good() && m.status.val.DisplayName != "" {
		parts = append(parts, style.Plain.Render(m.status.val.DisplayName))
	}
	if m.version.good() && m.version.val != "" {
		parts = append(parts, style.Subtle.Render("moshi-hook "+m.version.val))
	}
	if m.status.good() {
		word := "unpaired"
		if m.status.val.Paired {
			word = "paired"
		}
		parts = append(parts, style.Subtle.Render(word))
	}
	if len(parts) > 0 {
		left += "  " + strings.Join(parts, style.Muted.Render(" · "))
	}

	var alerts []string
	if runs, warn := m.daemonDrift(); warn {
		alerts = append(alerts, style.Warn.Render("⚠ daemon "+driftText(runs)))
	}
	if n := m.staleAgents(); n > 0 {
		word := "agents"
		if n == 1 {
			word = "agent"
		}
		alerts = append(alerts, style.Bad.Render(fmt.Sprintf("%d %s stale", n, word)))
	}
	right := strings.Join(alerts, style.Muted.Render(" · "))

	gap := max(2, m.width-lipgloss.Width(left)-lipgloss.Width(right))
	return fitLine(left+strings.Repeat(" ", gap)+right, m.width)
}

// staleAgents counts the installed hooks that are not up to date.
func (m Model) staleAgents() int {
	n := 0
	for _, h := range m.status.val.Hooks {
		if h.Installed() && !h.Healthy() {
			n++
		}
	}
	return n
}
