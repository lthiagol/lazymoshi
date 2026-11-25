package gui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// box draws a bordered panel w cells wide and h rows tall, border included.
// The title sits in the top border at the left, the count at the right. A body
// line is cut to the inner width, and rows past the inner height are dropped.
// A focused box has the accent border and title.
func box(title, count string, body []string, w, h int, focused bool) []string {
	return boxFoot(title, count, "", body, w, h, focused)
}

// boxFoot is box with foot, a dim note, set in the bottom border at the left.
// A foot too long for the border is cut. An empty foot draws a plain border.
func boxFoot(title, count, foot string, body []string, w, h int, focused bool) []string {
	if w < 4 || h < 2 {
		rows := make([]string, max(0, h))
		for i := range rows {
			rows[i] = strings.Repeat(" ", max(0, w))
		}
		return rows
	}
	edge, titleStyle := style.Edge, style.PanelTitle
	if focused {
		edge, titleStyle = style.FocusEdge, style.PanelTitleActive
	}

	label := ""
	if count != "" {
		label = " " + count + " "
	}
	name := ansi.Truncate(title, max(0, w-7-lipgloss.Width(label)), "…")
	dashes := max(1, w-6-lipgloss.Width(name)-lipgloss.Width(label))
	top := edge.Render("╭─") + titleStyle.Render(" "+name+" ") +
		edge.Render(strings.Repeat("─", dashes)) + label + edge.Render("─╮")

	inner := w - 2
	side := edge.Render("│")
	rows := []string{top}
	for i := 0; i < h-2; i++ {
		line := ""
		if i < len(body) {
			line = body[i]
		}
		rows = append(rows, side+fitLine(line, inner)+side)
	}
	bottom := edge.Render("╰" + strings.Repeat("─", inner) + "╯")
	if foot != "" && inner >= 5 {
		foot = ansi.Truncate(foot, inner-4, "…")
		dashes := inner - 3 - lipgloss.Width(foot)
		bottom = edge.Render("╰─") + style.Muted.Render(" "+foot+" ") + edge.Render(strings.Repeat("─", dashes)+"╯")
	}
	return append(rows, bottom)
}

// fitLine cuts s to w cells and pads it to exactly w.
func fitLine(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

// padRight pads s with spaces to w cells. A wider s is left as it is.
func padRight(s string, w int) string {
	return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s)))
}

// padLeft pads s with spaces on the left to w cells. A wider s is left as it is.
func padLeft(s string, w int) string {
	return strings.Repeat(" ", max(0, w-lipgloss.Width(s))) + s
}
