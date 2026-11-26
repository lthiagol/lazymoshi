package gui

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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
	panelAgents: {"Overview", "Config file", "Sessions", "Settings"},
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
		return item{name: "daemon", text: hostRow("daemon", loadNote(m.probe))}
	}
	state, icon := "stopped", style.Muted.Render("○")
	if m.probe.val.Running {
		state, icon = "running", style.Good.Render("●")
	}
	value := icon + " " + state
	if runs, warn := m.daemonDrift(); warn {
		value += "  " + style.Warn.Render("⚠ "+driftText(runs))
	}
	return item{name: "daemon", text: hostRow("daemon", value)}
}

// installedItem is the installed moshi-hook version.
func (m Model) installedItem() item {
	value := valueOf(m.version, func(v string) string { return v })
	return item{name: "installed", text: hostRow("installed", value)}
}

// pairingItem is the host's pairing: the display name when paired.
func (m Model) pairingItem() item {
	if !m.status.good() {
		return item{name: "pairing", text: hostRow("pairing", loadNote(m.status))}
	}
	s := m.status.val
	value := style.Bad.Render("✗ unpaired")
	if s.Paired {
		value = style.Good.Render("✓ " + s.DisplayName)
	}
	return item{name: "pairing", text: hostRow("pairing", value)}
}

// e2eeItem is the E2EE policy from status.
func (m Model) e2eeItem() item {
	value := valueOf(m.status, func(s moshi.Status) string { return s.E2EEPolicy })
	return item{name: "e2ee", text: hostRow("e2ee", value)}
}

// autoUpdateItem is the auto-update setting.
func (m Model) autoUpdateItem() item {
	return item{name: "auto-update", text: hostRow("auto-update", m.autoUpdate())}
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
	var counts []string
	if fail > 0 {
		counts = append(counts, style.Bad.Render(fmt.Sprintf("%d✗", fail)))
	}
	if warn > 0 {
		counts = append(counts, style.Warn.Render(fmt.Sprintf("%d⚠", warn)))
	}
	if len(counts) == 0 {
		counts = append(counts, style.Good.Render("✓"))
	}
	return panelContent{count: strings.Join(counts, " "), items: items}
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
// showAll is set. The count is installed of total. Once cwd-list has landed the
// rows run newest used first, each with its last session's age; an agent with no
// session goes after them, dimmed. Until then they keep status order, no ages.
func (m Model) agentsContent() panelContent {
	if !m.status.good() {
		return panelContent{note: loadNote(m.status)}
	}
	hooks := m.status.val.Hooks
	installed, hidden := 0, 0
	var listed []moshi.Hook
	for _, h := range hooks {
		if h.Installed() {
			installed++
		} else {
			hidden++
			if !m.showAll {
				continue
			}
		}
		listed = append(listed, h)
	}
	c := panelContent{
		count: fmt.Sprintf("%d of %d", installed, len(hooks)),
	}
	switch {
	case m.showAll:
		c.footnote = "a: hide not installed"
	case hidden > 0:
		c.footnote = fmt.Sprintf("a: show %d not installed", hidden)
	}

	dated := m.cwd.good()
	last := lastUses(m.cwd.val)
	if dated {
		slices.SortStableFunc(listed, func(a, b moshi.Hook) int {
			return newestFirst(last, a.Target, b.Target)
		})
	}
	// The row text is the panel column less its border and the selection mark.
	rowW := leftWidth(m.width) - 4
	now := m.clock()
	for _, h := range listed {
		t, used := last[h.Target]
		it := agentItem(h, dated && !used)
		if dated {
			age := "—"
			if used {
				age = ageText(now.Sub(t))
			}
			it.text = agentRow(it.text, age, rowW)
		}
		c.items = append(c.items, it)
	}
	return c
}

// lastUses is each target's most recent session: the newest LastUsed among the
// cwd-list entries whose sources include it. A target no entry names is absent,
// as is one whose entries have no lastUsed.
func lastUses(entries []moshi.CwdEntry) map[string]time.Time {
	last := make(map[string]time.Time)
	for _, e := range entries {
		if unset(e.LastUsed) {
			continue
		}
		for _, s := range e.Sources {
			if e.LastUsed.After(last[s]) {
				last[s] = e.LastUsed
			}
		}
	}
	return last
}

// newestFirst orders two targets by their last use, newest first. A target with
// a last use goes before one without; two without keep their order.
func newestFirst(last map[string]time.Time, a, b string) int {
	ta, aok := last[a]
	tb, bok := last[b]
	switch {
	case aok && bok:
		return tb.Compare(ta)
	case aok:
		return -1
	case bok:
		return 1
	}
	return 0
}

// agentItem is one agent's hook: its icon, target and status word. A dimmed row
// is an agent with no session, its target and word muted. Its detail is the
// active Agents tab, not fields.
func agentItem(h moshi.Hook, dim bool) item {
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
	name, status := style.Plain, style.Subtle
	if dim {
		name, status = style.Muted, style.Muted
	}
	return item{
		name: h.Target,
		text: icon + " " + name.Render(padRight(h.Target, agentLabelW)) + status.Render(word),
	}
}

// agentGapW is the cells between an Agents row's text and its age.
const agentGapW = 2

// agentRow is an Agents row, rowW cells wide, with its age at the right edge, so
// the ages line up. The text is cut with "…" when it leaves no room for the age.
func agentRow(text, age string, rowW int) string {
	textW := max(0, rowW-lipgloss.Width(age)-agentGapW)
	return padRight(ansi.Truncate(text, textW, "…"), textW) + strings.Repeat(" ", agentGapW) +
		style.Muted.Render(age)
}

// settingGapW is the cells between a Settings row's key and its value, and
// settingValueMinW is the fewest cells its value column keeps.
const (
	settingGapW      = 2
	settingValueMinW = 8
)

// settingsContent is the Settings panel: each setting's key and value. The keys
// share one column as wide as the longest key, or narrower so the value column
// keeps settingValueMinW cells; a key wider than the column is cut with "…".
func (m Model) settingsContent() panelContent {
	if !m.settings.good() {
		return panelContent{note: loadNote(m.settings)}
	}
	// The row text is the panel column less its border and the selection mark.
	rowW := leftWidth(m.width) - 4
	keyW := 0
	for _, s := range m.settings.val.Items {
		keyW = max(keyW, lipgloss.Width(s.Key))
	}
	keyW = min(keyW, max(0, rowW-settingGapW-settingValueMinW))
	var items []item
	for _, s := range m.settings.val.Items {
		key := ansi.Truncate(s.Key, keyW, "…")
		items = append(items, item{
			name: s.Key,
			text: style.Subtle.Render(padRight(key, keyW)) + strings.Repeat(" ", settingGapW) + style.Plain.Render(s.Value),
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
		name := usageName(u)
		peak := style.Muted.Render("—")
		if len(u.Windows) > 0 {
			top := u.Windows[0].UsedPercentage
			for _, w := range u.Windows[1:] {
				top = max(top, w.UsedPercentage)
			}
			peak = style.Subtle.Render(fmt.Sprintf("%.0f%%", top))
		}
		items = append(items, item{
			name: name,
			text: style.Plain.Render(name) + "  " + peak,
		})
	}
	return panelContent{count: strconv.Itoa(len(items)), items: items}
}

// sessionsContent is the Sessions panel: the directories agents ran in, with
// their sources and how long ago they were last used.
func (m Model) sessionsContent() panelContent {
	if !m.cwd.good() {
		return panelContent{note: loadNote(m.cwd)}
	}
	now := m.clock()
	// The row text is the panel column less its border and the selection mark.
	rows := sessionRows(m.cwd.val, leftWidth(m.width)-4, now)
	var items []item
	for i, e := range m.cwd.val {
		items = append(items, item{
			name: homeRelative(e.Cwd),
			text: rows[i],
			fields: []field{
				{"path", e.Cwd},
				{"sources", strings.Join(e.Sources, ",")},
				{"last used", lastUsedText(e.LastUsed, now)},
			},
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
