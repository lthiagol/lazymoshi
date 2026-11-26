package gui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// wheelLines is how many lines a wheel notch scrolls the detail pane.
const wheelLines = 3

// clickGuard is how long after a modal opens its buttons ignore clicks, so the
// second press of a double-click that opened it cannot answer it unseen.
const clickGuard = 400 * time.Millisecond

// rect is a block of screen cells: x and y its top left, w by h cells.
type rect struct{ x, y, w, h int }

// has reports whether the cell at x, y lies in r.
func (r rect) has(x, y int) bool {
	return x >= r.x && x < r.x+r.w && y >= r.y && y < r.y+r.h
}

// mouseOff reports whether the mouse does nothing: before the first size, or
// on the too-small screen.
func (m Model) mouseOff() bool {
	return m.width < minWidth || m.height < minHeight
}

// panelRects are the six panels' boxes on screen, from the heights renderLeft
// lays them out with.
func (m Model) panelRects() [numPanels]rect {
	var contents [numPanels]panelContent
	for p := range numPanels {
		contents[p] = m.content(p)
	}
	heights := m.panelHeights(contents, m.height-headerRows-footerRows)
	var rs [numPanels]rect
	y := headerRows
	for p := range numPanels {
		rs[p] = rect{0, y, leftWidth(m.width), heights[p]}
		y += heights[p]
	}
	return rs
}

// detailRect is the detail pane's box on screen.
func (m Model) detailRect() rect {
	w, h := m.detailSize()
	return rect{leftWidth(m.width), headerRows, w, h}
}

// panelAt is the panel whose box holds x, y.
func (m Model) panelAt(x, y int) (panelID, rect, bool) {
	for p, r := range m.panelRects() {
		if r.has(x, y) {
			return panelID(p), r, true
		}
	}
	return 0, rect{}, false
}

// rowAt is the list row of panel p, in box r, drawn on screen line y, as
// renderPanel scrolls it. It is false on the border or past the last row.
func (m Model) rowAt(p panelID, r rect, y int) (int, bool) {
	if y <= r.y || y >= r.y+r.h-1 {
		return 0, false
	}
	n := len(m.content(p).items)
	row := panelStart(m.selected(p, n), r.h) + y - r.y - 1
	return row, row < n
}

// tabAt is the detail tab whose name sits at x, y on the tab row, as tabRow
// lays it out.
func (m Model) tabAt(x, y int) (int, bool) {
	tabs := m.tabNames(m.focus)
	d := m.detailRect()
	if len(tabs) == 0 || y != d.y+1 {
		return 0, false
	}
	// The tab row follows the left border and the body's one-space indent.
	first, last, gap := tabLayout(tabs, m.tab, d.w-3)
	at := d.x + 2
	for i := first; i < last; i++ {
		w := lipgloss.Width(tabs[i])
		if x >= at && x < at+w {
			return i, true
		}
		at += w + gap
	}
	return 0, false
}

// buttonAt is the open modal's button at x, y, from where overlay centres the
// box and modalKeyLine lays its last line out.
func (m Model) buttonAt(x, y int) (modalButton, bool) {
	box := m.modalView()
	if box == "" {
		return modalButton{}, false
	}
	bx, by := overlayOrigin(box, m.width, m.height)
	// The key line closes the box, above its bottom border; the buttons sit on
	// its first row should the hints wrap.
	keys := lipgloss.NewStyle().Width(lipgloss.Width(box) - 4).Render(m.modalKeyLine())
	if y != by+lipgloss.Height(box)-1-lipgloss.Height(keys) {
		return modalButton{}, false
	}
	at := bx + 2 // after the border and the padding
	for _, b := range m.modalButtons() {
		w := lipgloss.Width(b.label)
		if x >= at && x < at+w {
			return b, true
		}
		at += w + len(buttonGap)
	}
	return modalButton{}, false
}

// mouseClick runs a left click. On an open modal only its buttons answer, each
// as its key, once clickGuard has passed since it opened; the help overlay and a filter being typed take no clicks. Else a
// click on a panel focuses it and selects the row under it, and a click on a
// detail tab switches to it, each by the same path as the keys.
func (m *Model) mouseClick(ms tea.Mouse) tea.Cmd {
	if ms.Button != tea.MouseLeft || m.mouseOff() {
		return nil
	}
	switch {
	case m.dlg.kind != noDialog:
		if m.clock().Sub(m.dlg.opened) < clickGuard {
			return nil
		}
		if b, ok := m.buttonAt(ms.X, ms.Y); ok {
			return m.dialogKey(b.key)
		}
		return nil
	case m.help, m.filters[m.focus].editing:
		return nil
	}
	if p, r, ok := m.panelAt(ms.X, ms.Y); ok {
		row, onRow := m.rowAt(p, r, ms.Y)
		cmd := m.focusPanel(p)
		if onRow {
			m.cursor[p] = row
		}
		return cmd
	}
	if i, ok := m.tabAt(ms.X, ms.Y); ok && i != m.tab {
		return m.selectTab(i)
	}
	return nil
}

// mouseWheel scrolls what lies under the pointer: the focused panel's selection
// by a row, or the detail pane by wheelLines. Unfocused panels and the Log pane
// ignore the wheel, as does the screen under a modal, the help overlay or a
// filter being typed.
func (m *Model) mouseWheel(ms tea.Mouse) {
	if m.mouseOff() || m.dlg.kind != noDialog || m.help || m.filters[m.focus].editing {
		return
	}
	d := 0
	switch ms.Button {
	case tea.MouseWheelUp:
		d = -1
	case tea.MouseWheelDown:
		d = 1
	default:
		return
	}
	if p, _, ok := m.panelAt(ms.X, ms.Y); ok {
		if p == m.focus {
			m.moveCursor(d)
		}
		return
	}
	if m.detailRect().has(ms.X, ms.Y) {
		m.scrollDetail(d * wheelLines)
	}
}
