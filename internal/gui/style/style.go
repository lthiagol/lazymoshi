package style

import "charm.land/lipgloss/v2"

// Roles: the colours the GUI draws with, mapped onto the Mocha palette.
var (
	// FocusColor is the focused panel's border and accent.
	FocusColor = Mocha.Mauve
	// BorderColor is an unfocused panel's border.
	BorderColor = Mocha.Surface2
)

// Text roles.
var (
	AppName          = lipgloss.NewStyle().Foreground(Mocha.Mauve).Bold(true)
	Accent           = lipgloss.NewStyle().Foreground(Mocha.Mauve)
	ActiveTab        = lipgloss.NewStyle().Foreground(Mocha.Mauve).Bold(true)
	PanelTitle       = lipgloss.NewStyle().Foreground(Mocha.Subtext0)
	PanelTitleActive = lipgloss.NewStyle().Foreground(Mocha.Mauve).Bold(true)
	Edge             = lipgloss.NewStyle().Foreground(BorderColor)
	FocusEdge        = lipgloss.NewStyle().Foreground(FocusColor)
	Plain            = lipgloss.NewStyle().Foreground(Mocha.Text)
	Subtle           = lipgloss.NewStyle().Foreground(Mocha.Subtext0)
	Muted            = lipgloss.NewStyle().Foreground(Mocha.Overlay0)
	Off              = lipgloss.NewStyle().Foreground(Mocha.Overlay1)
	Good             = lipgloss.NewStyle().Foreground(Mocha.Green)
	Warn             = lipgloss.NewStyle().Foreground(Mocha.Yellow)
	Bad              = lipgloss.NewStyle().Foreground(Mocha.Red)
)
