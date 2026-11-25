// Package moshi is the domain side of lazymoshi: it runs moshi-hook and
// parses what it prints. It must not import internal/gui.
package moshi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
)

// Result is what a finished command wrote and how it exited.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner runs moshi-hook. Callers inspect Result.ExitCode for failures; an
// error means the command could not run or was cancelled.
type Runner interface {
	// Run waits for the command to finish and returns its output. A non-zero
	// exit is not an error.
	Run(ctx context.Context, args ...string) (Result, error)
	// Stream starts the command and returns its stdout. Reading stops at EOF.
	// Cancelling ctx or calling Close kills the process; Close must be called
	// to reap it.
	Stream(ctx context.Context, args ...string) (io.ReadCloser, error)
}

// ExecRunner runs Bin with the given arguments as a child process.
type ExecRunner struct {
	Bin string
}

var _ Runner = ExecRunner{}

// command is the process for args. It gets an empty stdin, so a command can
// never stop to read from the terminal, and its own process group.
func (r ExecRunner) command(ctx context.Context, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	cmd.Stdin = bytes.NewReader(nil)
	setProcessGroup(cmd)
	return cmd
}

// Run executes the command and collects its stdout and stderr.
func (r ExecRunner) Run(ctx context.Context, args ...string) (Result, error) {
	cmd := r.command(ctx, args)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	res := Result{}
	err := finishErr(cmd.Run())
	res.Stdout = stdout.Bytes()
	res.Stderr = stderr.Bytes()

	if err == nil {
		return res, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return res, fmt.Errorf("%s: %w", commandLine(r.Bin, args), ctxErr)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, fmt.Errorf("%s: %w", commandLine(r.Bin, args), err)
}

// Stream starts the command and returns a reader over its stdout. Stderr is
// discarded.
func (r ExecRunner) Stream(ctx context.Context, args ...string) (io.ReadCloser, error) {
	cmd := r.command(ctx, args)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", commandLine(r.Bin, args), err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("%s: %w", commandLine(r.Bin, args), err)
	}
	return &streamReader{cmd: cmd, out: out}, nil
}

// streamReader is the stdout of a running command. Close kills its process
// group and reaps the process.
type streamReader struct {
	cmd  *exec.Cmd
	out  io.ReadCloser
	once sync.Once
}

func (s *streamReader) Read(p []byte) (int, error) {
	return s.out.Read(p)
}

// Close kills the command if it is still running and waits for it. The exit
// status is not reported: a stream is closed when the caller is done with it.
func (s *streamReader) Close() error {
	s.once.Do(func() {
		killGroup(s.cmd)
		_ = s.cmd.Wait()
	})
	return nil
}

// finishErr is the error of a finished process. exec.ErrWaitDelay means the
// command exited 0 and only a stray child still held its output open past
// WaitDelay, so that is not a failure.
func finishErr(err error) error {
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}

func commandLine(bin string, args []string) string {
	return strings.TrimSpace(bin + " " + strings.Join(args, " "))
}
