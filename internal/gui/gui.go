// Package gui is the Bubble Tea front end. It reads moshi-hook state only
// through the moshi.Client it is given.
package gui

import (
	"os/exec"
	"slices"
	"strconv"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/gui/task"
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

	detailOff int        // the detail body's first line shown, or detailBottom; see detailTop
	shown     detailShow // what the detail pane showed at the last Update

	status    result[moshi.Status]
	doctor    result[moshi.Doctor]
	probe     result[moshi.Probe]
	version   result[string]
	settings  result[moshi.Settings]
	usage     result[[]moshi.UsageSnapshot]
	cwd       result[[]moshi.CwdEntry]
	e2ee      result[moshi.E2EE]
	manager   result[moshi.DaemonManager]
	service   result[moshi.ServiceInfo]
	keys      result[[]moshi.HostKey]
	keysAsked bool             // the SSH keys tab has been shown, so R and writes re-read the keys
	tail      result[[]string] // the Logs tab's last lines, read when the tab is shown
	streamed  []string         // lines a follow has streamed in, newest last
	follow    *logFollow       // the running logs -f, or nil
	config    configFile       // the Agents Config file tab's file and its read

	// readFile reads a hook's config file, editor builds the command that
	// edits one, and open builds the moshi command Sessions runs on a directory.
	// Tests replace them; New sets the real ones.
	readFile func(path string) ([]byte, error)
	editor   func(path string) *exec.Cmd
	open     func(dir string) *exec.Cmd

	// now is the clock the Usage and Sessions panels age by. Tests fix it; nil
	// means time.Now.
	now func() time.Time

	tasks   task.Manager // the write queue
	cmdLog  commandLog   // the Log pane's rows
	spin    spinner.Model
	ticking bool   // the spinner's tick loop is running
	dlg     dialog // the open confirm or input modal, if any
	help    bool   // the help overlay is open
	filters [numPanels]panelFilter

	// settling are the setting keys whose write has finished and whose settings
	// read has not landed yet; settledAt is the Log row id from before the read
	// that followed the last such write. See settleSetting and landSettings.
	settling  []string
	settledAt int
}

// New returns the program model. It reads moshi-hook through c.
func New(c *moshi.Client) tea.Model {
	spin := spinner.New(spinner.WithSpinner(spinner.MiniDot), spinner.WithStyle(style.Accent))
	return Model{client: c, spin: spin, readFile: readHookFile, editor: editorCmd, open: openCmd}
}

// clock is the time the Usage and Sessions panels age by.
func (m Model) clock() time.Time {
	if m.now == nil {
		return time.Now()
	}
	return m.now()
}

// Init asks Update to start every read. Update starts them, so their Log rows
// stay in the model Update keeps.
func (m Model) Init() tea.Cmd {
	return func() tea.Msg { return startReadsMsg{} }
}

// refresh fires every read at once, as one batch on a single Log row. Each read
// lands as a readDone message.
func (m *Model) refresh() tea.Cmd {
	c := m.client
	// The Config file tab re-reads its file: the write or edit that led here may
	// have changed it. syncConfig starts the read.
	m.config = configFile{}
	id := m.cmdLog.addBatch("refresh")
	reads := []tea.Cmd{
		fetch(id, "status --json", c.Status),
		fetch(id, "doctor --json", c.Doctor),
		fetch(id, "probe --json", c.Probe),
		fetch(id, "version", c.Version),
		fetch(id, "set", c.Settings),
		fetch(id, "usage", c.Usage),
		fetch(id, "cwd-list --json --limit "+strconv.Itoa(cwdLimit), func() ([]moshi.CwdEntry, error) {
			return c.CwdList(cwdLimit)
		}),
		fetch(id, "e2ee status", c.E2EE),
		fetch(id, "daemon manager", c.DaemonManager),
		fetch(id, "service info", c.ServiceInfo),
	}
	if m.keysAsked {
		reads = append(reads, fetch(id, "host list", c.HostKeys))
	}
	m.cmdLog.expect(id, len(reads))
	return tea.Batch(append(reads, m.spinStart())...)
}

// Update lands read results, write results and the spinner's ticks, and
// handles keys and window size. A landed read keeps the Agents selection on its
// agent, since a read can move the agent's row. Then the detail pane's scroll is
// brought in step with the screen it now shows, and the Config file tab's read
// with its agent.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	agent := m.selectedAgent()
	next, cmd := m.update(msg)
	if _, ok := msg.(readLanded); ok {
		next.followAgent(agent)
	}
	next.syncDetail()
	readFile := next.syncConfig()
	if readFile != nil {
		cmd = tea.Batch(cmd, readFile)
	}
	return next, cmd
}

// update is Update's work before the detail pane's scroll is synced.
func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	if r, ok := msg.(readLanded); ok {
		id, args, err := r.landedOn()
		m.cmdLog.landRead(id, args, err)
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.MouseClickMsg:
		cmd := m.mouseClick(tea.Mouse(msg))
		return m, cmd
	case tea.MouseWheelMsg:
		m.mouseWheel(tea.Mouse(msg))
	case followOpenMsg:
		cmd := m.followOpened(msg)
		return m, cmd
	case followLineMsg:
		cmd := m.followLine(msg)
		return m, cmd
	case followEndMsg:
		cmd := m.followEnded(msg)
		return m, cmd
	case startReadsMsg:
		cmd := m.refresh()
		return m, cmd
	case configReadMsg:
		m.config.land(msg)
	case openDoneMsg:
		cmd := m.openDone(msg)
		return m, cmd
	case editPeekMsg:
		cmd := m.editPeeked(msg)
		return m, cmd
	case editDoneMsg:
		cmd := m.editDone(msg)
		return m, cmd
	case taskDoneMsg:
		// settleSetting runs before refresh, so the refresh's Log row id is past
		// settledAt.
		m.settleSetting(m.finishTask(msg))
		reads := m.refresh()
		next := m.startNext()
		return m, tea.Batch(reads, next)
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		if !m.busy() {
			// The spinner stops when no write runs and no read is pending; the
			// next write or refresh starts it again.
			m.ticking = false
			cmd = nil
		}
		return m, cmd
	case readDone[moshi.Status]:
		m.status = landed(msg)
	case readDone[moshi.Doctor]:
		m.doctor = landed(msg)
	case readDone[moshi.Probe]:
		m.probe = landed(msg)
	case readDone[string]:
		m.version = landed(msg)
	case readDone[moshi.Settings]:
		m.landSettings(msg)
	case readDone[[]moshi.UsageSnapshot]:
		m.usage = landed(msg)
	case readDone[[]moshi.CwdEntry]:
		m.cwd = landed(msg)
	case readDone[moshi.E2EE]:
		m.e2ee = landed(msg)
	case readDone[moshi.DaemonManager]:
		m.manager = landed(msg)
	case readDone[moshi.ServiceInfo]:
		m.service = landed(msg)
	case readDone[[]moshi.HostKey]:
		m.keys = landed(msg)
	case readDone[[]string]:
		m.tail = landed(msg)
	default:
		// Other messages, such as a paste, go to the input field when one is open.
		if m.dlg.kind == inputDialog {
			m.dlg.field, _ = m.dlg.field.Update(msg)
		}
	}
	return m, nil
}

// handleKey runs the keys. ctrl+c always quits. An open modal, the help
// overlay and a filter being typed take the keys first; the rest are the global
// keys: quit, refresh, panel focus, selection, detail tabs, detail scroll,
// filter, help, and the Agents panel's show-all toggle.
func (m Model) handleKey(key tea.KeyPressMsg) (Model, tea.Cmd) {
	if key.String() == "ctrl+c" {
		cmd := m.quit()
		return m, cmd
	}
	switch {
	case m.dlg.kind != noDialog:
		cmd := m.dialogKey(key)
		return m, cmd
	case m.help:
		if s := key.String(); s == "esc" || s == "?" {
			m.help = false
		}
		return m, nil
	case m.filters[m.focus].editing:
		m.filterKey(key)
		return m, nil
	}

	if m.focus == panelHost {
		if hostCmd, ok := m.hostKey(key.String()); ok {
			return m, hostCmd
		}
	}
	if m.focus == panelDoctor {
		if doctorCmd, ok := m.doctorKey(key.String()); ok {
			return m, doctorCmd
		}
	}
	if m.focus == panelAgents {
		if agentCmd, ok := m.agentsKey(key.String()); ok {
			return m, agentCmd
		}
	}
	if m.focus == panelSettings {
		if settingCmd, ok := m.settingsKey(key.String()); ok {
			return m, settingCmd
		}
	}
	if m.focus == panelUsage {
		if usageCmd, ok := m.usageKey(key.String()); ok {
			return m, usageCmd
		}
	}
	if m.focus == panelSessions {
		if sessionCmd, ok := m.sessionsKey(key.String()); ok {
			return m, sessionCmd
		}
	}

	var cmd tea.Cmd
	switch key.String() {
	case "q":
		cmd = m.quit()
	case "R":
		cmd = m.refresh()
		if m.focus == panelHost && m.tab == hostLogs {
			// After refresh, so refresh's spinner ticks are the only ones; the
			// tail read goes first in the batch so the ticks stop once it lands.
			cmd = tea.Batch(m.reloadLog(), cmd)
		}
	case "/":
		m.filters[m.focus].editing = true
	case "?":
		m.help = true
	case "esc":
		if m.filters[m.focus].active() {
			m.filters[m.focus] = panelFilter{}
			m.cursor[m.focus] = 0
		}
	case "tab":
		cmd = m.focusPanel((m.focus + 1) % numPanels)
	case "shift+tab":
		cmd = m.focusPanel((m.focus + numPanels - 1) % numPanels)
	case "1", "2", "3", "4", "5", "6":
		cmd = m.focusPanel(panelID(key.String()[0] - '1'))
	case "j", "down":
		m.moveCursor(1)
	case "k", "up":
		m.moveCursor(-1)
	case "[", "h", "left":
		cmd = m.cycleTab(-1)
	case "]", "l", "right":
		cmd = m.cycleTab(1)
	case "ctrl+d":
		m.scrollDetail(max(1, m.detailRoom()/2))
	case "ctrl+u":
		m.scrollDetail(-max(1, m.detailRoom()/2))
	case "ctrl+e":
		m.scrollDetail(1)
	case "ctrl+y":
		m.scrollDetail(-1)
	case "a":
		if m.focus == panelAgents {
			m.toggleAgents()
		}
	}
	return m, cmd
}

// toggleAgents flips Agents between installed targets and every target. The
// selection stays on the same agent: at its new row if it is still listed, else
// on its nearest listed neighbour in the display order it had, else row 0.
func (m *Model) toggleAgents() {
	before := m.content(panelAgents).items
	at := 0
	if len(before) > 0 {
		at = m.selected(panelAgents, len(before))
	}
	m.showAll = !m.showAll
	m.cursor[panelAgents] = 0

	listed := m.content(panelAgents).items
	for d := range len(before) {
		for _, i := range [...]int{at - d, at + d} {
			if i < 0 || i >= len(before) {
				continue
			}
			row := slices.IndexFunc(listed, func(it item) bool { return it.name == before[i].name })
			if row >= 0 {
				m.cursor[panelAgents] = row
				return
			}
		}
	}
}

// selectedAgent is the target the Agents panel's selection is on, or "" when the
// panel lists none.
func (m Model) selectedAgent() string {
	items := m.content(panelAgents).items
	if len(items) == 0 {
		return ""
	}
	return items[m.selected(panelAgents, len(items))].name
}

// followAgent moves the Agents selection to agent's row, where a landed read
// has left it. An agent the panel no longer lists leaves the selection where it
// is.
func (m *Model) followAgent(agent string) {
	if agent == "" {
		return
	}
	items := m.content(panelAgents).items
	if i := slices.IndexFunc(items, func(it item) bool { return it.name == agent }); i >= 0 {
		m.cursor[panelAgents] = i
	}
}

// focusPanel moves focus to p. The detail tab starts over on a new panel, and
// leaving Host stops a running log follow.
func (m *Model) focusPanel(p panelID) tea.Cmd {
	if p == m.focus {
		return nil
	}
	cmd := m.stopFollow()
	m.focus = p
	m.tab = 0
	return cmd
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

// cycleTab moves the focused panel's detail tab by d, wrapping at both ends. It
// returns what the tab it lands on needs to read.
func (m *Model) cycleTab(d int) tea.Cmd {
	n := len(m.tabNames(m.focus))
	if n < 2 {
		return nil
	}
	return m.selectTab((m.tab + d + n) % n)
}

// selectTab makes tab i the focused panel's active detail tab. It returns what
// the tab needs to read.
func (m *Model) selectTab(i int) tea.Cmd {
	old := m.tab
	m.tab = i
	return m.tabChanged(old)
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
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
