package moshi

import (
	"errors"
	"fmt"
	"strings"
)

// ErrManualFix is returned by RunFix for a fix that is only a hint.
var ErrManualFix = errors.New("manual fix: apply it yourself")

// FixKind says how a doctor fix is applied.
type FixKind int

const (
	FixCommand FixKind = iota // run Args through moshi-hook
	FixRestart                // restart the daemon
	FixManual                 // a hint; lazymoshi cannot run it
)

// FixAction is a doctor fix resolved to what lazymoshi can do with it.
type FixAction struct {
	Kind FixKind
	Args []string // FixCommand: the moshi-hook arguments
	Text string   // the fix text as the doctor printed it
}

// fixPrefix starts the text of a fix that is a moshi-hook command.
const fixPrefix = "moshi-hook "

// ResolveFix maps a doctor fix to an action: a moshi-hook command, a daemon
// restart, or a manual hint.
func ResolveFix(f Fix) FixAction {
	if rest, ok := strings.CutPrefix(f.Text, fixPrefix); ok {
		return FixAction{Kind: FixCommand, Args: strings.Fields(rest), Text: f.Text}
	}
	lower := strings.ToLower(f.Text)
	if strings.Contains(lower, "restart") && strings.Contains(lower, "daemon") {
		return FixAction{Kind: FixRestart, Text: f.Text}
	}
	return FixAction{Kind: FixManual, Text: f.Text}
}

// fixSubcommands are the moshi-hook subcommands RunFix will run for a
// FixCommand. Anything else is refused.
var fixSubcommands = map[string]bool{
	"install":   true,
	"uninstall": true,
	"service":   true,
	"set":       true,
	"update":    true,
	"e2ee":      true,
	"pair":      true,
}

// RunFix applies a fix. A FixCommand runs through the moshi runner when its
// subcommand is on the allow list. A FixRestart restarts the daemon that mgr
// reports. A FixManual is ErrManualFix.
func (c *Client) RunFix(a FixAction, mgr DaemonManager) (WriteResult, error) {
	switch a.Kind {
	case FixCommand:
		if len(a.Args) == 0 || !fixSubcommands[a.Args[0]] {
			return WriteResult{}, fmt.Errorf("fix %q: refusing to run a moshi-hook command that is not on the allow list", a.Text)
		}
		return c.write(c.Moshi, "moshi-hook", a.Args...)
	case FixRestart:
		return c.RestartDaemon(mgr)
	case FixManual:
		return WriteResult{}, ErrManualFix
	default:
		return WriteResult{}, fmt.Errorf("fix %q: unknown fix kind %d", a.Text, a.Kind)
	}
}
