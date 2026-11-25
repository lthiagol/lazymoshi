package gui

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// settingSelected returns the model on Settings with key selected, read through
// the fixture client c.
func settingSelected(t *testing.T, c *moshi.Client, key string) Model {
	t.Helper()
	return settingSelectedAt(t, c, 120, key)
}

// settingSelectedAt is settingSelected on a screen w cells wide.
func settingSelectedAt(t *testing.T, c *moshi.Client, w int, key string) Model {
	t.Helper()
	m := press(start(t, c, w, 40), "4").(Model)
	for range 25 {
		if strings.Contains(view(m), "Settings › "+key) {
			return m
		}
		m = press(m, "j").(Model)
	}
	t.Fatalf("Settings never selected %s:\n%s", key, view(m))
	return m
}

// setOutput is the set fixture with key's value replaced by value, for a test
// that needs the setting to hold another value.
func setOutput(t *testing.T, key, value string) []byte {
	t.Helper()
	b, err := moshitest.LoadFixture("set.txt")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `\s+\S+`)
	return re.ReplaceAllLiteral(b, []byte(key+"   "+value))
}

func TestSettingsDetailShowsTheSelectedSetting(t *testing.T) {
	useHome(t)
	cases := []struct {
		key  string
		want []string
		not  []string
	}{
		{"mute-push",
			[]string{"Settings › mute-push", "value: off", "kind: bool", "mute completion and error notifications", "moshi-hook set mute-push <value>", "config: ~/.config/moshi/config.toml"},
			[]string{"options:"}},
		{"auto-update",
			[]string{"value: auto", "kind: enum", "options: auto, ask, off"},
			[]string{"or any text"}},
		{"proxy",
			[]string{"value: env", "kind: enum", "options: env, system, off (or any text)"},
			nil},
		{"scan-ports",
			[]string{"value: all", "kind: text"},
			[]string{"options:"}},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			c, _ := fixtureClient(t)
			v := view(settingSelected(t, c, tc.key))
			for _, w := range tc.want {
				if !strings.Contains(v, w) {
					t.Errorf("detail lacks %q:\n%s", w, v)
				}
			}
			for _, w := range tc.not {
				if strings.Contains(v, w) {
					t.Errorf("detail has %q, which this kind does not show:\n%s", w, v)
				}
			}
		})
	}
}

func TestSettingDescriptionWrapsInsideThePane(t *testing.T) {
	c, _ := fixtureClient(t)
	v := view(settingSelected(t, c, "allow-other-users"))

	// The description is longer than the pane, so its end wraps onto a second
	// line; a clipped description would lose the closing words.
	for _, w := range []string{"(off: only", "sockets)"} {
		if !strings.Contains(v, w) {
			t.Errorf("description lacks %q, so it was clipped:\n%s", w, v)
		}
	}
}

func TestSpaceMovesABoolOrAnEnumToItsNextValue(t *testing.T) {
	cases := []struct {
		key, value string // the setting, and the value it holds
		want       string // the runner call space makes
	}{
		{"mute-push", "off", "set mute-push on"},
		{"mute-push", "on", "set mute-push off"},
		{"auto-update", "auto", "set auto-update ask"},
		{"auto-update", "ask", "set auto-update off"},
		{"auto-update", "off", "set auto-update auto"},
		{"proxy", "env", "set proxy system"},
		{"proxy", "http://p:3128", "set proxy env"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			c, f := fixtureClient(t)
			f.SetRun("set", moshi.Result{Stdout: setOutput(t, tc.key, tc.value)})
			f.SetRun(tc.want, moshi.Result{})
			m := settingSelected(t, c, tc.key)

			press(m, " ")
			if n := callCount(f, tc.want); n != 1 {
				t.Errorf("space ran %q %d times, want 1; calls %q", tc.want, n, f.Calls())
			}
		})
	}
}

func TestSpaceOnATextSettingOpensTheEditor(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "scan-ports")

	asked := press(m, " ")
	if v := view(asked); !strings.Contains(v, "value for scan-ports") {
		t.Fatalf("space did not open the editor for a text setting:\n%s", v)
	}
	if n := callsWithPrefix(f, 0, "set scan-ports"); len(n) != 0 {
		t.Errorf("opening the editor ran %q", n)
	}
}

func TestEnterEditsATextSettingFromItsCurrentValue(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set scan-ports 3000,5173", moshi.Result{})
	m := settingSelected(t, c, "scan-ports")

	m = press(m, "enter").(Model)
	if v := view(m); !strings.Contains(v, "value for scan-ports") || !strings.Contains(v, "all") {
		t.Fatalf("enter did not open the editor prefilled with all:\n%s", v)
	}
	for range len("all") {
		m = press(m, "backspace").(Model)
	}
	m = typeText(m, "3000,5173").(Model)
	press(m, "enter")

	if n := callCount(f, "set scan-ports 3000,5173"); n != 1 {
		t.Errorf("enter ran set scan-ports 3000,5173 %d times, want 1; calls %q", n, f.Calls())
	}
}

func TestEnterOnAnEnumRejectsAValueOutsideItsOptions(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "auto-update")

	m = press(m, "enter").(Model)
	for range len("auto") {
		m = press(m, "backspace").(Model)
	}
	m = typeText(m, "bogus").(Model)
	m = press(m, "enter").(Model)

	if n := callsWithPrefix(f, 0, "set auto-update"); len(n) != 0 {
		t.Errorf("a value outside the options ran %q, want nothing", n)
	}
	lines := strings.Split(logLines(m), "\n")
	row := -1
	for i, l := range lines {
		if strings.Contains(l, "set auto-update bogus") {
			row = i
		}
	}
	if row < 0 || !strings.Contains(lines[row], "✗") {
		t.Fatalf("Log lacks a ✗ row for the rejected value:\n%s", logLines(m))
	}
	if lineWith(logLines(m), "invalid value") < 0 {
		t.Errorf("Log row lacks the reason \"invalid value\":\n%s", logLines(m))
	}
}

func TestEnterOnAnEnumSetsAListedOption(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set auto-update ask", moshi.Result{})
	m := settingSelected(t, c, "auto-update")

	m = press(m, "enter").(Model)
	for range len("auto") {
		m = press(m, "backspace").(Model)
	}
	m = typeText(m, "ask").(Model)
	press(m, "enter")

	if n := callCount(f, "set auto-update ask"); n != 1 {
		t.Errorf("enter ran set auto-update ask %d times, want 1", n)
	}
}

func TestProxyEditAcceptsAURL(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set proxy http://proxy.local:3128", moshi.Result{})
	m := settingSelected(t, c, "proxy")

	m = press(m, "enter").(Model)
	for range len("env") {
		m = press(m, "backspace").(Model)
	}
	m = typeText(m, "http://proxy.local:3128").(Model)
	press(m, "enter")

	if n := callCount(f, "set proxy http://proxy.local:3128"); n != 1 {
		t.Errorf("enter ran the proxy URL %d times, want 1; calls %q", n, f.Calls())
	}
}

func TestEditedValueStartingWithDashIsRefusedByTheClient(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "scan-ports")

	m = press(m, "enter").(Model)
	for range len("all") {
		m = press(m, "backspace").(Model)
	}
	m = typeText(m, "-x").(Model)
	m = press(m, "enter").(Model)

	if n := callsWithPrefix(f, 0, "set scan-ports"); len(n) != 0 {
		t.Errorf("a value starting with - reached the runner: %q", n)
	}
	if lineWith(logLines(m), "must not start with -") < 0 {
		t.Errorf("Log lacks the client's refusal:\n%s", logLines(m))
	}
}

func TestEmptyEditSubmitCancelsWithoutAWrite(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "scan-ports")

	m = press(m, "enter").(Model)
	for range len("all") {
		m = press(m, "backspace").(Model)
	}
	m = press(m, "enter").(Model)

	if strings.Contains(view(m), "value for scan-ports") {
		t.Errorf("input still open after an empty submit")
	}
	if n := callsWithPrefix(f, 0, "set scan-ports"); len(n) != 0 {
		t.Errorf("an empty submit ran %q", n)
	}
}

func TestSelectionStaysOnItsKeyAfterAWriteRefreshes(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set mute-push on", moshi.Result{})
	m := settingSelected(t, c, "mute-push")

	// The refresh after the write reads the settings with a new key first, so the
	// row mute-push sat on has moved down one.
	reordered := append([]byte("new-setting   on   a new setting\n"), setOutput(t, "mute-push", "off")...)
	f.SetRun("set", moshi.Result{Stdout: reordered})
	m = press(m, " ").(Model)

	if !strings.Contains(view(m), "Settings › mute-push") {
		t.Errorf("selection moved off mute-push after the write refreshed:\n%s", view(m))
	}
}

func TestRKeepsTheSelectedSettingByKey(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "scan-ports")

	reordered := append([]byte("new-setting   on   a new setting\n"), setOutput(t, "scan-ports", "all")...)
	f.SetRun("set", moshi.Result{Stdout: reordered})
	m = press(m, "R").(Model)

	if !strings.Contains(view(m), "Settings › scan-ports") {
		t.Errorf("R moved the selection off scan-ports:\n%s", view(m))
	}
}

func TestSettingsFooterShowsItsKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "4")
	if !strings.Contains(view(m), "space toggle · enter edit") {
		t.Errorf("Settings footer lacks its keys:\n%s", view(m))
	}
}

// finishWrite carries out the write that cmd starts, and applies the message
// that finishes it, but not the reads the finish fires. It returns the model and
// those reads, not yet run. The spinner's tick in cmd is skipped.
func finishWrite(t *testing.T, m Model, cmd tea.Cmd) (Model, tea.Cmd) {
	t.Helper()
	var done tea.Msg
	if batch, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range batch {
			if msg, ok := c().(taskDoneMsg); ok {
				done = msg
			}
		}
	} else {
		done = cmd()
	}
	if _, ok := done.(taskDoneMsg); !ok {
		t.Fatalf("command did not finish a write: %#v", done)
	}
	next, reads := m.Update(done)
	return next.(Model), reads
}

func TestSpaceWaitsForItsPendingWriteBeforeToggling(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set", moshi.Result{Stdout: setOutput(t, "mute-push", "off")})
	m := settingSelected(t, c, "mute-push")

	// The first space's command is held back, so its write has not run yet.
	next, cmd := m.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	m = next.(Model)
	if v := view(m); !strings.Contains(v, "pending…") {
		t.Errorf("detail does not show the write pending:\n%s", v)
	}
	m = press(m, " ").(Model)
	if n := callsWithPrefix(f, 0, "set mute-push"); len(n) != 0 {
		t.Errorf("a write ran before its command was carried out: %q", n)
	}

	run(m, cmd)
	if n := callCount(f, "set mute-push on"); n != 1 {
		t.Errorf("two spaces ran set mute-push on %d times, want 1; calls %q", n, f.Calls())
	}
	if n := callsWithPrefix(f, 0, "set mute-push"); len(n) != 1 {
		t.Errorf("two spaces ran %q, want one write", n)
	}
}

func TestEnterWaitsForItsPendingWriteBeforeEditing(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set", moshi.Result{Stdout: setOutput(t, "mute-push", "off")})
	m := settingSelected(t, c, "mute-push")

	// The space's command is held back, so its write has not run yet.
	next, cmd := m.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	m = press(next.(Model), "enter").(Model)
	if v := view(m); strings.Contains(v, "value for mute-push") {
		t.Errorf("enter opened the editor while the write was pending:\n%s", v)
	}

	run(m, cmd)
	if n := callsWithPrefix(f, 0, "set mute-push"); len(n) != 1 {
		t.Errorf("space then enter ran %q, want one write", n)
	}
}

func TestSettingStaysPendingUntilTheReadAfterItsWriteLands(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set mute-push on", moshi.Result{})
	f.SetRun("set", moshi.Result{Stdout: setOutput(t, "mute-push", "on")})
	m := settingSelected(t, c, "mute-push")

	next, cmd := m.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	m, reads := finishWrite(t, next.(Model), cmd)
	if v := view(m); !strings.Contains(v, "pending…") {
		t.Fatalf("detail lost pending before the settings read landed:\n%s", v)
	}

	// The settings read is still to run, so the value on screen is still the
	// one from before the write: space must not act on it.
	m = press(m, " ").(Model)
	run(m, reads)
	if n := callsWithPrefix(f, 0, "set mute-push"); len(n) != 1 {
		t.Errorf("space acted on the value before the read landed: %q", n)
	}
}

func TestSpaceToggleAgainOnceTheSettingsReadLands(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("set", moshi.Result{Stdout: setOutput(t, "mute-push", "on")})
	m := settingSelected(t, c, "mute-push")

	// The write turns mute-push off, and the read after it shows off.
	next, cmd := m.Update(tea.KeyPressMsg{Code: ' ', Text: " "})
	f.SetRun("set", moshi.Result{Stdout: setOutput(t, "mute-push", "off")})
	m, reads := finishWrite(t, next.(Model), cmd)
	m = run(m, reads).(Model)
	if v := view(m); strings.Contains(v, "pending…") {
		t.Fatalf("detail still shows pending after the settings read landed:\n%s", v)
	}

	press(m, " ")
	if n := callCount(f, "set mute-push on"); n != 1 {
		t.Errorf("space after the read landed ran set mute-push on %d times, want 1; calls %q", n, f.Calls())
	}
}

func TestEnterWithTheCurrentValueCancelsWithoutAWrite(t *testing.T) {
	c, f := fixtureClient(t)
	m := settingSelected(t, c, "scan-ports")

	m = press(m, "enter").(Model)
	m = press(m, "enter").(Model)

	if strings.Contains(view(m), "value for scan-ports") {
		t.Errorf("input still open after submitting the current value:\n%s", view(m))
	}
	if n := callsWithPrefix(f, 0, "set scan-ports"); len(n) != 0 {
		t.Errorf("submitting the current value ran %q, want nothing", n)
	}
	if lineWith(logLines(m), "set scan-ports all") >= 0 {
		t.Errorf("submitting the current value logged a write:\n%s", logLines(m))
	}
}

func TestSettingsRowsKeepAGapBeforeTheirValue(t *testing.T) {
	cases := []struct {
		w    int    // the screen width
		want string // the long key's row: its key, its gap and its value
	}{
		// At 120 the key column fits the longest key.
		{120, "suppress-push-while-unlocked  off"},
		// At 80 the key column is cut to keep the value column at least 8 cells,
		// so the key ends in "…" and the gap still follows it.
		{80, "suppress-push-while…  off"},
	}
	for _, tc := range cases {
		c, _ := fixtureClient(t)
		v := view(settingSelectedAt(t, c, tc.w, "suppress-push-while-unlocked"))
		if !strings.Contains(v, tc.want) {
			t.Errorf("at %d columns the row lacks %q:\n%s", tc.w, tc.want, v)
		}
	}
}
