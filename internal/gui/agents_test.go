package gui

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// useHome points the home directory at /home/devel, where the fixtures were
// captured, so the ~ paths on screen are the same on every machine.
func useHome(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", "/home/devel")
}

// hookClient is fixtureClient with status reporting one installed claude hook
// whose file is path.
func hookClient(t *testing.T, path string) (*moshi.Client, *moshitest.FakeRunner) {
	t.Helper()
	c, f := fixtureClient(t)
	b, err := json.Marshal(map[string]any{
		"hooks": []map[string]string{{"target": "claude", "status": "ok", "path": path}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.SetRun("status --json", moshi.Result{Stdout: b})
	return c, f
}

// screenLine is the first line of s holding substr, or "".
func screenLine(s, substr string) string {
	for _, line := range strings.Split(s, "\n") {
		if strings.Contains(line, substr) {
			return line
		}
	}
	return ""
}

func TestAgentsOverviewShowsStatusFileScopeAndMissingGrid(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	v := view(press(start(t, c, 120, 40), "3"))

	for _, want := range []string{
		"Agents › claude",
		"status: ✗ stale",
		"path: ~/.claude/settings.json",
		"scope: global",
		"missing:",
		"fix: moshi-hook install --target claude",
		"restart running claude sessions after installing",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("Overview lacks %q:\n%s", want, v)
		}
	}
	// Two entries share a row, and the outdated suffix is gone.
	row := screenLine(v, "✗ Notification")
	if !strings.Contains(row, "✗ PermissionRequest") {
		t.Errorf("missing entries are not in two columns; row %q", row)
	}
	if strings.Contains(v, "entries outdated") {
		t.Errorf("Overview keeps the \" entries outdated\" suffix:\n%s", v)
	}
}

func TestAgentsOverviewHidesTheFixLineForAHealthyHook(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	// A healthy claude hook that still reports the command that installs it.
	b, err := json.Marshal(map[string]any{
		"hooks": []map[string]string{{
			"target":  "claude",
			"status":  "ok",
			"path":    "/home/devel/.claude/settings.json",
			"command": "moshi-hook install --target claude",
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.SetRun("status --json", moshi.Result{Stdout: b})

	pane := detailPane(view(press(start(t, c, 120, 40), "3")), 120)
	if !strings.Contains(pane, "status: ✓ installed") {
		t.Fatalf("Overview of the healthy hook lacks its status:\n%s", pane)
	}
	if strings.Contains(pane, "fix:") {
		t.Errorf("a healthy hook shows a fix line:\n%s", pane)
	}
	if strings.Contains(pane, "restart running claude") {
		t.Errorf("a healthy hook says to restart sessions:\n%s", pane)
	}
}

func TestAgentsNotInstalledOverviewAndConfigSayNotInstalled(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")
	m = press(m, "a")
	m = press(press(m, "j"), "j") // claude, cursor, then codex
	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("j j did not select codex:\n%s", view(m))
	}

	pane := detailPane(view(m), 120)
	if !strings.Contains(pane, "status: · not installed") {
		t.Errorf("Overview of codex lacks its status:\n%s", pane)
	}
	if !strings.Contains(pane, "fix: moshi-hook install --target codex") {
		t.Errorf("Overview of a not installed agent lacks its fix line:\n%s", pane)
	}
	if strings.Contains(pane, "restart running codex") {
		t.Errorf("a not installed agent says to restart sessions:\n%s", pane)
	}

	pane = detailPane(view(press(m, "]")), 120)
	if !strings.Contains(pane, "not installed") {
		t.Errorf("Config file of codex does not say not installed:\n%s", pane)
	}
}

func TestConfigFileNumbersLinesAndMarksMoshiLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	body := "{\n" +
		"  \"hooks\": {\n" +
		"    \"Stop\": [{\"command\": \"moshi-hook claude stop\"}],\n" +
		"    \"Notify\": \"other tool\",\n" +
		"    \"Moshi\": true\n" +
		"  }\n" +
		"}\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := hookClient(t, path)
	pane := detailPane(view(press(press(start(t, c, 160, 40), "3"), "]")), 160)

	if !strings.Contains(pane, path+"   2 moshi lines") {
		t.Errorf("Config file header lacks the path and its count of 2:\n%s", pane)
	}
	if line := screenLine(pane, "moshi-hook claude stop"); !strings.Contains(line, "3 ▌") {
		t.Errorf("line 3 lacks the moshi gutter: %q", line)
	}
	if line := screenLine(pane, "\"Moshi\": true"); !strings.Contains(line, "5 ▌") {
		t.Errorf("line 5, the case-insensitive moshi match, lacks the gutter: %q", line)
	}
	if line := screenLine(pane, "other tool"); line == "" || strings.Contains(line, "▌") {
		t.Errorf("a line without moshi is missing or marked: %q", line)
	}
}

func TestConfigFileSaysWhyItCannotShowAFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "absent.json")
	large := filepath.Join(dir, "large.json")
	if err := os.WriteFile(large, make([]byte, configMaxBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct{ path, want string }{
		{missing, "file not found: " + missing},
		{large, "file too large to show"},
	}
	for _, tc := range cases {
		c, _ := hookClient(t, tc.path)
		pane := detailPane(view(press(press(start(t, c, 160, 40), "3"), "]")), 160)
		if !strings.Contains(pane, tc.want) {
			t.Errorf("Config file of %s lacks %q:\n%s", tc.path, tc.want, pane)
		}
	}
}

func TestConfigFileMasksSecretsOnScreen(t *testing.T) {
	// A fake home keeps the path short, as ~/.claude/settings.json is, so the
	// header's note is not cut off by the pane.
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".claude"), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "settings.json")
	body := "{\n" +
		"  \"env\": {\n" +
		"    \"MOSHI_TOKEN\": \"fake-moshi-token-value\"\n" +
		"  },\n" +
		"  \"headers\": {\n" +
		"    \"X-Note\": \"Authorization: Bearer fake-bearer-value\"\n" +
		"  },\n" +
		"  \"matcher\": \"Bash\",\n" +
		"  \"command\": \"moshi-hook claude stop\"\n" +
		"}\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := hookClient(t, path)
	m := press(press(start(t, c, 160, 40), "3"), "]")
	screen := view(m)
	pane := detailPane(screen, 160)

	for _, secret := range []string{"fake-moshi-token-value", "fake-bearer-value"} {
		if strings.Contains(screen, secret) {
			t.Errorf("Config file shows the secret %q:\n%s", secret, pane)
		}
	}
	if !strings.Contains(screen, "••••••") {
		t.Errorf("Config file shows no mask:\n%s", pane)
	}
	if line := screenLine(pane, "MOSHI_TOKEN"); !strings.Contains(line, "\"MOSHI_TOKEN\": \"••••••\"") {
		t.Errorf("MOSHI_TOKEN line is not masked: %q", line)
	}
	if line := screenLine(pane, "X-Note"); !strings.Contains(line, "Authorization: Bearer ••••••") {
		t.Errorf("Bearer header is not masked: %q", line)
	}
	for _, want := range []string{"\"matcher\": \"Bash\"", "\"command\": \"moshi-hook claude stop\""} {
		if !strings.Contains(pane, want) {
			t.Errorf("non-secret line %q changed or vanished:\n%s", want, pane)
		}
	}
	if !strings.Contains(pane, "secrets hidden · e to edit") {
		t.Errorf("Config file header lacks the secrets hidden note:\n%s", pane)
	}
}

func TestRefreshAndEditorExitReReadTheConfigFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("first moshi line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := hookClient(t, path)
	m := press(press(start(t, c, 160, 40), "3"), "]")
	if !strings.Contains(detailPane(view(m), 160), "first moshi line") {
		t.Fatalf("Config file did not show the first read")
	}

	if err := os.WriteFile(path, []byte("second moshi line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m = press(m, "R")
	if !strings.Contains(detailPane(view(m), 160), "second moshi line") {
		t.Errorf("R did not re-read the Config file")
	}

	if err := os.WriteFile(path, []byte("third moshi line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m = send(m, editDoneMsg{target: "claude"}).(Model)
	if !strings.Contains(detailPane(view(m), 160), "third moshi line") {
		t.Errorf("the editor's exit did not re-read the Config file")
	}
}

func TestSessionsTabListsTheRowsWhoseSourcesIncludeTheTarget(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 160, 40), "3")
	m = press(m, "j") // claude, then cursor
	m = press(press(m, "]"), "]")
	if !strings.Contains(view(m), "Agents › cursor") {
		t.Fatalf("j j did not select cursor:\n%s", view(m))
	}

	pane := detailPane(view(m), 160)
	for _, want := range []string{"/tmp", "~/coding/lazybrew", "~/coding/Frond"} {
		if !strings.Contains(pane, want) {
			t.Errorf("cursor Sessions lacks %q:\n%s", want, pane)
		}
	}
	if strings.Contains(pane, "widget") {
		t.Errorf("cursor Sessions lists widget, which only claude used:\n%s", pane)
	}

	m = press(m, "k") // claude lists every row
	if pane := detailPane(view(m), 160); !strings.Contains(pane, "~/coding/widget") {
		t.Errorf("claude Sessions lacks widget:\n%s", pane)
	}
}

// agentSettingsTab steps the Agents detail to its Settings tab from Overview.
func agentSettingsTab(m tea.Model) tea.Model {
	return press(press(press(m, "]"), "]"), "]")
}

func TestAgentsSettingsTabShowsHostWideSettingsForClaude(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := agentSettingsTab(press(start(t, c, 160, 40), "3"))

	if got := underlinedTab(view(m), panelTabs[panelAgents]); got != "Settings" {
		t.Fatalf("active tab = %q, want Settings:\n%s", got, view(m))
	}
	pane := detailPane(view(m), 160)
	if !strings.Contains(pane, "host-wide · applies to all agents · change in 4 Settings") {
		t.Errorf("Settings tab does not say its settings are host-wide:\n%s", pane)
	}
	// Each row is in the order the tab lists them, with its fixture value.
	rows := []string{
		"inline-visuals: on",
		"usage-collection: on",
		"mute-push: off",
		"suppress-nested-agent-push: on",
		"suppress-push-while-unlocked: off",
		"suppress-push-without-mux: on",
	}
	last := -1
	for _, row := range rows {
		at := strings.Index(pane, row)
		if at < 0 {
			t.Fatalf("Settings tab lacks %q:\n%s", row, pane)
		}
		if at < last {
			t.Errorf("Settings tab lists %q out of order:\n%s", row, pane)
		}
		last = at
	}
	for _, want := range []string{
		"teach Claude Code and Codex to show charts",
		"call Claude, Codex and other agents' account APIs",
		"mute completion and error notifications",
		"stop notifying for agents launched by another agent",
		"silence push notifications while this Mac is unlocked",
		"silence push notifications for agents outside a multiplexer",
	} {
		if !strings.Contains(pane, want) {
			t.Errorf("Settings tab lacks the description %q:\n%s", want, pane)
		}
	}
}

func TestAgentsSettingsTabHidesInlineVisualsForOtherTargets(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 160, 40), "3")
	m = press(m, "a")
	m = press(press(m, "j"), "j") // claude, cursor, then codex
	m = agentSettingsTab(m)

	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("j did not select codex:\n%s", view(m))
	}
	if pane := detailPane(view(m), 160); !strings.Contains(pane, "inline-visuals: on") {
		t.Errorf("Settings tab of codex lacks inline-visuals:\n%s", pane)
	}

	m = press(press(m, "j"), "j") // opencode, then gemini
	if !strings.Contains(view(m), "Agents › gemini") {
		t.Fatalf("j j did not select gemini:\n%s", view(m))
	}
	pane := detailPane(view(m), 160)
	if strings.Contains(pane, "inline-visuals") {
		t.Errorf("Settings tab of gemini lists inline-visuals:\n%s", pane)
	}
	if !strings.Contains(pane, "usage-collection: on") {
		t.Errorf("Settings tab of gemini lacks usage-collection:\n%s", pane)
	}
}

func TestAgentsSettingsTabSkipsASettingMissingFromTheRead(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	b, err := moshitest.LoadFixture("set.txt")
	if err != nil {
		t.Fatal(err)
	}
	// An older moshi-hook does not list inline-visuals.
	var kept []string
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "inline-visuals") {
			kept = append(kept, line)
		}
	}
	f.SetRun("set", moshi.Result{Stdout: []byte(strings.Join(kept, "\n"))})
	m := agentSettingsTab(press(start(t, c, 160, 40), "3"))

	pane := detailPane(view(m), 160)
	if strings.Contains(pane, "inline-visuals") {
		t.Errorf("Settings tab lists a setting the read lacks:\n%s", pane)
	}
	if !strings.Contains(pane, "usage-collection: on") {
		t.Errorf("Settings tab dropped the settings the read has:\n%s", pane)
	}
}

func TestAgentsSettingsTabSaysWhileSettingsLoad(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := agentSettingsTab(press(start(t, c, 160, 40), "3")).(Model)
	m.settings = result[moshi.Settings]{} // the settings read has not landed

	if pane := detailPane(view(m), 160); !strings.Contains(pane, "loading…") {
		t.Errorf("Settings tab does not say it is loading:\n%s", pane)
	}
}

func TestAgentsSettingsTabSaysWhyTheSettingsReadFailed(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	f.SetRunErr("set", errTest("boom"))
	m := agentSettingsTab(press(start(t, c, 160, 40), "3"))

	pane := detailPane(view(m), 160)
	if !strings.Contains(pane, "✗") || !strings.Contains(pane, "boom") {
		t.Errorf("Settings tab does not say why the read failed:\n%s", pane)
	}
	if strings.Contains(pane, "host-wide") {
		t.Errorf("Settings tab shows its header over a failed read:\n%s", pane)
	}
}

func TestAgentsFooterShowsItsKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(press(start(t, c, 160, 40), "3"))
	if want := "i install · I local · u uninstall · e edit · a all"; !strings.Contains(v, want) {
		t.Errorf("footer lacks %q:\n%s", want, v)
	}
}

func TestInstallAndUninstallRunExactArgs(t *testing.T) {
	t.Run("i installs at once", func(t *testing.T) {
		c, f := fixtureClient(t)
		f.SetRun("install --target claude", moshi.Result{})
		m := press(press(start(t, c, 120, 40), "3"), "i").(Model)
		if m.dlg.kind != noDialog {
			t.Errorf("i opened a confirm")
		}
		if n := callCount(f, "install --target claude"); n != 1 {
			t.Errorf("i ran install --target claude %d times, want 1", n)
		}
	})

	t.Run("I asks, then installs local", func(t *testing.T) {
		c, f := fixtureClient(t)
		f.SetRun("install --target claude --local", moshi.Result{})
		asked := press(press(start(t, c, 120, 40), "3"), "I")
		// The modal wraps its question, so each half is checked on its own.
		if v := view(asked); !strings.Contains(v, "Install claude hooks into") || !strings.Contains(v, "scope)?") {
			t.Fatalf("I did not ask about a project install:\n%s", v)
		}

		press(asked, "n")
		if n := callCount(f, "install --target claude --local"); n != 0 {
			t.Errorf("n on the confirm still ran the install: %d calls", n)
		}
		press(asked, "y")
		if n := callCount(f, "install --target claude --local"); n != 1 {
			t.Errorf("y ran install --target claude --local %d times, want 1", n)
		}
		if n := callCount(f, "install --target claude"); n != 0 {
			t.Errorf("I also ran the global install %d times", n)
		}
	})

	t.Run("u asks, then uninstalls", func(t *testing.T) {
		c, f := fixtureClient(t)
		f.SetRun("uninstall --target claude", moshi.Result{})
		asked := press(press(start(t, c, 120, 40), "3"), "u")
		if !strings.Contains(view(asked), "Remove claude hooks?") {
			t.Fatalf("u did not ask to remove claude's hooks:\n%s", view(asked))
		}

		press(asked, "n")
		if n := callCount(f, "uninstall --target claude"); n != 0 {
			t.Errorf("n on the confirm still uninstalled: %d calls", n)
		}
		press(asked, "y")
		if n := callCount(f, "uninstall --target claude"); n != 1 {
			t.Errorf("y ran uninstall --target claude %d times, want 1", n)
		}
	})
}

func TestUninstallIsIgnoredForANotFoundAgent(t *testing.T) {
	c, f := fixtureClient(t)
	m := press(press(press(start(t, c, 120, 40), "3"), "a"), "j")
	m = press(m, "j") // claude, cursor, then codex
	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("j j did not select codex:\n%s", view(m))
	}

	after := press(m, "u").(Model)
	if after.dlg.kind != noDialog {
		t.Errorf("u on a not installed agent opened a confirm")
	}
	if n := callCount(f, "uninstall --target codex"); n != 0 {
		t.Errorf("u ran uninstall for a not installed agent: %d calls", n)
	}
}

func TestEditorCommandComesFromVisualThenEditorThenVi(t *testing.T) {
	const path = "/home/devel/.claude/settings.json"
	cases := []struct {
		visual, editor string
		want           []string
	}{
		{"code -w", "nano", []string{"code", "-w", path}},
		{"", "nano", []string{"nano", path}},
		{"", "", []string{"vi", path}},
	}
	for _, tc := range cases {
		t.Setenv("VISUAL", tc.visual)
		t.Setenv("EDITOR", tc.editor)
		// editorCmd only builds the command; nothing here runs it.
		if got := editorCmd(path).Args; !slices.Equal(got, tc.want) {
			t.Errorf("VISUAL=%q EDITOR=%q: editor args %q, want %q", tc.visual, tc.editor, got, tc.want)
		}
	}
}

func TestEKeyBuildsTheEditorForTheFileWithoutRunningIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, _ := hookClient(t, path)
	m := press(start(t, c, 120, 40), "3").(Model)

	var edited []string
	m.editor = func(p string) *exec.Cmd {
		edited = append(edited, p)
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if cmd == nil {
		t.Fatal("e returned no command")
	}
	// From the Overview tab the file is peeked first; the editor opens on its msg.
	next, _ = next.Update(cmd())
	if n := next.(Model); n.dlg.kind != noDialog {
		t.Errorf("e on a hand-written file asked:\n%s", view(n))
	}
	if !slices.Equal(edited, []string{path}) {
		t.Errorf("e built the editor for %q, want %q", edited, path)
	}
}

func TestEKeyLogsAMissingFileAndOpensNoEditor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.json")
	c, _ := hookClient(t, path)
	m := press(start(t, c, 120, 40), "3").(Model)
	m.editor = func(string) *exec.Cmd {
		t.Errorf("e opened an editor for a file that does not exist")
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	next, _ = next.Update(cmd())
	if got := logLines(next.(Model)); !strings.Contains(got, "✗ edit claude") {
		t.Errorf("e on a missing file is not logged as ✗:\n%s", got)
	}
}

// generatedPlugin is the body of the opencode plugin moshi-hook writes whole.
const generatedPlugin = "// Auto-generated by moshi-hook. Update with care.\n" +
	"export const MoshiHooks = {}\n"

// writeHome writes body to rel under a fresh fake home, so the file shows as
// ~/rel, and returns its path.
func writeHome(t *testing.T, rel, body string) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	path := filepath.Join(home, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigFileMarksAGeneratedFile(t *testing.T) {
	path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", generatedPlugin)
	c, _ := hookClient(t, path)
	pane := detailPane(view(press(press(start(t, c, 200, 40), "3"), "]")), 200)

	if !strings.Contains(pane, "generated by moshi-hook · edits are lost on reinstall") {
		t.Errorf("Config file of a generated file lacks the note:\n%s", pane)
	}
}

func TestConfigFileLeavesMoshiOnlyFilesUnmarked(t *testing.T) {
	path := writeHome(t, ".claude/settings.json", "{\n  \"hooks\": \"moshi-hook claude stop\"\n}\n")
	c, _ := hookClient(t, path)
	pane := detailPane(view(press(press(start(t, c, 200, 40), "3"), "]")), 200)

	if !strings.Contains(pane, "~/.claude/settings.json   1 moshi line") {
		t.Errorf("Config file header lacks the path and its count:\n%s", pane)
	}
	if strings.Contains(pane, "generated by moshi-hook") {
		t.Errorf("a file with only moshi lines is marked as generated:\n%s", pane)
	}
}

func TestConfigFileFindsTheGeneratedMarkerOnlyInItsFirstFiveLines(t *testing.T) {
	filler := strings.Repeat("filler\n", 4)
	cases := []struct {
		name, body string
		marked     bool
	}{
		{"capitals on line 1", "// AUTO-GENERATED BY MOSHI-HOOK\n", true},
		{"on line 5", filler + "# Auto-generated by moshi-hook\n", true},
		{"on line 6", filler + "filler\n# Auto-generated by moshi-hook\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", tc.body)
			c, _ := hookClient(t, path)
			pane := detailPane(view(press(press(start(t, c, 200, 40), "3"), "]")), 200)
			if got := strings.Contains(pane, "generated by moshi-hook · edits"); got != tc.marked {
				t.Errorf("generated note shown %v, want %v:\n%s", got, tc.marked, pane)
			}
		})
	}
}

// lineBelow is the line after the first line of pane holding substr, or "".
func lineBelow(pane, substr string) string {
	lines := strings.Split(pane, "\n")
	for i, line := range lines {
		if strings.Contains(line, substr) && i+1 < len(lines) {
			return lines[i+1]
		}
	}
	return ""
}

func TestConfigFileShowsTheGeneratedNoteUnderTheHeaderAt100Columns(t *testing.T) {
	path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", generatedPlugin)
	c, _ := hookClient(t, path)
	pane := detailPane(view(press(press(start(t, c, 100, 40), "3"), "]")), 100)

	if line := lineBelow(pane, "~/.config/opencode/plugins/moshi-hooks.ts"); !strings.Contains(line, "generated by moshi-hook · edits are lost on reinstall") {
		t.Errorf("the line under the Config file header is %q, not the generated note:\n%s", line, pane)
	}
}

func TestConfigFileShowsBothNotesOnAGeneratedFileWithSecrets(t *testing.T) {
	body := "// Auto-generated by moshi-hook\n" +
		"const header = \"Authorization: Bearer fake-bearer-value\"\n"
	// A short path keeps both notes inside the header line.
	path := writeHome(t, "moshi.ts", body)
	c, _ := hookClient(t, path)
	pane := detailPane(view(press(press(start(t, c, 200, 40), "3"), "]")), 200)

	if line := screenLine(pane, "~/moshi.ts"); !strings.Contains(line, "secrets hidden · e to edit") {
		t.Errorf("header lacks the secrets note: %q", line)
	}
	if line := lineBelow(pane, "~/moshi.ts"); !strings.Contains(line, "generated by moshi-hook · edits are lost on reinstall") {
		t.Errorf("the line under the header is %q, not the generated note:\n%s", line, pane)
	}
}

func TestEKeyAsksBeforeEditingAGeneratedFile(t *testing.T) {
	path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", generatedPlugin)
	c, _ := hookClient(t, path)
	m := press(press(start(t, c, 160, 40), "3"), "]").(Model)
	var edited []string
	m.editor = func(p string) *exec.Cmd {
		edited = append(edited, p)
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	asked := next.(Model)
	if asked.dlg.kind != confirmDialog {
		t.Fatalf("e on a generated file did not ask:\n%s", view(asked))
	}
	if v := view(asked); !strings.Contains(v, "moshi-hooks.ts") || !strings.Contains(v, "generated by moshi-hook;") || !strings.Contains(v, "Edit anyway?") {
		t.Errorf("the confirm lacks the file or its question:\n%s", v)
	}
	if len(edited) != 0 {
		t.Errorf("e built the editor before the answer: %q", edited)
	}

	next, _ = asked.Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if n := next.(Model); n.dlg.kind != noDialog {
		t.Errorf("n did not close the confirm")
	}
	if len(edited) != 0 {
		t.Errorf("n on the confirm still built the editor: %q", edited)
	}

	next, _ = next.(Model).Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	next, cmd := next.(Model).Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd == nil {
		t.Errorf("y on the confirm returned no editor command")
	}
	if !slices.Equal(edited, []string{path}) {
		t.Errorf("y built the editor for %q, want %q", edited, path)
	}
}

func TestEKeyEditsAFileWithoutAskingWhenItIsNotGenerated(t *testing.T) {
	path := writeHome(t, ".claude/settings.json", "{\n  \"hooks\": \"moshi-hook claude stop\"\n}\n")
	c, _ := hookClient(t, path)
	m := press(press(start(t, c, 160, 40), "3"), "]").(Model)
	var edited []string
	m.editor = func(p string) *exec.Cmd {
		edited = append(edited, p)
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}

	next, _ := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if n := next.(Model); n.dlg.kind != noDialog {
		t.Errorf("e on a hand-written file asked:\n%s", view(n))
	}
	if !slices.Equal(edited, []string{path}) {
		t.Errorf("e built the editor for %q, want %q", edited, path)
	}
}

func TestEKeyFromOverviewAsksBeforeEditingAGeneratedFile(t *testing.T) {
	path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", generatedPlugin)
	c, _ := hookClient(t, path)
	m := press(start(t, c, 160, 40), "3").(Model)
	var edited []string
	m.editor = func(p string) *exec.Cmd {
		edited = append(edited, p)
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if n := next.(Model); n.dlg.kind != noDialog || len(edited) != 0 {
		t.Fatalf("e asked or built the editor before the file was read:\n%s", view(n))
	}
	if cmd == nil {
		t.Fatal("e on the Overview tab returned no read of the file")
	}
	asked, _ := next.Update(cmd())
	if asked.(Model).dlg.kind != confirmDialog {
		t.Fatalf("e on a generated file from the Overview tab did not ask:\n%s", view(asked))
	}
	if v := view(asked); !strings.Contains(v, "moshi-hooks.ts") || !strings.Contains(v, "Edit anyway?") {
		t.Errorf("the confirm lacks the file or its question:\n%s", v)
	}
	if len(edited) != 0 {
		t.Errorf("e built the editor before the answer: %q", edited)
	}

	asked.Update(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !slices.Equal(edited, []string{path}) {
		t.Errorf("y built the editor for %q, want %q", edited, path)
	}
}

func TestEditPeekDoesNothingOnceTheSelectionMoved(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	first := filepath.Join(home, ".config/opencode/plugins/moshi-hooks.ts")
	second := filepath.Join(home, ".config/moshi/generated.ts")
	for _, p := range []string{first, second} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(generatedPlugin), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c, f := fixtureClient(t)
	b, err := json.Marshal(map[string]any{"hooks": []map[string]string{
		{"target": "claude", "status": "ok", "path": first},
		{"target": "opencode", "status": "ok", "path": second},
	}})
	if err != nil {
		t.Fatal(err)
	}
	f.SetRun("status --json", moshi.Result{Stdout: b})
	m := press(start(t, c, 160, 40), "3").(Model)
	var edited []string
	m.editor = func(p string) *exec.Cmd {
		edited = append(edited, p)
		return exec.Command("moshi-lazymoshi-test-editor-not-run")
	}
	before, ok := m.selectedHook()
	if !ok {
		t.Fatal("no agent is selected")
	}

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	moved := press(next, "j").(Model)
	if after, _ := moved.selectedHook(); after.Path == before.Path {
		t.Fatal("j did not move the selection to the other agent")
	}
	next, _ = moved.Update(cmd())
	if n := next.(Model); n.dlg.kind != noDialog {
		t.Errorf("a read for an agent no longer selected asked:\n%s", view(n))
	}
	if len(edited) != 0 {
		t.Errorf("a read for an agent no longer selected opened the editor for %q", edited)
	}
}

func TestEditPeekDoesNotOpenOverAnOpenModal(t *testing.T) {
	path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", generatedPlugin)
	c, _ := hookClient(t, path)
	m := press(start(t, c, 160, 40), "3").(Model)

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	next = press(next, "u")
	next, _ = next.Update(cmd())
	if n := next.(Model); n.dlg.kind != confirmDialog || !strings.Contains(n.dlg.text, "Remove claude hooks?") {
		t.Errorf("the read of the file replaced the open modal:\n%s", view(n))
	}
}

func TestEditPeekDoesNotOpenWhenTheKeysHaveMovedOn(t *testing.T) {
	cases := []struct {
		name, key, body string
	}{
		{"help is open", "?", generatedPlugin},
		{"a filter is being typed", "/", generatedPlugin},
		{"focus has moved to another panel", "tab", generatedPlugin},
		{"focus has moved and the file is not generated", "tab", "export const x = 1\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeHome(t, ".config/opencode/plugins/moshi-hooks.ts", tc.body)
			c, _ := hookClient(t, path)
			m := press(start(t, c, 160, 40), "3").(Model)
			var edited []string
			m.editor = func(p string) *exec.Cmd {
				edited = append(edited, p)
				return exec.Command("moshi-lazymoshi-test-editor-not-run")
			}

			next, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
			if cmd == nil {
				t.Fatal("e on the Overview tab returned no read of the file")
			}
			next = press(next, tc.key)
			next, cmd = next.Update(cmd())
			if n := next.(Model); n.dlg.kind != noDialog {
				t.Errorf("the read of the file asked or opened a modal:\n%s", view(n))
			}
			if v := view(next); strings.Contains(v, "Edit anyway?") {
				t.Errorf("the confirm showed over the screen:\n%s", v)
			}
			if cmd != nil {
				t.Error("the read of the file returned a command")
			}
			if len(edited) != 0 {
				t.Errorf("the read of the file opened the editor for %q", edited)
			}
		})
	}
}

func TestPeekGeneratedReadsOnlyTheFirstFiveLines(t *testing.T) {
	filler := strings.Repeat("filler\n", 4)
	cases := []struct {
		name, body string
		marked     bool
	}{
		{"on line 1 with no newline after it", "# Auto-generated by moshi-hook", true},
		{"on line 5", filler + "# Auto-generated by moshi-hook\n", true},
		{"on line 6", filler + "filler\n# Auto-generated by moshi-hook\n", false},
		{"on line 1 before a line over 64KB", "# Auto-generated by moshi-hook\n" + strings.Repeat("x", 64<<10+1) + "\n", true},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "plugin.ts")
			if err := os.WriteFile(path, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := peekGenerated(path)
			if err != nil {
				t.Fatalf("peekGenerated: %v", err)
			}
			if got != tc.marked {
				t.Errorf("peekGenerated = %v, want %v", got, tc.marked)
			}
		})
	}
}

// agentRows is the Agents panel's rows in the left column, in screen order, as
// the lines that hold each target's icon and name.
func agentRows(lines []string, targets ...string) []int {
	var at []int
	for _, t := range targets {
		at = append(at, slices.IndexFunc(lines, func(l string) bool {
			return strings.Contains(l, t)
		}))
	}
	return at
}

func TestAgentsRunNewestUsedFirstWithTheAgeOfTheirLastSession(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := atTime(press(start(t, c, 120, 40), "3"), sessionsNow)
	lines := leftColumn(view(m), 120)

	at := agentRows(lines, "✗ claude", "✗ cursor", "✗ opencode")
	if at[0] < 0 || at[1] < 0 || at[2] < 0 || !(at[0] < at[1] && at[1] < at[2]) {
		t.Fatalf("rows are not claude, cursor, opencode: %v\n%s", at, strings.Join(lines, "\n"))
	}
	// claude was used five minutes ago, cursor twenty; opencode has no session.
	for _, want := range []struct{ row, age string }{{"✗ claude", "5m"}, {"✗ cursor", "20m"}, {"✗ opencode", "—"}} {
		row := rowWith(lines, want.row)
		if !strings.HasSuffix(strings.TrimRight(row, " │"), want.age) {
			t.Errorf("%s row lacks its age %s: %q", want.row, want.age, row)
		}
	}
}

func TestAgentsWithNoSessionAreDimmedAndSortLast(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")
	raw := m.View().Content

	if !strings.Contains(raw, style.Muted.Render(padRight("opencode", agentLabelW))) {
		t.Errorf("the opencode row, which has no session, is not dimmed")
	}
	if strings.Contains(raw, style.Muted.Render(padRight("claude", agentLabelW))) {
		t.Errorf("the claude row, which has a session, is dimmed")
	}
}

func TestAgentsShowAllKeepsUsedAgentsFirst(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(press(start(t, c, 120, 40), "3"), "a")
	lines := leftColumn(view(m), 120)

	at := agentRows(lines, "✗ claude", "✗ cursor", "· codex", "✗ opencode")
	if !(at[0] < at[1] && at[1] < at[2] && at[2] < at[3]) {
		t.Fatalf("show all is not claude, cursor, then the unused codex and opencode: %v\n%s", at, strings.Join(lines, "\n"))
	}
	if row := rowWith(lines, "· codex"); !strings.HasSuffix(strings.TrimRight(row, " │"), "—") {
		t.Errorf("codex has no session but its row shows an age: %q", row)
	}
}

func TestAgentsKeepStatusOrderWithNoAgesWhenCwdListFails(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	f.SetRunErr("cwd-list --json --limit 20", errors.New("cwd-list broke"))
	m := press(start(t, c, 120, 40), "3")
	lines := leftColumn(view(m), 120)

	at := agentRows(lines, "✗ claude", "✗ opencode", "✗ cursor")
	if !(at[0] < at[1] && at[1] < at[2]) {
		t.Fatalf("rows are not in status order: %v\n%s", at, strings.Join(lines, "\n"))
	}
	for _, name := range []string{"✗ claude", "✗ opencode", "✗ cursor"} {
		row := rowWith(lines, name)
		if strings.Contains(row, "—") || strings.Contains(row, "m ") {
			t.Errorf("%s row shows an age while cwd-list failed: %q", name, row)
		}
	}
	// The panel still moves its selection.
	if m = press(m, "j"); !strings.Contains(view(m), "Agents › opencode") {
		t.Errorf("j did not move to opencode while cwd-list failed:\n%s", view(m))
	}
}

func TestSelectionFollowsTheAgentWhenARefreshReordersTheRows(t *testing.T) {
	useHome(t)
	c, f := fixtureClient(t)
	m := press(press(start(t, c, 120, 40), "3"), "j") // claude, then cursor
	if !strings.Contains(view(m), "Agents › cursor") {
		t.Fatalf("j did not select cursor:\n%s", view(m))
	}

	// opencode is used after the others, so it moves to the top and cursor moves
	// down a row.
	b, err := json.Marshal([]map[string]any{
		{"cwd": "/home/devel/coding/lazymoshi", "sources": []string{"claude"}, "lastUsed": 1795611613},
		{"cwd": "/tmp", "sources": []string{"claude", "cursor"}, "lastUsed": 1795610707},
		{"cwd": "/tmp/opencode", "sources": []string{"opencode"}, "lastUsed": 1795612000},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.SetRun("cwd-list --json --limit 20", moshi.Result{Stdout: b})
	m = press(m, "R")

	lines := leftColumn(view(m), 120)
	at := agentRows(lines, "✗ opencode", "✗ claude", "✗ cursor")
	if !(at[0] < at[1] && at[1] < at[2]) {
		t.Fatalf("refresh did not reorder the rows: %v\n%s", at, strings.Join(lines, "\n"))
	}
	if !strings.Contains(view(m), "Agents › cursor") {
		t.Errorf("the selection left cursor when the rows reordered:\n%s", view(m))
	}
	if row := lines[at[2]]; !strings.Contains(row, "▸") {
		t.Errorf("the cursor row is not the selected one: %q", row)
	}
}

func TestAgentsRowsKeepTheirWordAndAgeAtEightyColumns(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := atTime(press(press(start(t, c, 80, 40), "3"), "a"), sessionsNow)
	lines := leftColumn(view(m), 80)

	row := rowWith(lines, "· codex")
	if !strings.Contains(row, "not installed") || !strings.HasSuffix(strings.TrimRight(row, " │"), "—") {
		t.Errorf("codex row at 80 columns lacks its status word or dash: %q", row)
	}
	if row := rowWith(lines, "✗ cursor"); !strings.HasSuffix(strings.TrimRight(row, " │"), "20m") {
		t.Errorf("cursor row at 80 columns lacks its age: %q", row)
	}
}
