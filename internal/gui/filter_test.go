package gui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// typeText sends each character of s as a key press.
func typeText(m tea.Model, s string) tea.Model {
	for _, r := range s {
		m = press(m, string(r))
	}
	return m
}

func TestSlashFiltersTheSessionsRowsAndEscRestoresThem(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	if v := view(m); !strings.Contains(v, "10") || !strings.Contains(v, "~/coding/Frond") {
		t.Fatalf("Sessions does not list its ten directories:\n%s", v)
	}

	m = press(m, "/")
	m = typeText(m, "lazy")
	v := view(m)
	if !strings.Contains(v, "6 Sessions /lazy▏") {
		t.Errorf("filter input is not in the panel's title:\n%s", v)
	}
	if !strings.Contains(v, "2/10") {
		t.Errorf("panel count is not 2/10 while filtered:\n%s", v)
	}
	if !strings.Contains(v, "~/coding/lazymoshi") || !strings.Contains(v, "~/coding/lazybrew") {
		t.Errorf("filter hid a matching row:\n%s", v)
	}
	if strings.Contains(v, "~/coding/Frond") {
		t.Errorf("filter kept a row that does not match:\n%s", v)
	}

	m = press(m, "esc")
	v = view(m)
	if !strings.Contains(v, "~/coding/Frond") || strings.Contains(v, "Sessions /") || !strings.Contains(v, "10") {
		t.Errorf("esc did not restore the unfiltered Sessions list:\n%s", v)
	}
}

func TestFilterTypesHLAndArrowsDoNotSwitchTabs(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "3")
	m = press(m, "/")
	for _, k := range []string{"h", "l", "left", "right"} {
		m = press(m, k)
	}

	if v := view(m); !strings.Contains(v, "/hl▏") {
		t.Errorf("h and l did not type into the filter:\n%s", v)
	}
	if tab := m.(Model).tab; tab != 0 {
		t.Errorf("h, l or an arrow switched the tab while the filter was being typed: tab %d", tab)
	}
}

func TestFilterIgnoresCase(t *testing.T) {
	useHome(t)
	c, _ := fixtureClient(t)
	m := typeText(press(start(t, c, 120, 40), "6"), "")
	m = typeText(press(m, "/"), "FROND")

	if v := view(m); !strings.Contains(v, "1/10") || !strings.Contains(v, "~/coding/Frond") {
		t.Errorf("upper-case filter did not match Frond:\n%s", v)
	}
}

func TestFilterMatchesTheRowLabelOnly(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	m = typeText(press(m, "/"), "claude")

	v := view(m)
	if !strings.Contains(v, "0/10") || !strings.Contains(v, "no match") {
		t.Errorf("a source name matched a Sessions row:\n%s", v)
	}
}

func TestEnterKeepsTheFilterAndReturnsToNavigation(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	m = typeText(press(m, "/"), "lazy")
	m = press(m, "enter")

	v := view(m)
	if !strings.Contains(v, "6 Sessions /lazy") || strings.Contains(v, "▏") {
		t.Errorf("enter did not keep the filter as set text:\n%s", v)
	}
	if !strings.Contains(v, "2/10") {
		t.Errorf("enter dropped the filter count:\n%s", v)
	}
	if got := lastLine(v); !strings.Contains(got, "R refresh") {
		t.Errorf("footer after enter is %q, want the normal keys", got)
	}

	// Navigation works again: 1 jumps to Host, and the filter stays on Sessions.
	m = press(m, "1")
	if v := view(m); !strings.Contains(v, "Host › daemon") {
		t.Errorf("1 did not jump to Host after enter:\n%s", v)
	}
}

func TestFilteredRowsAreSelectableAndTypingSwallowsKeys(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	m = press(m, "/")

	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		t.Errorf("q quit while the filter was being typed")
	}
	m = typeText(m, "1")
	if focus := m.(Model).focus; focus != panelSessions {
		t.Errorf("1 jumped panels while the filter was being typed")
	}
	if v := view(m); !strings.Contains(v, "6 Sessions /1▏") {
		t.Errorf("typed characters did not reach the filter:\n%s", v)
	}

	m = press(m, "backspace")
	if v := view(m); !strings.Contains(v, "6 Sessions /▏") {
		t.Errorf("backspace did not delete the last character:\n%s", v)
	}
}

func TestFilterIsPerPanel(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "6")
	m = typeText(press(m, "/"), "lazy")
	m = press(m, "enter")

	// Sessions keeps its filter in its title while another panel has focus; the
	// Usage panel is not filtered by it.
	m = press(m, "5")
	v := view(m)
	if !strings.Contains(v, "6 Sessions /lazy") || !strings.Contains(v, "2/10") {
		t.Errorf("Sessions lost its filter when another panel took focus:\n%s", v)
	}
	if strings.Contains(v, "5 Usage /") || !strings.Contains(v, "claude-code Max") {
		t.Errorf("Sessions' filter reached the Usage panel:\n%s", v)
	}
}
