package gui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

func TestQuitKeysReturnQuitCommand(t *testing.T) {
	keys := []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	}
	for _, key := range keys {
		m := New(moshitest.NewFakeRunner())

		_, cmd := m.Update(key)
		if cmd == nil {
			t.Fatalf("key %q: Update returned no command", key.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("key %q: command did not produce tea.QuitMsg", key.String())
		}
	}
}

func TestOtherKeysDoNotQuit(t *testing.T) {
	m := New(moshitest.NewFakeRunner())

	next, cmd := m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	if cmd != nil {
		t.Errorf("j returned a command: %T", cmd())
	}
	if next == nil {
		t.Fatal("Update returned a nil model")
	}
}

func TestViewRendersPlaceholder(t *testing.T) {
	m := New(moshitest.NewFakeRunner())

	view := m.View().Content
	if !strings.Contains(view, "lazymoshi") {
		t.Errorf("view does not contain the app name:\n%s", view)
	}
	if !strings.Contains(view, "press q to quit") {
		t.Errorf("view does not mention how to quit:\n%s", view)
	}
}
