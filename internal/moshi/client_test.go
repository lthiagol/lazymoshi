package moshi_test

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// newTestClient returns a Client whose moshi-hook and brew runners are fakes.
func newTestClient(t *testing.T) (*moshi.Client, *moshitest.FakeRunner, *moshitest.FakeRunner) {
	t.Helper()
	moshiRun := moshitest.NewFakeRunner()
	brewRun := moshitest.NewFakeRunner()
	return &moshi.Client{Moshi: moshiRun, Brew: brewRun}, moshiRun, brewRun
}

// fixtureOut loads a fixture and registers it as the stdout of args.
func fixtureOut(t *testing.T, f *moshitest.FakeRunner, name, args string) {
	t.Helper()
	b, err := moshitest.LoadFixture(name)
	if err != nil {
		t.Fatal(err)
	}
	f.SetRun(args, moshi.Result{Stdout: b})
}

func TestClientReadsRunTheirCommandAndParseFixtures(t *testing.T) {
	cases := []struct {
		name    string
		fixture string
		args    string
		read    func(*moshi.Client) error
	}{
		{"Status", "status.json", "status --json", func(c *moshi.Client) error {
			s, err := c.Status()
			if err == nil && (s.HostID == "" || len(s.Hooks) != 20) {
				t.Errorf("Status = %+v", s)
			}
			return err
		}},
		{"Doctor", "doctor.json", "doctor --json", func(c *moshi.Client) error {
			d, err := c.Doctor()
			if err == nil && len(d.Fixes) != 4 {
				t.Errorf("Doctor fixes = %d", len(d.Fixes))
			}
			return err
		}},
		{"Probe", "probe.json", "probe --json", func(c *moshi.Client) error {
			_, err := c.Probe()
			return err
		}},
		{"Settings", "set.txt", "set", func(c *moshi.Client) error {
			s, err := c.Settings()
			if err == nil && len(s.Items) != 22 {
				t.Errorf("Settings items = %d", len(s.Items))
			}
			return err
		}},
		{"Usage", "usage.json", "usage", func(c *moshi.Client) error {
			_, err := c.Usage()
			return err
		}},
		{"CwdList", "cwd-list.json", "cwd-list --json --limit 5", func(c *moshi.Client) error {
			_, err := c.CwdList(5)
			return err
		}},
		{"E2EE", "e2ee-status.txt", "e2ee status", func(c *moshi.Client) error {
			_, err := c.E2EE()
			return err
		}},
		{"HostKeys", "host-list.txt", "host list", func(c *moshi.Client) error {
			_, err := c.HostKeys()
			return err
		}},
		{"Version", "version.txt", "version", func(c *moshi.Client) error {
			v, err := c.Version()
			if err == nil && v != "0.4.65" {
				t.Errorf("Version = %q", v)
			}
			return err
		}},
		{"Logs", "logs.txt", "logs -n 50", func(c *moshi.Client) error {
			lines, err := c.Logs(50)
			if err == nil && len(lines) != 20 {
				t.Errorf("Logs lines = %d", len(lines))
			}
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, moshiRun, _ := newTestClient(t)
			fixtureOut(t, moshiRun, tc.fixture, tc.args)

			if err := tc.read(c); err != nil {
				t.Fatal(err)
			}
			want := strings.Fields(tc.args)
			if got := moshiRun.Calls(); !reflect.DeepEqual(got, [][]string{want}) {
				t.Errorf("calls = %q, want [%q]", got, want)
			}
		})
	}
}

func TestClientNonZeroExitIsErrorWithTrimmedStderr(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetRun("status --json", moshi.Result{Stderr: []byte("  daemon not running \n"), ExitCode: 1})

	_, err := c.Status()
	if err == nil {
		t.Fatal("want error for exit 1")
	}
	if want := "status --json: exit status 1: daemon not running"; err.Error() != want {
		t.Errorf("err = %q, want %q", err, want)
	}
}

func TestClientNonZeroExitWithoutStderr(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetRun("version", moshi.Result{ExitCode: 2})

	_, err := c.Version()
	if err == nil || err.Error() != "version: exit status 2" {
		t.Errorf("err = %v, want version: exit status 2", err)
	}
}

func TestClientRunErrorIsReturned(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	want := errors.New("exec failed")
	moshiRun.SetRunErr("probe --json", want)

	if _, err := c.Probe(); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

// blockingRunner returns only when its context ends, like a command that
// hangs.
type blockingRunner struct{}

func (blockingRunner) Run(ctx context.Context, _ ...string) (moshi.Result, error) {
	<-ctx.Done()
	return moshi.Result{}, ctx.Err()
}

func (blockingRunner) Stream(context.Context, ...string) (io.ReadCloser, error) {
	return nil, errors.New("not used")
}

func TestClientReadTimesOut(t *testing.T) {
	c := &moshi.Client{Moshi: blockingRunner{}, Timeout: 10 * time.Millisecond}

	start := time.Now()
	_, err := c.Status()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("read took %v with a 10ms timeout", elapsed)
	}
}

func TestDaemonManagerBrewRegistered(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	fixtureOut(t, brewRun, "brew-services-info.json", "services info moshi-hook --json")

	got, err := c.DaemonManager()
	if err != nil {
		t.Fatal(err)
	}
	if got != moshi.DaemonBrew {
		t.Errorf("DaemonManager = %v, want DaemonBrew", got)
	}
	if calls := moshiRun.Calls(); len(calls) != 0 {
		t.Errorf("moshi-hook was run after brew matched: %q", calls)
	}
}

func TestDaemonManagerBrewMissingServiceOK(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRunErr("services info moshi-hook --json", errors.New(`exec: "brew": executable file not found`))
	moshiRun.SetRun("service status", moshi.Result{Stdout: []byte("running\n")})

	got, err := c.DaemonManager()
	if err != nil {
		t.Fatal(err)
	}
	if got != moshi.DaemonMoshiService {
		t.Errorf("DaemonManager = %v, want DaemonMoshiService", got)
	}
}

func TestDaemonManagerBrewRegisteredNotLoadedFallsThrough(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRun("services info moshi-hook --json", moshi.Result{
		Stdout: []byte(`[{"name":"moshi-hook","registered":true,"loaded":false}]`),
	})
	moshiRun.SetRun("service status", moshi.Result{Stdout: []byte("running\n")})

	got, err := c.DaemonManager()
	if err != nil {
		t.Fatal(err)
	}
	if got != moshi.DaemonMoshiService {
		t.Errorf("DaemonManager = %v, want DaemonMoshiService", got)
	}
}

func TestDaemonManagerNeither(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRunErr("services info moshi-hook --json", errors.New(`exec: "brew": executable file not found`))
	out, err := moshitest.LoadFixture("service-status.txt")
	if err != nil {
		t.Fatal(err)
	}
	moshiRun.SetRun("service status", moshi.Result{Stdout: out, ExitCode: 1})

	got, err := c.DaemonManager()
	if err != nil {
		t.Fatal(err)
	}
	if got != moshi.DaemonNone {
		t.Errorf("DaemonManager = %v, want DaemonNone", got)
	}
}

func TestDaemonManagerMoshiRunErrorIsReturned(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRunErr("services info moshi-hook --json", errors.New("no brew"))
	want := errors.New("moshi-hook missing")
	moshiRun.SetRunErr("service status", want)

	got, err := c.DaemonManager()
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
	if got != moshi.DaemonNone {
		t.Errorf("DaemonManager = %v, want DaemonNone", got)
	}
}

func TestServiceInfoFromBrewWhenRegisteredAndLoaded(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	fixtureOut(t, brewRun, "brew-services-info.json", "services info moshi-hook --json")

	got, err := c.ServiceInfo()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Lines) == 0 || got.Lines[0] != "status: started" {
		t.Errorf("Lines = %q, want the brew details", got.Lines)
	}
	if calls := moshiRun.Calls(); len(calls) != 0 {
		t.Errorf("moshi-hook was run after brew matched: %q", calls)
	}
}

func TestServiceInfoFromServiceStatusWhenBrewDoesNotManage(t *testing.T) {
	cases := map[string]func(brew *moshitest.FakeRunner){
		"brew missing": func(brew *moshitest.FakeRunner) {
			brew.SetRunErr("services info moshi-hook --json", errors.New(`exec: "brew": executable file not found`))
		},
		"registered not loaded": func(brew *moshitest.FakeRunner) {
			brew.SetRun("services info moshi-hook --json", moshi.Result{
				Stdout: []byte(`[{"name":"moshi-hook","registered":true,"loaded":false,"status":"stopped"}]`),
			})
		},
		"brew output unreadable": func(brew *moshitest.FakeRunner) {
			brew.SetRun("services info moshi-hook --json", moshi.Result{Stdout: []byte("not json")})
		},
	}
	for name, setBrew := range cases {
		t.Run(name, func(t *testing.T) {
			c, moshiRun, brewRun := newTestClient(t)
			setBrew(brewRun)
			moshiRun.SetRun("service status", moshi.Result{
				Stdout: []byte("moshi-hook service: running\n\n  pid 4242  \n"),
			})

			got, err := c.ServiceInfo()
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"moshi-hook service: running", "pid 4242"}
			if !reflect.DeepEqual(got.Lines, want) {
				t.Errorf("Lines = %q, want %q", got.Lines, want)
			}
		})
	}
}

func TestServiceInfoKeepsStatusTextWhenExitIsNonZero(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRunErr("services info moshi-hook --json", errors.New("no brew"))
	moshiRun.SetRun("service status", moshi.Result{
		Stdout:   []byte("Unit moshi-hook.service could not be found.\n"),
		Stderr:   []byte("systemctl --user status moshi-hook.service: exit status 4\n"),
		ExitCode: 1,
	})

	got, err := c.ServiceInfo()
	if err != nil {
		t.Fatalf("non-zero exit is an error: %v", err)
	}
	want := []string{
		"Unit moshi-hook.service could not be found.",
		"systemctl --user status moshi-hook.service: exit status 4",
	}
	if !reflect.DeepEqual(got.Lines, want) {
		t.Errorf("Lines = %q, want %q", got.Lines, want)
	}
}

func TestServiceInfoRunErrorIsReturned(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRunErr("services info moshi-hook --json", errors.New("no brew"))
	want := errors.New("moshi-hook missing")
	moshiRun.SetRunErr("service status", want)

	if _, err := c.ServiceInfo(); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

func TestClientLogsFollowStreamsLogsDashF(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetStream("logs -f", "first\nsecond\n")

	rc, err := c.LogsFollow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "first\nsecond\n" {
		t.Errorf("stream = %q", b)
	}
	if got, want := moshiRun.Calls(), [][]string{{"logs", "-f"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}
