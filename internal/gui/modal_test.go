package gui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// lastLine is the footer: the screen's bottom row.
func lastLine(v string) string {
	lines := strings.Split(v, "\n")
	return lines[len(lines)-1]
}

func TestConfirmYesRunsTheCallbackAndCloses(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	ran := false
	m.confirm("Uninstall claude?", func(*Model) tea.Cmd {
		ran = true
		return nil
	})

	v := view(m)
	if !strings.Contains(v, "Uninstall claude?") || !strings.Contains(v, "y confirm · n cancel") {
		t.Fatalf("confirm box lacks its question or keys:\n%s", v)
	}
	if got := lastLine(v); !strings.Contains(got, "y confirm") || strings.Contains(got, "R refresh") {
		t.Errorf("footer while a confirm is open is %q, want the confirm keys", got)
	}

	m = press(m, "y").(Model)
	if !ran {
		t.Errorf("y did not run the callback")
	}
	if strings.Contains(view(m), "Uninstall claude?") {
		t.Errorf("confirm box still open after y")
	}
}

func TestConfirmEnterAlsoRunsTheCallback(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	ran := false
	m.confirm("Proceed?", func(*Model) tea.Cmd {
		ran = true
		return nil
	})

	press(m, "enter")
	if !ran {
		t.Errorf("enter did not run the callback")
	}
}

func TestConfirmNoAndEscCancel(t *testing.T) {
	for _, key := range []string{"n", "esc"} {
		t.Run(key, func(t *testing.T) {
			c, _ := fixtureClient(t)
			m := model(t, c)
			ran := false
			m.confirm("Proceed?", func(*Model) tea.Cmd {
				ran = true
				return nil
			})

			m = press(m, key).(Model)
			if ran {
				t.Errorf("%s ran the callback", key)
			}
			if strings.Contains(view(m), "Proceed?") {
				t.Errorf("%s left the confirm box open", key)
			}
		})
	}
}

func TestConfirmSwallowsOtherKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	m.confirm("Proceed?", func(*Model) tea.Cmd { return nil })

	m = press(m, "3").(Model)
	if m.focus != panelHost {
		t.Errorf("3 moved focus while a confirm was open")
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		t.Errorf("q quit while a confirm was open")
	}
	if !strings.Contains(view(m), "Proceed?") {
		t.Errorf("confirm closed on a key it does not answer")
	}
}

func TestInputEnterSubmitsTheTrimmedValue(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	var got string
	m.input("Session name", func(_ *Model, value string) tea.Cmd {
		got = value
		return nil
	})

	v := view(m)
	if !strings.Contains(v, "Session name") || !strings.Contains(v, "enter submit · esc cancel") {
		t.Fatalf("input box lacks its prompt or keys:\n%s", v)
	}
	for _, s := range []string{" ", "x", "y", " "} {
		m = press(m, s).(Model)
	}
	m = press(m, "enter").(Model)

	if got != "xy" {
		t.Errorf("submitted %q, want %q", got, "xy")
	}
	if strings.Contains(view(m), "Session name") {
		t.Errorf("input box still open after enter")
	}
}

func TestInputTypesHLAndArrowsMoveItsCursor(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3").(Model)
	var got string
	m.input("Session name", func(_ *Model, value string) tea.Cmd {
		got = value
		return nil
	})

	var tm tea.Model = m
	for _, k := range []string{"a", "h", "l", "left", "b", "right", "c"} {
		tm = press(tm, k)
	}
	if tab := tm.(Model).tab; tab != 0 {
		t.Errorf("h, l or an arrow switched the tab while the input was open: tab %d", tab)
	}
	press(tm, "enter")
	if got != "ahblc" {
		t.Errorf("submitted %q, want %q: h and l must type, left and right must move the cursor", got, "ahblc")
	}
}

func TestInputEscCancels(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	ran := false
	m.input("Session name", func(*Model, string) tea.Cmd {
		ran = true
		return nil
	})

	m = press(m, "x").(Model)
	m = press(m, "esc").(Model)
	if ran {
		t.Errorf("esc submitted the input")
	}
	if strings.Contains(view(m), "Session name") {
		t.Errorf("input box still open after esc")
	}
}

func TestInputEmptySubmitCancels(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	ran := false
	m.input("Session name", func(*Model, string) tea.Cmd {
		ran = true
		return nil
	})

	m = press(m, " ").(Model)
	m = press(m, "enter").(Model)
	if ran {
		t.Errorf("an empty submit ran the callback")
	}
	if strings.Contains(view(m), "Session name") {
		t.Errorf("input box still open after an empty submit")
	}
}

func TestHelpOpensWithQuestionMarkAndCloses(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 120, 40)

	m = press(m, "?")
	v := view(m)
	for _, want := range []string{"Keys", "Global", "move", "refresh", "Host", "restart", "esc or ? closes"} {
		if !strings.Contains(v, want) {
			t.Errorf("help overlay lacks %q:\n%s", want, v)
		}
	}
	if got := lastLine(v); !strings.Contains(got, "close") {
		t.Errorf("footer while help is open is %q, want the help keys", got)
	}

	m = press(m, "?")
	if strings.Contains(view(m), "esc or ? closes") {
		t.Errorf("? did not close the help overlay")
	}
}

func TestHelpEscClosesAndOtherKeysAreSwallowed(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 120, 40)

	m = press(m, "?")
	m = press(m, "6")
	if focus := m.(Model).focus; focus != panelHost {
		t.Errorf("6 moved focus while help was open")
	}

	m = press(m, "esc")
	if strings.Contains(view(m), "esc or ? closes") {
		t.Errorf("esc did not close the help overlay")
	}
}

func TestHelpSwallowsTabKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")

	m = press(m, "?")
	for _, k := range []string{"h", "l", "left", "right"} {
		m = press(m, k)
	}
	if tab := m.(Model).tab; tab != 0 {
		t.Errorf("h, l or an arrow switched the tab while help was open: tab %d", tab)
	}
	if !strings.Contains(view(m), "esc or ? closes") {
		t.Errorf("a tab key closed the help overlay")
	}
}

func TestHelpListsTheFocusedPanelsKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")

	m = press(m, "?")
	if v := view(m); !strings.Contains(v, "Sessions") || !strings.Contains(v, "enter  open") {
		t.Errorf("help for Sessions lacks its panel heading or its enter key:\n%s", v)
	}
}

func TestOverlayKeepsTheScreenAroundTheBox(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	before := strings.Split(view(m), "\n")

	m.confirm("Proceed?", func(*Model) tea.Cmd { return nil })
	after := strings.Split(view(m), "\n")

	if len(after) != len(before) {
		t.Fatalf("overlay changed the screen height: %d lines, want %d", len(after), len(before))
	}
	if ansi.StringWidth(after[0]) != ansi.StringWidth(before[0]) {
		t.Errorf("overlay changed the header row")
	}
	if !strings.Contains(after[0], "lazymoshi") {
		t.Errorf("header row is gone under the overlay")
	}
}
