// Package moshitest holds the test double for moshi.Runner. Tests register
// canned replies by the arguments joined with spaces, e.g. "status --json".
package moshitest

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// FakeRunner is a moshi.Runner that never starts a process. It is safe for
// concurrent use.
type FakeRunner struct {
	mu      sync.Mutex
	runs    map[string]runReply
	streams map[string]streamReply
	calls   [][]string
}

type runReply struct {
	result moshi.Result
	err    error
}

type streamReply struct {
	out string
	err error
}

var _ moshi.Runner = (*FakeRunner)(nil)

// NewFakeRunner returns a FakeRunner with no replies. Any call fails until a
// reply is registered for its arguments.
func NewFakeRunner() *FakeRunner {
	return &FakeRunner{
		runs:    map[string]runReply{},
		streams: map[string]streamReply{},
	}
}

// SetRun registers the result Run returns for the args joined with spaces.
func (f *FakeRunner) SetRun(args string, res moshi.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs[args] = runReply{result: res}
}

// SetRunErr registers an error Run returns for the args joined with spaces.
func (f *FakeRunner) SetRunErr(args string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs[args] = runReply{err: err}
}

// SetStream registers the stdout Stream returns for the args joined with spaces.
func (f *FakeRunner) SetStream(args string, out string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.streams[args] = streamReply{out: out}
}

// SetStreamErr registers an error Stream returns for the args joined with spaces.
func (f *FakeRunner) SetStreamErr(args string, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.streams[args] = streamReply{err: err}
}

// Run returns the reply registered for args. Unknown args are an error that
// names them.
func (f *FakeRunner) Run(_ context.Context, args ...string) (moshi.Result, error) {
	key := strings.Join(args, " ")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, append([]string(nil), args...))

	reply, ok := f.runs[key]
	if !ok {
		return moshi.Result{}, fmt.Errorf("moshitest: no canned Run for %q", key)
	}
	return reply.result, reply.err
}

// Stream returns the stdout registered for args. Unknown args are an error
// that names them.
func (f *FakeRunner) Stream(_ context.Context, args ...string) (io.ReadCloser, error) {
	key := strings.Join(args, " ")
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, append([]string(nil), args...))

	reply, ok := f.streams[key]
	if !ok {
		return nil, fmt.Errorf("moshitest: no canned Stream for %q", key)
	}
	if reply.err != nil {
		return nil, reply.err
	}
	return io.NopCloser(strings.NewReader(reply.out)), nil
}

// Calls returns the args of every Run and Stream call, in order, including
// calls that failed for unknown args.
func (f *FakeRunner) Calls() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]string, len(f.calls))
	for i, c := range f.calls {
		out[i] = append([]string(nil), c...)
	}
	return out
}

// LoadFixture returns the bytes of testdata/fixtures/<name>, where testdata
// is at the repo root. The root is the nearest directory above the working
// directory that holds a go.mod.
func LoadFixture(name string) ([]byte, error) {
	if name == "" || filepath.Base(name) != name {
		return nil, fmt.Errorf("moshitest: fixture name %q must be a bare file name", name)
	}
	root, err := repoRoot()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, "testdata", "fixtures", name))
	if err != nil {
		return nil, fmt.Errorf("moshitest: load fixture: %w", err)
	}
	return data, nil
}

func repoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("moshitest: working directory: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("moshitest: no go.mod above %s", dir)
		}
		dir = parent
	}
}
