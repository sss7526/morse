package tui

import (
	"errors"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

// openCalls opens the callsign editor from the settings screen with s in
// effect and saved, and records each save.
func openCalls(t *testing.T, s store.Settings) (*harness, *[]store.Settings) {
	t.Helper()
	h, saves := openSettings(t, nil)
	h.cfg.Settings, h.cfg.Saved = s, s
	h.selectRow("Callsigns")
	h.press("enter")
	assert.True(t, current[*callsScreen](h).own.Focused(), "the editor focuses its first field")
	return h, saves
}

func TestSettingsOpensTheCallsignEditor(t *testing.T) {
	for _, key := range []string{"enter", "space"} {
		h, _ := openSettings(t, nil)
		h.selectRow("Callsigns")
		view := h.view()
		assert.Contains(t, view, "Callsigns            none")
		assert.Contains(t, view, "up/down select   Enter edit   Esc menu")

		h.press(key)
		assert.NotNil(t, h.app.View().Cursor, key)

		view = h.view()
		assert.Contains(t, view, "Your callsign")
		assert.Contains(t, view, "Contacts, one per line")
		assert.Contains(t, view, "Letters, digits and /. Esc checks and saves both.")
		assert.Contains(t, view, "Tab other field   Esc save and return")
		assert.True(t, current[*callsScreen](h).own.Focused(), key)
	}
}

func TestCallsEditorShowsTheSavedCallsigns(t *testing.T) {
	h, _ := openCalls(t, withCallsigns("W1XYZ", "K2ABC", "N3DEF"))

	c := current[*callsScreen](h)
	assert.Equal(t, "W1XYZ", c.own.Value())
	assert.Equal(t, "K2ABC\nN3DEF", c.contacts.Value())
	view := h.view()
	assert.Contains(t, view, "W1XYZ")
	assert.Contains(t, view, "K2ABC")
	assert.Contains(t, view, "N3DEF")
}

func TestCallsEditorFollowsTheBackground(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	c := current[*callsScreen](h)
	assert.Equal(t, fieldStyle, c.own.Styles())
	assert.Equal(t, areaStyle, c.contacts.Styles())
	dark := drawn(c)

	h.send(tea.BackgroundColorMsg{Color: color.White})

	assert.Equal(t, lightPalette.dim, c.own.Styles().Blurred.Text.GetForeground(), "an open editor changes too")
	assert.Equal(t, fieldStyle, c.own.Styles())
	assert.Equal(t, areaStyle, c.contacts.Styles())
	assert.NotEqual(t, dark, drawn(c))
	assert.Equal(t, ansi.Strip(dark), ansi.Strip(drawn(c)), "only the colors change")
}

func TestCallsEditorShowsSelectedContacts(t *testing.T) {
	settings := store.DefaultSettings()
	settings.Contacts = []string{"K2ABC", "N3DEF"}
	h, _ := openCalls(t, settings)
	c := current[*callsScreen](h)
	h.press("tab")
	assert.NotContains(t, withoutColor(t, drawn(c)), withoutColor(t, lipgloss.NewStyle().Reverse(true).Render("N3DEF")))

	h.send(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})

	require.True(t, c.contacts.HasSelection())
	for _, call := range settings.Contacts {
		assert.Contains(t, withoutColor(t, drawn(c)), withoutColor(t, lipgloss.NewStyle().Reverse(true).Render(call)))
	}
}

func TestCallsEditorTabSwitchesFields(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	c := current[*callsScreen](h)

	h.press("tab")
	assert.NotNil(t, h.app.View().Cursor, "the field gaining focus shows its cursor")
	h.send(tea.KeyReleaseMsg{Code: tea.KeyTab})
	h.send(held("tab"))
	assert.False(t, c.own.Focused())
	assert.True(t, c.contacts.Focused())

	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	assert.NotNil(t, h.app.View().Cursor)
	assert.True(t, c.own.Focused())
	assert.False(t, c.contacts.Focused())
}

func TestCallsEditorTakesPastes(t *testing.T) {
	h, saves := openCalls(t, store.DefaultSettings())

	h.send(tea.PasteMsg{Content: " k2abcdefghijklmn"})
	h.press("tab")
	h.send(tea.PasteMsg{Content: "n3def\r\nve3ghi\n"})
	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Equal(t, "K2ABCDEFGHIJKLMN", (*saves)[0].Callsign)
	assert.Equal(t, []string{"N3DEF", "VE3GHI"}, (*saves)[0].Contacts)
}

func TestCallsEditorRunsNoClipboardProgram(t *testing.T) {
	h, _ := openCalls(t, withCallsigns("W1XYZ", "N3DEF"))
	c := current[*callsScreen](h)
	ctrlV := tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}

	assert.Nil(t, h.send(ctrlV), "Ctrl+V in the callsign field")
	h.press("tab")
	assert.Nil(t, h.send(ctrlV), "Ctrl+V in the contacts")
	h.send(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl})
	assert.Nil(t, h.send(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl | tea.ModShift}), "copying the contacts")

	assert.Equal(t, "W1XYZ", c.own.Value())
	assert.Equal(t, "N3DEF", c.contacts.Value())
}

func TestCallsEditorTakesAHundredContacts(t *testing.T) {
	h, saves := openCalls(t, store.DefaultSettings())
	h.press("tab")
	for i := range store.MaxContacts {
		if i > 0 {
			h.press("enter")
		}
		h.typeText(fmt.Sprintf("K%dA", i))
	}

	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Len(t, (*saves)[0].Contacts, store.MaxContacts)
}

func TestCallsEditorHeldEscLeavesOnce(t *testing.T) {
	h, saves := openCalls(t, store.DefaultSettings())
	h.press("esc")

	assert.Nil(t, h.send(held("esc")))
	assert.Nil(t, h.send(held("esc")))

	current[*settingsScreen](h)
	assert.Len(t, *saves, 1)
}

func TestCallsEditorSaves(t *testing.T) {
	h, saves := openCalls(t, store.DefaultSettings())

	h.typeText("w1xyz")
	h.press("tab")
	h.typeText("k2abc")
	h.press("enter")
	h.typeText("n3def")
	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Equal(t, "W1XYZ", (*saves)[0].Callsign)
	assert.Equal(t, []string{"K2ABC", "N3DEF"}, (*saves)[0].Contacts)
	assert.Equal(t, "W1XYZ", h.cfg.Settings.Callsign)
	assert.Equal(t, []string{"K2ABC", "N3DEF"}, h.cfg.Settings.Contacts)
	s := current[*settingsScreen](h)
	assert.Equal(t, "Callsigns", settingRows[s.selected].label)
	assert.Contains(t, h.view(), "W1XYZ and 2 contacts")
}

func TestCallsEditorSplitsContacts(t *testing.T) {
	h, saves := openCalls(t, store.DefaultSettings())

	h.press("tab")
	h.typeText("k2abc, n3def  ve3ghi,")
	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Equal(t, []string{"K2ABC", "N3DEF", "VE3GHI"}, (*saves)[0].Contacts)
}

func TestCallsEditorClears(t *testing.T) {
	h, saves := openCalls(t, withCallsigns("W1XYZ", "K2ABC"))

	for range len("W1XYZ") {
		h.press("backspace")
	}
	h.typeText("   ")
	h.press("tab")
	for range len("K2ABC") {
		h.press("backspace")
	}
	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Empty(t, (*saves)[0].Callsign)
	assert.Empty(t, (*saves)[0].Contacts)
	current[*settingsScreen](h)
}

func TestCallsEditorRejects(t *testing.T) {
	for want, typed := range map[string]struct{ own, contacts string }{
		"W1/: a / needs a letter or digit on each side":       {"w1/", ""},
		"K2ABCDEFGHIJKLMNO has 17 characters, at most 16 fit": {"k2abcdefghijklmno", ""},
		`K2-ABC: "-" is not a letter, a digit or /`:           {"", "k2-abc"},
		"contact K2ABC appears twice":                         {"", "k2abc K2ABC"},
		"contact W1XYZ is your own callsign":                  {"w1xyz", "w1xyz"},
	} {
		h, saves := openCalls(t, store.DefaultSettings())
		h.typeText(typed.own)
		h.press("tab")
		h.typeText(typed.contacts)

		h.press("esc")

		assert.Equal(t, want, current[*callsScreen](h).notice)
		assert.Contains(t, h.view(), want)
		assert.Empty(t, *saves, want)
		assert.Empty(t, h.cfg.Settings.Callsign, want)
		assert.Empty(t, h.cfg.Settings.Contacts, want)
	}
}

func TestCallsEditorSaveError(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	h.store.err = errors.New("disk full")

	h.typeText("w1xyz")
	h.press("esc")

	current[*settingsScreen](h, "a failed save still leaves the editor")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	assert.Equal(t, "W1XYZ", h.cfg.Settings.Callsign, "the callsign takes effect for this run")
}

func TestCallsEditorFitsTheScreen(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	h.press("tab")
	line := "K2ABC N3DEF VE3GHI W1AB K9XYZ12QZZ"
	h.typeText(line)

	view := ansi.Strip(drawn(current[*callsScreen](h)))

	assert.Len(t, strings.Split(view, "\n"), 20)
	assert.Contains(t, view, "K9XYZ12QZZ", "the field wraps a long line and loses no character")
}

func TestTheCallsignEditorMarksItsFieldWithoutColor(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Callsigns")
	h.press("enter")
	bold := func(s string) string { return withoutColor(t, keyStyle.Render(s)) }

	view := withoutColor(t, h.app.View().Content)
	assert.Contains(t, view, bold("Your callsign"))
	assert.NotContains(t, view, bold("Contacts, one per line"))

	h.press("tab")
	view = withoutColor(t, h.app.View().Content)
	assert.NotContains(t, view, bold("Your callsign"))
	assert.Contains(t, view, bold("Contacts, one per line"))
}

func TestCallsignsFitASmallWindow(t *testing.T) {
	for _, size := range smallWindows {
		h, _ := openSettings(t, nil)
		h.cfg.Settings.Contacts = slices.Repeat([]string{"K2ABC"}, 30)
		h.selectRow("Callsigns")
		h.press("enter")
		h.resize(size[0], size[1])
		h.fits("your callsign")
		h.press("tab")
		h.fits("contacts")
		h.typeText("?")
		h.press("esc")
		h.fits("refused")
		assert.NotEmpty(t, current[*callsScreen](h).notice)
		assert.Contains(t, h.view(), "K2ABC?", "the line being typed stays in view")
		assert.Contains(t, h.view(), "Esc save and return")
	}
}

func TestALongCallsignStaysInTheWindow(t *testing.T) {
	for _, size := range [][2]int{{fullWidth, fullHeight}, {minWidth, minHeight}} {
		h, _ := openSettings(t, nil)
		h.resize(size[0], size[1])
		h.selectRow("Callsigns")
		h.press("enter")
		h.typeText(strings.Repeat("K2ABC", 20) + "XYZ")
		h.fits("a long callsign")
		assert.Contains(t, h.view(), "XYZ", "the end being typed shows")
		assert.Less(t, h.app.View().Cursor.X, size[0])
		h.press("esc")
		assert.NotEmpty(t, current[*callsScreen](h).notice)
		h.fits("refused")
	}
}

func TestTheCursorFollowsTheCallsignFields(t *testing.T) {
	for _, size := range [][2]int{{fullWidth, fullHeight}, {minWidth, minHeight}} {
		h, _ := openSettings(t, nil)
		h.resize(size[0], size[1])
		h.selectRow("Callsigns")
		h.press("enter")
		before := func() string {
			c := h.app.View().Cursor
			require.NotNil(t, c)
			return strings.TrimSpace(string([]rune(strings.Split(h.view(), "\n")[c.Y])[:c.X]))
		}
		h.typeText("W1")
		assert.Equal(t, "> W1", before())
		h.press("tab")
		h.typeText("K2")
		h.press("enter")
		h.typeText("N3D")
		assert.Regexp(t, "2 N3D$", before())
	}
}

func TestSpokenCallsignEditor(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.Contacts = []string{"K2ABC", "N3DEF"}
	h.press("o")
	for h.saidFor("down") != "Callsigns, 2 contacts." {
		require.Less(t, len(h.lines), 2*len(settingRows))
	}
	assert.Equal(t, "Callsigns. Your callsign, empty. Tab moves to the contacts. Escape saves.", h.saidFor("enter"))
	assert.Equal(t, "W, whiskey.", h.saidFor("w"))
	assert.Equal(t, "1.", h.saidFor("1"))
	assert.Equal(t, "1, deleted.", h.saidFor("backspace"))
	assert.Equal(t, "Slash.", h.saidFor("/"))
	assert.Equal(t, "Slash.", h.saidFor("left"))
	assert.Equal(t, "End.", h.saidFor("right"))
	assert.Empty(t, h.saidFor("right"))

	assert.Equal(t, "Contacts, one per line. Line 2, N 3 D E F.", h.saidFor("tab"))
	assert.Equal(t, "Line 1, K 2 A B C.", h.saidFor("up"))
	assert.Equal(t, "Line 2, empty.", h.saidFor("enter"))
	assert.Equal(t, "Line 1, K 2 A B C.", h.saidFor("backspace"))
	assert.Equal(t, "K 2 A B C W 4 X.", h.said(tea.PasteMsg{Content: "W4X"}))
	assert.Equal(t, "Tab other field. Escape save and return. Period says the last line again.", h.saidFor("?"))
	assert.Equal(t, "Space.", h.saidFor("space"))
	assert.Equal(t, "Space, deleted.", h.saidFor("backspace"))
	lines := len(h.lines)
	h.send(held("."))
	assert.Len(t, h.lines, lines, "a held Period types nothing")
	assert.Contains(t, h.saidFor("esc"), "W/", "the line says which callsign it refuses")
	assert.IsType(t, &callsScreen{}, h.app.current)
}
