// Package gui is the Bubble Tea front end. It reads and writes moshi-hook
// state only through the moshi.Runner it is given.
package gui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/moshi"
)

// Model is the placeholder screen. It is replaced by the real layout.
type Model struct {
	runner moshi.Runner
}

// New returns the program model. The placeholder does not call runner yet.
func New(runner moshi.Runner) tea.Model {
	return Model{runner: runner}
}

// Init has no startup command.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update quits on q or ctrl+c and ignores other keys.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

// View renders the placeholder frame.
func (m Model) View() tea.View {
	v := tea.NewView("lazymoshi\n\nplaceholder: press q to quit\n")
	v.AltScreen = true
	return v
}
