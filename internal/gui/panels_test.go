package gui

import (
	"testing"
	"time"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

func TestAgeTextUsesOneUnit(t *testing.T) {
	cases := map[time.Duration]string{
		-time.Second:                    "0m",
		3 * time.Minute:                 "3m",
		59*time.Minute + 59*time.Second: "59m",
		2 * time.Hour:                   "2h",
		5 * 24 * time.Hour:              "5d",
	}
	for d, want := range cases {
		if got := ageText(d); got != want {
			t.Errorf("ageText(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestHomeRelativeShowsHomeAsTilde(t *testing.T) {
	t.Setenv("HOME", "/home/devel")
	cases := map[string]string{
		"/home/devel":              "~",
		"/home/devel/coding/lazy":  "~/coding/lazy",
		"/home/develx/coding/lazy": "/home/develx/coding/lazy",
		"/tmp":                     "/tmp",
	}
	for path, want := range cases {
		if got := homeRelative(path); got != want {
			t.Errorf("homeRelative(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestDaemonDriftReadsTheRunningVersion(t *testing.T) {
	cases := []struct {
		detail   string
		status   string
		runs     string
		wantWarn bool
	}{
		{"127.0.0.1:24543 runs daemon 0.4.64, but 0.4.65 is installed", "warn", "0.4.64", true},
		{"gateway is down", "warn", "", true},
		{"127.0.0.1:24543 runs daemon 0.4.65", "ok", "", false},
	}
	for _, c := range cases {
		m := Model{doctor: result[moshi.Doctor]{ok: true, val: moshi.Doctor{
			Checks: []moshi.Check{{Subject: "gateway", Status: c.status, Detail: c.detail}},
		}}}
		runs, warn := m.daemonDrift()
		if runs != c.runs || warn != c.wantWarn {
			t.Errorf("daemonDrift(%q, %s) = (%q, %v), want (%q, %v)",
				c.detail, c.status, runs, warn, c.runs, c.wantWarn)
		}
	}
}

func TestLeftHeightsFillTheColumn(t *testing.T) {
	full := [numPanels]int{7, 7, 7, 7, 7, 7}
	for _, h := range []int{22, 38, 60} {
		for focus := panelID(0); focus < numPanels; focus++ {
			hs := leftHeights(h, focus, full)
			sum := 0
			for _, x := range hs {
				sum += x
			}
			if sum != h {
				t.Errorf("h=%d focus=%d: heights %v sum to %d", h, focus, hs, sum)
			}
			for p := range numPanels {
				limit := unfocusedRows
				if p == panelHost {
					limit = hostUnfocusedRows
				}
				if p != focus && hs[p] > 2+limit {
					t.Errorf("h=%d focus=%d: unfocused panel %d takes %d rows", h, focus, p, hs[p])
				}
			}
			if hs[focus] < 3 {
				t.Errorf("h=%d focus=%d: focused panel has %d rows", h, focus, hs[focus])
			}
		}
	}
}

func TestLeftHeightsGiveTheFocusedPanelTheSpare(t *testing.T) {
	full := [numPanels]int{7, 7, 7, 7, 7, 7}
	hs := leftHeights(38, panelHost, full)
	// The five unfocused panels show three rows each, so 5 cells apiece with
	// their borders: 25 in all.
	if want := 38 - 25; hs[panelHost] != want {
		t.Errorf("focused Host height = %d, want %d (heights %v)", hs[panelHost], want, hs)
	}
}
