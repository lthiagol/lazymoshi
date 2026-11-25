package gui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// The Agents panel's detail tabs, as indexes into panelTabs[panelAgents].
const (
	agentsOverview = iota
	agentsConfig
	agentsSessions
)

// configMaxBytes is the largest config file the Config file tab reads.
const configMaxBytes = 512 << 10

// errTooLarge is what reading a config file over configMaxBytes returns.
var errTooLarge = errors.New("file too large to show")

// configFile is the Config file tab's state: the file it shows, and what its
// read found. fresh is set once the read of path has landed; until then the tab
// says it is loading.
type configFile struct {
	path  string
	fresh bool
	text  string
	err   error
}

// configReadMsg is a finished read of path's text.
type configReadMsg struct {
	path string
	text string
	err  error
}

// editDoneMsg is the end of the editor that opened target's file. err is the
// editor's exit error, if it failed.
type editDoneMsg struct {
	target string
	err    error
}

// agentsKeyHints are the keys the Agents panel answers to, as the footer and
// help show them.
func agentsKeyHints() []keyHint {
	return []keyHint{{"i", "install"}, {"I", "local"}, {"u", "uninstall"}, {"e", "edit"}, {"a", "all"}}
}

// agentsKey answers the keys the Agents panel takes: i installs the selected
// target, I installs it into the working directory, u uninstalls it and e edits
// its file. It reports false for any other key.
func (m *Model) agentsKey(key string) (tea.Cmd, bool) {
	switch key {
	case "i", "I", "u", "e":
	default:
		return nil, false
	}
	h, ok := m.selectedHook()
	if !ok {
		return nil, true
	}
	switch key {
	case "i":
		return m.queueWrite("install --target "+h.Target, installRun(h.Target, false)), true
	case "I":
		// The runner inherits the TUI's working directory, so a local install
		// writes into the directory lazymoshi was started from.
		m.confirmWrite("Install "+h.Target+" hooks into "+cwdText()+" (project scope)?",
			"install --target "+h.Target+" --local", installRun(h.Target, true))
		return nil, true
	case "u":
		if h.Installed() {
			m.confirmWrite("Remove "+h.Target+" hooks?", "uninstall --target "+h.Target, uninstallRun(h.Target))
		}
		return nil, true
	}
	return m.edit(h), true
}

// installRun is the install of target on the client, at project scope when local.
func installRun(target string, local bool) writeRun {
	return func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.Install([]string{target}, local)
	}
}

// uninstallRun is the global uninstall of target on the client.
func uninstallRun(target string) writeRun {
	return func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.Uninstall([]string{target}, false)
	}
}

// cwdText is the working directory, shown with ~ for the home directory.
func cwdText() string {
	wd, err := os.Getwd()
	if err != nil {
		return "the current directory"
	}
	return homeRelative(wd)
}

// edit opens h's file in the editor through tea.ExecProcess, which suspends the
// TUI while the editor runs. A hook with no file to open is logged as failed
// and nothing runs.
func (m *Model) edit(h moshi.Hook) tea.Cmd {
	title := "edit " + h.Target
	if !hasFile(h) {
		m.cmdLog.add(title, logFailed, []string{"not installed"})
		return nil
	}
	if _, err := os.Stat(h.Path); err != nil {
		m.cmdLog.add(title, logFailed, []string{oneLine(err.Error())})
		return nil
	}
	build := m.editor
	if build == nil {
		build = editorCmd
	}
	target := h.Target
	return tea.ExecProcess(build(h.Path), func(err error) tea.Msg {
		return editDoneMsg{target: target, err: err}
	})
}

// editorCmd is the command that edits path: $VISUAL, else $EDITOR, else vi. The
// editor is split on spaces, so "code -w" runs code with -w. It builds the
// command and does not run it.
func editorCmd(path string) *exec.Cmd {
	argv := strings.Fields(os.Getenv("VISUAL"))
	if len(argv) == 0 {
		argv = strings.Fields(os.Getenv("EDITOR"))
	}
	if len(argv) == 0 {
		argv = []string{"vi"}
	}
	return exec.Command(argv[0], append(argv[1:], path)...)
}

// editDone runs when the editor exits. A failed editor is logged, then every
// read fires again, so the Config file tab shows what was saved.
func (m *Model) editDone(d editDoneMsg) tea.Cmd {
	if d.err != nil {
		m.cmdLog.add("edit "+d.target, logFailed, []string{oneLine(d.err.Error())})
	}
	return m.refresh()
}

// selectedHook is the Agents panel's selected target and its hook from status.
// It reports false when no target is selected or status has not landed.
func (m Model) selectedHook() (moshi.Hook, bool) {
	c := m.content(panelAgents)
	if len(c.items) == 0 || !m.status.good() {
		return moshi.Hook{}, false
	}
	name := c.items[m.selected(panelAgents, len(c.items))].name
	for _, h := range m.status.val.Hooks {
		if h.Target == name {
			return h, true
		}
	}
	return moshi.Hook{}, false
}

// hasFile reports whether h is installed with a known path, so there is a file
// to show and edit.
func hasFile(h moshi.Hook) bool {
	return h.Installed() && h.Path != ""
}

// syncConfig brings the Config file tab's read in step with the screen. The tab
// reads the selected installed target's file, and reads it again when the
// target changes or refresh has cleared it. It returns the read it starts, if
// any.
func (m *Model) syncConfig() tea.Cmd {
	path := ""
	if m.focus == panelAgents && m.tab == agentsConfig {
		if h, ok := m.selectedHook(); ok && hasFile(h) {
			path = h.Path
		}
	}
	if path == "" {
		m.config = configFile{}
		return nil
	}
	if m.config.path == path {
		return nil
	}
	m.config = configFile{path: path}
	return m.readConfig(path)
}

// readConfig is the command that reads path for the Config file tab. A file read
// is not a moshi-hook command, so it gets no Log row.
func (m Model) readConfig(path string) tea.Cmd {
	read := m.readFile
	if read == nil {
		read = readHookFile
	}
	return func() tea.Msg {
		b, err := read(path)
		return configReadMsg{path: path, text: string(b), err: err}
	}
}

// readHookFile reads a hook's config file, refusing one over configMaxBytes.
func readHookFile(path string) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if fi.Size() > configMaxBytes {
		return nil, errTooLarge
	}
	return os.ReadFile(path)
}

// land takes the read of a file. A read of a file the tab no longer shows is
// dropped.
func (c *configFile) land(d configReadMsg) {
	if d.path != c.path {
		return
	}
	c.fresh, c.text, c.err = true, d.text, d.err
}

// agentBody is the body of the active Agents tab for h, w cells wide.
func (m Model) agentBody(h moshi.Hook, w int) []string {
	switch m.tab {
	case agentsConfig:
		return m.agentConfigBody(h)
	case agentsSessions:
		return m.agentSessionsBody(h)
	}
	return agentOverviewBody(h, w)
}

// agentOverviewBody is the Overview tab: the hook's status, file and scope, the
// entries it is missing as a two-column grid, and, when the hook is stale or not
// installed, the command that fixes it. An installed hook that is out of date
// also says sessions must restart.
func agentOverviewBody(h moshi.Hook, w int) []string {
	path := "—"
	if h.Path != "" {
		path = homeRelative(h.Path)
	}
	lines := []string{
		fieldLine("status", agentStatusText(h)),
		fieldLine("path", path),
		fieldLine("scope", "global"),
	}
	if len(h.Missing) > 0 {
		lines = append(lines, style.Subtle.Render("missing:"))
		for _, row := range missingGrid(h.Missing, w-2) {
			lines = append(lines, "  "+row)
		}
	}
	if h.Command != "" && !h.Healthy() {
		lines = append(lines, fieldLine("fix", h.Command))
	}
	if h.Installed() && !h.Healthy() {
		lines = append(lines, "", style.Muted.Render("restart running "+h.Target+" sessions after installing"))
	}
	return lines
}

// agentStatusText is a hook's status as an icon and a word: ✓ installed, ✗ stale
// or · not installed.
func agentStatusText(h moshi.Hook) string {
	switch {
	case !h.Installed():
		return style.Muted.Render("· not installed")
	case h.Healthy():
		return style.Good.Render("✓ installed")
	}
	return style.Bad.Render("✗ stale")
}

// missingGrid lays the missing entries out as "✗ entry" rows in two columns,
// w cells wide. The " entries outdated" suffix is dropped for brevity.
func missingGrid(items []string, w int) []string {
	cells := make([]string, len(items))
	colW := 0
	for i, it := range items {
		cells[i] = style.Bad.Render("✗") + " " + style.Plain.Render(strings.TrimSuffix(it, " entries outdated"))
		colW = max(colW, lipgloss.Width(cells[i]))
	}
	colW = min(colW, max(1, (w-2)/2))

	var rows []string
	for i := 0; i < len(cells); i += 2 {
		row := fitLine(cells[i], colW)
		if i+1 < len(cells) {
			row += "  " + cells[i+1]
		}
		rows = append(rows, row)
	}
	return rows
}

// agentConfigBody is the Config file tab: the hook's file with line numbers, and
// a ▌ gutter on each line that mentions moshi, and secret values hidden. The
// header names the file and counts those lines. A hook with no file, a read still
// pending or a failed read says so instead.
func (m Model) agentConfigBody(h moshi.Hook) []string {
	if !hasFile(h) {
		return []string{style.Muted.Render("not installed")}
	}
	if m.config.path != h.Path || !m.config.fresh {
		return []string{style.Muted.Render("loading…")}
	}
	if m.config.err != nil {
		return []string{style.Bad.Render("✗ " + configErrText(m.config.err, h.Path))}
	}

	var text []string
	if m.config.text != "" {
		text = strings.Split(strings.TrimSuffix(m.config.text, "\n"), "\n")
	}
	numW := len(strconv.Itoa(len(text)))
	mentions, masked := 0, false
	rows := make([]string, len(text))
	for i, line := range text {
		line = strings.ReplaceAll(strings.TrimRight(line, "\r"), "\t", "  ")
		// Secrets are hidden on screen only; the file itself is never changed.
		hidden := maskSecrets(line)
		masked = masked || hidden != line
		gutter, shown := " ", style.Subtle.Render(hidden)
		if strings.Contains(strings.ToLower(line), "moshi") {
			mentions++
			gutter, shown = style.Accent.Render("▌"), style.Plain.Render(hidden)
		}
		rows[i] = style.Muted.Render(fmt.Sprintf("%*d", numW, i+1)) + " " + gutter + " " + shown
	}
	header := style.Plain.Render(homeRelative(h.Path)) + "   " + style.Subtle.Render(moshiCount(mentions))
	if masked {
		header += "   " + style.Muted.Render("secrets hidden · e to edit")
	}
	return append([]string{header}, rows...)
}

// moshiCount is how many lines mention moshi, as the Config file header says it.
func moshiCount(n int) string {
	if n == 1 {
		return "1 moshi line"
	}
	return fmt.Sprintf("%d moshi lines", n)
}

// configErrText is why the Config file tab cannot show path.
func configErrText(err error, path string) string {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "file not found: " + homeRelative(path)
	case errors.Is(err, errTooLarge):
		return errTooLarge.Error()
	}
	return oneLine(err.Error())
}

// agentSessionsBody is the Sessions tab: the directories whose sources include
// the target, in cwd-list order, each with how long ago it was last used.
func (m Model) agentSessionsBody(h moshi.Hook) []string {
	if !m.cwd.good() {
		return []string{loadNote(m.cwd)}
	}
	var lines []string
	for _, e := range m.cwd.val {
		if !slices.Contains(e.Sources, h.Target) {
			continue
		}
		age := "—"
		if !unset(e.LastUsed) {
			age = ageText(time.Since(e.LastUsed))
		}
		lines = append(lines, style.Plain.Render(homeRelative(e.Cwd))+"  "+style.Muted.Render(age))
	}
	if len(lines) == 0 {
		return []string{style.Muted.Render(fmt.Sprintf("none in the last %d directories", cwdLimit))}
	}
	return lines
}
