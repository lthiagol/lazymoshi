package gui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// doctorAt returns the model on Doctor, its detail tab at index tab and the
// feature at row sel selected.
func doctorAt(t *testing.T, c *moshi.Client, tab, sel int) Model {
	t.Helper()
	m := press(model(t, c), "2")
	for range tab {
		m = press(m, "]")
	}
	for range sel {
		m = press(m, "j")
	}
	return m.(Model)
}

// detailPane is the screen's detail pane: the columns right of the panel column,
// one line per screen line.
func detailPane(screen string, w int) string {
	left := leftWidth(w)
	lines := strings.Split(screen, "\n")
	for i, line := range lines {
		lines[i] = ansi.Cut(line, left, w)
	}
	return strings.Join(lines, "\n")
}

// paneLine is the first line of pane that holds substr, or "" when none does.
func paneLine(pane, substr string) string {
	for _, line := range strings.Split(pane, "\n") {
		if strings.Contains(line, substr) {
			return line
		}
	}
	return ""
}

// callsSince is the runner calls made after the first n, joined with spaces.
func callsSince(f *moshitest.FakeRunner, n int) []string {
	var out []string
	for _, c := range f.Calls()[n:] {
		out = append(out, strings.Join(c, " "))
	}
	return out
}

// callsWithPrefix is the runner calls made since the first n calls, whose args
// start with prefix, joined with spaces, in order.
func callsWithPrefix(f *moshitest.FakeRunner, n int, prefix string) []string {
	var out []string
	for _, c := range f.Calls()[n:] {
		if s := strings.Join(c, " "); strings.HasPrefix(s, prefix) {
			out = append(out, s)
		}
	}
	return out
}

func TestDoctorTabsShowTheReadInFull(t *testing.T) {
	c, _ := fixtureClient(t)

	checks := detailPane(view(doctorAt(t, c, doctorChecks, 0)), 120)
	if got := paneLine(checks, "✓ daemon"); !strings.Contains(got, "Host") {
		t.Errorf("first check row lacks its group Host: %q", got)
	}
	if got := paneLine(checks, "⚠ gateway"); got == "" || strings.Contains(got, "Host") {
		t.Errorf("group Host is shown again on a later row of its group: %q", got)
	}
	if got := paneLine(checks, "✗ claude"); !strings.Contains(got, "Agents") {
		t.Errorf("claude check row lacks its group Agents: %q", got)
	}
	if got := paneLine(checks, "✗ opencode"); got == "" || strings.Contains(got, "Agents") {
		t.Errorf("group Agents is shown again on opencode: %q", got)
	}
	if got := paneLine(checks, "✓ herdr"); !strings.Contains(got, "Multiplexers") {
		t.Errorf("herdr check row lacks its group Multiplexers: %q", got)
	}
	if got := paneLine(checks, "✓ pairing"); !strings.Contains(got, "Account") || !strings.Contains(got, "paired as devbox") {
		t.Errorf("pairing check row lacks its group or detail: %q", got)
	}

	features := detailPane(view(doctorAt(t, c, doctorFeatures, 0)), 120)
	for _, want := range []string{
		"✗ Agent inbox & alerts",
		"notifications, Live Activity, Apple Watch, approvals",
		"⚠ Workspaces & Jump To",
		"✓ Session picker",
		"attach to running tmux / herdr sessions when connecting",
	} {
		if !strings.Contains(features, want) {
			t.Errorf("Features tab lacks %q:\n%s", want, features)
		}
	}

	list := detailPane(view(doctorAt(t, c, doctorChecklist, 0)), 120)
	if n := strings.Count(list, "☐"); n != 5 {
		t.Errorf("Checklist tab has %d ☐ items, want 5:\n%s", n, list)
	}
	for _, want := range []string{
		"Notifications are allowed for Moshi on your phone",
		"Live Activity is on in Moshi",
		"nothing is exposed to the network.",
		"zellij cannot be followed.",
		"Agents read their hook config at startup",
	} {
		if !strings.Contains(list, want) {
			t.Errorf("Checklist tab lacks %q:\n%s", want, list)
		}
	}
}

func TestDoctorChecksMarkTheFixesOfTheSelectedFeature(t *testing.T) {
	c, _ := fixtureClient(t)

	inbox := detailPane(view(doctorAt(t, c, doctorChecks, 0)), 120)
	for _, id := range []string{"2", "3", "4"} {
		if got := paneLine(inbox, "["+id+"]"); !strings.Contains(got, "▸") {
			t.Errorf("Agent inbox does not mark fix %s with ▸: %q", id, got)
		}
	}
	if got := paneLine(inbox, "[1] restart"); got == "" || strings.Contains(got, "▸") {
		t.Errorf("Agent inbox marks fix 1, which is not its own: %q", got)
	}

	workspaces := detailPane(view(doctorAt(t, c, doctorChecks, 2)), 120)
	if got := paneLine(workspaces, "[1] restart"); !strings.Contains(got, "▸") {
		t.Errorf("Workspaces does not mark fix 1: %q", got)
	}
	if got := paneLine(workspaces, "[2] moshi-hook"); got == "" || strings.Contains(got, "▸") {
		t.Errorf("Workspaces marks fix 2, which is not its own: %q", got)
	}
}

func TestDoctorFixesByHandAreDim(t *testing.T) {
	f := moshitest.NewFakeRunner()
	c := &moshi.Client{Moshi: f, Brew: f}
	doctor := `{"version":"0.4.65","hostname":"devbox","features":[{"id":"x","name":"Manual feature","about":"about it","status":"fail","detail":"off","fixes":[5]}],"checks":[{"group":"Host","subject":"toggle","status":"fail","detail":"off","fix":5}],"fixes":[{"id":5,"text":"turn it on in the app"}]}`
	f.SetRun("doctor --json", moshi.Result{Stdout: []byte(doctor)})
	m := doctorAt(t, c, doctorChecks, 0)

	if got := paneLine(detailPane(view(m), 120), "[5] turn it on in the app (by hand)"); got == "" {
		t.Errorf("a by-hand fix lacks its (by hand) note:\n%s", view(m))
	}
}

func TestFRunsEveryFixOfTheSelectedFeatureInOrder(t *testing.T) {
	c, f := fixtureClient(t)
	for _, args := range []string{"install --target claude", "install --target opencode", "install --target cursor"} {
		f.SetRun(args, moshi.Result{})
	}
	m := doctorAt(t, c, doctorChecks, 0)
	before := len(f.Calls())

	m = press(m, "f").(Model)
	want := []string{"install --target claude", "install --target opencode", "install --target cursor"}
	got := callsWithPrefix(f, before, "install")
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("f on Agent inbox ran %q, want %q", got, want)
	}
	if !strings.Contains(logLines(m), "moshi-hook install --target cursor") {
		t.Errorf("Log lacks the last fix's row:\n%s", logLines(m))
	}
}

func TestFRestartsTheDaemonWithTheBrewManager(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("services restart moshi-hook", moshi.Result{})
	m := doctorAt(t, c, doctorChecks, 2) // Workspaces: its one fix is the restart
	before := len(f.Calls())

	press(m, "f")
	if n := callCount(f, "services restart moshi-hook"); n != 1 {
		t.Errorf("f on Workspaces ran brew services restart moshi-hook %d times, want 1", n)
	}
	if got := callsWithPrefix(f, before, "install"); len(got) != 0 {
		t.Errorf("f on Workspaces ran a hook install %q", got)
	}
}

func TestFRestartWithNoDaemonManagerRunsNothing(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRunErr("services info moshi-hook --json", errTest("no such service"))
	f.SetRun("service status", moshi.Result{ExitCode: 3})
	m := doctorAt(t, c, doctorChecks, 2)
	before := len(f.Calls())

	m = press(m, "f").(Model)
	if got := callsSince(f, before); len(got) != 0 {
		t.Errorf("f with no daemon manager ran %q, want nothing", got)
	}
	got := logLines(m)
	if !strings.Contains(got, "✗ restart daemon") || !strings.Contains(got, "none — restart by hand") {
		t.Errorf("Log lacks the restart hint as ✗:\n%s", got)
	}
}

func TestFOnAnOkFeatureDoesNothing(t *testing.T) {
	c, f := fixtureClient(t)
	m := doctorAt(t, c, doctorChecks, 3) // Session picker is ok
	if !strings.Contains(view(m), "nothing to fix") {
		t.Errorf("footer does not say an ok feature has nothing to fix:\n%s", view(m))
	}
	before := len(f.Calls())
	logBefore := logLines(m)

	m = press(m, "f").(Model)
	if got := callsSince(f, before); len(got) != 0 {
		t.Errorf("f on an ok feature ran %q, want nothing", got)
	}
	if m.tasks.Queued() != 0 || logLines(m) != logBefore {
		t.Errorf("f on an ok feature queued or logged something:\n%s", logLines(m))
	}
}

func TestFOnAFeatureWithNoRunnableFixLogsIt(t *testing.T) {
	f := moshitest.NewFakeRunner()
	c := &moshi.Client{Moshi: f, Brew: f}
	doctor := `{"version":"0.4.65","hostname":"devbox","features":[{"id":"x","name":"Manual feature","about":"about it","status":"fail","detail":"off","fixes":[5]}],"checks":[],"fixes":[{"id":5,"text":"turn it on in the app"}]}`
	f.SetRun("doctor --json", moshi.Result{Stdout: []byte(doctor)})
	f.SetRun("service status", moshi.Result{ExitCode: 3})
	f.SetRunErr("services info moshi-hook --json", errTest("no such service"))
	m := doctorAt(t, c, doctorChecks, 0)
	before := len(f.Calls())

	m = press(m, "f").(Model)
	if got := callsSince(f, before); len(got) != 0 {
		t.Errorf("f on a feature with only a by-hand fix ran %q", got)
	}
	if got := logLines(m); !strings.Contains(got, "✗ no automatic fix for Manual feature") {
		t.Errorf("Log lacks the no-fix row:\n%s", got)
	}
}

func TestFDoctorFixAllRunsOnlyAfterConfirm(t *testing.T) {
	// The modal wraps its question, so the test looks for its first words.
	const question = "Run moshi-hook doctor -y"
	cases := []struct {
		name string
		keys []string
		runs int
	}{
		{"yes", []string{"F", "y"}, 1},
		{"no", []string{"F", "n"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, f := fixtureClient(t)
			f.SetRun("doctor -y", moshi.Result{})
			m := doctorAt(t, c, doctorChecks, 0)
			before := len(f.Calls())

			m = press(m, tc.keys[0]).(Model)
			if !strings.Contains(view(m), question) {
				t.Fatalf("F did not ask %q:\n%s", question, view(m))
			}
			pressKeys(m, tc.keys[1:]...)
			if n := callCount(f, "doctor -y"); n != tc.runs {
				t.Errorf("doctor -y ran %d times, want %d", n, tc.runs)
			}
			if got := callsWithPrefix(f, before, "doctor -y"); len(got) != tc.runs {
				t.Errorf("doctor -y calls after F were %q, want %d", got, tc.runs)
			}
		})
	}
}

func TestDoctorFooterListsItsKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := doctorAt(t, c, doctorChecks, 0)
	if !strings.Contains(view(m), "f fix · F fix all") {
		t.Errorf("footer lacks the Doctor keys:\n%s", view(m))
	}
}

// doctorBorder is the Doctor panel's top border, its title and count, with the
// detail pane cut away.
func doctorBorder(t *testing.T, c *moshi.Client) string {
	t.Helper()
	v := view(start(t, c, 120, 40))
	border := screenLine(v, "2 Doctor")
	if border == "" {
		t.Fatalf("view lacks the Doctor title:\n%s", v)
	}
	return ansi.Cut(border, 0, leftWidth(120))
}

// doctorClient is fixtureClient with the doctor read reporting one feature per
// status given.
func doctorClient(t *testing.T, statuses ...string) *moshi.Client {
	t.Helper()
	c, f := fixtureClient(t)
	var features []string
	for i, s := range statuses {
		features = append(features, fmt.Sprintf(`{"id":"f%d","name":"Feature %d","about":"about it","status":%q,"detail":"","fixes":[]}`, i, i, s))
	}
	doctor := `{"version":"0.4.65","hostname":"devbox","features":[` + strings.Join(features, ",") + `],"checks":[],"fixes":[]}`
	f.SetRun("doctor --json", moshi.Result{Stdout: []byte(doctor)})
	return c
}

func TestDoctorCountShowsOnlyNonZeroCounts(t *testing.T) {
	for _, tc := range []struct {
		name     string
		statuses []string
		want     string
		absent   []string
	}{
		{"fails and warnings", []string{"fail", "ok", "fail", "warn", "warn", "warn"}, "2✗ 3⚠", []string{"0"}},
		{"only warnings", []string{"ok", "warn", "warn"}, "2⚠", []string{"✗", "0"}},
		{"only fails", []string{"fail", "ok"}, "1✗", []string{"⚠", "0"}},
		{"all ok", []string{"ok", "ok"}, "✓", []string{"✗", "⚠", "0"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			border := doctorBorder(t, doctorClient(t, tc.statuses...))
			if !strings.Contains(border, tc.want) {
				t.Errorf("Doctor count lacks %q: %q", tc.want, border)
			}
			for _, bad := range tc.absent {
				if strings.Contains(border, bad) {
					t.Errorf("Doctor count has %q, want none: %q", bad, border)
				}
			}
		})
	}
}
