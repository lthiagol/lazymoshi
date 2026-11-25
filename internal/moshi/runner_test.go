package moshi

import (
	"context"
	"io"
	"testing"
	"time"
)

// These tests run harmless shell commands through ExecRunner. They never run
// moshi-hook.

func TestExecRunnerRunCapturesOutputAndExitCode(t *testing.T) {
	r := ExecRunner{Bin: "sh"}

	res, err := r.Run(context.Background(), "-c", "echo out; echo err >&2; exit 3")
	if err != nil {
		t.Fatalf("Run returned error for non-zero exit: %v", err)
	}
	if string(res.Stdout) != "out\n" {
		t.Errorf("Stdout = %q, want %q", res.Stdout, "out\n")
	}
	if string(res.Stderr) != "err\n" {
		t.Errorf("Stderr = %q, want %q", res.Stderr, "err\n")
	}
	if res.ExitCode != 3 {
		t.Errorf("ExitCode = %d, want 3", res.ExitCode)
	}
}

func TestExecRunnerRunSuccessIsExitZero(t *testing.T) {
	res, err := ExecRunner{Bin: "sh"}.Run(context.Background(), "-c", "echo ok")
	if err != nil {
		t.Fatal(err)
	}
	if res.ExitCode != 0 || string(res.Stdout) != "ok\n" {
		t.Errorf("got exit %d stdout %q, want 0 and \"ok\\n\"", res.ExitCode, res.Stdout)
	}
}

func TestExecRunnerRunMissingBinaryIsError(t *testing.T) {
	_, err := ExecRunner{Bin: "/nonexistent/lazymoshi-test-bin"}.Run(context.Background(), "status")
	if err == nil {
		t.Fatal("expected an error for a missing binary")
	}
}

func TestExecRunnerStreamReadsStdout(t *testing.T) {
	rc, err := ExecRunner{Bin: "sh"}.Stream(context.Background(), "-c", "echo a; echo b")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()

	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "a\nb\n" {
		t.Errorf("stream = %q, want %q", got, "a\nb\n")
	}
}

func TestExecRunnerStreamMissingBinaryIsError(t *testing.T) {
	if _, err := (ExecRunner{Bin: "/nonexistent/lazymoshi-test-bin"}).Stream(context.Background(), "logs", "-f"); err == nil {
		t.Fatal("expected an error for a missing binary")
	}
}

func TestExecRunnerStreamCancelKillsProcess(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rc, err := ExecRunner{Bin: "sh"}.Stream(ctx, "-c", "sleep 30")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()

	start := time.Now()
	cancel()
	readDone := make(chan error, 1)
	go func() {
		_, err := io.ReadAll(rc)
		readDone <- err
	}()

	select {
	case <-readDone:
	case <-time.After(5 * time.Second):
		t.Fatal("stream did not end after cancel")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("cancel took %v to end the stream", elapsed)
	}
}

func TestExecRunnerStreamCloseKillsProcess(t *testing.T) {
	rc, err := ExecRunner{Bin: "sh"}.Stream(context.Background(), "-c", "echo start; sleep 30")
	if err != nil {
		t.Fatal(err)
	}

	buf := make([]byte, len("start\n"))
	if _, err := io.ReadFull(rc, buf); err != nil {
		t.Fatal(err)
	}
	if string(buf) != "start\n" {
		t.Fatalf("first read = %q, want %q", buf, "start\n")
	}

	start := time.Now()
	if err := rc.Close(); err != nil {
		t.Errorf("Close: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("Close took %v; the process was not killed", elapsed)
	}
}
