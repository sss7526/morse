package tui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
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
	require.IsType(t, &callsScreen{}, h.app.current)
	return h, saves
}

func (h *harness) calls() *callsScreen {
	h.t.Helper()
	c, ok := h.app.current.(*callsScreen)
	require.True(h.t, ok, "current screen is %T", h.app.current)
	return c
}

func withCallsigns(own string, contacts ...string) store.Settings {
	s := store.DefaultSettings()
	s.Callsign, s.Contacts = own, contacts
	return s
}

func TestSettingsOpensTheCallsignEditor(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Callsigns")
	view := h.app.View().Content
	assert.Contains(t, view, "Callsigns            none")
	assert.Contains(t, view, "Enter edits your callsign and your contacts'.")

	h.press("enter")

	view = h.app.View().Content
	assert.Contains(t, view, "Your callsign")
	assert.Contains(t, view, "Contacts, one per line")
	assert.Contains(t, view, "Tab other field   Esc save and return")
	assert.True(t, h.calls().own.Focused())
}

func TestCallsignsValue(t *testing.T) {
	for want, s := range map[string]store.Settings{
		"none":                 withCallsigns(""),
		"W1XYZ":                withCallsigns("W1XYZ"),
		"W1XYZ and 1 contact":  withCallsigns("W1XYZ", "K2ABC"),
		"W1XYZ and 4 contacts": withCallsigns("W1XYZ", "K2ABC", "N3DEF", "VE3GHI", "G4JKL"),
		"3 contacts":           withCallsigns("", "K2ABC", "N3DEF", "VE3GHI"),
	} {
		assert.Equal(t, want, callsValue(&Config{Settings: s}))
	}
}

func TestCallsEditorShowsTheSavedCallsigns(t *testing.T) {
	h, _ := openCalls(t, withCallsigns("W1XYZ", "K2ABC", "N3DEF"))

	c := h.calls()
	assert.Equal(t, "W1XYZ", c.own.Value())
	assert.Equal(t, "K2ABC\nN3DEF", c.contacts.Value())
	view := h.app.View().Content
	assert.Contains(t, view, "W1XYZ")
	assert.Contains(t, view, "K2ABC")
	assert.Contains(t, view, "N3DEF")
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
	s, ok := h.app.current.(*settingsScreen)
	require.True(t, ok, "current screen is %T", h.app.current)
	assert.Equal(t, "Callsigns", settingRows[s.selected].label)
	assert.Contains(t, h.app.View().Content, "W1XYZ and 2 contacts")
}

func TestCallsEditorTabSwitchesFields(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	c := h.calls()

	h.press("tab")
	assert.False(t, c.own.Focused())
	assert.True(t, c.contacts.Focused())

	h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	assert.True(t, c.own.Focused())
	assert.False(t, c.contacts.Focused())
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
	h.press("tab")
	for range len("K2ABC") {
		h.press("backspace")
	}
	h.press("esc")

	require.Len(t, *saves, 1)
	assert.Empty(t, (*saves)[0].Callsign)
	assert.Empty(t, (*saves)[0].Contacts)
	assert.IsType(t, &settingsScreen{}, h.app.current)
}

func TestCallsEditorRejects(t *testing.T) {
	for want, typed := range map[string]struct{ own, contacts string }{
		"W1/: a / needs a letter or digit on each side": {"w1/", ""},
		`K2-ABC: "-" is not a letter, a digit or /`:     {"", "k2-abc"},
		"contact K2ABC appears twice":                   {"", "k2abc K2ABC"},
		"contact W1XYZ is your own callsign":            {"w1xyz", "w1xyz"},
	} {
		h, saves := openCalls(t, store.DefaultSettings())
		h.typeText(typed.own)
		h.press("tab")
		h.typeText(typed.contacts)

		h.press("esc")

		assert.Equal(t, want, h.calls().notice)
		assert.Contains(t, h.app.View().Content, want)
		assert.Empty(t, *saves, want)
		assert.Empty(t, h.cfg.Settings.Callsign, want)
		assert.Empty(t, h.cfg.Settings.Contacts, want)
	}
}

func TestCallsEditorLimitsYourCallsign(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())

	h.typeText("K2ABCDEFGHIJKLMNO")

	assert.Equal(t, "K2ABCDEFGHIJKLMN", h.calls().own.Value())
}

func TestCallsEditorSaveError(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	h.cfg.SaveSettings = func(store.Settings) error { return errors.New("disk full") }

	h.typeText("w1xyz")
	h.press("esc")

	assert.Equal(t, "settings not saved: disk full", h.calls().notice)
	assert.Contains(t, h.app.View().Content, "settings not saved: disk full")
}
