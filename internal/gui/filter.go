package gui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// panelFilter is one panel's list filter: the text its rows must contain, and
// whether the user is typing it now.
type panelFilter struct {
	text    string
	editing bool
}

// active reports whether the filter narrows the list.
func (f panelFilter) active() bool {
	return f.text != ""
}

// filterKey edits the focused panel's filter while the user types it. enter
// keeps the filter, esc clears it, and every other key that prints is typed.
func (m *Model) filterKey(key tea.KeyPressMsg) {
	p := m.focus
	f := &m.filters[p]
	switch key.String() {
	case "enter":
		f.editing = false
	case "esc":
		m.filters[p] = panelFilter{}
		m.cursor[p] = 0
	case "backspace":
		if r := []rune(f.text); len(r) > 0 {
			f.text = string(r[:len(r)-1])
			m.cursor[p] = 0
		}
	default:
		if key.Text != "" {
			f.text += key.Text
			m.cursor[p] = 0
		}
	}
}

// applyFilter keeps the items of c whose name contains the panel's filter text,
// ignoring case. The count becomes shown of total. A panel that has not landed
// is left as it is.
func (m Model) applyFilter(p panelID, c panelContent) panelContent {
	text := m.filters[p].text
	if text == "" || c.note != "" {
		return c
	}
	want := strings.ToLower(text)
	total := len(c.items)
	var kept []item
	for _, it := range c.items {
		if strings.Contains(strings.ToLower(it.name), want) {
			kept = append(kept, it)
		}
	}
	c.items = kept
	c.count = fmt.Sprintf("%d/%d", len(kept), total)
	if len(kept) == 0 {
		c.note = style.Muted.Render("no match")
	}
	return c
}

// filterTitle is the text a panel's title border carries while its filter is
// active or being typed, e.g. " /ses▏". It is "" otherwise.
func (m Model) filterTitle(p panelID) string {
	f := m.filters[p]
	if !f.active() && !f.editing {
		return ""
	}
	if f.editing {
		return " /" + f.text + "▏"
	}
	return " /" + f.text
}
