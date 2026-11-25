package gui

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
	"github.com/lthiagol/lazymoshi/internal/gui/task"
	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// settingsKeyHints are the keys the Settings panel answers to, as the footer and
// help show them.
func settingsKeyHints() []keyHint {
	return []keyHint{{"space", "toggle"}, {"enter", "edit"}}
}

// settingsKey answers the keys the Settings panel takes: space moves a bool or
// an enum to its next value, and edits a text setting; enter edits. Space and
// enter do nothing while a write of the selected setting is pending, so two
// presses before the first write lands do not queue the same value twice, and no
// editor opens on a value that is about to change. It reports false for any other
// key.
func (m *Model) settingsKey(key string) (tea.Cmd, bool) {
	if key != "space" && key != "enter" {
		return nil, false
	}
	st, ok := m.selectedSetting()
	if !ok {
		return nil, true
	}
	if m.settingPending(st.Key) {
		return nil, true
	}
	if key == "enter" || st.Kind == moshi.SettingText {
		m.editSetting(st)
		return nil, true
	}
	return m.toggleSetting(st), true
}

// selectedSetting is the Settings panel's selected setting. It reports false when
// no row is selected or the read has not landed.
func (m Model) selectedSetting() (moshi.Setting, bool) {
	c := m.content(panelSettings)
	if len(c.items) == 0 || !m.settings.good() {
		return moshi.Setting{}, false
	}
	name := c.items[m.selected(panelSettings, len(c.items))].name
	return settingNamed(m.settings.val, name)
}

// toggleSetting queues the write that moves st to its next value. No confirm.
func (m *Model) toggleSetting(st moshi.Setting) tea.Cmd {
	value := nextSettingValue(st)
	return m.queueSet(st.Key, value)
}

// queueSet queues the write that sets key to value. The write targets key, so
// the setting reads as pending until a settings read fired after it lands.
func (m *Model) queueSet(key, value string) tea.Cmd {
	c := m.client
	run := settingRun(key, value)
	return m.enqueue(task.Task{
		Title:  "set " + key + " " + value,
		Target: key,
		Run: func(context.Context) (moshi.WriteResult, error) {
			return run(c)
		},
	})
}

// settingPending reports whether a write of key waits or runs, or has finished
// without a settings read after it having landed yet.
func (m Model) settingPending(key string) bool {
	return m.tasks.Pending(key) || slices.Contains(m.settling, key)
}

// settleSetting notes that the write of key has finished, and keeps key pending
// until a settings read fired from now on lands, so the detail does not show the
// value from before the write. An empty key is no setting's write. It is called
// before refresh, so the read refresh fires has a Log row id above settledAt.
func (m *Model) settleSetting(key string) {
	if key == "" {
		return
	}
	m.settling = append(m.settling, key)
	m.settledAt = m.cmdLog.seq
}

// nextSettingValue is the value space moves st to: the opposite of a bool, the
// next option of an enum, wrapping from the last to the first. An enum value
// that is not one of its options, such as a proxy URL, moves to the first.
func nextSettingValue(st moshi.Setting) string {
	if st.Kind == moshi.SettingBool {
		if st.Value == "on" {
			return "off"
		}
		return "on"
	}
	// slices.Index is -1 for a value that is not an option, and (-1+1) wraps to 0.
	i := slices.Index(st.Options, st.Value)
	return st.Options[(i+1)%len(st.Options)]
}

// editSetting opens st's value in an input, prefilled with the current value. A
// submit equal to that value is a cancel, as an empty one is: nothing runs. An
// enum without free text takes only its options: any other value is logged as
// invalid and nothing runs. Every other value is set as typed.
func (m *Model) editSetting(st moshi.Setting) {
	m.inputValue("value for "+st.Key, st.Value, func(m *Model, value string) tea.Cmd {
		if value == st.Value {
			return nil
		}
		if st.Kind == moshi.SettingEnum && !st.FreeText && !slices.Contains(st.Options, value) {
			m.cmdLog.add("set "+st.Key+" "+value, logFailed, []string{"invalid value"})
			return nil
		}
		return m.queueSet(st.Key, value)
	})
}

// settingRun is the write that sets key to value.
func settingRun(key, value string) writeRun {
	return func(c *moshi.Client) (moshi.WriteResult, error) {
		return c.Set(key, value)
	}
}

// landSettings takes a finished read of the settings and keeps the selection on
// the same key: the row with the selected key, wherever the new list puts it.
// When that key is gone, the selection keeps its index.
func (m *Model) landSettings(d readDone[moshi.Settings]) {
	key := ""
	if items := m.content(panelSettings).items; len(items) > 0 {
		key = items[m.selected(panelSettings, len(items))].name
	}
	m.settings = landed(d)
	// A read fired after the last settled write shows that write's value, so the
	// settings waiting on it are no longer pending.
	if d.id > m.settledAt {
		m.settling = nil
	}
	items := m.content(panelSettings).items
	if i := slices.IndexFunc(items, func(it item) bool { return it.name == key }); i >= 0 {
		m.cursor[panelSettings] = i
	}
}

// settingBody is the Settings detail: the setting's value, kind and, for an enum,
// its options; then its description wrapped to w cells; then, dim, the command a
// change runs and the config file.
func (m Model) settingBody(st moshi.Setting, w int) []string {
	value := settingValueText(st)
	if m.settingPending(st.Key) {
		value += "  " + style.Muted.Render("pending…")
	}
	lines := []string{
		fieldLine("value", value),
		fieldLine("kind", string(st.Kind)),
	}
	if st.Kind == moshi.SettingEnum {
		options := strings.Join(st.Options, ", ")
		if st.FreeText {
			options += " (or any text)"
		}
		lines = append(lines, fieldLine("options", options))
	}
	if st.Description != "" {
		lines = append(lines, "")
		lines = append(lines, strings.Split(style.Plain.Width(w).Render(st.Description), "\n")...)
	}
	lines = append(lines, "", style.Muted.Render("moshi-hook set "+st.Key+" <value>"))
	if path := m.settings.val.ConfigPath; path != "" {
		lines = append(lines, style.Muted.Render("config: "+homeRelative(path)))
	}
	return lines
}

// settingValueText is a setting's value: on in green, off dimmed, and any other
// value plain.
func settingValueText(st moshi.Setting) string {
	switch {
	case st.Kind != moshi.SettingBool:
		return style.Plain.Render(st.Value)
	case st.Value == "on":
		return style.Good.Render(st.Value)
	}
	return style.Off.Render(st.Value)
}
