package moshi

import (
	"encoding/json"
	"fmt"
)

// parseStatus decodes `status --json`.
func parseStatus(b []byte) (Status, error) {
	var w struct {
		Paired      bool   `json:"paired"`
		DisplayName string `json:"displayName"`
		HostID      string `json:"hostId"`
		Platform    string `json:"platform"`
		BaseURL     string `json:"baseUrl"`
		E2EE        struct {
			Policy string `json:"policy"`
		} `json:"e2ee"`
		SocketPath  string `json:"socketPath"`
		LogPath     string `json:"logPath"`
		SecretStore string `json:"secretStore"`
		Hooks       []struct {
			Target  string   `json:"target"`
			Status  string   `json:"status"`
			Path    string   `json:"path"`
			Missing []string `json:"missing"`
			Command string   `json:"command"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return Status{}, fmt.Errorf("parse status: %w", err)
	}
	s := Status{
		Paired:      w.Paired,
		DisplayName: w.DisplayName,
		HostID:      w.HostID,
		Platform:    w.Platform,
		BaseURL:     w.BaseURL,
		E2EEPolicy:  w.E2EE.Policy,
		SocketPath:  w.SocketPath,
		LogPath:     w.LogPath,
		SecretStore: w.SecretStore,
	}
	for _, h := range w.Hooks {
		s.Hooks = append(s.Hooks, Hook{
			Target:  h.Target,
			Status:  h.Status,
			Path:    h.Path,
			Missing: h.Missing,
			Command: h.Command,
		})
	}
	return s, nil
}
