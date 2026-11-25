package moshi

import "time"

// Status is `status --json`.
type Status struct {
	Paired      bool
	DisplayName string
	HostID      string
	Platform    string
	BaseURL     string
	E2EEPolicy  string
	SocketPath  string
	LogPath     string
	SecretStore string
	Hooks       []Hook
}

// Hook is one agent's hook install as `status` reports it. Path is empty
// when the hook has never been installed.
type Hook struct {
	Target  string
	Status  string
	Path    string
	Missing []string
	Command string
}

// Installed reports whether the hook is present in any form.
func (h Hook) Installed() bool { return h.Status != "not_found" }

// Healthy reports whether the hook is installed and up to date.
func (h Hook) Healthy() bool { return h.Status != "stale" && h.Status != "not_found" }

// Doctor is `doctor --json`.
type Doctor struct {
	Version  string
	Hostname string
	Features []Feature
	Checks   []Check
	Fixes    []Fix
}

// Feature is one user-facing capability and its health.
type Feature struct {
	ID             string
	Name           string
	About          string
	Status         string
	Detail         string
	Fixes          []int
	NotReadyAgents []string
}

// Check is one row of the doctor's checklist.
type Check struct {
	Group   string
	Subject string
	Status  string
	Detail  string
	Fix     int // fix ID; 0 when the check has none
}

// Fix is a remedy the doctor can apply. Its text is a moshi-hook command or
// a hint.
type Fix struct {
	ID   int
	Text string
}

// Probe is `probe --json`.
type Probe struct {
	Installed bool
	Running   bool
	Gateway   bool
	Version   string
}

// SettingKind says how a setting is edited.
type SettingKind string

const (
	SettingBool SettingKind = "bool" // value is on or off
	SettingEnum SettingKind = "enum" // value is one of Options
	SettingText SettingKind = "text" // free text
)

// Setting is one row of `set`. FreeText is set for an enum that also takes
// any typed value, such as proxy's URL.
type Setting struct {
	Key         string
	Value       string
	Description string
	Kind        SettingKind
	Options     []string // set for SettingEnum only
	FreeText    bool
}

// Settings is the output of `set` with no arguments.
type Settings struct {
	Items      []Setting
	ConfigPath string
}

// UsageSnapshot is one account's rate-limit state from `usage`.
type UsageSnapshot struct {
	AccountID    string
	AccountLabel string
	Agent        string
	HostName     string
	CapturedAt   time.Time
	Windows      []UsageWindow
}

// UsageWindow is one rate-limit window of an account.
type UsageWindow struct {
	Label          string
	UsedPercentage float64
	ResetsAt       time.Time
}

// CwdEntry is a directory agents have run in, from `cwd-list --json`.
type CwdEntry struct {
	Cwd      string
	Sources  []string
	LastUsed time.Time
}

// E2EE is `e2ee status`. Policy is the word after "e2ee:" and On is true
// when it is "on". Lines holds any other non-blank lines.
type E2EE struct {
	On     bool
	Policy string
	Lines  []string
}

// HostKey is one line of `host list`. ID is its first field and Raw is the
// whole line, kept because the output format is not known beyond the
// empty case.
type HostKey struct {
	ID  string
	Raw string
}

// ServiceInfo is the daemon's service as its manager reports it. Lines are
// "label: value" lines when brew runs the service, else the text `service
// status` printed.
type ServiceInfo struct {
	Lines []string
}

// DaemonManager is what runs the moshi-hook daemon.
type DaemonManager int

const (
	DaemonNone DaemonManager = iota
	DaemonBrew
	DaemonMoshiService
)
