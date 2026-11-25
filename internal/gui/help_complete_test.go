package gui

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// designGlobal are the global keys DESIGN.md's Keys section names, as the help
// overlay shows them.
var designGlobal = []string{
	"↑↓", "jk", "←→", "hl", "[ ]", "ctrl+d/u ctrl+e/y", "tab", "shift+tab", "1–6", "/", "R", "?", "q", "ctrl+c", "esc",
}

// designKeys are the panel keys DESIGN.md's Keys section names: those under ""
// are answered on every tab of the panel, the rest on the tab named.
var designKeys = [numPanels]map[string][]string{
	panelHost: {
		"":         {"r", "p", "P"},
		"Update":   {"U", "v"},
		"E2EE":     {"e", "d", "o"},
		"SSH keys": {"x"},
		"Logs":     {"f"},
	},
	panelDoctor:   {"": {"f", "F"}},
	panelAgents:   {"": {"i", "I", "u", "e", "a"}},
	panelSettings: {"": {"space", "enter"}},
	panelUsage:    {"": {"s"}},
	panelSessions: {"": {"enter"}},
}

// listed reports whether text shows key as a token of its own: after the start
// of a line, a space, a rule or a dot, and before a space or the end of a line.
// So "tab" is not listed by "shift+tab".
func listed(text, key string) bool {
	re := regexp.MustCompile(`(?m)(^|[\s│·])` + regexp.QuoteMeta(key) + `(\s|$)`)
	return re.MatchString(text)
}

// TestHelpListsEveryKeyTheFooterAndDesignShow goes through every panel and tab.
// On each, the footer on screen shows the keys the focused panel and the global
// bar answer to, and the ? overlay lists each of them and each key DESIGN.md
// names for that context.
func TestHelpListsEveryKeyTheFooterAndDesignShow(t *testing.T) {
	c, _ := fixtureClient(t)
	base := start(t, c, 160, 60)

	for p := panelID(0); p < numPanels; p++ {
		tabs := panelTabs[p]
		if len(tabs) == 0 {
			tabs = []string{""}
		}
		for i, tab := range tabs {
			name := panelNames[p]
			if tab != "" {
				name += " › " + tab
			}
			t.Run(name, func(t *testing.T) {
				m := press(base, strconv.Itoa(int(p)+1))
				for range i {
					m = press(m, "]")
				}

				hints := slices.Concat(globalKeys, m.(Model).panelKeyHints())
				footer := lastLine(view(m))
				for _, h := range hints {
					if !listed(footer, h.key) {
						t.Errorf("footer does not show %q:\n%s", h.key, footer)
					}
				}

				// The box's closing line names esc and ? itself, so it is left out:
				// only the key rows may show a key.
				help := ansi.Strip(press(m, "?").(Model).helpView())
				help = strings.ReplaceAll(help, "esc or ? closes", "")
				for _, h := range hints {
					if !listed(help, h.key) {
						t.Errorf("help overlay does not list footer key %q", h.key)
					}
				}
				want := slices.Concat(designGlobal, designKeys[p][""], designKeys[p][tab])
				for _, key := range want {
					if !listed(help, key) {
						t.Errorf("help overlay does not list DESIGN.md key %q", key)
					}
				}
			})
		}
	}
}
