package gui

import (
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// The Doctor panel's detail tabs, as indexes into panelTabs[panelDoctor].
const (
	doctorChecks = iota
	doctorFeatures
	doctorChecklist
)

// doctorChecklistItems are the "check these yourself" items moshi-hook doctor
// prints after its checks. They are not in its JSON, so they are kept here.
var doctorChecklistItems = [...]struct{ title, why string }{
	{
		"Notifications are allowed for Moshi on your phone (iOS Settings → Notifications → Moshi).",
		"The inbox, Live Activity, Apple Watch, and Files uploads all ride on push; without permission alerts arrive silently or not at all.",
	},
	{
		"Live Activity is on in Moshi → Settings → Hooks, if you want lock-screen status.",
		"It is a separate toggle and also needs notifications allowed.",
	},
	{
		"This host is added in the Moshi app and you connect to it from there (SSH or Mosh).",
		"Chat View, Workspaces, Diff and Browser preview reach this host's gateway through that connection; nothing is exposed to the network.",
	},
	{
		"You start agents inside a multiplexer like tmux or herdr.",
		"Chat View, Workspaces, and approvals find an agent by its pane; an agent in a bare shell or zellij cannot be followed.",
	},
	{
		"Agents that were already running when hooks changed have been restarted.",
		"Agents read their hook config at startup, so older sessions never report to Moshi.",
	},
}

// doctorBody is the body of the active Doctor tab, w cells wide. Every row shows
// the same tab; the Checks tab marks the fixes of the selected feature.
func (m Model) doctorBody(w int) []string {
	if !m.doctor.good() {
		return []string{loadNote(m.doctor)}
	}
	switch m.tab {
	case doctorFeatures:
		return m.doctorFeaturesBody(w)
	case doctorChecklist:
		return doctorChecklistBody(w)
	}
	return m.doctorChecksBody(w)
}

// doctorChecksBody is the Checks tab: every check, its group named once at the
// start of the group, then the list of fixes. The fixes of the selected feature
// are marked ▸, and a fix to be done by hand is dim.
func (m Model) doctorChecksBody(w int) []string {
	d := m.doctor.val
	groupW, subjectW := 0, 0
	for _, c := range d.Checks {
		groupW = max(groupW, lipgloss.Width(c.Group))
		subjectW = max(subjectW, lipgloss.Width(c.Subject))
	}

	var lines []string
	shown := ""
	for _, c := range d.Checks {
		group := ""
		if c.Group != shown {
			group, shown = c.Group, c.Group
		}
		lead := style.Subtle.Render(padRight(group, groupW)) + "  " +
			statusIcon(c.Status) + " " + style.Plain.Render(padRight(c.Subject, subjectW)) + "  "
		lines = append(lines, wrapped(lead, c.Detail, w, style.Subtle)...)
	}

	lines = append(lines, "", style.Subtle.Render("Fixes"))
	if len(d.Fixes) == 0 {
		return append(lines, style.Muted.Render("none"))
	}
	mine := map[int]bool{}
	if f, ok := m.selectedFeature(); ok {
		for _, id := range f.Fixes {
			mine[id] = true
		}
	}
	for _, fx := range d.Fixes {
		mark := "  "
		if mine[fx.ID] {
			mark = style.Accent.Render("▸") + " "
		}
		lead := mark + "[" + strconv.Itoa(fx.ID) + "] "
		if moshi.ResolveFix(fx).Kind == moshi.FixManual {
			lines = append(lines, wrapped(lead, fx.Text+" (by hand)", w, style.Muted)...)
		} else {
			lines = append(lines, wrapped(lead, fx.Text, w, style.Plain)...)
		}
	}
	return lines
}

// doctorFeaturesBody is the Features tab: every feature with its icon and name,
// then its about line and its detail line, both wrapped.
func (m Model) doctorFeaturesBody(w int) []string {
	var lines []string
	for _, f := range m.doctor.val.Features {
		lines = append(lines, statusIcon(f.Status)+" "+style.Plain.Render(f.Name))
		lines = append(lines, wrapped("  ", f.About, w, style.Muted)...)
		lines = append(lines, wrapped("  ", f.Detail, w, style.Subtle)...)
	}
	return lines
}

// doctorChecklistBody is the Checklist tab: the static "check these yourself"
// items, each title with its explanation dim beneath.
func doctorChecklistBody(w int) []string {
	var lines []string
	for _, it := range doctorChecklistItems {
		lines = append(lines, wrapped("☐ ", it.title, w, style.Plain)...)
		lines = append(lines, wrapped("  ", it.why, w, style.Muted)...)
	}
	return lines
}

// wrapped lays text out in w cells, after lead on the first line, styled as st.
// Later lines are indented to the column the text starts at. Empty text is lead
// alone.
func wrapped(lead, text string, w int, st lipgloss.Style) []string {
	if text == "" {
		return []string{strings.TrimRight(lead, " ")}
	}
	pad := strings.Repeat(" ", lipgloss.Width(lead))
	width := max(1, w-lipgloss.Width(lead))
	parts := strings.Split(lipgloss.NewStyle().Width(width).Render(text), "\n")
	lines := make([]string, len(parts))
	for i, p := range parts {
		prefix := pad
		if i == 0 {
			prefix = lead
		}
		lines[i] = prefix + st.Render(strings.TrimRight(p, " "))
	}
	return lines
}

// doctorKeyHints are the keys the Doctor panel answers to. The f hint says there
// is nothing to fix when the selected feature is ok.
func (m Model) doctorKeyHints() []keyHint {
	if f, ok := m.selectedFeature(); ok && f.Status == "ok" {
		return []keyHint{{"f", "nothing to fix"}, {"F", "fix all"}}
	}
	return []keyHint{{"f", "fix"}, {"F", "fix all"}}
}

// doctorKey answers the keys the Doctor panel takes: f runs the selected
// feature's fixes, F asks to run doctor -y. It reports false for any other key.
func (m *Model) doctorKey(key string) (tea.Cmd, bool) {
	switch key {
	case "f":
		return m.fixSelected(), true
	case "F":
		m.confirmWrite("Run moshi-hook doctor -y (applies every fix it can)?", "doctor -y", (*moshi.Client).DoctorFixAll)
		return nil, true
	}
	return nil, false
}

// fixSelected runs the selected feature's fixes. Each runnable fix is queued, in
// the order the feature lists them, with no confirm. A restart needs a daemon
// manager: with none, the Log says so and nothing runs. A feature that is ok has
// nothing to fix, so nothing happens.
func (m *Model) fixSelected() tea.Cmd {
	f, ok := m.selectedFeature()
	if !ok || f.Status == "ok" {
		return nil
	}
	var cmds []tea.Cmd
	logged := false
	for _, id := range f.Fixes {
		fix, ok := fixByID(m.doctor.val, id)
		if !ok {
			continue
		}
		a := moshi.ResolveFix(fix)
		switch a.Kind {
		case moshi.FixManual:
			continue
		case moshi.FixRestart:
			mgr, reason := m.daemonManager()
			if reason != "" {
				m.cmdLog.add("restart daemon", logFailed, []string{reason})
				logged = true
				continue
			}
			cmds = append(cmds, m.queueFix(a, mgr))
		default:
			cmds = append(cmds, m.queueFix(a, moshi.DaemonNone))
		}
	}
	if len(cmds) == 0 && !logged {
		m.cmdLog.add("no automatic fix for "+f.Name, logFailed, nil)
	}
	return tea.Batch(cmds...)
}

// queueFix queues the write that applies fix a. mgr is the daemon manager a
// restart uses; a command fix ignores it.
func (m *Model) queueFix(a moshi.FixAction, mgr moshi.DaemonManager) tea.Cmd {
	title := a.Text
	if a.Kind == moshi.FixRestart {
		title = "restart daemon"
	}
	return m.queueWrite(title, func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.RunFix(a, mgr)
	})
}

// daemonManager is what runs the daemon, for a restart. reason says why a
// restart cannot run: the manager is not read yet, or nothing runs the daemon.
func (m Model) daemonManager() (mgr moshi.DaemonManager, reason string) {
	if !m.manager.good() {
		return moshi.DaemonNone, "daemon manager not read yet: press R to read it again"
	}
	if m.manager.val == moshi.DaemonNone {
		return moshi.DaemonNone, "none — restart by hand"
	}
	return m.manager.val, ""
}

// selectedFeature is the Doctor panel's selected feature. It reports false when
// the doctor has not landed or no feature is listed.
func (m Model) selectedFeature() (moshi.Feature, bool) {
	c := m.content(panelDoctor)
	if len(c.items) == 0 || !m.doctor.good() {
		return moshi.Feature{}, false
	}
	name := c.items[m.selected(panelDoctor, len(c.items))].name
	for _, f := range m.doctor.val.Features {
		if f.Name == name {
			return f, true
		}
	}
	return moshi.Feature{}, false
}

// fixByID is the doctor's fix with id, if it has one.
func fixByID(d moshi.Doctor, id int) (moshi.Fix, bool) {
	for _, f := range d.Fixes {
		if f.ID == id {
			return f, true
		}
	}
	return moshi.Fix{}, false
}
