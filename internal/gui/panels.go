package gui

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// panelID numbers the six panels in the order of their number keys.
type panelID int

const (
	panelHost panelID = iota
	panelDoctor
	panelAgents
	panelSettings
	panelUsage
	panelSessions
	numPanels
)

// panelNames are the panels' titles, by panelID.
var panelNames = [numPanels]string{"Host", "Doctor", "Agents", "Settings", "Usage", "Sessions"}

// panelTabs are each panel's detail tabs. A panel with no tabs shows no tab row.
var panelTabs = [numPanels][]string{
	panelHost:   {"Status", "Update", "Service", "E2EE", "SSH keys", "Logs"},
	panelDoctor: {"Checks", "Features", "Checklist"},
	panelAgents: {"Overview", "Config file", "Sessions"},
}

const (
	// hostLabelW is the label column width of the Host rows.
	hostLabelW = 12
	// agentLabelW is the target column width of the Agents rows.
	agentLabelW = 12
)

// runsDaemon finds the version a daemon runs in the doctor's gateway detail,
// e.g. "127.0.0.1:24543 runs daemon 0.4.64, but 0.4.65 is installed".
var runsDaemon = regexp.MustCompile(`runs daemon ([^,\s]+)`)

// panelContent is what one panel shows.
type panelContent struct {
	count    string // the right-hand label of the panel's title
	items    []item
	note     string // shown in place of the rows when there are none
	footnote string // shown after the rows and never selected
}

// item is one selectable row. text is the row as the list draws it, name is
// its title in the detail pane, and fields are its detail lines.
type item struct {
	text   string
	name   string
	fields []field
}

// field is one label: value line of a row's detail.
type field struct {
	label string
	value string
}

// placeholder is the line a panel with no rows shows: why it has none, else
// "none".
func (c panelContent) placeholder() string {
	if c.note != "" {
		return c.note
	}
	return style.Muted.Render("none")
}

// content is what panel p shows: its rows, narrowed by the panel's filter.
func (m Model) content(p panelID) panelContent {
	return m.applyFilter(p, m.listContent(p))
}

// listContent is what panel p lists, read from the model's landed data, before
// any filter.
func (m Model) listContent(p panelID) panelContent {
	switch p {
	case panelHost:
		return m.hostContent()
	case panelDoctor:
		return m.doctorContent()
	case panelAgents:
		return m.agentsContent()
	case panelSettings:
		return m.settingsContent()
	case panelUsage:
		return m.usageContent()
	default:
		return m.sessionsContent()
	}
}

// hostContent is the Host panel: the daemon, the installed version, the
// pairing, E2EE and auto-update.
func (m Model) hostContent() panelContent {
	return panelContent{items: []item{
		m.daemonItem(),
		m.installedItem(),
		m.pairingItem(),
		m.e2eeItem(),
		m.autoUpdateItem(),
	}}
}

// hostRow is a Host row: its label in the subtle text, then its value.
func hostRow(label, value string) string {
	return style.Subtle.Render(padRight(label, hostLabelW)) + value
}

// daemonItem is the daemon row: running or stopped from the probe, with the
// version the daemon runs when the gateway check warns.
func (m Model) daemonItem() item {
	if !m.probe.good() {
		note := loadNote(m.probe)
		return item{name: "daemon", text: hostRow("daemon", note), fields: []field{{"state", note}}}
	}
	state, icon := "stopped", style.Muted.Render("○")
	if m.probe.val.Running {
		state, icon = "running", style.Good.Render("●")
	}
	value := icon + " " + state
	it := item{name: "daemon", fields: []field{{"state", state}}}
	if gw, ok := m.gatewayCheck(); ok {
		it.fields = append(it.fields, field{"gateway", gw.Detail})
	}
	if runs, warn := m.daemonDrift(); warn {
		value += "  " + style.Warn.Render("⚠ "+driftText(runs))
	}
	it.text = hostRow("daemon", value)
	return it
}

// installedItem is the installed moshi-hook version.
func (m Model) installedItem() item {
	value := valueOf(m.version, func(v string) string { return v })
	return item{name: "installed", text: hostRow("installed", value), fields: []field{{"version", value}}}
}

// pairingItem is the host's pairing: the display name when paired.
func (m Model) pairingItem() item {
	if !m.status.good() {
		note := loadNote(m.status)
		return item{name: "pairing", text: hostRow("pairing", note), fields: []field{{"status", note}}}
	}
	s := m.status.val
	value, word := style.Bad.Render("✗ unpaired"), "unpaired"
	if s.Paired {
		value, word = style.Good.Render("✓ "+s.DisplayName), "paired"
	}
	return item{
		name:   "pairing",
		text:   hostRow("pairing", value),
		fields: []field{{"status", word}, {"name", s.DisplayName}},
	}
}

// e2eeItem is the E2EE policy from status.
func (m Model) e2eeItem() item {
	value := valueOf(m.status, func(s moshi.Status) string { return s.E2EEPolicy })
	return item{name: "e2ee", text: hostRow("e2ee", value), fields: []field{{"policy", value}}}
}

// autoUpdateItem is the auto-update setting.
func (m Model) autoUpdateItem() item {
	it := item{name: "auto-update"}
	value := valueOf(m.settings, func(s moshi.Settings) string {
		st, _ := settingNamed(s, "auto-update")
		return st.Value
	})
	it.text = hostRow("auto-update", value)
	it.fields = []field{{"value", value}}
	if m.settings.good() {
		if st, ok := settingNamed(m.settings.val, "auto-update"); ok {
			it.fields = append(it.fields, field{"about", st.Description})
		}
	}
	return it
}

// gatewayCheck is the doctor's gateway check, if the doctor has landed.
func (m Model) gatewayCheck() (moshi.Check, bool) {
	if !m.doctor.good() {
		return moshi.Check{}, false
	}
	for _, c := range m.doctor.val.Checks {
		if c.Subject == "gateway" {
			return c, true
		}
	}
	return moshi.Check{}, false
}

// daemonDrift reports whether the gateway check warns that the daemon runs an
// older version than the one installed. runs is the version the daemon runs,
// or empty when the check's detail does not name it.
func (m Model) daemonDrift() (runs string, warn bool) {
	c, ok := m.gatewayCheck()
	if !ok || c.Status != "warn" {
		return "", false
	}
	if sub := runsDaemon.FindStringSubmatch(c.Detail); sub != nil {
		return sub[1], true
	}
	return "", true
}

// driftText says what a daemon drift is, e.g. "runs 0.4.64".
func driftText(runs string) string {
	if runs == "" {
		return "out of date"
	}
	return "runs " + runs
}

// settingNamed finds the setting with key in s.
func settingNamed(s moshi.Settings, key string) (moshi.Setting, bool) {
	for _, st := range s.Items {
		if st.Key == key {
			return st, true
		}
	}
	return moshi.Setting{}, false
}

// doctorContent is the Doctor panel: one row per feature, counted by fail and
// warn.
func (m Model) doctorContent() panelContent {
	if !m.doctor.good() {
		return panelContent{note: loadNote(m.doctor)}
	}
	fail, warn := 0, 0
	var items []item
	for _, f := range m.doctor.val.Features {
		switch f.Status {
		case "fail":
			fail++
		case "warn":
			warn++
		}
		items = append(items, item{
			name: f.Name,
			text: statusIcon(f.Status) + " " + style.Plain.Render(f.Name),
			fields: []field{
				{"status", f.Status},
				{"about", f.About},
				{"detail", f.Detail},
			},
		})
	}
	count := style.Bad.Render(fmt.Sprintf("%d✗", fail)) + " " + style.Warn.Render(fmt.Sprintf("%d⚠", warn))
	return panelContent{count: count, items: items}
}

// statusIcon is the coloured icon of a doctor status: ✓ ok, ⚠ warn, ✗ fail.
func statusIcon(status string) string {
	switch status {
	case "ok":
		return style.Good.Render("✓")
	case "warn":
		return style.Warn.Render("⚠")
	case "fail":
		return style.Bad.Render("✗")
	}
	return style.Muted.Render("·")
}

// agentsContent is the Agents panel: the installed hooks, or every target when
// showAll is set. The count is installed of total.
func (m Model) agentsContent() panelContent {
	if !m.status.good() {
		return panelContent{note: loadNote(m.status)}
	}
	hooks := m.status.val.Hooks
	installed, hidden := 0, 0
	var items []item
	for _, h := range hooks {
		if h.Installed() {
			installed++
		} else {
			hidden++
			if !m.showAll {
				continue
			}
		}
		items = append(items, agentItem(h))
	}
	c := panelContent{
		count: fmt.Sprintf("%d of %d", installed, len(hooks)),
		items: items,
	}
	switch {
	case m.showAll:
		c.footnote = "a: hide not installed"
	case hidden > 0:
		c.footnote = fmt.Sprintf("a: show %d not installed", hidden)
	}
	return c
}

// agentItem is one agent's hook: its icon, target and status word.
func agentItem(h moshi.Hook) item {
	icon := style.Muted.Render("·")
	switch {
	case h.Healthy():
		icon = style.Good.Render("✓")
	case h.Installed():
		icon = style.Bad.Render("✗")
	}
	word := h.Status
	if !h.Installed() {
		word = "not installed"
	}
	path := h.Path
	if path == "" {
		path = "—"
	}
	it := item{
		name:   h.Target,
		text:   icon + " " + style.Plain.Render(padRight(h.Target, agentLabelW)) + style.Subtle.Render(word),
		fields: []field{{"status", h.Status}, {"path", path}},
	}
	for _, miss := range h.Missing {
		it.fields = append(it.fields, field{"missing", miss})
	}
	if h.Command != "" {
		it.fields = append(it.fields, field{"command", h.Command})
	}
	return it
}

// settingsContent is the Settings panel: each setting's key and value.
func (m Model) settingsContent() panelContent {
	if !m.settings.good() {
		return panelContent{note: loadNote(m.settings)}
	}
	keyW := 0
	for _, s := range m.settings.val.Items {
		keyW = max(keyW, lipgloss.Width(s.Key))
	}
	var items []item
	for _, s := range m.settings.val.Items {
		items = append(items, item{
			name:   s.Key,
			text:   style.Subtle.Render(padRight(s.Key, keyW)) + style.Plain.Render(s.Value),
			fields: []field{{"value", s.Value}, {"about", s.Description}},
		})
	}
	return panelContent{count: strconv.Itoa(len(items)), items: items}
}

// usageContent is the Usage panel: one row per account, with its highest
// window.
func (m Model) usageContent() panelContent {
	if !m.usage.good() {
		return panelContent{note: loadNote(m.usage)}
	}
	var items []item
	for _, u := range m.usage.val {
		name := u.Agent + " " + u.AccountLabel
		peak := style.Muted.Render("—")
		if len(u.Windows) > 0 {
			top := u.Windows[0].UsedPercentage
			for _, w := range u.Windows[1:] {
				top = max(top, w.UsedPercentage)
			}
			peak = style.Subtle.Render(fmt.Sprintf("%.0f%%", top))
		}
		it := item{
			name:   name,
			text:   style.Plain.Render(name) + "  " + peak,
			fields: []field{{"agent", u.Agent}, {"account", u.AccountLabel}},
		}
		for _, w := range u.Windows {
			it.fields = append(it.fields, field{w.Label, fmt.Sprintf("%.0f%%, resets %s", w.UsedPercentage, timeText(w.ResetsAt))})
		}
		items = append(items, it)
	}
	return panelContent{count: strconv.Itoa(len(items)), items: items}
}

// sessionsContent is the Sessions panel: the directories agents ran in, with
// their sources and how long ago they were last used.
func (m Model) sessionsContent() panelContent {
	if !m.cwd.good() {
		return panelContent{note: loadNote(m.cwd)}
	}
	var items []item
	for _, e := range m.cwd.val {
		dir := homeRelative(e.Cwd)
		sources := strings.Join(e.Sources, ",")
		age := "—"
		if !unset(e.LastUsed) {
			age = ageText(time.Since(e.LastUsed))
		}
		items = append(items, item{
			name:   dir,
			text:   style.Plain.Render(dir) + "  " + style.Subtle.Render(sources) + "  " + style.Muted.Render(age),
			fields: []field{{"sources", sources}, {"last used", timeText(e.LastUsed)}},
		})
	}
	return panelContent{count: strconv.Itoa(len(items)), items: items}
}

// homeRelative shows a path under the home directory as ~, the way a shell
// does.
func homeRelative(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + path[len(home):]
	}
	return path
}

// ageText is a duration in the one unit that reads well at a glance: minutes
// under an hour, hours under a day, then days.
func ageText(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(0, int(d.Minutes())))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// timeText is a time in local time, or a dash when it is unset.
func timeText(t time.Time) string {
	if unset(t) {
		return "—"
	}
	return t.Local().Format("2006-01-02 15:04")
}

// unset reports whether t is missing: the zero time, or unix time zero, which
// is what a cwd-list entry without a lastUsed decodes to.
func unset(t time.Time) bool {
	return t.Unix() <= 0
}
