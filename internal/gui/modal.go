package gui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/lthiagol/lazymoshi/internal/gui/style"
)

// dialogKind is which modal is open, if any.
type dialogKind int

const (
	noDialog dialogKind = iota
	confirmDialog
	inputDialog
)

// modalWidth is the width of the confirm and input boxes.
const modalWidth = 50

// dialog is the open modal: a question or a prompt, and what its answer does.
// The callbacks take the live model, so they change state that Update keeps;
// a closure over the caller's copy of the model would lose its changes.
type dialog struct {
	kind     dialogKind
	text     string // the question or the prompt
	onYes    func(m *Model) tea.Cmd
	onSubmit func(m *Model, value string) tea.Cmd
	field    textinput.Model
}

// confirm opens a y/n question. onYes runs when the user answers yes; no
// answer or esc runs nothing. Opening a modal runs no command.
func (m *Model) confirm(question string, onYes func(m *Model) tea.Cmd) {
	m.dlg = dialog{kind: confirmDialog, text: question, onYes: onYes}
}

// input opens a one-line prompt. onSubmit gets the value with its surrounding
// spaces trimmed. An empty submit cancels, as does esc. The field's cursor
// stays lit rather than blinking: a blink is a command that waits and then
// returns, and nothing here needs it.
func (m *Model) input(prompt string, onSubmit func(m *Model, value string) tea.Cmd) {
	m.inputValue(prompt, "", onSubmit)
}

// inputValue is input with its field filled with value, the cursor at the end.
func (m *Model) inputValue(prompt, value string, onSubmit func(m *Model, value string) tea.Cmd) {
	field := textinput.New()
	field.SetWidth(modalWidth - 8)
	field.SetValue(value)
	field.Focus()
	m.dlg = dialog{kind: inputDialog, text: prompt, onSubmit: onSubmit, field: field}
}

// dialogKey answers the open modal. It swallows every key the modal does not
// answer.
func (m *Model) dialogKey(key tea.KeyPressMsg) tea.Cmd {
	d := m.dlg
	if d.kind == confirmDialog {
		switch key.String() {
		case "y", "enter":
			m.dlg = dialog{}
			if d.onYes != nil {
				return d.onYes(m)
			}
		case "n", "esc":
			m.dlg = dialog{}
		}
		return nil
	}

	switch key.String() {
	case "enter":
		m.dlg = dialog{}
		if value := strings.TrimSpace(d.field.Value()); value != "" && d.onSubmit != nil {
			return d.onSubmit(m, value)
		}
	case "esc":
		m.dlg = dialog{}
	default:
		m.dlg.field, _ = d.field.Update(key)
	}
	return nil
}

// modalView is the open modal's box, or "" when none is open.
func (m Model) modalView() string {
	switch m.dlg.kind {
	case confirmDialog:
		body := lipgloss.NewStyle().Width(modalWidth - 4).Render(style.Plain.Bold(true).Render(m.dlg.text))
		return modalBox(body, "", hintLine(confirmKeys))
	case inputDialog:
		body := lipgloss.NewStyle().Width(modalWidth - 4).Render(style.Plain.Render(m.dlg.text))
		return modalBox(body, m.dlg.field.View(), hintLine(inputKeys))
	}
	return ""
}

// modalBox draws a modal's body, then its field and key line where they are
// not empty, in a rounded box of modalWidth.
func modalBox(body, field, keys string) string {
	lines := []string{body}
	if field != "" {
		lines = append(lines, "", field)
	}
	if keys != "" {
		lines = append(lines, "", keys)
	}
	return lipgloss.NewStyle().
		Width(modalWidth-2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(style.FocusColor).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

// overlay draws box over screen, centred, and returns the composed screen.
func overlay(screen, box string, w, h int) string {
	x := max(0, (w-lipgloss.Width(box))/2)
	y := max(0, (h-lipgloss.Height(box))/2)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(box).X(x).Y(y),
	).Render()
}
