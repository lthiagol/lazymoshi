// Package gui is the Bubble Tea front end. It reads moshi-hook state only
// through the moshi.Client it is given.
package gui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// cwdLimit is how many session directories the Sessions panel reads.
const cwdLimit = 20

// Model is the lazymoshi screen: six panels filled from moshi-hook reads, the
// detail pane for the focused panel's selected row, and the log pane.
type Model struct {
	client *moshi.Client
	width  int
	height int

	focus   panelID
	cursor  [numPanels]int // the selected row of each panel
	tab     int            // the focused panel's active detail tab
	showAll bool           // Agents lists every target, not only installed ones

	status   result[moshi.Status]
	doctor   result[moshi.Doctor]
	probe    result[moshi.Probe]
	version  result[string]
	settings result[moshi.Settings]
	usage    result[[]moshi.UsageSnapshot]
	cwd      result[[]moshi.CwdEntry]
	e2ee     result[moshi.E2EE]
}

// New returns the program model. It reads moshi-hook through c.
func New(c *moshi.Client) tea.Model {
	return Model{client: c}
}

// Init starts every read.
func (m Model) Init() tea.Cmd {
	return m.refresh()
}

// refresh fires every read at once. Each one lands as a readDone message.
func (m Model) refresh() tea.Cmd {
	c := m.client
	return tea.Batch(
		fetch(c.Status),
		fetch(c.Doctor),
		fetch(c.Probe),
		fetch(c.Version),
		fetch(c.Settings),
		fetch(c.Usage),
		fetch(func() ([]moshi.CwdEntry, error) { return c.CwdList(cwdLimit) }),
		fetch(c.E2EE),
	)
}

// Update lands read results and handles keys and window size.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case readDone[moshi.Status]:
		m.status = landed(msg)
	case readDone[moshi.Doctor]:
		m.doctor = landed(msg)
	case readDone[moshi.Probe]:
		m.probe = landed(msg)
	case readDone[string]:
		m.version = landed(msg)
	case readDone[moshi.Settings]:
		m.settings = landed(msg)
	case readDone[[]moshi.UsageSnapshot]:
		m.usage = landed(msg)
	case readDone[[]moshi.CwdEntry]:
		m.cwd = landed(msg)
	case readDone[moshi.E2EE]:
		m.e2ee = landed(msg)
	}
	return m, nil
}

// handleKey runs the global keys: quit, refresh, panel focus, selection, detail
// tabs, and the Agents panel's show-all toggle.
func (m Model) handleKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "R":
		cmd := m.refresh()
		return m, cmd
	case "tab":
		m.focusPanel((m.focus + 1) % numPanels)
	case "shift+tab":
		m.focusPanel((m.focus + numPanels - 1) % numPanels)
	case "1", "2", "3", "4", "5", "6":
		m.focusPanel(panelID(key.String()[0] - '1'))
	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)
	case "[":
		m.cycleTab(-1)
	case "]":
		m.cycleTab(1)
	case "a":
		if m.focus == panelAgents {
			m.toggleAgents()
		}
	}
	return m, nil
}

// toggleAgents flips Agents between installed targets and every target. The
// selection stays on the same agent: at its new row if it is still listed, else
// on its nearest listed neighbour in full-list order, else row 0.
func (m *Model) toggleAgents() {
	name := ""
	if items := m.content(panelAgents).items; len(items) > 0 {
		name = items[m.selected(panelAgents, len(items))].name
	}
	m.showAll = !m.showAll
	m.cursor[panelAgents] = 0

	hooks := m.status.val.Hooks
	full := slices.IndexFunc(hooks, func(h moshi.Hook) bool { return h.Target == name })
	if full < 0 {
		return
	}
	listed := m.content(panelAgents).items
	for d := range len(hooks) {
		for _, i := range [...]int{full - d, full + d} {
			if i < 0 || i >= len(hooks) {
				continue
			}
			row := slices.IndexFunc(listed, func(it item) bool { return it.name == hooks[i].Target })
			if row >= 0 {
				m.cursor[panelAgents] = row
				return
			}
		}
	}
}

// focusPanel moves focus to p. The detail tab starts over on a new panel.
func (m *Model) focusPanel(p panelID) {
	if p != m.focus {
		m.focus = p
		m.tab = 0
	}
}

// moveCursor moves the focused panel's selection by d rows, stopping at the
// first and last row.
func (m *Model) moveCursor(d int) {
	n := len(m.content(m.focus).items)
	if n == 0 {
		return
	}
	m.cursor[m.focus] = m.selected(m.focus, n) + d
	m.cursor[m.focus] = max(0, min(m.cursor[m.focus], n-1))
}

// cycleTab moves the focused panel's detail tab by d, wrapping at both ends.
func (m *Model) cycleTab(d int) {
	n := len(panelTabs[m.focus])
	if n < 2 {
		return
	}
	m.tab = (m.tab + d + n) % n
}

// selected is panel p's selected row out of n, clamped so a list that shrank
// still has a valid selection.
func (m Model) selected(p panelID, n int) int {
	return max(0, min(m.cursor[p], n-1))
}

// View renders the screen in the alternate screen buffer.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}
