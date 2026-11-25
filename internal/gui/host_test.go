package gui

import (
	"context"
	"io"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// hostClient is fixtureClient plus the reads of the Host tabs: the SSH keys and
// the log tail.
func hostClient(t *testing.T) (*moshi.Client, *moshitest.FakeRunner) {
	t.Helper()
	c, f := fixtureClient(t)
	for args, name := range map[string]string{"host list": "host-list.txt", "logs -n 200": "logs.txt"} {
		b, err := moshitest.LoadFixture(name)
		if err != nil {
			t.Fatal(err)
		}
		f.SetRun(args, moshi.Result{Stdout: b})
	}
	return c, f
}

// hostTab returns the model on Host with its detail tab at index tab.
func hostTab(t *testing.T, c *moshi.Client, tab int) Model {
	t.Helper()
	m := model(t, c)
	for range tab {
		m = press(m, "]").(Model)
	}
	return m
}

// pressKeys sends each key in turn.
func pressKeys(m tea.Model, keys ...string) tea.Model {
	for _, k := range keys {
		m = press(m, k)
	}
	return m
}

// callCount is how many runner calls had the args joined with spaces.
func callCount(f *moshitest.FakeRunner, args string) int {
	n := 0
	for _, c := range f.Calls() {
		if strings.Join(c, " ") == args {
			n++
		}
	}
	return n
}

func TestHostTabsShowTheirContentFromFixtures(t *testing.T) {
	cases := []struct {
		tab  int
		name string
		want []string
	}{
		{hostStatus, "Status", []string{"paired: yes", "display name: devbox", "host id: host_0123456789abcdef0123456789abcdef", "socket: /run/user/1000/moshi-hook.sock", "gateway: yes"}},
		{hostUpdate, "Update", []string{"installed: 0.4.65", "running: 0.4.64  ⚠ restart needed", "auto-update: auto"}},
		{hostService, "Service", []string{"manager: brew services (sh.brew.moshi-hook)", "daemon: ● running"}},
		{hostE2EE, "E2EE", []string{"e2ee: off"}},
		{hostSSH, "SSH keys", []string{"No host pairings."}},
		{hostLogs, "Logs", []string{"09:54:05.335"}},
	}
	for _, tc := range cases {
		c, _ := hostClient(t)
		v := view(hostTab(t, c, tc.tab))
		if got := underlinedTab(v, panelTabs[panelHost]); got != tc.name {
			t.Errorf("active tab = %q, want %q", got, tc.name)
		}
		for _, w := range tc.want {
			if !strings.Contains(v, w) {
				t.Errorf("%s tab lacks %q:\n%s", tc.name, w, v)
			}
		}
	}
}

func TestHostTabBodyIsTheSameForEveryRow(t *testing.T) {
	c, _ := hostClient(t)
	m := press(hostTab(t, c, hostUpdate), "j")

	v := view(m)
	if !strings.Contains(v, "Host › installed") {
		t.Fatalf("selecting a second row did not move the detail title:\n%s", v)
	}
	if !strings.Contains(v, "installed: 0.4.65") || !strings.Contains(v, "running: 0.4.64") {
		t.Errorf("Update tab changed with the selected row:\n%s", v)
	}
}

func TestLogsTabShowsTheNewestLinesThatFit(t *testing.T) {
	c, _ := hostClient(t)
	m := start(t, c, 120, 24).(Model)
	for range hostLogs {
		m = press(m, "]").(Model)
	}

	v := view(m)
	if !strings.Contains(v, "09:54:05.335") {
		t.Errorf("Logs at 120x24 lacks the newest line:\n%s", v)
	}
	if strings.Contains(v, "07:29:31.670") {
		t.Errorf("Logs at 120x24 shows lines that do not fit above the newest:\n%s", v)
	}
}

func TestLogsTabReadsItsTailEachTimeItIsShown(t *testing.T) {
	c, f := hostClient(t)
	m := hostTab(t, c, hostLogs)
	if n := callCount(f, "logs -n 200"); n != 1 {
		t.Fatalf("showing Logs ran logs -n 200 %d times, want 1", n)
	}
	m = pressKeys(m, "[", "]").(Model) // away to SSH keys and back
	if n := callCount(f, "logs -n 200"); n != 2 {
		t.Errorf("showing Logs again ran logs -n 200 %d times in all, want 2", n)
	}
}

func TestSSHKeysReadWhenFirstShownAndOnRefresh(t *testing.T) {
	c, f := hostClient(t)
	m := model(t, c)
	if n := callCount(f, "host list"); n != 0 {
		t.Fatalf("Host read the SSH keys %d times before the tab was shown", n)
	}

	m = hostTab(t, c, hostSSH)
	if n := callCount(f, "host list"); n != 1 {
		t.Fatalf("showing SSH keys ran host list %d times, want 1", n)
	}
	m = pressKeys(m, "[", "]").(Model) // leaving and returning does not read again
	if n := callCount(f, "host list"); n != 1 {
		t.Errorf("returning to SSH keys ran host list again: %d calls", n)
	}
	m = press(m, "R").(Model)
	if n := callCount(f, "host list"); n != 2 {
		t.Errorf("R ran host list %d times in all, want 2", n)
	}
}

func TestHostWritesRunOnlyAfterTheirConfirm(t *testing.T) {
	cases := []struct {
		name   string
		tab    int
		keys   []string // pressed to reach the question or prompt
		want   string   // text on screen at the decision point
		yes    []string
		cancel []string
		args   string // the runner call the yes path makes
	}{
		{"update to latest", hostUpdate, []string{"U"}, "Update moshi-hook to the latest release?", []string{"y"}, []string{"n"}, "update"},
		{"update to version", hostUpdate, []string{"v", "0", ".", "4", ".", "6", "5", "enter"}, "Update moshi-hook to 0.4.65?", []string{"y"}, []string{"esc"}, "update --version v0.4.65"},
		{"restart daemon", hostService, []string{"r"}, "Restart the moshi-hook daemon?", []string{"enter"}, []string{"n"}, "services restart moshi-hook"},
		{"enable E2EE", hostE2EE, []string{"e"}, "Enable E2EE on this host?", []string{"y"}, []string{"n"}, "e2ee enable"},
		{"disable E2EE", hostE2EE, []string{"d"}, "Disable E2EE? Keys are kept 7 days.", []string{"y"}, []string{"n"}, "e2ee disable"},
		{"rotate E2EE", hostE2EE, []string{"o"}, "Rotate the E2EE keys?", []string{"y"}, []string{"n"}, "e2ee rotate"},
		{"revoke SSH key", hostSSH, []string{"x", "a", "b", "c", "enter"}, "Revoke host key abc?", []string{"y"}, []string{"n"}, "host revoke abc"},
		{"pair", hostStatus, []string{"p", "t", "o", "k"}, "pairing token", []string{"enter"}, []string{"esc"}, "pair --token tok"},
		{"unpair", hostStatus, []string{"P"}, "Unpair this host from Moshi?", []string{"y"}, []string{"n"}, "unpair"},
	}
	for _, tc := range cases {
		t.Run(tc.name+" yes", func(t *testing.T) {
			c, f := hostClient(t)
			f.SetRun(tc.args, moshi.Result{})
			m := pressKeys(hostTab(t, c, tc.tab), tc.keys...)
			if !strings.Contains(view(m), tc.want) {
				t.Fatalf("screen lacks %q at the decision point:\n%s", tc.want, view(m))
			}
			pressKeys(m, tc.yes...)
			if callCount(f, tc.args) != 1 {
				t.Errorf("yes ran %q %d times, want 1; calls %q", tc.args, callCount(f, tc.args), f.Calls())
			}
		})
		t.Run(tc.name+" cancel", func(t *testing.T) {
			c, f := hostClient(t)
			f.SetRun(tc.args, moshi.Result{})
			m := pressKeys(hostTab(t, c, tc.tab), tc.keys...)
			before := len(f.Calls())
			pressKeys(m, tc.cancel...)
			if got := len(f.Calls()) - before; got != 0 {
				t.Errorf("cancel ran %d commands, want none: %q", got, f.Calls()[before:])
			}
		})
	}
}

func TestPairLogShowsNoToken(t *testing.T) {
	c, f := hostClient(t)
	f.SetRun("pair --token s3cr3t", moshi.Result{})
	m := pressKeys(hostTab(t, c, hostStatus), "p", "s", "3", "c", "r", "3", "t", "enter")

	v := view(m)
	if !strings.Contains(v, "moshi-hook pair --token <token>") {
		t.Errorf("pair Log row lacks the redacted command:\n%s", v)
	}
	if strings.Contains(v, "s3cr3t") {
		t.Errorf("pairing token shows on screen:\n%s", v)
	}
	if callCount(f, "pair --token s3cr3t") != 1 {
		t.Errorf("pair did not run with the typed token")
	}
}

func TestRestartWithNoDaemonManagerLogsTheHintAndRunsNothing(t *testing.T) {
	c, f := hostClient(t)
	f.SetRunErr("services info moshi-hook --json", errTest("no such service"))
	f.SetRun("service status", moshi.Result{ExitCode: 3})
	m := hostTab(t, c, hostService)
	before := len(f.Calls())

	m = press(m, "r").(Model)
	if m.dlg.kind != noDialog {
		t.Errorf("r with no daemon manager opened a confirm")
	}
	got := logLines(m)
	if !strings.Contains(got, "✗ restart daemon") || !strings.Contains(got, "none — restart by hand") {
		t.Errorf("Log lacks the restart hint as ✗:\n%s", got)
	}
	for _, call := range f.Calls()[before:] {
		if strings.Contains(strings.Join(call, " "), "restart") {
			t.Errorf("restart ran %q with no daemon manager", call)
		}
	}
}

func TestHostTabKeysWorkOnlyOnTheirTab(t *testing.T) {
	tabKeys := map[int][]string{
		hostUpdate: {"U", "v"},
		hostE2EE:   {"e", "d", "o"},
		hostSSH:    {"x"},
		hostLogs:   {"f"},
	}
	for tab := hostStatus; tab <= hostLogs; tab++ {
		for owner, keys := range tabKeys {
			if owner == tab {
				continue
			}
			for _, k := range keys {
				c, f := hostClient(t)
				m := press(hostTab(t, c, tab), k).(Model)
				if m.dlg.kind != noDialog || m.follow != nil || callCount(f, "logs -f") != 0 {
					t.Errorf("%q on tab %d acted, though it belongs to tab %d", k, tab, owner)
				}
			}
		}
	}

	for _, k := range []string{"r", "p", "P", "U", "x", "f"} {
		// Doctor is focused: Host's keys do nothing there.
		c, f := hostClient(t)
		m := press(press(model(t, c), "2"), k).(Model)
		if m.dlg.kind != noDialog || m.follow != nil || callCount(f, "logs -f") != 0 {
			t.Errorf("%q acted with Doctor focused", k)
		}
	}
}

func TestLogsFollowAppendsLinesAndStopsOnLeavingTheTab(t *testing.T) {
	c, f := hostClient(t)
	fr := &followRunner{FakeRunner: f}
	c.Moshi = fr
	m := hostTab(t, c, hostLogs)

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	m = next.(Model)
	open := cmd().(followOpenMsg)
	next, cmd = m.Update(open)
	m = next.(Model)
	if m.follow == nil || m.follow != open.f {
		t.Fatal("f did not start a follow")
	}
	if !strings.Contains(view(m), "Logs (following)") {
		t.Errorf("Logs tab does not say it is following:\n%s", view(m))
	}

	go fr.pw.Write([]byte("streamed-one\nstreamed-two\n"))
	for range 2 {
		next, cmd = m.Update(cmd())
		m = next.(Model)
	}
	v := view(m)
	for _, want := range []string{"streamed-one", "streamed-two"} {
		if !strings.Contains(v, want) {
			t.Errorf("Logs lacks streamed line %q:\n%s", want, v)
		}
	}
	if fr.ctx.Err() != nil {
		t.Fatal("the stream was cancelled while the tab was still followed")
	}

	m = press(m, "]").(Model)
	if fr.ctx.Err() == nil {
		t.Errorf("leaving Logs did not cancel the stream's context")
	}
	if !fr.closed {
		t.Errorf("leaving Logs did not close the stream")
	}
	if m.follow != nil {
		t.Errorf("leaving Logs left the follow running")
	}

	next, _ = m.Update(followLineMsg{f: open.f, line: "late"})
	if strings.Contains(strings.Join(next.(Model).streamed, "\n"), "late") {
		t.Errorf("a line from the stopped stream was appended")
	}
}

func TestLogsFollowThatFailsToStartIsLogged(t *testing.T) {
	c, f := hostClient(t)
	f.SetStreamErr("logs -f", errTest("no logs"))
	m := press(hostTab(t, c, hostLogs), "f").(Model)

	if m.follow != nil {
		t.Errorf("a follow that failed to start is still marked running")
	}
	if got := logLines(m); !strings.Contains(got, "✗ moshi-hook logs -f") || !strings.Contains(got, "no logs") {
		t.Errorf("failed follow is not logged as ✗ with its error:\n%s", got)
	}
}

func TestQuitCancelsALogFollow(t *testing.T) {
	c, f := hostClient(t)
	fr := &followRunner{FakeRunner: f}
	c.Moshi = fr
	m := hostTab(t, c, hostLogs)
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)

	_, quit := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if fr.ctx.Err() == nil {
		t.Errorf("ctrl+c did not cancel the running stream")
	}
	if quit == nil {
		t.Errorf("ctrl+c returned no command")
	}
}

func TestLeavingHostCancelsALogFollow(t *testing.T) {
	c, f := hostClient(t)
	fr := &followRunner{FakeRunner: f}
	c.Moshi = fr
	m := hostTab(t, c, hostLogs)
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)

	m = press(m, "2").(Model)
	if fr.ctx.Err() == nil {
		t.Errorf("leaving Host did not cancel the stream's context")
	}
	if !fr.closed {
		t.Errorf("leaving Host did not close the stream")
	}
	if m.follow != nil {
		t.Errorf("leaving Host left the follow running")
	}
}

func TestRReadsTheLogTailWhenLogsIsNotFollowed(t *testing.T) {
	c, f := hostClient(t)
	m := hostTab(t, c, hostLogs)
	f.SetRun("logs -n 200", moshi.Result{Stdout: []byte("fresh tail line\n")})

	m = press(m, "R").(Model)
	if n := callCount(f, "logs -n 200"); n != 2 {
		t.Errorf("R ran logs -n 200 %d times in all, want 2", n)
	}
	if v := view(m); !strings.Contains(v, "fresh tail line") {
		t.Errorf("R did not show the re-read tail:\n%s", v)
	}
}

func TestRAfterAFollowShowsOnlyTheFreshTail(t *testing.T) {
	c, f := hostClient(t)
	f.SetStream("logs -f", "streamed-one\n")
	m := press(hostTab(t, c, hostLogs), "f").(Model)
	if !strings.Contains(view(m), "streamed-one") {
		t.Fatalf("follow did not show its streamed line:\n%s", view(m))
	}
	f.SetRun("logs -n 200", moshi.Result{Stdout: []byte("fresh tail line\n")})

	m = press(m, "R").(Model)
	v := view(m)
	if strings.Contains(v, "streamed-one") {
		t.Errorf("R kept the streamed lines beside the re-read tail:\n%s", v)
	}
	if !strings.Contains(v, "fresh tail line") {
		t.Errorf("R did not show the re-read tail:\n%s", v)
	}
}

func TestRLeavesARunningFollowAlone(t *testing.T) {
	c, f := hostClient(t)
	fr := &followRunner{FakeRunner: f}
	c.Moshi = fr
	m := hostTab(t, c, hostLogs)
	next, cmd := m.Update(tea.KeyPressMsg{Code: 'f', Text: "f"})
	m = next.(Model)
	next, _ = m.Update(cmd())
	m = next.(Model)
	follow := m.follow

	m = press(m, "R").(Model)
	if n := callCount(f, "logs -n 200"); n != 1 {
		t.Errorf("R during a follow ran logs -n 200 %d times in all, want 1", n)
	}
	if m.follow != follow {
		t.Errorf("R replaced or stopped the running follow")
	}
	if fr.ctx.Err() != nil || fr.closed {
		t.Errorf("R cancelled or closed the running stream")
	}
}

// followRunner is a runner whose `logs -f` stream the test feeds through a pipe.
// It records the stream's context, and whether the stream was closed.
type followRunner struct {
	*moshitest.FakeRunner
	pw     *io.PipeWriter
	ctx    context.Context
	closed bool
}

func (r *followRunner) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	if strings.Join(args, " ") != "logs -f" {
		return r.FakeRunner.Stream(ctx, args...)
	}
	pr, pw := io.Pipe()
	r.pw, r.ctx = pw, ctx
	return noteClose{ReadCloser: pr, onClose: func() { r.closed = true }}, nil
}

// noteClose is a stream that reports its Close.
type noteClose struct {
	io.ReadCloser
	onClose func()
}

func (n noteClose) Close() error {
	n.onClose()
	return n.ReadCloser.Close()
}

// setManager makes the fake runner say what runs the daemon. "brew" keeps the
// fixtures, where brew runs the service. "none" has brew and `service status`
// report no service. "moshi" has `service status` exit 0. "unreadable" fails
// both reads, so the manager is not known.
func setManager(t *testing.T, f *moshitest.FakeRunner, kind string) {
	t.Helper()
	switch kind {
	case "brew":
	case "none":
		f.SetRunErr("services info moshi-hook --json", errTest(`exec: "brew": executable file not found`))
		out, err := moshitest.LoadFixture("service-status.txt")
		if err != nil {
			t.Fatal(err)
		}
		f.SetRun("service status", moshi.Result{Stdout: out, ExitCode: 1})
	case "moshi":
		f.SetRunErr("services info moshi-hook --json", errTest(`exec: "brew": executable file not found`))
		f.SetRun("service status", moshi.Result{Stdout: []byte("moshi-hook service: running\n")})
	case "unreadable":
		f.SetRunErr("services info moshi-hook --json", errTest("no brew"))
		f.SetRunErr("service status", errTest("moshi-hook missing"))
	default:
		t.Fatalf("setManager: unknown manager %q", kind)
	}
}

func TestServiceTabShowsTheServiceAndTheHintForItsManager(t *testing.T) {
	cases := []struct {
		kind string
		want []string
	}{
		{"brew", []string{"manager: brew services (sh.brew.moshi-hook)", "status: started", "pid: 841", "unit: sh.brew.moshi-hook", "managed by brew services · r restart"}},
		{"none", []string{"manager: none — restart by hand", "Unit moshi-hook.service could not be found.", "i install the service (runs it in the background)"}},
		{"moshi", []string{"manager: moshi-hook service", "moshi-hook service: running", "r restart · u uninstall the service"}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			c, f := hostClient(t)
			setManager(t, f, tc.kind)
			v := view(hostTab(t, c, hostService))
			for _, w := range tc.want {
				if !strings.Contains(v, w) {
					t.Errorf("Service tab lacks %q:\n%s", w, v)
				}
			}
		})
	}
}

func TestServiceTabShowsLoadingNoteWhileServiceIsUnread(t *testing.T) {
	c, f := hostClient(t)
	setManager(t, f, "unreadable")
	v := view(hostTab(t, c, hostService))
	if !strings.Contains(v, "✗ moshi-hook missing") {
		t.Errorf("Service tab does not show the service read's error:\n%s", v)
	}
	if strings.Contains(v, "r restart · u uninstall") || strings.Contains(v, "install the service (runs") {
		t.Errorf("Service tab shows a hint with no manager read:\n%s", v)
	}
}

func TestServiceKeysAnswerOnlyForTheManager(t *testing.T) {
	cases := []struct {
		kind     string
		key      string
		question string // the confirm the key opens; "" when it opens none
	}{
		{"brew", "i", ""},
		{"brew", "u", ""},
		{"none", "i", "Install the moshi-hook background service?"},
		{"none", "u", ""},
		{"moshi", "i", ""},
		{"moshi", "u", "Uninstall the moshi-hook service?"}, // the box wraps the rest
		{"unreadable", "i", ""},
		{"unreadable", "u", ""},
	}
	for _, tc := range cases {
		t.Run(tc.kind+" "+tc.key, func(t *testing.T) {
			c, f := hostClient(t)
			setManager(t, f, tc.kind)
			m := hostTab(t, c, hostService)
			before := len(f.Calls())

			m = press(m, tc.key).(Model)
			if tc.question == "" {
				if m.dlg.kind != noDialog {
					t.Errorf("%q opened a confirm on %s:\n%s", tc.key, tc.kind, view(m))
				}
			} else if !strings.Contains(view(m), tc.question) {
				t.Errorf("%q did not ask %q:\n%s", tc.key, tc.question, view(m))
			}
			for _, call := range f.Calls()[before:] {
				if strings.Contains(strings.Join(call, " "), "service install") || strings.Contains(strings.Join(call, " "), "service uninstall") {
					t.Errorf("%q ran %q without a confirm", tc.key, call)
				}
			}
		})
	}
}

func TestServiceInstallRunsAfterItsConfirmAndRefreshesTheManager(t *testing.T) {
	c, f := hostClient(t)
	setManager(t, f, "none")
	f.SetRun("service install", moshi.Result{Stdout: []byte("installed\n")})
	m := hostTab(t, c, hostService)

	m = pressKeys(m, "i", "n").(Model)
	if n := callCount(f, "service install"); n != 0 {
		t.Fatalf("cancelled install ran service install %d times", n)
	}
	m = press(m, "i").(Model)
	if !strings.Contains(view(m), "Install the moshi-hook background service?") {
		t.Fatalf("i did not ask to install:\n%s", view(m))
	}

	setManager(t, f, "moshi") // what the daemon reads once installed
	m = press(m, "y").(Model)
	if n := callCount(f, "service install"); n != 1 {
		t.Errorf("yes ran service install %d times, want 1", n)
	}
	if got := logLines(m); !strings.Contains(got, "moshi-hook service install") {
		t.Errorf("Log lacks the install command:\n%s", got)
	}
	if v := view(m); !strings.Contains(v, "r restart · u uninstall the service") {
		t.Errorf("Service tab did not refresh to the installed manager:\n%s", v)
	}
}

func TestServiceUninstallRunsAfterItsConfirmAndRefreshesTheManager(t *testing.T) {
	c, f := hostClient(t)
	setManager(t, f, "moshi")
	f.SetRun("service uninstall", moshi.Result{Stdout: []byte("uninstalled\n")})
	m := hostTab(t, c, hostService)

	m = pressKeys(m, "u", "n").(Model)
	if n := callCount(f, "service uninstall"); n != 0 {
		t.Fatalf("cancelled uninstall ran service uninstall %d times", n)
	}
	m = press(m, "u").(Model)
	if !strings.Contains(view(m), "Uninstall the moshi-hook service?") {
		t.Fatalf("u did not ask to uninstall:\n%s", view(m))
	}

	setManager(t, f, "none") // what the daemon reads once uninstalled
	m = press(m, "y").(Model)
	if n := callCount(f, "service uninstall"); n != 1 {
		t.Errorf("yes ran service uninstall %d times, want 1", n)
	}
	if v := view(m); !strings.Contains(v, "i install the service (runs it in the background)") {
		t.Errorf("Service tab did not refresh to no manager:\n%s", v)
	}
}

func TestServiceFooterShowsOnlyTheKeysThatApply(t *testing.T) {
	cases := []struct {
		kind        string
		wantInstall bool
		wantUninst  bool
	}{
		{"brew", false, false},
		{"none", true, false},
		{"moshi", false, true},
		{"unreadable", false, false},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			c, f := hostClient(t)
			setManager(t, f, tc.kind)
			m := pressKeys(start(t, c, 160, 60), "]", "]").(Model)
			footer := lastLine(view(m))
			if !strings.Contains(footer, "r restart") {
				t.Errorf("footer lacks the shared Host keys:\n%s", footer)
			}
			if got := strings.Contains(footer, "i install"); got != tc.wantInstall {
				t.Errorf("footer shows i install = %v, want %v:\n%s", got, tc.wantInstall, footer)
			}
			if got := strings.Contains(footer, "u uninstall"); got != tc.wantUninst {
				t.Errorf("footer shows u uninstall = %v, want %v:\n%s", got, tc.wantUninst, footer)
			}
		})
	}
}

func TestServiceKeysAreNotShownOffTheServiceTab(t *testing.T) {
	c, f := hostClient(t)
	setManager(t, f, "none")
	m := start(t, c, 160, 60)
	if footer := lastLine(view(m)); strings.Contains(footer, "i install") {
		t.Errorf("Status tab footer shows i install:\n%s", footer)
	}
	m = press(m, "]").(Model) // Update
	if footer := lastLine(view(m)); strings.Contains(footer, "i install") {
		t.Errorf("Update tab footer shows i install:\n%s", footer)
	}
	m = press(m, "[").(Model) // Status
	m = press(m, "]").(Model)
	m = press(m, "]").(Model) // Service
	if footer := lastLine(view(m)); !strings.Contains(footer, "i install") {
		t.Errorf("Service tab footer lacks i install:\n%s", footer)
	}
}
