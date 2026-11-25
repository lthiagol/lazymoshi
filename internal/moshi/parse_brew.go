package moshi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// brewService is the part of `brew services info <name> --json` that says
// how the service is managed, and what the service is.
type brewService struct {
	registered bool
	loaded     bool
	status     string
	pid        int
	unit       string // service_name
	file       string
	logPath    string
	command    string
}

// parseBrewServices reads `brew services info moshi-hook --json`, a JSON
// array with one entry for the service.
func parseBrewServices(b []byte) (brewService, error) {
	var w []struct {
		Registered  bool   `json:"registered"`
		Loaded      bool   `json:"loaded"`
		Status      string `json:"status"`
		Pid         int    `json:"pid"`
		ServiceName string `json:"service_name"`
		File        string `json:"file"`
		LogPath     string `json:"log_path"`
		Command     string `json:"command"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return brewService{}, fmt.Errorf("parse brew services: %w", err)
	}
	if len(w) == 0 {
		return brewService{}, errors.New("parse brew services: no service in output")
	}
	e := w[0]
	return brewService{
		registered: e.Registered,
		loaded:     e.Loaded,
		status:     e.Status,
		pid:        e.Pid,
		unit:       e.ServiceName,
		file:       e.File,
		logPath:    e.LogPath,
		command:    e.Command,
	}, nil
}

// lines is the service's details as "label: value" lines. A field with no
// value (empty, or null in the JSON, or a pid of 0) has no line.
func (s brewService) lines() []string {
	pid := ""
	if s.pid > 0 {
		pid = strconv.Itoa(s.pid)
	}
	fields := []struct{ label, value string }{
		{"status", s.status},
		{"pid", pid},
		{"unit", s.unit},
		{"file", s.file},
		{"log", s.logPath},
		{"command", s.command},
	}
	var lines []string
	for _, f := range fields {
		if f.value != "" {
			lines = append(lines, f.label+": "+f.value)
		}
	}
	return lines
}
