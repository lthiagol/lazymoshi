package moshi

import (
	"encoding/json"
	"fmt"
	"time"
)

// parseUsage decodes `usage`, a JSON array of account snapshots. The cost
// block is ignored.
func parseUsage(b []byte) ([]UsageSnapshot, error) {
	var w []struct {
		AccountID    string    `json:"accountId"`
		AccountLabel string    `json:"accountLabel"`
		Agent        string    `json:"agent"`
		HostName     string    `json:"hostName"`
		CapturedAt   time.Time `json:"capturedAt"`
		Windows      []struct {
			Label          string    `json:"label"`
			UsedPercentage float64   `json:"usedPercentage"`
			ResetsAt       time.Time `json:"resetsAt"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return nil, fmt.Errorf("parse usage: %w", err)
	}
	var out []UsageSnapshot
	for _, a := range w {
		snap := UsageSnapshot{
			AccountID:    a.AccountID,
			AccountLabel: a.AccountLabel,
			Agent:        a.Agent,
			HostName:     a.HostName,
			CapturedAt:   a.CapturedAt,
		}
		for _, win := range a.Windows {
			snap.Windows = append(snap.Windows, UsageWindow{
				Label:          win.Label,
				UsedPercentage: win.UsedPercentage,
				ResetsAt:       win.ResetsAt,
			})
		}
		out = append(out, snap)
	}
	return out, nil
}
