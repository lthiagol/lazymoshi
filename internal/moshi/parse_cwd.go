package moshi

import (
	"encoding/json"
	"fmt"
	"time"
)

// parseCwdList decodes `cwd-list --json`. lastUsed is unix seconds.
func parseCwdList(b []byte) ([]CwdEntry, error) {
	var w []struct {
		Cwd      string   `json:"cwd"`
		Sources  []string `json:"sources"`
		LastUsed int64    `json:"lastUsed"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return nil, fmt.Errorf("parse cwd-list: %w", err)
	}
	var out []CwdEntry
	for _, e := range w {
		out = append(out, CwdEntry{
			Cwd:      e.Cwd,
			Sources:  e.Sources,
			LastUsed: time.Unix(e.LastUsed, 0),
		})
	}
	return out, nil
}
