package moshitest

import (
	"context"
	"errors"
	"io"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

func TestFakeRunnerReturnsCannedResult(t *testing.T) {
	f := NewFakeRunner()
	f.SetRun("version", moshi.Result{Stdout: []byte("moshi-hook 1.0.0\n")})

	res, err := f.Run(context.Background(), "version")
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Stdout) != "moshi-hook 1.0.0\n" {
		t.Errorf("Stdout = %q", res.Stdout)
	}
}

func TestFakeRunnerReturnsCannedExitCodeWithoutError(t *testing.T) {
	f := NewFakeRunner()
	f.SetRun("host list", moshi.Result{Stderr: []byte("nope\n"), ExitCode: 2})

	res, err := f.Run(context.Background(), "host", "list")
	if err != nil {
		t.Fatalf("a canned non-zero exit is not an error: %v", err)
	}
	if res.ExitCode != 2 || string(res.Stderr) != "nope\n" {
		t.Errorf("got exit %d stderr %q", res.ExitCode, res.Stderr)
	}
}

func TestFakeRunnerReturnsCannedRunError(t *testing.T) {
	f := NewFakeRunner()
	want := errors.New("boom")
	f.SetRunErr("status --json", want)

	if _, err := f.Run(context.Background(), "status", "--json"); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
}

func TestFakeRunnerUnknownArgsIsErrorNamingThem(t *testing.T) {
	f := NewFakeRunner()

	_, err := f.Run(context.Background(), "install", "--target", "claude")
	if err == nil {
		t.Fatal("expected an error for unregistered args")
	}
	if !strings.Contains(err.Error(), "install --target claude") {
		t.Errorf("error %q does not name the args", err)
	}
}

func TestFakeRunnerStreamReturnsCannedOutput(t *testing.T) {
	f := NewFakeRunner()
	f.SetStream("logs -f", "line 1\nline 2\n")

	rc, err := f.Stream(context.Background(), "logs", "-f")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "line 1\nline 2\n" {
		t.Errorf("stream = %q", got)
	}
}

func TestFakeRunnerStreamErrorAndUnknownArgs(t *testing.T) {
	f := NewFakeRunner()
	want := errors.New("stream failed")
	f.SetStreamErr("logs -f", want)

	if _, err := f.Stream(context.Background(), "logs", "-f"); !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}
	if _, err := f.Stream(context.Background(), "logs", "-n", "5"); err == nil {
		t.Error("expected an error for unregistered stream args")
	}
}

func TestFakeRunnerRunDoesNotAnswerStreamReply(t *testing.T) {
	f := NewFakeRunner()
	f.SetStream("logs -f", "x")

	if _, err := f.Run(context.Background(), "logs", "-f"); err == nil {
		t.Error("a stream reply must not answer Run")
	}
}

func TestFakeRunnerRecordsEveryCall(t *testing.T) {
	f := NewFakeRunner()
	f.SetRun("version", moshi.Result{})
	f.SetStream("logs -f", "")

	_, _ = f.Run(context.Background(), "version")
	_, _ = f.Stream(context.Background(), "logs", "-f")
	_, _ = f.Run(context.Background(), "unknown", "thing")

	want := [][]string{{"version"}, {"logs", "-f"}, {"unknown", "thing"}}
	if got := f.Calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("Calls() = %q, want %q", got, want)
	}
}

func TestFakeRunnerCallsAreCopies(t *testing.T) {
	f := NewFakeRunner()
	f.SetRun("version", moshi.Result{})
	_, _ = f.Run(context.Background(), "version")

	f.Calls()[0][0] = "changed"
	if got := f.Calls()[0][0]; got != "version" {
		t.Errorf("recorded call was modified through Calls(): %q", got)
	}
}

func TestFakeRunnerIsSafeForConcurrentUse(t *testing.T) {
	f := NewFakeRunner()
	f.SetRun("version", moshi.Result{Stdout: []byte("v")})

	const n = 50
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.Run(context.Background(), "version"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	if got := len(f.Calls()); got != n {
		t.Errorf("recorded %d calls, want %d", got, n)
	}
}

func TestLoadFixtureReadsFromRepoFixtures(t *testing.T) {
	got, err := LoadFixture("version.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "moshi-hook ") {
		t.Errorf("fixture = %q", got)
	}
}

func TestLoadFixtureRejectsMissingAndPathLikeNames(t *testing.T) {
	for _, name := range []string{"does-not-exist.txt", "", "../go.mod", "sub/version.txt"} {
		if _, err := LoadFixture(name); err == nil {
			t.Errorf("LoadFixture(%q): expected an error", name)
		}
	}
}
