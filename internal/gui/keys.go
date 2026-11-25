package gui

import (
	"strings"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// keyHint is one key and what it does, as the footer and help show it.
type keyHint struct {
	key  string
	desc string
}

// globalKeys are the keys every panel answers to.
var globalKeys = []keyHint{
	{"↑↓", "move"},
	{"tab", "next"},
	{"1–6", "jump"},
	{"←→", "tabs"},
	{"/", "filter"},
	{"R", "refresh"},
	{"?", "help"},
	{"q", "quit"},
}

// scrollKeys scroll the detail pane whatever panel is focused. The help overlay
// lists them after the global keys; the footer is full and leaves them out.
var scrollKeys = []keyHint{{"ctrl+d/u ctrl+e/y", "scroll detail"}}

// altKeys are the global keys the help overlay lists after the scroll keys and
// the footer leaves out: the alternate keys and the ones the footer has no room
// for.
var altKeys = []keyHint{
	{"jk", "move"},
	{"hl", "tabs"},
	{"[ ]", "tabs"},
	{"shift+tab", "prev panel"},
	{"ctrl+c", "quit"},
	{"esc", "close or clear filter"},
}

// panelKeys is each panel's own keys, shown in the footer before the global
// keys and listed in the help overlay. A panel's handler answers to its keys.
// Host and Doctor list theirs by tab or by state instead; see panelKeyHints.
var panelKeys = [numPanels][]keyHint{}

// panelKeyHints are the focused panel's own keys as the footer and help show
// them: Host's depend on the tab that is open, Doctor's on the feature selected.
func (m Model) panelKeyHints() []keyHint {
	switch m.focus {
	case panelHost:
		return m.hostKeyHints()
	case panelDoctor:
		return m.doctorKeyHints()
	case panelAgents:
		return agentsKeyHints()
	case panelSettings:
		return settingsKeyHints()
	case panelUsage:
		return usageKeyHints()
	case panelSessions:
		return sessionsKeyHints()
	}
	return panelKeys[m.focus]
}

// The keys each open mode answers to. While a mode is open the footer and the
// mode's box show these instead of the normal footer.
var (
	confirmKeys  = []keyHint{{"y", "confirm"}, {"n", "cancel"}}
	inputKeys    = []keyHint{{"enter", "submit"}, {"esc", "cancel"}}
	filterKeys   = []keyHint{{"enter", "keep"}, {"esc", "clear"}}
	helpModeKeys = []keyHint{{"esc", "close"}, {"?", "close"}}
)

// hintLine draws key hints as "key desc · key desc".
func hintLine(hints []keyHint) string {
	parts := make([]string, len(hints))
	for i, h := range hints {
		parts[i] = style.Accent.Render(h.key) + " " + style.Subtle.Render(h.desc)
	}
	return strings.Join(parts, style.Muted.Render(" · "))
}

// modeKeys are the keys of the open modal or filter, or nil when none is open.
func (m Model) modeKeys() []keyHint {
	switch {
	case m.dlg.kind == confirmDialog:
		return confirmKeys
	case m.dlg.kind == inputDialog:
		return inputKeys
	case m.help:
		return helpModeKeys
	case m.filters[m.focus].editing:
		return filterKeys
	}
	return nil
}
