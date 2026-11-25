package gui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// detailBottom is the scroll offset of a Logs tab pinned to its newest line. It
// holds as lines arrive, until the user scrolls up from the bottom.
const detailBottom = -1

// detailShow is what the detail pane shows: the focused panel, its tab and the
// selected row. A change in any of them starts the body's scroll over.
type detailShow struct {
	panel panelID
	tab   int
	row   string
}

// renderDetail draws the detail pane for the focused panel's selected row,
// c being that panel's content: the title "<panel> › <row>", the panel's tab
// row, and the row's fields as label: value lines. A Host or Doctor row shows
// the body of the active tab instead, the same for every row. Only the body
// scrolls; a hint in the bottom border says what lies above and below it.
func (m Model) renderDetail(c panelContent, w, h int) []string {
	title, head, body := m.detailParts(c, w)
	room := max(0, h-2-len(head))
	top := m.detailTop(len(body), room)
	shown := slices.Concat(head, body[top:min(len(body), top+room)])
	for i := range shown {
		shown[i] = " " + shown[i]
	}
	return boxFoot(title, "", scrollHint(top, len(body), room), shown, w, h, false)
}

// detailParts is the detail pane's title, its rows above the body and its body,
// for the focused panel's selected row, w cells wide.
func (m Model) detailParts(c panelContent, w int) (title string, head, body []string) {
	title = panelNames[m.focus]
	head = m.detailHead(w)
	switch {
	case m.focus == panelDoctor:
		if len(c.items) > 0 {
			title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		}
		body = m.doctorBody(w - 3)
	case len(c.items) == 0:
		body = []string{c.placeholder()}
	case m.focus == panelHost:
		title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		body = m.hostBody()
	case m.focus == panelAgents:
		title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		h, _ := m.selectedHook()
		body = m.agentBody(h, w-3)
	case m.focus == panelSettings:
		name := c.items[m.selected(m.focus, len(c.items))].name
		title += " › " + name
		if st, ok := settingNamed(m.settings.val, name); ok {
			body = m.settingBody(st, w-3)
		}
	case m.focus == panelUsage:
		title += " › " + c.items[m.selected(m.focus, len(c.items))].name
		if u, ok := m.selectedSnapshot(); ok {
			body = m.usageBody(u, w-3)
		}
	case m.focus == panelSessions:
		it := c.items[m.selected(m.focus, len(c.items))]
		title += " › " + it.name
		body = append(fieldLines(it.fields), "", style.Muted.Render("enter open in moshi (tmux)"))
	default:
		it := c.items[m.selected(m.focus, len(c.items))]
		title += " › " + it.name
		body = fieldLines(it.fields)
	}
	return title, head, body
}

// detailHead is the detail pane's rows above its body: the tab row, the rule
// under the active tab and a blank line. A panel with no tabs has none.
func (m Model) detailHead(w int) []string {
	tabs := m.tabNames(m.focus)
	if len(tabs) == 0 {
		return nil
	}
	avail := w - 3 // the box's inner width, less the one-space indent
	return []string{tabRow(tabs, m.tab, avail), tabUnderline(tabs, m.tab, avail), ""}
}

// detailSize is the detail pane's width and height at the current window size:
// the right column, above the Log pane.
func (m Model) detailSize() (w, h int) {
	return max(0, m.width-leftWidth(m.width)), max(0, m.height-headerRows-footerRows-logRows)
}

// detailRoom is how many body lines the detail pane shows: its height less the
// border and the rows above the body.
func (m Model) detailRoom() int {
	w, h := m.detailSize()
	return max(0, h-2-len(m.detailHead(w)))
}

// detailNow is the focused panel's detail pane at the current size: its title,
// the rows above its body and its body.
func (m Model) detailNow() (title string, head, body []string) {
	w, _ := m.detailSize()
	return m.detailParts(m.content(m.focus), w)
}

// pinsBottom reports whether the detail body is the Logs tail, which starts
// pinned to its newest line.
func (m Model) pinsBottom() bool {
	return m.focus == panelHost && m.tab == hostLogs
}

// detailTop is the first body line the pane shows, of n body lines in room
// rows. A pinned body shows its last room lines; otherwise the offset is held,
// clamped to the body.
func (m Model) detailTop(n, room int) int {
	last := max(0, n-room)
	if m.detailOff == detailBottom {
		return last
	}
	return max(0, min(m.detailOff, last))
}

// scrollDetail moves the detail body by d lines, stopping at its first and last
// line. On the Logs tab, reaching the last line pins it there again.
func (m *Model) scrollDetail(d int) {
	_, _, body := m.detailNow()
	room := m.detailRoom()
	last := max(0, len(body)-room)
	top := max(0, min(m.detailTop(len(body), room)+d, last))
	m.detailOff = top
	if top == last && m.pinsBottom() {
		m.detailOff = detailBottom
	}
}

// syncDetail brings the detail body's scroll in step with the screen. A new
// panel, tab or selected row starts the body over, at its top or, on Logs, its
// bottom. A body that got shorter, or a pane that got taller, clamps the offset.
func (m *Model) syncDetail() {
	show := detailShow{panel: m.focus, tab: m.tab, row: m.selectedName()}
	if show != m.shown {
		m.shown = show
		m.detailOff = 0
		if m.pinsBottom() {
			m.detailOff = detailBottom
		}
	}
	if m.detailOff == detailBottom {
		return
	}
	_, _, body := m.detailNow()
	room := m.detailRoom()
	m.detailOff = m.detailTop(len(body), room)
	if m.pinsBottom() && m.detailOff == max(0, len(body)-room) {
		m.detailOff = detailBottom
	}
}

// selectedName is the title of the focused panel's selected row, or "" when the
// panel lists none.
func (m Model) selectedName() string {
	c := m.content(m.focus)
	if len(c.items) == 0 {
		return ""
	}
	return c.items[m.selected(m.focus, len(c.items))].name
}

// scrollHint is the dim note in the detail pane's bottom border: how many body
// lines lie above the top shown and below the last of room, e.g. "↑ 3 above ·
// ↓ 12 more". It is "" when nothing lies outside the pane.
func scrollHint(top, n, room int) string {
	var parts []string
	if top > 0 {
		parts = append(parts, fmt.Sprintf("↑ %d above", top))
	}
	if below := n - top - room; below > 0 {
		parts = append(parts, fmt.Sprintf("↓ %d more", below))
	}
	return strings.Join(parts, " · ")
}

// fieldLine is one label: value line of a detail body.
func fieldLine(label, value string) string {
	return style.Subtle.Render(label+":") + " " + value
}

// fieldLines is the detail body lines of a row's fields.
func fieldLines(fields []field) []string {
	lines := make([]string, 0, len(fields))
	for _, f := range fields {
		lines = append(lines, fieldLine(f.label, f.value))
	}
	return lines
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
