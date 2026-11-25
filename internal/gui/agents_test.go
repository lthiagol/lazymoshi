package gui

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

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
	m = press(m, "j") // claude, then codex
	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("j did not select codex:\n%s", view(m))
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
	m = press(press(m, "j"), "j") // claude, opencode, cursor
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

	m = press(press(m, "k"), "k") // claude lists every row
	if pane := detailPane(view(m), 160); !strings.Contains(pane, "~/coding/widget") {
		t.Errorf("claude Sessions lacks widget:\n%s", pane)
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
	if !strings.Contains(view(m), "Agents › codex") {
		t.Fatalf("j did not select codex:\n%s", view(m))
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
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if cmd == nil {
		t.Fatal("e returned no command")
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

	next, _ := m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if got := logLines(next.(Model)); !strings.Contains(got, "✗ edit claude") {
		t.Errorf("e on a missing file is not logged as ✗:\n%s", got)
	}
}
