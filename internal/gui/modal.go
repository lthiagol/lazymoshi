package gui

import (
	"strings"
	"time"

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
	opened   time.Time // when it opened, by m.clock; see clickGuard
}

// openDialog shows d, stamped with when it opened.
func (m *Model) openDialog(d dialog) {
	d.opened = m.clock()
	m.dlg = d
}

// confirm opens a y/n question. onYes runs when the user answers yes; no
// answer or esc runs nothing. Opening a modal runs no command.
func (m *Model) confirm(question string, onYes func(m *Model) tea.Cmd) {
	m.openDialog(dialog{kind: confirmDialog, text: question, onYes: onYes})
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
	m.openDialog(dialog{kind: inputDialog, text: prompt, onSubmit: onSubmit, field: field})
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
		return modalBox(body, "", m.modalKeyLine())
	case inputDialog:
		body := lipgloss.NewStyle().Width(modalWidth - 4).Render(style.Plain.Render(m.dlg.text))
		return modalBox(body, m.dlg.field.View(), m.modalKeyLine())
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
	x, y := overlayOrigin(box, w, h)
	return lipgloss.NewCompositor(
		lipgloss.NewLayer(screen),
		lipgloss.NewLayer(box).X(x).Y(y),
	).Render()
}

// overlayOrigin is the screen cell of box's top left corner when overlay
// centres it on a w by h screen.
func overlayOrigin(box string, w, h int) (x, y int) {
	return max(0, (w-lipgloss.Width(box))/2), max(0, (h-lipgloss.Height(box))/2)
}

// modalButton is a clickable button on a modal's key line and the key a click
// on it stands for.
type modalButton struct {
	label string
	key   tea.KeyPressMsg
}

// buttonGap is the space between a modal's buttons; hintGap is the space
// between the last button and the key hints, one cell so the line fits the box.
const (
	buttonGap = "  "
	hintGap   = " "
)

// modalButtons are the open modal's buttons, in the order the key line shows
// them: yes and no on a confirm, ok and cancel on an input.
func (m Model) modalButtons() []modalButton {
	switch m.dlg.kind {
	case confirmDialog:
		return []modalButton{
			{"[ yes ]", tea.KeyPressMsg{Code: 'y', Text: "y"}},
			{"[ no ]", tea.KeyPressMsg{Code: 'n', Text: "n"}},
		}
	case inputDialog:
		return []modalButton{
			{"[ ok ]", tea.KeyPressMsg{Code: tea.KeyEnter}},
			{"[ cancel ]", tea.KeyPressMsg{Code: tea.KeyEscape}},
		}
	}
	return nil
}

// modalKeyLine is the open modal's last line: its buttons, then its key hints.
func (m Model) modalKeyLine() string {
	keys := confirmKeys
	if m.dlg.kind == inputDialog {
		keys = inputKeys
	}
	var parts []string
	for _, b := range m.modalButtons() {
		parts = append(parts, style.Plain.Bold(true).Render(b.label))
	}
	return strings.Join(parts, buttonGap) + hintGap + hintLine(keys)
}
