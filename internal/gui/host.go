package gui

import (
	"bufio"
	"context"
	"io"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/gui/task"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// The Host panel's detail tabs, as indexes into panelTabs[panelHost].
const (
	hostStatus = iota
	hostUpdate
	hostService
	hostE2EE
	hostSSH
	hostLogs
)

// logTailLines is how many lines of the log the Logs tab reads when it is shown.
const logTailLines = 200

// followLines bounds the lines a follow keeps: the newest are kept.
const followLines = 1000

// writeRun is a write on the client, as queueWrite runs it.
type writeRun func(c *moshi.Client) (moshi.WriteResult, error)

// logFollow is a running `logs -f`. cancel stops the command. rc is its output,
// once the open has landed, and r reads it a line at a time.
type logFollow struct {
	cancel context.CancelFunc
	rc     io.ReadCloser
	r      *bufio.Reader
}

// followOpenMsg is the open of a follow's stream: rc, or the error it failed
// with. f is the follow the open was for.
type followOpenMsg struct {
	f   *logFollow
	rc  io.ReadCloser
	err error
}

// followLineMsg is a line the follow f read from its stream.
type followLineMsg struct {
	f    *logFollow
	line string
}

// followEndMsg is the end of follow f's stream: io.EOF when the command exited,
// else the read's error.
type followEndMsg struct {
	f   *logFollow
	err error
}

// tabNames are panel p's detail tab names as the tab row shows them. Logs says
// it is following while a stream runs.
func (m Model) tabNames(p panelID) []string {
	names := panelTabs[p]
	if p == panelHost && m.follow != nil {
		names = slices.Clone(names)
		names[hostLogs] = "Logs (following)"
	}
	return names
}

// hostBody is the body of the active Host tab. Every Host row shows the same
// tab.
func (m Model) hostBody() []string {
	switch m.tab {
	case hostUpdate:
		return m.hostUpdateBody()
	case hostService:
		return m.hostServiceBody()
	case hostE2EE:
		return m.hostE2EEBody()
	case hostSSH:
		return m.hostSSHBody()
	case hostLogs:
		return m.logsBody()
	}
	return m.hostStatusBody()
}

// hostStatusBody is the Status tab: the status read, then the probe.
func (m Model) hostStatusBody() []string {
	var lines []string
	if m.status.good() {
		s := m.status.val
		lines = append(lines,
			fieldLine("paired", yesNo(s.Paired)),
			fieldLine("display name", s.DisplayName),
			fieldLine("host id", s.HostID),
			fieldLine("platform", s.Platform),
			fieldLine("base url", s.BaseURL),
			fieldLine("socket", s.SocketPath),
			fieldLine("log path", s.LogPath),
			fieldLine("secret store", s.SecretStore),
		)
	} else {
		lines = append(lines, fieldLine("status", loadNote(m.status)))
	}
	if m.probe.good() {
		p := m.probe.val
		lines = append(lines,
			fieldLine("installed", yesNo(p.Installed)),
			fieldLine("running", yesNo(p.Running)),
			fieldLine("gateway", yesNo(p.Gateway)),
		)
	} else {
		lines = append(lines, fieldLine("probe", loadNote(m.probe)))
	}
	return lines
}

// hostUpdateBody is the Update tab: the installed version, the running one and
// the auto-update setting. The running version is the daemon's, from the
// gateway check, when that check warns; else it is the installed one.
func (m Model) hostUpdateBody() []string {
	installed := valueOf(m.version, func(v string) string { return v })
	running := installed
	if runs, warn := m.daemonDrift(); warn && runs != "" {
		running = runs + "  " + style.Warn.Render("⚠ restart needed")
	} else if warn {
		running = style.Warn.Render("⚠ out of date")
	}
	return []string{
		fieldLine("installed", installed),
		fieldLine("running", running),
		fieldLine("auto-update", m.autoUpdate()),
	}
}

// hostServiceBody is the Service tab: the daemon's manager and its running state,
// the service's details, then the hint for the keys the manager takes.
func (m Model) hostServiceBody() []string {
	daemon := valueOf(m.probe, func(p moshi.Probe) string {
		if p.Running {
			return style.Good.Render("● running")
		}
		return style.Muted.Render("○ stopped")
	})
	lines := []string{
		fieldLine("manager", valueOf(m.manager, managerText)),
		fieldLine("daemon", daemon),
		"",
	}
	if m.service.good() {
		for _, l := range m.service.val.Lines {
			lines = append(lines, style.Subtle.Render(l))
		}
	} else {
		lines = append(lines, loadNote(m.service))
	}
	if m.manager.good() {
		lines = append(lines, style.Muted.Render(serviceHint(m.manager.val)))
	}
	return lines
}

// serviceHint says which keys the Service tab takes for the manager that runs
// the daemon.
func serviceHint(mgr moshi.DaemonManager) string {
	switch mgr {
	case moshi.DaemonBrew:
		return "managed by brew services · r restart"
	case moshi.DaemonMoshiService:
		return "r restart · u uninstall the service"
	}
	return "i install the service (runs it in the background)"
}

// serviceKeyHints are the Service tab's keys that the manager allows: i installs
// a service nothing manages, u uninstalls the moshi-hook service. None when the
// manager is not read yet or is brew.
func (m Model) serviceKeyHints() []keyHint {
	if !m.manager.good() {
		return nil
	}
	switch m.manager.val {
	case moshi.DaemonNone:
		return []keyHint{{"i", "install"}}
	case moshi.DaemonMoshiService:
		return []keyHint{{"u", "uninstall"}}
	}
	return nil
}

// managerText names what runs the daemon, as the Service tab shows it.
func managerText(mgr moshi.DaemonManager) string {
	switch mgr {
	case moshi.DaemonBrew:
		return "brew services (sh.brew.moshi-hook)"
	case moshi.DaemonMoshiService:
		return "moshi-hook service"
	}
	return "none — restart by hand"
}

// hostE2EEBody is the E2EE tab: the policy, then any other lines of the read.
func (m Model) hostE2EEBody() []string {
	if !m.e2ee.good() {
		return []string{fieldLine("e2ee", loadNote(m.e2ee))}
	}
	lines := []string{fieldLine("e2ee", m.e2ee.val.Policy)}
	for _, l := range m.e2ee.val.Lines {
		lines = append(lines, style.Subtle.Render(l))
	}
	return lines
}

// hostSSHBody is the SSH keys tab: one line per key, or none.
func (m Model) hostSSHBody() []string {
	if !m.keys.good() {
		return []string{loadNote(m.keys)}
	}
	if len(m.keys.val) == 0 {
		return []string{style.Muted.Render("No host pairings.")}
	}
	lines := make([]string, len(m.keys.val))
	for i, k := range m.keys.val {
		lines[i] = style.Plain.Render(k.Raw)
	}
	return lines
}

// logsBody is the Logs tab: the tail read when the tab was shown, then the lines
// a follow streamed. The detail pane pins it to its newest line.
func (m Model) logsBody() []string {
	var lines []string
	if m.tail.good() {
		lines = append(lines, m.tail.val...)
	} else {
		lines = append(lines, loadNote(m.tail))
	}
	lines = append(lines, m.streamed...)
	for i := range lines {
		lines[i] = style.Subtle.Render(lines[i])
	}
	return lines
}

// autoUpdate is the auto-update setting's value, or a note while it is unread.
func (m Model) autoUpdate() string {
	return valueOf(m.settings, func(s moshi.Settings) string {
		st, _ := settingNamed(s, "auto-update")
		return st.Value
	})
}

// yesNo is "yes" or "no".
func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// hostKeyHints are the keys the Host panel answers to on the active tab, with
// the keys every tab shares.
func (m Model) hostKeyHints() []keyHint {
	shared := []keyHint{{"r", "restart"}, {"p", "pair"}, {"P", "unpair"}}
	switch m.tab {
	case hostUpdate:
		return append([]keyHint{{"U", "update"}, {"v", "version"}}, shared...)
	case hostE2EE:
		return append([]keyHint{{"e", "enable"}, {"d", "disable"}, {"o", "rotate"}}, shared...)
	case hostSSH:
		return append([]keyHint{{"x", "revoke"}}, shared...)
	case hostService:
		return append(m.serviceKeyHints(), shared...)
	case hostLogs:
		word := "follow"
		if m.follow != nil {
			word = "stop following"
		}
		return append([]keyHint{{"f", word}}, shared...)
	}
	return shared
}

// hostKey answers the keys the Host panel takes: r, p and P on every tab, the
// rest only on the tab they belong to. It reports false for a key the panel does
// not take, which the global keys then handle.
func (m *Model) hostKey(key string) (tea.Cmd, bool) {
	switch key {
	case "r":
		return m.restartDaemon(), true
	case "p":
		m.input("pairing token", func(m *Model, token string) tea.Cmd {
			return m.queueWrite("pair", pairRun(token))
		})
		return nil, true
	case "P":
		m.confirmWrite("Unpair this host from Moshi?", "unpair", (*moshi.Client).Unpair)
		return nil, true
	}

	switch m.tab {
	case hostUpdate:
		switch key {
		case "U":
			m.confirmWrite("Update moshi-hook to the latest release?", "update", updateRun(""))
			return nil, true
		case "v":
			m.input("version (e.g. 0.4.65)", func(m *Model, version string) tea.Cmd {
				m.confirmWrite("Update moshi-hook to "+version+"?", "update", updateRun(version))
				return nil
			})
			return nil, true
		}
	case hostE2EE:
		switch key {
		case "e":
			m.confirmWrite("Enable E2EE on this host?", "e2ee enable", (*moshi.Client).E2EEEnable)
			return nil, true
		case "d":
			m.confirmWrite("Disable E2EE? Keys are kept 7 days.", "e2ee disable", (*moshi.Client).E2EEDisable)
			return nil, true
		case "o":
			m.confirmWrite("Rotate the E2EE keys?", "e2ee rotate", (*moshi.Client).E2EERotate)
			return nil, true
		}
	case hostSSH:
		if key == "x" {
			m.input("key id to revoke", func(m *Model, id string) tea.Cmd {
				m.confirmWrite("Revoke host key "+id+"?", "host revoke "+id, func(c *moshi.Client) (moshi.WriteResult, error) {
					return c.HostRevoke(id)
				})
				return nil
			})
			return nil, true
		}
	case hostService:
		switch {
		case key == "i" && m.manager.good() && m.manager.val == moshi.DaemonNone:
			m.confirmWrite("Install the moshi-hook background service?", "service install", (*moshi.Client).ServiceInstall)
			return nil, true
		case key == "u" && m.manager.good() && m.manager.val == moshi.DaemonMoshiService:
			m.confirmWrite("Uninstall the moshi-hook service? The daemon stops.", "service uninstall", (*moshi.Client).ServiceUninstall)
			return nil, true
		}
	case hostLogs:
		if key == "f" {
			return m.toggleFollow(), true
		}
	}
	return nil, false
}

// updateRun is the update write: to the latest release when version is empty.
func updateRun(version string) writeRun {
	return func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.Update(version)
	}
}

// pairRun is the pair write for token. Its Log row shows the command without
// the token.
func pairRun(token string) writeRun {
	return func(c *moshi.Client) (moshi.WriteResult, error) {
		res, err := c.Pair(token)
		if len(res.Args) > 0 {
			res.Args = []string{"moshi-hook", "pair", "--token", "<token>"}
		}
		return res, err
	}
}

// restartDaemon asks to restart the daemon with the manager that runs it. With no
// manager, or none read yet, nothing runs: the Log says why.
func (m *Model) restartDaemon() tea.Cmd {
	if !m.manager.good() {
		m.cmdLog.add("restart daemon", logFailed, []string{"daemon manager not read yet: press R to read it again"})
		return nil
	}
	mgr := m.manager.val
	if mgr == moshi.DaemonNone {
		m.cmdLog.add("restart daemon", logFailed, []string{"none — restart by hand"})
		return nil
	}
	m.confirmWrite("Restart the moshi-hook daemon?", "restart daemon", func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.RestartDaemon(mgr)
	})
	return nil
}

// confirmWrite asks question, and queues the write titled title that run makes
// when the user answers yes.
func (m *Model) confirmWrite(question, title string, run writeRun) {
	m.confirm(question, func(m *Model) tea.Cmd {
		return m.queueWrite(title, run)
	})
}

// queueWrite queues the write titled title that run makes on the client, and
// returns the command that starts it, as enqueue does.
func (m *Model) queueWrite(title string, run writeRun) tea.Cmd {
	c := m.client
	return m.enqueue(task.Task{
		Title: title,
		Run: func(context.Context) (moshi.WriteResult, error) {
			return run(c)
		},
	})
}

// tabChanged runs what the Host tabs need when the active tab moves off old. A
// running follow stops when Logs is left. Logs reads its tail whenever it is
// shown, and SSH keys are read the first time their tab is shown.
func (m *Model) tabChanged(old int) tea.Cmd {
	if m.focus != panelHost {
		return nil
	}
	c := m.client
	var cmds []tea.Cmd
	if old == hostLogs {
		cmds = append(cmds, m.stopFollow())
	}
	switch m.tab {
	case hostLogs:
		m.streamed = nil
		m.tail = result[[]string]{}
		cmds = append(cmds, m.readLogTail())
	case hostSSH:
		if !m.keysAsked {
			m.keysAsked = true
			cmds = append(cmds, fireRead(m, "host list", c.HostKeys))
		}
	}
	return tea.Batch(cmds...)
}

// readLogTail reads the log's last logTailLines lines into the Logs tab.
func (m *Model) readLogTail() tea.Cmd {
	c := m.client
	return fireRead(m, "logs -n "+strconv.Itoa(logTailLines), func() ([]string, error) {
		return c.Logs(logTailLines)
	})
}

// reloadLog is what R does on the Logs tab when no follow runs: the streamed
// lines go and the tail is read again. A running follow is left alone.
func (m *Model) reloadLog() tea.Cmd {
	if m.follow != nil {
		return nil
	}
	m.streamed = nil
	return m.readLogTail()
}

// toggleFollow starts the logs -f stream, or stops it when one runs.
func (m *Model) toggleFollow() tea.Cmd {
	if m.follow != nil {
		return m.stopFollow()
	}
	ctx, cancel := context.WithCancel(context.Background())
	f := &logFollow{cancel: cancel}
	m.follow = f
	m.streamed = nil
	c := m.client
	return func() tea.Msg {
		rc, err := c.LogsFollow(ctx)
		return followOpenMsg{f: f, rc: rc, err: err}
	}
}

// followOpened takes the stream a follow opened. A follow stopped before its
// stream opened closes the stream at once.
func (m *Model) followOpened(d followOpenMsg) tea.Cmd {
	if d.f != m.follow {
		return closeCmd(d.rc)
	}
	if d.err != nil {
		m.follow = nil
		d.f.cancel()
		m.cmdLog.add("moshi-hook logs -f", logFailed, []string{oneLine(d.err.Error())})
		return nil
	}
	d.f.rc = d.rc
	d.f.r = bufio.NewReader(d.rc)
	return followNext(d.f)
}

// followNext is the command that reads the next line f's stream prints. Update
// starts the next read when each line lands, so one read runs at a time.
func followNext(f *logFollow) tea.Cmd {
	return func() tea.Msg {
		line, err := f.r.ReadString('\n')
		if err != nil && line == "" {
			return followEndMsg{f: f, err: err}
		}
		return followLineMsg{f: f, line: strings.TrimRight(line, "\r\n")}
	}
}

// followLine appends a streamed line to the Logs tab and reads the next one. A
// line from a follow that has stopped is dropped.
func (m *Model) followLine(d followLineMsg) tea.Cmd {
	if d.f != m.follow {
		return nil
	}
	m.streamed = append(m.streamed, d.line)
	if over := len(m.streamed) - followLines; over > 0 {
		m.streamed = m.streamed[over:]
	}
	return followNext(d.f)
}

// followEnded stops a follow whose stream ended. A read error is logged; EOF,
// the command exiting, is not.
func (m *Model) followEnded(d followEndMsg) tea.Cmd {
	if d.f != m.follow {
		return nil
	}
	m.follow = nil
	d.f.cancel()
	if d.err != io.EOF {
		m.cmdLog.add("moshi-hook logs -f", logFailed, []string{oneLine(d.err.Error())})
	}
	return closeCmd(d.f.rc)
}

// stopFollow ends the running follow, if any. Its context is cancelled now, and
// the command it returns closes the stream, which reaps the process.
func (m *Model) stopFollow() tea.Cmd {
	f := m.follow
	if f == nil {
		return nil
	}
	m.follow = nil
	f.cancel()
	return closeCmd(f.rc)
}

// quit ends the program, stopping a running follow first.
func (m *Model) quit() tea.Cmd {
	if stop := m.stopFollow(); stop != nil {
		return tea.Sequence(stop, tea.Quit)
	}
	return tea.Quit
}

// closeCmd is the command that closes rc. It is nil when there is no stream.
func closeCmd(rc io.Closer) tea.Cmd {
	if rc == nil {
		return nil
	}
	return func() tea.Msg {
		_ = rc.Close()
		return nil
	}
}
