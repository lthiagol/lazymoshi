package moshi

import (
	"encoding/json"
	"fmt"
)

// parseDoctor decodes `doctor --json`.
func parseDoctor(b []byte) (Doctor, error) {
	var w struct {
		Version  string `json:"version"`
		Hostname string `json:"hostname"`
		Features []struct {
			ID             string   `json:"id"`
			Name           string   `json:"name"`
			About          string   `json:"about"`
			Status         string   `json:"status"`
			Detail         string   `json:"detail"`
			Fixes          []int    `json:"fixes"`
			NotReadyAgents []string `json:"notReadyAgents"`
		} `json:"features"`
		Checks []struct {
			Group   string `json:"group"`
			Subject string `json:"subject"`
			Status  string `json:"status"`
			Detail  string `json:"detail"`
			Fix     int    `json:"fix"`
		} `json:"checks"`
		Fixes []struct {
			ID   int    `json:"id"`
			Text string `json:"text"`
		} `json:"fixes"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return Doctor{}, fmt.Errorf("parse doctor: %w", err)
	}
	d := Doctor{Version: w.Version, Hostname: w.Hostname}
	for _, f := range w.Features {
		d.Features = append(d.Features, Feature{
			ID:             f.ID,
			Name:           f.Name,
			About:          f.About,
			Status:         f.Status,
			Detail:         f.Detail,
			Fixes:          f.Fixes,
			NotReadyAgents: f.NotReadyAgents,
		})
	}
	for _, c := range w.Checks {
		d.Checks = append(d.Checks, Check{
			Group:   c.Group,
			Subject: c.Subject,
			Status:  c.Status,
			Detail:  c.Detail,
			Fix:     c.Fix,
		})
	}
	for _, f := range w.Fixes {
		d.Fixes = append(d.Fixes, Fix{ID: f.ID, Text: f.Text})
	}
	return d, nil
}
