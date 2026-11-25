package moshi_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

func TestResolveFixDoctorFixture(t *testing.T) {
	c, moshiRun, _ := newTestClient(t)
	fixtureOut(t, moshiRun, "doctor.json", "doctor --json")
	d, err := c.Doctor()
	if err != nil {
		t.Fatal(err)
	}

	want := map[int]moshi.FixAction{
		1: {Kind: moshi.FixRestart, Text: "restart the moshi-hook daemon to run the installed version"},
		2: {Kind: moshi.FixCommand, Args: []string{"install", "--target", "claude"}, Text: "moshi-hook install --target claude"},
		3: {Kind: moshi.FixCommand, Args: []string{"install", "--target", "opencode"}, Text: "moshi-hook install --target opencode"},
		4: {Kind: moshi.FixCommand, Args: []string{"install", "--target", "cursor"}, Text: "moshi-hook install --target cursor"},
	}
	if len(d.Fixes) != len(want) {
		t.Fatalf("doctor fixes = %d, want %d", len(d.Fixes), len(want))
	}
	for _, f := range d.Fixes {
		got := moshi.ResolveFix(f)
		if !reflect.DeepEqual(got, want[f.ID]) {
			t.Errorf("fix %d: ResolveFix = %+v, want %+v", f.ID, got, want[f.ID])
		}
	}
}

func TestResolveFixClassifiesHints(t *testing.T) {
	cases := []struct {
		text string
		want moshi.FixKind
	}{
		{"Restart the Daemon to pick up the change", moshi.FixRestart},
		{"open the app and sign in", moshi.FixManual},
		{"restart the terminal", moshi.FixManual},
		{"", moshi.FixManual},
	}
	for _, tc := range cases {
		if got := moshi.ResolveFix(moshi.Fix{Text: tc.text}).Kind; got != tc.want {
			t.Errorf("ResolveFix(%q).Kind = %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestRunFixRunsCommandThroughMoshi(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	moshiRun.SetRun("install --target claude", moshi.Result{})

	a := moshi.ResolveFix(moshi.Fix{ID: 2, Text: "moshi-hook install --target claude"})
	res, err := c.RunFix(a, moshi.DaemonNone)
	if err != nil {
		t.Fatal(err)
	}
	if got := moshiRun.Calls(); !reflect.DeepEqual(got, [][]string{{"install", "--target", "claude"}}) {
		t.Errorf("moshi calls = %q", got)
	}
	if calls := brewRun.Calls(); len(calls) != 0 {
		t.Errorf("brew was run: %q", calls)
	}
	if want := []string{"moshi-hook", "install", "--target", "claude"}; !reflect.DeepEqual(res.Args, want) {
		t.Errorf("WriteResult.Args = %q, want %q", res.Args, want)
	}
}

func TestRunFixRefusesUnlistedSubcommand(t *testing.T) {
	cases := []moshi.FixAction{
		{Kind: moshi.FixCommand, Args: []string{"doctor", "-y"}, Text: "moshi-hook doctor -y"},
		{Kind: moshi.FixCommand, Args: []string{"unpair"}, Text: "moshi-hook unpair"},
		{Kind: moshi.FixCommand, Args: []string{"usage", "--sync"}, Text: "moshi-hook usage --sync"},
		{Kind: moshi.FixCommand, Args: nil, Text: "moshi-hook "},
	}
	for _, a := range cases {
		t.Run(a.Text, func(t *testing.T) {
			c, moshiRun, brewRun := newTestClient(t)

			if _, err := c.RunFix(a, moshi.DaemonBrew); err == nil {
				t.Error("want error for an unlisted command")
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

func TestRunFixRestartUsesDaemonManager(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)
	brewRun.SetRun("services restart moshi-hook", moshi.Result{})

	a := moshi.ResolveFix(moshi.Fix{ID: 1, Text: "restart the moshi-hook daemon to run the installed version"})
	if _, err := c.RunFix(a, moshi.DaemonBrew); err != nil {
		t.Fatal(err)
	}
	if got := brewRun.Calls(); !reflect.DeepEqual(got, [][]string{{"services", "restart", "moshi-hook"}}) {
		t.Errorf("brew calls = %q", got)
	}
	if calls := moshiRun.Calls(); len(calls) != 0 {
		t.Errorf("moshi-hook was run: %q", calls)
	}

	c2, _, _ := newTestClient(t)
	if _, err := c2.RunFix(a, moshi.DaemonNone); !errors.Is(err, moshi.ErrNoDaemonManager) {
		t.Errorf("err = %v, want ErrNoDaemonManager", err)
	}
}

func TestRunFixManualIsErrManualFix(t *testing.T) {
	c, moshiRun, brewRun := newTestClient(t)

	a := moshi.ResolveFix(moshi.Fix{ID: 9, Text: "open the app and sign in"})
	if _, err := c.RunFix(a, moshi.DaemonBrew); !errors.Is(err, moshi.ErrManualFix) {
		t.Errorf("err = %v, want ErrManualFix", err)
	}
	if len(moshiRun.Calls())+len(brewRun.Calls()) != 0 {
		t.Error("a runner was called for a manual fix")
	}
}
