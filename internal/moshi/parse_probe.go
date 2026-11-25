package moshi

import (
	"encoding/json"
	"fmt"
)

// parseProbe decodes `probe --json`.
func parseProbe(b []byte) (Probe, error) {
	var p Probe
	var w struct {
		Installed bool   `json:"installed"`
		Running   bool   `json:"running"`
		Gateway   bool   `json:"gateway"`
		Version   string `json:"version"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return p, fmt.Errorf("parse probe: %w", err)
	}
	return Probe{
		Installed: w.Installed,
		Running:   w.Running,
		Gateway:   w.Gateway,
		Version:   w.Version,
	}, nil
}
