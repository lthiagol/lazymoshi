package gui

import (
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// renderDetail draws the detail pane for the focused panel's selected row,
// c being that panel's content: the title "<panel> › <row>", the panel's tab
// row, and the row's fields as label: value lines. A Host or Doctor row shows
// the body of the active tab instead, the same for every row.
func (m Model) renderDetail(c panelContent, w, h int) []string {
	title := panelNames[m.focus]
	var body []string
	if tabs := m.tabNames(m.focus); len(tabs) > 0 {
		avail := w - 3 // the box's inner width, less the one-space indent
		body = append(body, tabRow(tabs, m.tab, avail), tabUnderline(tabs, m.tab, avail), "")
	}
	switch {
	case m.focus == panelDoctor:
		if len(c.items) > 0 {
			title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		}
		body = append(body, m.doctorBody(w-3)...)
	case len(c.items) == 0:
		body = append(body, c.placeholder())
	case m.focus == panelHost:
		title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		body = append(body, m.hostBody(h-2-len(body))...)
	default:
		it := c.items[m.selected(m.focus, len(c.items))]
		title += " › " + it.name
		for _, f := range it.fields {
			body = append(body, fieldLine(f.label, f.value))
		}
	}
	for i := range body {
		body[i] = " " + body[i]
	}
	return box(title, "", body, w, h, false)
}

// fieldLine is one label: value line of a detail body.
func fieldLine(label, value string) string {
	return style.Subtle.Render(label+":") + " " + value
}

// Gaps between tab names: two spaces when the row fits, one when it does not.
const (
	tabGapWide   = 2
	tabGapNarrow = 1
)

// tabLayout picks the tabs a row of width cells shows. All of them fit at the
// wide gap, or all at the narrow gap; else the run of tabs around the active
// one that fits at the narrow gap, so the active tab is whole. It returns the
// shown tabs as the half-open range [first, last) and the gap.
func tabLayout(names []string, active, width int) (first, last, gap int) {
	span := func(from, to, gap int) int {
		w := gap * (to - from - 1)
		for _, n := range names[from:to] {
			w += lipgloss.Width(n)
		}
		return w
	}
	for _, gap := range []int{tabGapWide, tabGapNarrow} {
		if span(0, len(names), gap) <= width {
			return 0, len(names), gap
		}
	}
	first, last = active, active+1
	for grew := true; grew; {
		grew = false
		if first > 0 && span(first-1, last, tabGapNarrow) <= width {
			first--
			grew = true
		}
		if last < len(names) && span(first, last+1, tabGapNarrow) <= width {
			last++
			grew = true
		}
	}
	return first, last, tabGapNarrow
}

// tabRow lays the shown tab names out on one line within width cells, the
// active one in the accent.
func tabRow(names []string, active, width int) string {
	first, last, gap := tabLayout(names, active, width)
	parts := make([]string, 0, last-first)
	for i := first; i < last; i++ {
		if i == active {
			parts = append(parts, style.ActiveTab.Render(names[i]))
		} else {
			parts = append(parts, style.Subtle.Render(names[i]))
		}
	}
	return strings.Join(parts, strings.Repeat(" ", gap))
}

// tabUnderline draws a rule under the active tab's name, on the line below the
// tab row, which is laid out within width cells.
func tabUnderline(names []string, active, width int) string {
	first, _, gap := tabLayout(names, active, width)
	offset := 0
	for _, n := range names[first:active] {
		offset += lipgloss.Width(n) + gap
	}
	return strings.Repeat(" ", offset) + style.Accent.Render(strings.Repeat("━", lipgloss.Width(names[active])))
}
