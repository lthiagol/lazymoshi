package moshi

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// defaultWriteTimeout bounds each write when Client.WriteTimeout is zero.
const defaultWriteTimeout = 5 * time.Minute

// ErrNoDaemonManager is returned by RestartDaemon when neither brew nor
// `moshi-hook service` runs the daemon.
var ErrNoDaemonManager = errors.New("no daemon manager: brew and moshi-hook service do not run the daemon")

// nameRE matches a hook target or a setting key.
var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// WriteResult is what a write command did. Args is the full command line,
// binary included, for the log pane. Output is stdout then stderr.
type WriteResult struct {
	Args     []string
	Output   []byte
	ExitCode int
}

// Install runs `install --target a,b`, with --local for project scope. No
// targets means no --target flag.
func (c *Client) Install(targets []string, local bool) (WriteResult, error) {
	return c.hookWrite("install", targets, local)
}

// Uninstall runs `uninstall --target a,b`, with --local for project scope.
func (c *Client) Uninstall(targets []string, local bool) (WriteResult, error) {
	return c.hookWrite("uninstall", targets, local)
}

// ServiceInstall runs `service install`, which installs the moshi-hook
// service and starts it.
func (c *Client) ServiceInstall() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "service", "install")
}

// ServiceUninstall runs `service uninstall`, which disables the moshi-hook
// service and removes it. The daemon stops.
func (c *Client) ServiceUninstall() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "service", "uninstall")
}

// Set runs `set key value`.
func (c *Client) Set(key, value string) (WriteResult, error) {
	if !nameRE.MatchString(key) {
		return WriteResult{}, fmt.Errorf("invalid setting key %q: must match %s", key, nameRE)
	}
	if err := notFlag("setting value", value); err != nil {
		return WriteResult{}, err
	}
	return c.write(c.Moshi, "moshi-hook", "set", key, value)
}

// Update runs `update`, or `update --version vX` when version is not empty.
func (c *Client) Update(version string) (WriteResult, error) {
	if version == "" {
		return c.write(c.Moshi, "moshi-hook", "update")
	}
	if !strings.HasPrefix(version, "v") {
		version = "v" + version
	}
	return c.write(c.Moshi, "moshi-hook", "update", "--version", version)
}

// RestartDaemon restarts the daemon with the manager that runs it: `brew
// services restart moshi-hook` or `moshi-hook service restart`.
func (c *Client) RestartDaemon(mgr DaemonManager) (WriteResult, error) {
	switch mgr {
	case DaemonBrew:
		return c.write(c.Brew, "brew", "services", "restart", "moshi-hook")
	case DaemonMoshiService:
		return c.write(c.Moshi, "moshi-hook", "service", "restart")
	default:
		return WriteResult{}, ErrNoDaemonManager
	}
}

// DoctorFixAll runs `doctor -y`, which applies every fix the doctor offers.
func (c *Client) DoctorFixAll() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "doctor", "-y")
}

// E2EEEnable runs `e2ee enable`.
func (c *Client) E2EEEnable() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "e2ee", "enable")
}

// E2EEDisable runs `e2ee disable`.
func (c *Client) E2EEDisable() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "e2ee", "disable")
}

// E2EERotate runs `e2ee rotate`.
func (c *Client) E2EERotate() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "e2ee", "rotate")
}

// HostRevoke runs `host revoke id`.
func (c *Client) HostRevoke(id string) (WriteResult, error) {
	if id == "" {
		return WriteResult{}, errors.New("host revoke: id is empty")
	}
	if err := notFlag("host id", id); err != nil {
		return WriteResult{}, err
	}
	return c.write(c.Moshi, "moshi-hook", "host", "revoke", id)
}

// Pair runs `pair --token t`.
func (c *Client) Pair(token string) (WriteResult, error) {
	if token == "" {
		return WriteResult{}, errors.New("pair: token is empty")
	}
	if err := notFlag("pair token", token); err != nil {
		return WriteResult{}, err
	}
	return c.write(c.Moshi, "moshi-hook", "pair", "--token", token)
}

// Unpair runs `unpair`.
func (c *Client) Unpair() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "unpair")
}

// UsageSync runs `usage --sync`.
func (c *Client) UsageSync() (WriteResult, error) {
	return c.write(c.Moshi, "moshi-hook", "usage", "--sync")
}

// hookWrite runs `sub` with the --target flag for targets and --local when
// local is set. The targets are checked before anything runs.
func (c *Client) hookWrite(sub string, targets []string, local bool) (WriteResult, error) {
	args := []string{sub}
	if len(targets) > 0 {
		for _, t := range targets {
			if !nameRE.MatchString(t) {
				return WriteResult{}, fmt.Errorf("invalid target %q: must match %s", t, nameRE)
			}
		}
		args = append(args, "--target", strings.Join(targets, ","))
	}
	if local {
		args = append(args, "--local")
	}
	return c.write(c.Moshi, "moshi-hook", args...)
}

// notFlag rejects text that the command would read as a flag.
func notFlag(kind, s string) error {
	if strings.HasPrefix(s, "-") {
		return fmt.Errorf("%s %q must not start with -", kind, s)
	}
	return nil
}

// write runs args on r under the write timeout. def is the binary name for
// a runner that is not an ExecRunner, such as a test double. A non-zero exit
// is an error whose message is the last non-empty output line.
func (c *Client) write(r Runner, def string, args ...string) (WriteResult, error) {
	res := WriteResult{Args: append([]string{binOf(r, def)}, args...)}

	timeout := c.WriteTimeout
	if timeout == 0 {
		timeout = defaultWriteTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	out, err := r.Run(ctx, args...)
	if err != nil {
		return res, err
	}
	res.Output = append(append([]byte(nil), out.Stdout...), out.Stderr...)
	res.ExitCode = out.ExitCode
	if out.ExitCode == 0 {
		return res, nil
	}
	lines := nonBlankLines(res.Output)
	if len(lines) == 0 {
		return res, fmt.Errorf("exit status %d", out.ExitCode)
	}
	return res, errors.New(lines[len(lines)-1])
}

// binOf is the binary r runs: the Bin of an ExecRunner, else def.
func binOf(r Runner, def string) string {
	if e, ok := r.(ExecRunner); ok && e.Bin != "" {
		return e.Bin
	}
	return def
}
