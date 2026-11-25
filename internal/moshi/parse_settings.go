package moshi

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// settingGap is the run of two or more spaces that separates the columns of
// `set`. Single spaces stay inside a column.
var settingGap = regexp.MustCompile(`\s{2,}`)

// enumSettings are the settings with a fixed set of values, by key. proxy
// also takes a URL, but it is still listed as an enum.
var enumSettings = map[string][]string{
	"auto-update": {"auto", "ask", "off"},
	"proxy":       {"env", "system", "off"},
}

// freeTextSettings are the enum settings that also accept a typed value, by
// key.
var freeTextSettings = map[string]bool{
	"proxy": true,
}

// parseSettings reads the `set` table: key, value and description in columns,
// then a `config: <path>` line.
func parseSettings(b []byte) (Settings, error) {
	var s Settings
	for _, line := range nonBlankLines(b) {
		if path, ok := strings.CutPrefix(line, "config:"); ok {
			s.ConfigPath = strings.TrimSpace(path)
			continue
		}
		cols := settingGap.Split(line, 3)
		if len(cols) < 2 {
			return Settings{}, fmt.Errorf("parse settings: no value column in %q", line)
		}
		item := Setting{Key: cols[0], Value: cols[1]}
		if len(cols) == 3 {
			item.Description = cols[2]
		}
		item.Kind, item.Options = settingKind(item.Key, item.Value)
		item.FreeText = freeTextSettings[item.Key]
		s.Items = append(s.Items, item)
	}
	if len(s.Items) == 0 {
		return Settings{}, errors.New("parse settings: no settings in output")
	}
	return s, nil
}

// settingKind is the editor for a setting. A known enum key wins over its
// value; otherwise on and off are a switch and everything else is text.
func settingKind(key, value string) (SettingKind, []string) {
	if opts, ok := enumSettings[key]; ok {
		return SettingEnum, slices.Clone(opts)
	}
	if value == "on" || value == "off" {
		return SettingBool, nil
	}
	return SettingText, nil
}
