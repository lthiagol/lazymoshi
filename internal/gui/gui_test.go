package gui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// fixtureClient returns a client whose every read is wired to its fixture, and
// the fake runner behind it.
func fixtureClient(t *testing.T) (*moshi.Client, *moshitest.FakeRunner) {
	t.Helper()
	f := moshitest.NewFakeRunner()
	fixtures := map[string]string{
		"status --json":                   "status.json",
		"doctor --json":                   "doctor.json",
		"probe --json":                    "probe.json",
		"version":                         "version.txt",
		"set":                             "set.txt",
		"usage":                           "usage.json",
		"cwd-list --json --limit 20":      "cwd-list.json",
		"e2ee status":                     "e2ee-status.txt",
		"services info moshi-hook --json": "brew-services-info.json",
	}
	for args, name := range fixtures {
		b, err := moshitest.LoadFixture(name)
		if err != nil {
			t.Fatal(err)
		}
		f.SetRun(args, moshi.Result{Stdout: b})
	}
	return &moshi.Client{Moshi: f, Brew: f}, f
}

// start returns the model after Init's reads have landed and the window is w
// by h.
func start(t *testing.T, c *moshi.Client, w, h int) tea.Model {
	t.Helper()
	m := New(c)
	m = run(m, m.Init())
	return send(m, tea.WindowSizeMsg{Width: w, Height: h})
}

// send applies msg to m and carries out the commands it returns.
func send(m tea.Model, msg tea.Msg) tea.Model {
	next, cmd := m.Update(msg)
	return run(next, cmd)
}

// run carries out cmd and each command its results return, feeding every result
// back into Update, until no commands are left.
func run(m tea.Model, cmd tea.Cmd) tea.Model {
	if cmd == nil {
		return m
	}
	msg := cmd()
	if msg == nil {
		return m
	}
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			m = run(m, c)
		}
		return m
	}
	next, c := m.Update(msg)
	return run(next, c)
}

// press sends the key named by s: "tab", "shift+tab", "left", "right", "esc",
// "enter", "backspace", "ctrl+c", or a single character.
func press(m tea.Model, s string) tea.Model {
	var key tea.KeyPressMsg
	switch s {
	case "tab":
		key = tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		key = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "left":
		key = tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		key = tea.KeyPressMsg{Code: tea.KeyRight}
	case "esc":
		key = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "enter":
		key = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		key = tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+c":
		key = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		key = tea.KeyPressMsg{Code: rune(s[0]), Text: s}
	}
	return send(m, key)
}

// view is the screen with its ANSI styling removed.
func view(m tea.Model) string {
	return ansi.Strip(m.View().Content)
}

// underlinedTab names the tab the rule under the tab row sits beneath. It
// compares columns, so the rule and the name line up on screen.
func underlinedTab(view string, names []string) string {
	lines := strings.Split(view, "\n")
	for i, line := range lines {
		at := strings.Index(line, "━")
		if at < 0 || i == 0 {
			continue
		}
		col := lipgloss.Width(line[:at])
		tabs := lines[i-1]
		for _, n := range names {
			for off := 0; ; {
				idx := strings.Index(tabs[off:], n)
				if idx < 0 {
					break
				}
				idx += off
				if lipgloss.Width(tabs[:idx]) == col {
					return n
				}
				off = idx + len(n)
			}
		}
	}
	return ""
}

func TestQuitKeysReturnQuitCommand(t *testing.T) {
	c, _ := fixtureClient(t)
	keys := []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	}
	for _, key := range keys {
		_, cmd := New(c).Update(key)
		if cmd == nil {
			t.Fatalf("key %q: Update returned no command", key.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("key %q: command did not produce tea.QuitMsg", key.String())
		}
	}
}

func TestHeaderShowsHostVersionPairingAndAlerts(t *testing.T) {
	c, _ := fixtureClient(t)
	lines := strings.Split(view(start(t, c, 120, 40)), "\n")

	want := []string{"◆ lazymoshi", "devbox", "moshi-hook 0.4.65", "paired", "⚠ daemon runs 0.4.64", "3 agents stale"}
	for _, w := range want {
		if !strings.Contains(lines[0], w) {
			t.Errorf("header %q lacks %q", lines[0], w)
		}
	}
}

func TestSixPanelTitlesAndLogPane(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(start(t, c, 120, 40))

	for _, title := range []string{"1 Host", "2 Doctor", "3 Agents", "4 Settings", "5 Usage", "6 Sessions", "Log"} {
		if !strings.Contains(v, title) {
			t.Errorf("view lacks panel title %q", title)
		}
	}
}

func TestPanelRowsFromFixtures(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(start(t, c, 120, 40))

	want := []string{
		"daemon", "● running",
		"installed", "0.4.65",
		"pairing", "✓ devbox",
		"e2ee", "off",
		"auto-update", "auto",
		"✗ Agent inbox & alerts", "✗ Chat View", "⚠ Workspaces & Jump To",
		"2✗ 3⚠",
		"3 of 20",
		"allow-other-users",
		"claude-code Max (u•••@e•••.io)  13%",
		"claude,cursor",
	}
	for _, w := range want {
		if !strings.Contains(v, w) {
			t.Errorf("view lacks %q", w)
		}
	}
}

func TestAgentsListInstalledTargetsUntilAShowsAll(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 120, 40)

	m = press(m, "3")
	v := view(m)
	for _, name := range []string{"claude", "opencode", "cursor"} {
		if !strings.Contains(v, name) {
			t.Errorf("Agents lacks installed target %q", name)
		}
	}
	if strings.Contains(v, "codex") {
		t.Errorf("Agents shows codex, which is not installed")
	}

	m = press(m, "a")
	if !strings.Contains(view(m), "codex") {
		t.Errorf("a did not reveal codex")
	}
	m = press(m, "a")
	if strings.Contains(view(m), "codex") {
		t.Errorf("a did not hide codex again")
	}
}

func TestFocusKeysMoveTheDetailTitle(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 120, 40)

	steps := []struct {
		key, title string
	}{
		{"", "Host › daemon"},
		{"tab", "Doctor › Agent inbox & alerts"},
		{"3", "Agents › claude"},
		{"6", "Sessions › "},
		{"shift+tab", "Usage › "},
		{"1", "Host › daemon"},
	}
	for _, s := range steps {
		if s.key != "" {
			m = press(m, s.key)
		}
		if !strings.Contains(view(m), s.title) {
			t.Errorf("after %q: view lacks detail title %q", s.key, s.title)
		}
	}
}

func TestJAndKMoveTheSelection(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "2")

	m = press(m, "j")
	if !strings.Contains(view(m), "Doctor › Chat View") {
		t.Errorf("j did not move to Chat View")
	}
	m = press(m, "k")
	m = press(m, "k")
	if !strings.Contains(view(m), "Doctor › Agent inbox & alerts") {
		t.Errorf("k did not stop at the first row")
	}
}

func TestBracketsSwitchDetailTabsAndWrap(t *testing.T) {
	c, _ := fixtureClient(t)
	names := panelTabs[panelAgents]
	m := press(start(t, c, 120, 40), "3")

	if got := underlinedTab(view(m), names); got != "Overview" {
		t.Fatalf("first tab = %q, want Overview", got)
	}
	steps := []struct{ key, want string }{
		{"]", "Config file"},
		{"]", "Sessions"},
		{"]", "Settings"},
		{"]", "Overview"},
		{"[", "Settings"},
	}
	for _, s := range steps {
		m = press(m, s.key)
		if got := underlinedTab(view(m), names); got != s.want {
			t.Errorf("after %q: active tab = %q, want %q", s.key, got, s.want)
		}
	}
}

func TestArrowsAndHLSwitchDetailTabsLikeBrackets(t *testing.T) {
	c, _ := fixtureClient(t)
	names := panelTabs[panelAgents]
	m := press(start(t, c, 120, 40), "3")

	// Each key moves the tab the same way as its partner, and both wrap.
	steps := []struct{ key, want string }{
		{"right", "Config file"},
		{"l", "Sessions"},
		{"]", "Settings"},
		{"]", "Overview"},
		{"left", "Settings"},
		{"h", "Sessions"},
		{"[", "Config file"},
	}
	for _, s := range steps {
		m = press(m, s.key)
		if got := underlinedTab(view(m), names); got != s.want {
			t.Errorf("after %q: active tab = %q, want %q", s.key, got, s.want)
		}
	}

	if v := lastLine(view(m)); !strings.Contains(v, "←→ tabs") {
		t.Errorf("footer lacks the tab hint %q:\n%s", "←→ tabs", v)
	}
}

func TestDetailTabResetsWhenThePanelChanges(t *testing.T) {
	c, _ := fixtureClient(t)
	names := panelTabs[panelAgents]
	m := press(start(t, c, 120, 40), "3")
	m = press(m, "]")

	m = press(m, "1")
	m = press(m, "3")
	if got := underlinedTab(view(m), names); got != "Overview" {
		t.Errorf("tab after changing panels = %q, want Overview", got)
	}
}

func TestReadErrorShowsCrossInItsPanel(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("doctor --json", moshi.Result{ExitCode: 1, Stderr: []byte("boom\nmore")})
	v := view(start(t, c, 120, 40))

	if !strings.Contains(v, "✗ doctor --json: exit status 1: boom more") {
		t.Errorf("Doctor panel does not show its read error on one line:\n%s", v)
	}
	if !strings.Contains(v, "✓ devbox") {
		t.Errorf("a failed Doctor read hid the Host panel's pairing row")
	}
}

func TestRowsShowLoadingBeforeDataLands(t *testing.T) {
	c, _ := fixtureClient(t)
	m := send(New(c), tea.WindowSizeMsg{Width: 120, Height: 40})

	if !strings.Contains(view(m), "loading…") {
		t.Errorf("no read has landed, yet no row says loading")
	}
}

func TestTooSmallTerminalShowsOneLineMessage(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(start(t, c, 70, 20))

	if !strings.Contains(v, "terminal too small") {
		t.Fatalf("70×20 does not show the too-small message:\n%s", v)
	}
	if strings.Contains(v, "1 Host") {
		t.Errorf("70×20 still draws the panels")
	}
}

func TestMinimumTerminalDrawsPanels(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(start(t, c, 80, 24))

	if strings.Contains(v, "terminal too small") {
		t.Fatalf("80×24 shows the too-small message")
	}
	if !strings.Contains(v, "6 Sessions") {
		t.Errorf("80×24 does not draw the Sessions panel")
	}
}

func TestRefreshFiresEveryRead(t *testing.T) {
	c, f := fixtureClient(t)
	m := start(t, c, 120, 40)
	before := len(f.Calls())

	press(m, "R")
	if got := len(f.Calls()) - before; got != 10 {
		t.Errorf("R ran %d reads, want 10", got)
	}
}

func TestAOnlyTogglesInAgents(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "a")

	if strings.Contains(view(m), "codex") {
		t.Errorf("a on Host showed codex; it should only act in Agents")
	}
}

func TestAToggleKeepsTheSelectedAgent(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")
	m = press(m, "j")
	m = press(m, "j") // claude, cursor, then opencode
	if !strings.Contains(view(m), "Agents › opencode") {
		t.Fatalf("j j did not select opencode")
	}

	// Showing every target: codex comes in before opencode, so opencode moves
	// down a row.
	m = press(m, "a")
	if !strings.Contains(view(m), "Agents › opencode") {
		t.Errorf("a (show all) moved the selection off opencode")
	}
	m = press(m, "a")
	if !strings.Contains(view(m), "Agents › opencode") {
		t.Errorf("a (hide) moved the selection off opencode")
	}
}

func TestHidingANotInstalledAgentSelectsItsNearestListedNeighbour(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")
	m = press(m, "a")
	for range 4 {
		m = press(m, "j") // claude, cursor, codex, opencode, gemini
	}
	if !strings.Contains(view(m), "Agents › gemini") {
		t.Fatalf("selection did not reach gemini in the full list")
	}

	// gemini is not installed, so hiding it moves the selection to opencode, its
	// nearest installed neighbour above.
	m = press(m, "a")
	if !strings.Contains(view(m), "Agents › opencode") {
		t.Errorf("hiding gemini did not select opencode:\n%s", view(m))
	}
}

func TestHidingANotInstalledAgentSelectsTheRowAboveItOnScreen(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(press(press(start(t, c, 120, 40), "3"), "a"), "j")
	m = press(m, "j") // claude, cursor, codex: the recency order on screen
	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("selection did not reach codex in the full list:\n%s", view(m))
	}

	// codex is not installed. In status order its neighbour is claude, but on
	// screen the row above it is cursor, which is the one hiding selects.
	m = press(m, "a")
	if !strings.Contains(view(m), "Agents › cursor") {
		t.Errorf("hiding codex did not select cursor, the row above it:\n%s", view(m))
	}
}

func TestHostLogsTabStaysVisibleAtMinimumWidth(t *testing.T) {
	c, _ := fixtureClient(t)
	names := panelTabs[panelHost]
	m := start(t, c, 80, 24)
	for range len(names) - 1 {
		m = press(m, "]")
	}

	v := view(m)
	if underlinedTab(v, names) != "Logs" {
		t.Errorf("no tab sits under the rule at 80x24 with Logs active:\n%s", v)
	}
	// All six tabs fit one space apart, so none is clipped away.
	if all := strings.Join(names, " "); !strings.Contains(v, all) {
		t.Errorf("80x24 tab row lacks %q, one space apart:\n%s", all, v)
	}
}

func TestTabRowClipsToTheActiveTab(t *testing.T) {
	names := panelTabs[panelHost]
	const width = 20 // too narrow for all six names, even one space apart
	col := func(line, sub string) int {
		return lipgloss.Width(line[:strings.Index(line, sub)])
	}
	for active, name := range names {
		row := ansi.Strip(tabRow(names, active, width))
		under := ansi.Strip(tabUnderline(names, active, width))
		if lipgloss.Width(row) > width {
			t.Errorf("active %q: row %q is wider than %d", name, row, width)
		}
		if !strings.Contains(row, name) {
			t.Errorf("active %q is not in the row %q", name, row)
			continue
		}
		if strings.Index(under, "━") < 0 || col(under, "━") != col(row, name) {
			t.Errorf("active %q: underline %q is not under the name in %q", name, under, row)
		}
	}
}
