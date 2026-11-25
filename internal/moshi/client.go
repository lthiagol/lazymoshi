package moshi

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

// defaultReadTimeout bounds each read when Client.Timeout is zero.
const defaultReadTimeout = 15 * time.Second

// Client makes typed reads and writes of moshi-hook. It keeps no cache: each
// call runs its command.
type Client struct {
	Moshi        Runner        // runs moshi-hook
	Brew         Runner        // runs brew, for DaemonManager and the daemon restart
	Timeout      time.Duration // per read; zero means 15s
	WriteTimeout time.Duration // per write; zero means 5m
}

// NewClient returns a Client that runs moshi-hook at bin and brew from PATH.
func NewClient(bin string) *Client {
	return &Client{Moshi: ExecRunner{Bin: bin}, Brew: ExecRunner{Bin: "brew"}}
}

// Status runs `status --json`.
func (c *Client) Status() (Status, error) {
	out, err := c.read(c.Moshi, "status", "--json")
	if err != nil {
		return Status{}, err
	}
	return parseStatus(out)
}

// Doctor runs `doctor --json`.
func (c *Client) Doctor() (Doctor, error) {
	out, err := c.read(c.Moshi, "doctor", "--json")
	if err != nil {
		return Doctor{}, err
	}
	return parseDoctor(out)
}

// Probe runs `probe --json`.
func (c *Client) Probe() (Probe, error) {
	out, err := c.read(c.Moshi, "probe", "--json")
	if err != nil {
		return Probe{}, err
	}
	return parseProbe(out)
}

// Settings runs `set` with no arguments, which lists the settings.
func (c *Client) Settings() (Settings, error) {
	out, err := c.read(c.Moshi, "set")
	if err != nil {
		return Settings{}, err
	}
	return parseSettings(out)
}

// Usage runs `usage`.
func (c *Client) Usage() ([]UsageSnapshot, error) {
	out, err := c.read(c.Moshi, "usage")
	if err != nil {
		return nil, err
	}
	return parseUsage(out)
}

// CwdList runs `cwd-list --json --limit n`.
func (c *Client) CwdList(limit int) ([]CwdEntry, error) {
	out, err := c.read(c.Moshi, "cwd-list", "--json", "--limit", strconv.Itoa(limit))
	if err != nil {
		return nil, err
	}
	return parseCwdList(out)
}

// E2EE runs `e2ee status`.
func (c *Client) E2EE() (E2EE, error) {
	out, err := c.read(c.Moshi, "e2ee", "status")
	if err != nil {
		return E2EE{}, err
	}
	return parseE2EE(out)
}

// HostKeys runs `host list`.
func (c *Client) HostKeys() ([]HostKey, error) {
	out, err := c.read(c.Moshi, "host", "list")
	if err != nil {
		return nil, err
	}
	return parseHostKeys(out)
}

// Version runs `version` and returns the bare version number.
func (c *Client) Version() (string, error) {
	out, err := c.read(c.Moshi, "version")
	if err != nil {
		return "", err
	}
	return parseVersion(out)
}

// Logs runs `logs -n n`. The path header line is dropped.
func (c *Client) Logs(n int) ([]string, error) {
	out, err := c.read(c.Moshi, "logs", "-n", strconv.Itoa(n))
	if err != nil {
		return nil, err
	}
	return parseLogs(out)
}

// LogsFollow starts `logs -f` and returns its output, one line at a time. The
// stream ends when ctx is cancelled or the reader is closed.
func (c *Client) LogsFollow(ctx context.Context) (io.ReadCloser, error) {
	return c.Moshi.Stream(ctx, "logs", "-f")
}

// DaemonManager reports what runs the daemon. It is brew when brew reports
// the moshi-hook service registered and loaded, else moshi when
// `moshi-hook service status` exits 0, else none. A brew failure (brew not
// installed, no such service) falls through to the moshi check.
func (c *Client) DaemonManager() (DaemonManager, error) {
	if out, err := c.read(c.Brew, "services", "info", "moshi-hook", "--json"); err == nil {
		if svc, err := parseBrewServices(out); err == nil && svc.registered && svc.loaded {
			return DaemonBrew, nil
		}
	}
	res, err := c.run(c.Moshi, "service", "status")
	if err != nil {
		return DaemonNone, err
	}
	if res.ExitCode == 0 {
		return DaemonMoshiService, nil
	}
	return DaemonNone, nil
}

// ServiceInfo reads the daemon's service. When brew reports the service
// registered and loaded, Lines are its details from brew. Otherwise Lines are
// the trimmed output of `moshi-hook service status`, whatever its exit code.
func (c *Client) ServiceInfo() (ServiceInfo, error) {
	if out, err := c.read(c.Brew, "services", "info", "moshi-hook", "--json"); err == nil {
		if svc, err := parseBrewServices(out); err == nil && svc.registered && svc.loaded {
			return ServiceInfo{Lines: svc.lines()}, nil
		}
	}
	res, err := c.run(c.Moshi, "service", "status")
	if err != nil {
		return ServiceInfo{}, err
	}
	return ServiceInfo{Lines: nonBlankLines(append(append([]byte(nil), res.Stdout...), res.Stderr...))}, nil
}

// run runs args on r under the read timeout.
func (c *Client) run(r Runner, args ...string) (Result, error) {
	timeout := c.Timeout
	if timeout == 0 {
		timeout = defaultReadTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return r.Run(ctx, args...)
}

// read runs args on r and returns its stdout. A non-zero exit is an error
// that carries the trimmed stderr.
func (c *Client) read(r Runner, args ...string) ([]byte, error) {
	res, err := c.run(r, args...)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		cmd := strings.Join(args, " ")
		if msg := strings.TrimSpace(string(res.Stderr)); msg != "" {
			return nil, fmt.Errorf("%s: exit status %d: %s", cmd, res.ExitCode, msg)
		}
		return nil, fmt.Errorf("%s: exit status %d", cmd, res.ExitCode)
	}
	return res.Stdout, nil
}
