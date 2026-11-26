package gui

import (
	"fmt"
	"strings"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

const (
	minWidth  = 80
	minHeight = 24

	headerRows = 1
	footerRows = 1

	// logRows is the Log pane's height, border included.
	logRows = 7
	// leftMinWidth is the narrowest the panel column gets.
	leftMinWidth = 34
	// unfocusedRows caps the rows an unfocused panel shows; Host shows more.
	unfocusedRows     = 3
	hostUnfocusedRows = 5
)

// render composes the screen: the header, the panel column beside the detail
// and log panes, and the footer.
func (m Model) render() string {
	if m.width == 0 || m.height == 0 {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		msg := fmt.Sprintf("terminal too small: %d×%d, need %d×%d", m.width, m.height, minWidth, minHeight)
		return fitLine(style.Subtle.Render(msg), m.width)
	}

	body := m.height - headerRows - footerRows
	leftW := leftWidth(m.width)
	left := m.renderLeft(leftW, body)
	right := m.renderRight(m.width-leftW, body)

	lines := []string{m.renderHeader()}
	for i := 0; i < body; i++ {
		lines = append(lines, left[i]+right[i])
	}
	lines = append(lines, m.renderFooter())
	screen := strings.Join(lines, "\n")
	if box := m.overlayBox(); box != "" {
		screen = overlay(screen, box, m.width, m.height)
	}
	return screen
}

// leftWidth is the panel column's width: 38% of the screen, never under
// leftMinWidth.
func leftWidth(total int) int {
	return max(leftMinWidth, total*38/100)
}

// renderLeft stacks the six panels in h rows. The focused panel takes the
// rows the others leave.
func (m Model) renderLeft(w, h int) []string {
	var contents [numPanels]panelContent
	for p := range numPanels {
		contents[p] = m.content(p)
	}
	heights := m.panelHeights(contents, h)
	var lines []string
	for p := range numPanels {
		lines = append(lines, m.renderPanel(p, contents[p], w, heights[p])...)
	}
	return lines
}

// panelHeights is each panel's height, border included, in a column of h rows,
// contents being the panels' contents.
func (m Model) panelHeights(contents [numPanels]panelContent, h int) [numPanels]int {
	var rows [numPanels]int
	for p := range numPanels {
		n := len(contents[p].items)
		if contents[p].footnote != "" {
			n++
		}
		rows[p] = max(1, n)
	}
	return leftHeights(h, m.focus, rows)
}

// leftHeights splits h rows among the six panels, where rows[p] is how many
// rows panel p has to show. Each unfocused panel shows its rows up to its cap,
// and the focused panel takes the rest. The caps shrink only when h is too
// short for them to leave the focused panel three rows.
func leftHeights(h int, focus panelID, rows [numPanels]int) [numPanels]int {
	var hs [numPanels]int
	used := 0
	for limit := hostUnfocusedRows; limit >= 1; limit-- {
		used = 0
		for p := range numPanels {
			if p == focus {
				continue
			}
			capRows := min(unfocusedRows, limit)
			if p == panelHost {
				capRows = min(hostUnfocusedRows, limit)
			}
			hs[p] = 2 + min(rows[p], capRows)
			used += hs[p]
		}
		if h-used >= 3 {
			break
		}
	}
	hs[focus] = h - used
	return hs
}

// renderPanel draws one list panel, w by h cells. The selected row is marked,
// and the list scrolls so the selection sits on the bottom visible row when it
// is past the last one.
func (m Model) renderPanel(p panelID, c panelContent, w, h int) []string {
	focused := p == m.focus
	sel := m.selected(p, len(c.items))

	rows := make([]string, 0, len(c.items)+2)
	for i, it := range c.items {
		mark := "  "
		if i == sel {
			mark = style.Accent.Render("▸") + " "
		}
		rows = append(rows, mark+it.text)
	}
	if len(c.items) == 0 {
		rows = append(rows, "  "+c.placeholder())
	}
	if c.footnote != "" {
		rows = append(rows, "  "+style.Muted.Render(c.footnote))
	}

	start := panelStart(sel, h)
	title := fmt.Sprintf("%d %s", int(p)+1, panelNames[p]) + m.filterTitle(p)
	return box(title, c.count, rows[start:], w, h, focused)
}

// panelStart is the first row a panel h rows tall shows, with row sel
// selected: the list scrolls so the selection sits on the bottom visible row.
func panelStart(sel, h int) int {
	if inner := h - 2; sel >= inner {
		return sel - inner + 1
	}
	return 0
}

// renderRight stacks the detail pane above the log pane, in h rows.
func (m Model) renderRight(w, h int) []string {
	lines := m.renderDetail(m.content(m.focus), w, h-logRows)
	return append(lines, m.renderLog(w, logRows)...)
}
