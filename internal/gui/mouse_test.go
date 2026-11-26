package gui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lthiagol/lazymoshi/internal/moshi"
	"github.com/lthiagol/lazymoshi/internal/moshi/moshitest"
)

// cellOf is the screen cell where substr first shows in the stripped view v.
func cellOf(t *testing.T, v, substr string) (x, y int) {
	t.Helper()
	for i, line := range strings.Split(v, "\n") {
		if at := strings.Index(line, substr); at >= 0 {
			return ansi.StringWidth(line[:at]), i
		}
	}
	t.Fatalf("screen lacks %q:\n%s", substr, v)
	return 0, 0
}

// click sends a left click at x, y.
func click(m tea.Model, x, y int) tea.Model {
	return send(m, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
}

// clickOn sends a left click on the first cell where substr shows.
func clickOn(t *testing.T, m tea.Model, substr string) tea.Model {
	t.Helper()
	x, y := cellOf(t, view(m), substr)
	return click(m, x, y)
}

// settled returns m with its clock past clickGuard since its modal opened, so
// the modal's buttons take clicks.
func settled(m tea.Model) Model {
	mm := m.(Model)
	return atTime(mm, mm.dlg.opened.Add(clickGuard+time.Millisecond))
}

// wheel sends a wheel notch, up or down, at x, y.
func wheel(m tea.Model, x, y int, b tea.MouseButton) tea.Model {
	return send(m, tea.MouseWheelMsg{X: x, Y: y, Button: b})
}

func TestViewTurnsOnCellMotionMouse(t *testing.T) {
	c, _ := fixtureClient(t)
	if got := start(t, c, 120, 40).View().MouseMode; got != tea.MouseModeCellMotion {
		t.Errorf("MouseMode = %v, want cell motion", got)
	}
}

func TestClickFocusesThePanel(t *testing.T) {
	c, _ := fixtureClient(t)
	m := clickOn(t, start(t, c, 120, 40), "3 Agents")
	if v := view(m); !strings.Contains(v, "Agents › claude") {
		t.Errorf("a click on the Agents title did not focus it:\n%s", v)
	}
}

func TestClickSelectsTheRow(t *testing.T) {
	c, _ := fixtureClient(t)
	m := clickOn(t, start(t, c, 120, 40), "opencode")
	v := view(m)
	if !strings.Contains(v, "Agents › opencode") || !strings.Contains(v, "▸ ✗ opencode") {
		t.Errorf("a click on opencode did not focus Agents and select it:\n%s", v)
	}
}

func TestClickOnAScrolledPanelSelectsTheRowShown(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 24), "4")
	for range 15 {
		m = press(m, "j")
	}
	// The list has scrolled: its first rows are off screen.
	if strings.Contains(view(m), "allow-other-users") {
		t.Fatalf("Settings did not scroll:\n%s", view(m))
	}
	_, y := cellOf(t, view(m), "4 Settings")
	m = click(m, 2, y+1)
	got := m.(Model).selectedName()
	if !strings.Contains(view(m), "▸ "+got) || !strings.Contains(view(m), "Settings › "+got) {
		t.Errorf("a click on the first row shown selected %q, which the screen does not mark:\n%s", got, view(m))
	}
	if _, rowY := cellOf(t, view(m), "▸ "+got); rowY != y+1 {
		t.Errorf("the selection sits on line %d, want the clicked line %d", rowY, y+1)
	}
}

func TestWheelMovesOnlyTheFocusedPanel(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 120, 40)
	ax, ay := cellOf(t, view(m), "cursor")
	m = wheel(m, ax, ay, tea.MouseWheelDown)
	if v := view(m); !strings.Contains(v, "Host › daemon") || !strings.Contains(v, "▸ ✗ claude") {
		t.Errorf("the wheel over the unfocused Agents panel changed focus or selection:\n%s", v)
	}

	m = press(m, "3")
	m = wheel(m, ax, ay, tea.MouseWheelDown)
	if v := view(m); !strings.Contains(v, "Agents › cursor") {
		t.Errorf("wheel down over the focused Agents did not select the next row:\n%s", v)
	}
	m = wheel(m, ax, ay, tea.MouseWheelUp)
	if v := view(m); !strings.Contains(v, "Agents › claude") {
		t.Errorf("wheel up over the focused Agents did not select the row before:\n%s", v)
	}
}

func TestWheelScrollsTheDetailPane(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 24), "2")
	if v := view(m); !strings.Contains(v, "more") {
		t.Fatalf("the Doctor body does not overflow at 120×24:\n%s", v)
	}
	x, y := cellOf(t, view(m), "Host          ✓ daemon")
	m = wheel(m, x, y, tea.MouseWheelDown)
	if v := view(m); !strings.Contains(v, "↑ 3 above") || strings.Contains(v, "Host          ✓ daemon") {
		t.Errorf("wheel down did not scroll the detail by 3 lines:\n%s", v)
	}
	m = wheel(m, x, y, tea.MouseWheelUp)
	if v := view(m); !strings.Contains(v, "Host          ✓ daemon") || strings.Contains(v, "above") {
		t.Errorf("wheel up did not scroll the detail back:\n%s", v)
	}
}

func TestClickATabSwitchesToIt(t *testing.T) {
	c, _ := fixtureClient(t)
	m := clickOn(t, start(t, c, 120, 40), "Service ")
	if got := underlinedTab(view(m), panelTabs[panelHost]); got != "Service" {
		t.Errorf("after a click on Service the active tab is %q", got)
	}
	want := view(press(press(press(start(t, c, 120, 40), "right"), "right"), "left"))
	m = clickOn(t, m, "Update")
	if view(m) != want {
		t.Errorf("a click on Update does not show what the keys do:\n%s\nwant:\n%s", view(m), want)
	}
}

func TestConfirmButtons(t *testing.T) {
	c, f := fixtureClient(t)
	f.SetRun("uninstall --target claude", moshi.Result{})
	asked := settled(press(press(start(t, c, 120, 40), "3"), "u"))
	if v := view(asked); !strings.Contains(v, "[ yes ]  [ no ]") || !strings.Contains(v, "y confirm · n cancel") {
		t.Fatalf("the confirm lacks its buttons or keys:\n%s", v)
	}

	no := clickOn(t, asked, "[ no ]")
	if n := callCount(f, "uninstall --target claude"); n != 0 {
		t.Errorf("clicking no uninstalled: %d calls", n)
	}
	if strings.Contains(view(no), "Remove claude hooks?") {
		t.Errorf("clicking no left the confirm open")
	}

	x, y := cellOf(t, view(asked), "[ yes ]")
	click(asked, x+6, y)
	if n := callCount(f, "uninstall --target claude"); n != 1 {
		t.Errorf("clicking yes ran uninstall --target claude %d times, want 1", n)
	}
}

func TestInputButtons(t *testing.T) {
	c, _ := fixtureClient(t)
	m := model(t, c)
	var got string
	m.inputValue("Name?", "devbox", func(_ *Model, v string) tea.Cmd {
		got = v
		return nil
	})
	if v := view(m); !strings.Contains(v, "[ ok ]  [ cancel ]") {
		t.Fatalf("the input lacks its buttons:\n%s", v)
	}
	m = settled(m)
	closed := clickOn(t, m, "[ cancel ]")
	if got != "" || strings.Contains(view(closed), "Name?") {
		t.Errorf("cancel submitted %q or left the input open", got)
	}
	clickOn(t, m, "[ ok ]")
	if got != "devbox" {
		t.Errorf("ok submitted %q, want devbox", got)
	}
}

// longVersion makes "Update moshi-hook to <v>?" wrap, so the confirm's key line
// lands on the input's: its [ yes ] under the [ ok ] just clicked.
const longVersion = "0.4.66-rc.1+build.20261126.abcdefabcdef"

// versionInput is the Host › Update version input at 120×24, filled with
// longVersion, its clock fixed and past the guard.
func versionInput(t *testing.T) (tea.Model, *moshitest.FakeRunner) {
	t.Helper()
	c, f := hostClient(t)
	f.SetRun("update --version v"+longVersion, moshi.Result{})
	m := pressKeys(start(t, c, 120, 24), "1", "]", "v")
	m = typeText(settled(m), longVersion)
	return m, f
}

func TestDoubleClickOnOkLeavesTheConfirmOpen(t *testing.T) {
	m, f := versionInput(t)
	x, y := cellOf(t, view(m), "[ ok ]")
	m = click(click(m, x, y), x, y)
	if !strings.Contains(view(m), "Update moshi-hook to") {
		t.Fatalf("the second click closed the confirm:\n%s", view(m))
	}
	if n := len(f.Calls()); callCount(f, "update --version v"+longVersion) != 0 {
		t.Errorf("a double-click on ok ran the update; calls %q (%d)", f.Calls(), n)
	}
}

func TestClickOnYesAfterTheGuardRunsTheWrite(t *testing.T) {
	m, f := versionInput(t)
	m = settled(clickOn(t, m, "[ ok ]"))
	clickOn(t, m, "[ yes ]")
	if n := callCount(f, "update --version v"+longVersion); n != 1 {
		t.Errorf("yes ran the update %d times, want 1", n)
	}
}

func TestClicksOutsideAModalDoNothing(t *testing.T) {
	c, f := fixtureClient(t)
	asked := settled(press(press(start(t, c, 120, 40), "3"), "u"))
	before := view(asked)
	// A Host panel row, the gap between the buttons, and a wheel over Host.
	m := clickOn(t, asked, "installed   0.4.65")
	x, y := cellOf(t, before, "[ no ]")
	m = click(m, x-1, y)
	m = send(m, tea.MouseWheelMsg{X: 2, Y: 3, Button: tea.MouseWheelDown})
	if v := view(m); v != before {
		t.Errorf("clicks outside the buttons changed the screen:\n%s\nwant:\n%s", v, before)
	}
	if n := callCount(f, "uninstall --target claude"); n != 0 {
		t.Errorf("clicks outside the buttons uninstalled: %d calls", n)
	}
}

func TestClicksUnderHelpDoNothing(t *testing.T) {
	c, _ := fixtureClient(t)
	m := press(start(t, c, 120, 40), "?")
	before := view(m)
	m = clickOn(t, m, "6 Sessions")
	if view(m) != before {
		t.Errorf("a click under the help overlay changed the screen")
	}
}

func TestMouseIgnoredOnTooSmallScreen(t *testing.T) {
	c, _ := fixtureClient(t)
	m := start(t, c, 60, 20)
	m = click(m, 2, 15)
	m = wheel(m, 2, 15, tea.MouseWheelDown)
	if got := m.(Model); got.focus != panelHost || got.cursor != [numPanels]int{} {
		t.Errorf("the mouse acted on a too-small screen: focus %d cursor %v", got.focus, got.cursor)
	}
}

func TestHelpMentionsTheMouse(t *testing.T) {
	c, _ := fixtureClient(t)
	if v := view(press(start(t, c, 120, 40), "?")); !strings.Contains(v, "mouse: click focuses") {
		t.Errorf("the help overlay does not mention the mouse:\n%s", v)
	}
}
