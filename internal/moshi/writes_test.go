package moshi_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

func TestWritesRunExactArgs(t *testing.T) {
	cases := []struct {
		name string
		call func(*moshi.Client) (moshi.WriteResult, error)
		want []string // moshi-hook arguments
	}{
		{"Install targets", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Install([]string{"claude", "opencode"}, false)
		}, []string{"install", "--target", "claude,opencode"}},
		{"Install local without targets", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Install(nil, true)
		}, []string{"install", "--local"}},
		{"Install without targets", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Install(nil, false)
		}, []string{"install"}},
		{"Uninstall local", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Uninstall([]string{"cursor"}, true)
		}, []string{"uninstall", "--target", "cursor", "--local"}},
		{"Set", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Set("auto-update", "ask")
		}, []string{"set", "auto-update", "ask"}},
		{"Set value with spaces", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Set("proxy", "http://proxy.local:3128")
		}, []string{"set", "proxy", "http://proxy.local:3128"}},
		{"Update latest", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Update("")
		}, []string{"update"}},
		{"Update version", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Update("0.4.65")
		}, []string{"update", "--version", "v0.4.65"}},
		{"Update version already prefixed", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Update("v0.4.65")
		}, []string{"update", "--version", "v0.4.65"}},
		{"DoctorFixAll", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.DoctorFixAll()
		}, []string{"doctor", "-y"}},
		{"E2EEEnable", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.E2EEEnable()
		}, []string{"e2ee", "enable"}},
		{"E2EEDisable", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.E2EEDisable()
		}, []string{"e2ee", "disable"}},
		{"E2EERotate", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.E2EERotate()
		}, []string{"e2ee", "rotate"}},
		{"HostRevoke", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.HostRevoke("ab12cd")
		}, []string{"host", "revoke", "ab12cd"}},
		{"Pair", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Pair("tok-123")
		}, []string{"pair", "--token", "tok-123"}},
		{"ServiceInstall", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.ServiceInstall()
		}, []string{"service", "install"}},
		{"ServiceUninstall", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.ServiceUninstall()
		}, []string{"service", "uninstall"}},
		{"Unpair", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.Unpair()
		}, []string{"unpair"}},
		{"UsageSync", func(c *moshi.Client) (moshi.WriteResult, error) {
			return c.UsageSync()
		}, []string{"usage", "--sync"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, moshiRun, brewRun := newTestClient(t)
			moshiRun.SetRun(strings.Join(tc.want, " "), moshi.Result{Stdout: []byte("done\n")})

			res, err := tc.call(c)
			if err != nil {
				t.Fatal(err)
			}
			if got := moshiRun.Calls(); !reflect.DeepEqual(got, [][]string{tc.want}) {
				t.Errorf("calls = %q, want [%q]", got, tc.want)
			}
			if calls := brewRun.Calls(); len(calls) != 0 {
				t.Errorf("brew was run: %q", calls)
			}
			if want := append([]string{"moshi-hook"}, tc.want...); !reflect.DeepEqual(res.Args, want) {
				t.Errorf("WriteResult.Args = %q, want %q", res.Args, want)
			}
			if string(res.Output) != "done\n" || res.ExitCode != 0 {
				t.Errorf("WriteResult = %+v", res)
			}
		})
	}
}

func TestRestartDaemonByManager(t *testing.T) {
	t.Run("brew", func(t *testing.T) {
		c, moshiRun, brewRun := newTestClient(t)
		brewRun.SetRun("services restart moshi-hook", moshi.Result{})

		res, err := c.RestartDaemon(moshi.DaemonBrew)
		if err != nil {
			t.Fatal(err)
		}
		if got := brewRun.Calls(); !reflect.DeepEqual(got, [][]string{{"services", "restart", "moshi-hook"}}) {
			t.Errorf("brew calls = %q", got)
		}
		if calls := moshiRun.Calls(); len(calls) != 0 {
			t.Errorf("moshi-hook was run: %q", calls)
		}
		if want := []string{"brew", "services", "restart", "moshi-hook"}; !reflect.DeepEqual(res.Args, want) {
			t.Errorf("WriteResult.Args = %q, want %q", res.Args, want)
		}
	})
	t.Run("moshi service", func(t *testing.T) {
		c, moshiRun, brewRun := newTestClient(t)
		moshiRun.SetRun("service restart", moshi.Result{})

		if _, err := c.RestartDaemon(moshi.DaemonMoshiService); err != nil {
			t.Fatal(err)
		}
		if got := moshiRun.Calls(); !reflect.DeepEqual(got, [][]string{{"service", "restart"}}) {
			t.Errorf("moshi calls = %q", got)
		}
		if calls := brewRun.Calls(); len(calls) != 0 {
			t.Errorf("brew was run: %q", calls)
		}
	})
	t.Run("none", func(t *testing.T) {
		c, moshiRun, brewRun := newTestClient(t)

		_, err := c.RestartDaemon(moshi.DaemonNone)
		if !errors.Is(err, moshi.ErrNoDaemonManager) {
			t.Errorf("err = %v, want ErrNoDaemonManager", err)
		}
		if len(moshiRun.Calls())+len(brewRun.Calls()) != 0 {
			t.Error("a runner was called with no daemon manager")
		}
	})
}

func TestWritesRejectInvalidInputBeforeRunning(t *testing.T) {
	cases := []struct {
		name string
		call func(*moshi.Client) error
	}{
		{"Install target with flag", func(c *moshi.Client) error {
			_, err := c.Install([]string{"claude", "--local"}, false)
			return err
		}},
		{"Install target uppercase", func(c *moshi.Client) error {
			_, err := c.Install([]string{"Claude"}, false)
			return err
		}},
		{"Install empty target", func(c *moshi.Client) error {
			_, err := c.Install([]string{""}, false)
			return err
		}},
		{"Install target with space", func(c *moshi.Client) error {
			_, err := c.Install([]string{"claude code"}, false)
			return err
		}},
		{"Uninstall target with comma", func(c *moshi.Client) error {
			_, err := c.Uninstall([]string{"claude,opencode"}, false)
			return err
		}},
		{"Set key with flag", func(c *moshi.Client) error {
			_, err := c.Set("--all", "on")
			return err
		}},
		{"Set key with space", func(c *moshi.Client) error {
			_, err := c.Set("auto update", "on")
			return err
		}},
		{"Set empty key", func(c *moshi.Client) error {
			_, err := c.Set("", "on")
			return err
		}},
		{"Set value with leading dash", func(c *moshi.Client) error {
			_, err := c.Set("proxy", "--help")
			return err
		}},
		{"HostRevoke empty id", func(c *moshi.Client) error {
			_, err := c.HostRevoke("")
			return err
		}},
		{"HostRevoke id with leading dash", func(c *moshi.Client) error {
			_, err := c.HostRevoke("--all")
			return err
		}},
		{"Pair empty token", func(c *moshi.Client) error {
			_, err := c.Pair("")
			return err
		}},
		{"Pair token with leading dash", func(c *moshi.Client) error {
			_, err := c.Pair("-x")
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, moshiRun, brewRun := newTestClient(t)
			if err := tc.call(c); err == nil {
				t.Fatal("want error")
			}
			if calls := moshiRun.Calls(); len(calls) != 0 {
				t.Errorf("moshi-hook was run: %q", calls)
			}
			if calls := brewRun.Calls(); len(calls) != 0 {
				t.Errorf("brew was run: %q", calls)
			}
		})
	}
}

func TestWriteNonZeroExitIsErrorWithLastOutputLine(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetRun("install --target claude", moshi.Result{
		Stdout:   []byte("installing claude\nerror: config is read-only\n\n"),
		Stderr:   []byte("  \n"),
		ExitCode: 2,
	})

	res, err := c.Install([]string{"claude"}, false)
	if err == nil || err.Error() != "error: config is read-only" {
		t.Fatalf("err = %v, want the last output line", err)
	}
	if res.ExitCode != 2 {
		t.Errorf("ExitCode = %d, want 2", res.ExitCode)
	}
	if want := "installing claude\nerror: config is read-only\n\n  \n"; string(res.Output) != want {
		t.Errorf("Output = %q, want %q", res.Output, want)
	}
	if want := []string{"moshi-hook", "install", "--target", "claude"}; !reflect.DeepEqual(res.Args, want) {
		t.Errorf("Args = %q, want %q", res.Args, want)
	}
}

func TestWriteNonZeroExitWithStderrOnly(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetRun("e2ee rotate", moshi.Result{Stderr: []byte("daemon busy\n"), ExitCode: 1})

	if _, err := c.E2EERotate(); err == nil || err.Error() != "daemon busy" {
		t.Errorf("err = %v, want daemon busy", err)
	}
}

func TestWriteNonZeroExitWithoutOutput(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	moshiRun.SetRun("unpair", moshi.Result{ExitCode: 3})

	if _, err := c.Unpair(); err == nil || err.Error() != "exit status 3" {
		t.Errorf("err = %v, want exit status 3", err)
	}
}

func TestWriteRunErrorIsReturned(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	want := errors.New("exec failed")
	moshiRun.SetRunErr("usage --sync", want)

	if _, err := c.UsageSync(); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

func TestWriteUsesWriteTimeout(t *testing.T) {
	// The read timeout is not the write timeout: a write is bounded by
	// WriteTimeout even when Timeout is long.
	c := &moshi.Client{Moshi: blockingRunner{}, Timeout: time.Hour, WriteTimeout: 10 * time.Millisecond}

	start := time.Now()
	_, err := c.UsageSync()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want deadline exceeded", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("write took %v with a 10ms timeout", elapsed)
	}
}
