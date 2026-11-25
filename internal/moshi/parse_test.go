package moshi

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// fixture reads testdata/fixtures/<name>. It cannot use moshitest, which
// imports this package.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "fixtures", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestParseStatus(t *testing.T) {
	s, err := parseStatus(fixture(t, "status.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Paired || s.DisplayName != "devbox" || s.Platform != "linux" {
		t.Errorf("identity = paired %v name %q platform %q", s.Paired, s.DisplayName, s.Platform)
	}
	if s.HostID != "host_0123456789abcdef0123456789abcdef" || s.BaseURL != "https://api.getmoshi.app/api/v1" {
		t.Errorf("host %q base %q", s.HostID, s.BaseURL)
	}
	if s.E2EEPolicy != "off" || s.SecretStore != "file" {
		t.Errorf("e2ee %q secret store %q", s.E2EEPolicy, s.SecretStore)
	}
	if s.SocketPath != "/run/user/1000/moshi-hook.sock" || s.LogPath != "/home/devel/.local/state/moshi/hook.log" {
		t.Errorf("socket %q log %q", s.SocketPath, s.LogPath)
	}
	if len(s.Hooks) != 20 {
		t.Fatalf("hooks = %d, want 20", len(s.Hooks))
	}

	claude := s.Hooks[0]
	if claude.Target != "claude" || claude.Status != "stale" || len(claude.Missing) != 9 {
		t.Errorf("claude = %+v", claude)
	}
	if claude.Path != "/home/devel/.claude/settings.json" || claude.Command != "moshi-hook install --target claude" {
		t.Errorf("claude path %q command %q", claude.Path, claude.Command)
	}
	if !claude.Installed() || claude.Healthy() {
		t.Errorf("claude Installed %v Healthy %v, want true and false", claude.Installed(), claude.Healthy())
	}

	codex := s.Hooks[1]
	if codex.Target != "codex" || codex.Installed() || codex.Healthy() || codex.Path != "" {
		t.Errorf("codex = %+v", codex)
	}
}

func TestParseStatusMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"empty":   "",
		"garbage": "not json",
		"wrong":   `{"hooks":"nope"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseStatus([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestHookHealth(t *testing.T) {
	for _, tc := range []struct {
		status    string
		installed bool
		healthy   bool
	}{
		{"ok", true, true},
		{"installed", true, true},
		{"stale", true, false},
		{"not_found", false, false},
	} {
		h := Hook{Status: tc.status}
		if h.Installed() != tc.installed || h.Healthy() != tc.healthy {
			t.Errorf("%s: Installed %v Healthy %v, want %v and %v",
				tc.status, h.Installed(), h.Healthy(), tc.installed, tc.healthy)
		}
	}
}

func TestParseDoctor(t *testing.T) {
	d, err := parseDoctor(fixture(t, "doctor.json"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Version != "0.4.65" || d.Hostname != "devbox" {
		t.Errorf("version %q hostname %q", d.Version, d.Hostname)
	}
	if len(d.Features) != 7 {
		t.Fatalf("features = %d, want 7", len(d.Features))
	}
	inbox := d.Features[0]
	if inbox.ID != "inbox" || inbox.Name != "Agent inbox & alerts" || inbox.Status != "fail" {
		t.Errorf("inbox = %+v", inbox)
	}
	if !reflect.DeepEqual(inbox.Fixes, []int{2, 3, 4}) {
		t.Errorf("inbox fixes = %v", inbox.Fixes)
	}
	if !reflect.DeepEqual(inbox.NotReadyAgents, []string{"claude", "opencode", "cursor"}) {
		t.Errorf("inbox not ready = %v", inbox.NotReadyAgents)
	}

	if len(d.Checks) != 7 {
		t.Fatalf("checks = %d, want 7", len(d.Checks))
	}
	gateway := d.Checks[1]
	if gateway.Subject != "gateway" || gateway.Status != "warn" || gateway.Fix != 1 {
		t.Errorf("gateway check = %+v", gateway)
	}
	if daemon := d.Checks[0]; daemon.Fix != 0 {
		t.Errorf("daemon check has fix %d, want none", daemon.Fix)
	}

	if len(d.Fixes) != 4 {
		t.Fatalf("fixes = %d, want 4", len(d.Fixes))
	}
	if d.Fixes[1] != (Fix{ID: 2, Text: "moshi-hook install --target claude"}) {
		t.Errorf("fix 2 = %+v", d.Fixes[1])
	}
}

func TestParseDoctorMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"empty":   "",
		"garbage": "{",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseDoctor([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseProbe(t *testing.T) {
	p, err := parseProbe(fixture(t, "probe.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := Probe{Installed: true, Running: true, Gateway: true, Version: "0.4.65"}
	if p != want {
		t.Errorf("probe = %+v, want %+v", p, want)
	}
}

func TestParseProbeMalformed(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "garbage": "installed"} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseProbe([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseSettings(t *testing.T) {
	s, err := parseSettings(fixture(t, "set.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Items) != 22 {
		t.Fatalf("items = %d, want 22", len(s.Items))
	}
	if s.ConfigPath != "/home/devel/.config/moshi/config.toml" {
		t.Errorf("ConfigPath = %q", s.ConfigPath)
	}

	byKey := map[string]Setting{}
	for _, it := range s.Items {
		byKey[it.Key] = it
	}
	if got := byKey["allow-other-users"]; got.Value != "off" || got.Kind != SettingBool ||
		got.Description != "let other accounts on this machine connect to the gateway (off: only you, and root where macOS still shows its sockets)" {
		t.Errorf("allow-other-users = %+v", got)
	}
	if got := byKey["auto-update"]; got.Value != "auto" || got.Kind != SettingEnum ||
		!reflect.DeepEqual(got.Options, []string{"auto", "ask", "off"}) {
		t.Errorf("auto-update = %+v", got)
	}
	if got := byKey["proxy"]; got.Value != "env" || got.Kind != SettingEnum || !got.FreeText ||
		!reflect.DeepEqual(got.Options, []string{"env", "system", "off"}) {
		t.Errorf("proxy = %+v", got)
	}
	if got := byKey["auto-update"]; got.FreeText {
		t.Errorf("auto-update FreeText = true, want false")
	}
	if got := byKey["mute-push"]; got.Value != "off" || got.Kind != SettingBool {
		t.Errorf("mute-push = %+v", got)
	}
	if got := byKey["scan-ports"]; got.Value != "all" || got.Kind != SettingText || got.Options != nil {
		t.Errorf("scan-ports = %+v", got)
	}
	if got := byKey["osewa-port"]; got.Value != "7322" || got.Kind != SettingText {
		t.Errorf("osewa-port = %+v", got)
	}
}

func TestParseSettingsProxyURL(t *testing.T) {
	s, err := parseSettings([]byte("proxy                         http://10.0.0.1:3128  a proxy URL\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := s.Items[0]
	if got.Value != "http://10.0.0.1:3128" || got.Kind != SettingEnum || !got.FreeText {
		t.Errorf("proxy = %+v", got)
	}
}

func TestParseSettingsMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"empty":       "",
		"config only": "config: /tmp/config.toml\n",
		"one column":  "garbage\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseSettings([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseUsage(t *testing.T) {
	snaps, err := parseUsage(fixture(t, "usage.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(snaps) != 1 {
		t.Fatalf("snapshots = %d, want 1", len(snaps))
	}
	u := snaps[0]
	if u.AccountID != "claude:0a1b2c3d4e5f" || u.AccountLabel != "Max (u•••@e•••.io)" ||
		u.Agent != "claude-code" || u.HostName != "devbox" {
		t.Errorf("snapshot = %+v", u)
	}
	wantAt, _ := time.Parse(time.RFC3339Nano, "2026-11-25T09:49:18.31100123-03:00")
	if !u.CapturedAt.Equal(wantAt) {
		t.Errorf("CapturedAt = %v, want %v", u.CapturedAt, wantAt)
	}
	if len(u.Windows) != 3 {
		t.Fatalf("windows = %d, want 3", len(u.Windows))
	}
	w5h, w7d := u.Windows[0], u.Windows[1]
	if w5h.Label != "5h" || w5h.UsedPercentage != 0 {
		t.Errorf("5h = %+v", w5h)
	}
	if !w5h.ResetsAt.Equal(time.Date(2026, 11, 25, 17, 40, 0, 0, time.UTC)) {
		t.Errorf("5h resets %v", w5h.ResetsAt)
	}
	if w7d.Label != "7d" || w7d.UsedPercentage != 13 {
		t.Errorf("7d = %+v", w7d)
	}
	if !w7d.ResetsAt.Equal(time.Date(2026, 11, 30, 17, 0, 0, 0, time.UTC)) {
		t.Errorf("7d resets %v", w7d.ResetsAt)
	}
}

func TestParseUsageMalformed(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "garbage": "[{"} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseUsage([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseCwdList(t *testing.T) {
	entries, err := parseCwdList(fixture(t, "cwd-list.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 10 {
		t.Fatalf("entries = %d, want 10", len(entries))
	}
	first := entries[0]
	if first.Cwd != "/home/devel/coding/lazymoshi" || !reflect.DeepEqual(first.Sources, []string{"claude"}) {
		t.Errorf("first = %+v", first)
	}
	if !first.LastUsed.Equal(time.Unix(1795611613, 0)) {
		t.Errorf("LastUsed = %v", first.LastUsed)
	}
	if second := entries[1]; !reflect.DeepEqual(second.Sources, []string{"claude", "cursor"}) {
		t.Errorf("second sources = %v", second.Sources)
	}
}

func TestParseCwdListMalformed(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "garbage": "{}"} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseCwdList([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseE2EE(t *testing.T) {
	e, err := parseE2EE(fixture(t, "e2ee-status.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if e.On || e.Policy != "off" || len(e.Lines) != 0 {
		t.Errorf("e2ee = %+v", e)
	}
}

func TestParseE2EEOnWithExtraLines(t *testing.T) {
	e, err := parseE2EE([]byte("e2ee: on\n\nkey fingerprint: abc\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !e.On || e.Policy != "on" || !reflect.DeepEqual(e.Lines, []string{"key fingerprint: abc"}) {
		t.Errorf("e2ee = %+v", e)
	}
}

func TestParseE2EEMalformed(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "garbage": "enabled\n"} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseE2EE([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseHostKeysNoPairings(t *testing.T) {
	keys, err := parseHostKeys(fixture(t, "host-list.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 0 {
		t.Errorf("keys = %+v, want none", keys)
	}
}

func TestParseHostKeysLines(t *testing.T) {
	keys, err := parseHostKeys([]byte("host_abc  laptop  2026-11-01\n\nhost_def  phone\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []HostKey{
		{ID: "host_abc", Raw: "host_abc  laptop  2026-11-01"},
		{ID: "host_def", Raw: "host_def  phone"},
	}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("keys = %+v, want %+v", keys, want)
	}
}

func TestParseHostKeysEmptyIsNoKeys(t *testing.T) {
	keys, err := parseHostKeys([]byte(""))
	if err != nil || len(keys) != 0 {
		t.Errorf("keys = %+v, err = %v; want none and no error", keys, err)
	}
}

func TestParseVersion(t *testing.T) {
	v, err := parseVersion(fixture(t, "version.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if v != "0.4.65" {
		t.Errorf("version = %q, want 0.4.65", v)
	}
}

func TestParseVersionMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"empty":   "",
		"garbage": "hello world\n",
		"no ver":  "moshi-hook\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseVersion([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}

func TestParseLogs(t *testing.T) {
	lines, err := parseLogs(fixture(t, "logs.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 20 {
		t.Fatalf("lines = %d, want 20", len(lines))
	}
	if !strings.HasPrefix(lines[0], "time=2026-11-24T22:50:05.784-03:00 level=INFO msg=\"usage sync: server pull\"") {
		t.Errorf("first line = %q", lines[0])
	}
	if last := lines[19]; !strings.Contains(last, "09:54:05.335") {
		t.Errorf("last line = %q", last)
	}
}

func TestParseLogsDropsPathHeader(t *testing.T) {
	lines, err := parseLogs([]byte("# /home/devel/.local/state/moshi/hook.log\nfirst\nsecond\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(lines, []string{"first", "second"}) {
		t.Errorf("lines = %q", lines)
	}
}

func TestParseLogsEmptyIsNoLines(t *testing.T) {
	lines, err := parseLogs([]byte(""))
	if err != nil || len(lines) != 0 {
		t.Errorf("lines = %q, err = %v; want none and no error", lines, err)
	}
}

func TestParseBrewServices(t *testing.T) {
	svc, err := parseBrewServices(fixture(t, "brew-services-info.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !svc.registered || !svc.loaded {
		t.Errorf("service = %+v, want registered and loaded", svc)
	}
}

func TestParseBrewServicesLines(t *testing.T) {
	svc, err := parseBrewServices(fixture(t, "brew-services-info.json"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"status: started",
		"pid: 841",
		"unit: sh.brew.moshi-hook",
		"file: /home/devel/.config/systemd/user/sh.brew.moshi-hook.service",
		"log: /home/linuxbrew/.linuxbrew/var/log/moshi-hook.log",
		"command: /home/linuxbrew/.linuxbrew/opt/moshi-hook/bin/moshi-hook serve",
	}
	if got := svc.lines(); !reflect.DeepEqual(got, want) {
		t.Errorf("lines = %q\nwant %q", got, want)
	}
}

func TestParseBrewServicesLinesSkipEmptyAndNull(t *testing.T) {
	svc, err := parseBrewServices([]byte(`[{"registered":true,"loaded":false,"status":"","pid":null,"service_name":"sh.brew.moshi-hook","file":null,"log_path":"/var/log/m.log","command":""}]`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"unit: sh.brew.moshi-hook", "log: /var/log/m.log"}
	if got := svc.lines(); !reflect.DeepEqual(got, want) {
		t.Errorf("lines = %q, want %q", got, want)
	}
}

func TestParseBrewServicesMalformed(t *testing.T) {
	for name, in := range map[string]string{
		"empty":   "",
		"no list": "[]",
		"garbage": "registered",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseBrewServices([]byte(in)); err == nil {
				t.Error("want error")
			}
		})
	}
}
