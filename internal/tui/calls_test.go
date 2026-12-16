package tui

import (
	"errors"
	"fmt"
	"image/color"
	"strings"
	"testing"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

// openCalls opens the callsign editor from the settings screen with s in
// effect and saved, and records each save.
func openCalls(t *testing.T, s store.Settings) (*harness, *[]store.Settings) {
	t.Helper()
	h, saves := openSettings(t, nil)
	h.cfg.Settings, h.cfg.Saved = s, s
	h.selectRow("Callsigns")
	assert.NotNil(t, h.press("enter"), "the editor focuses its first field")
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
	for _, key := range []string{"enter", "space"} {
		h, _ := openSettings(t, nil)
		h.selectRow("Callsigns")
		view := h.app.View().Content
		assert.Contains(t, view, "Callsigns            none")
		assert.Contains(t, view, "Enter edits your callsign and your contacts'.")
		assert.Contains(t, view, "up/down select   left/right change   Enter rebind, edit or reset   Esc menu")

		assert.NotNil(t, h.press(key), key)

		view = h.app.View().Content
		assert.Contains(t, view, "Your callsign")
		assert.Contains(t, view, "Contacts, one per line")
		assert.Contains(t, view, "Letters, digits and /. Esc checks and saves both.")
		assert.Contains(t, view, "Tab other field   Esc save and return")
		assert.True(t, h.calls().own.Focused(), key)
	}
}

func TestCallsEditorFitsTheScreen(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	h.press("tab")
	line := "K2ABC N3DEF VE3GHI W1AB K9XYZ12QZZ"
	h.typeText(line)

	view := ansi.Strip(h.calls().view())

	assert.Len(t, strings.Split(view, "\n"), 20)
	assert.Contains(t, view, "K9XYZ12QZZ", "the field wraps a long line and loses no character")
}

func TestCallsEditorFollowsTheBackground(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())

	h.send(tea.BackgroundColorMsg{Color: color.White})

	c := h.calls()
	assert.Equal(t, textinput.DefaultStyles(false), c.own.Styles())
	assert.Equal(t, textarea.DefaultStyles(false), c.contacts.Styles())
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

	assert.NotNil(t, h.press("tab"), "the field gaining focus starts its cursor")
	h.send(tea.KeyReleaseMsg{Code: tea.KeyTab})
	h.send(held("tab"))
	assert.False(t, c.own.Focused())
	assert.True(t, c.contacts.Focused())

	assert.NotNil(t, h.send(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}))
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

	assert.IsType(t, &settingsScreen{}, h.app.current)
	assert.Len(t, *saves, 1)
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
	assert.IsType(t, &settingsScreen{}, h.app.current)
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

		assert.Equal(t, want, h.calls().notice)
		assert.Contains(t, h.app.View().Content, want)
		assert.Empty(t, *saves, want)
		assert.Empty(t, h.cfg.Settings.Callsign, want)
		assert.Empty(t, h.cfg.Settings.Contacts, want)
	}
}

func TestCallsEditorSaveError(t *testing.T) {
	h, _ := openCalls(t, store.DefaultSettings())
	h.cfg.SaveSettings = func(store.Settings) error { return errors.New("disk full") }

	h.typeText("w1xyz")
	h.press("esc")

	assert.IsType(t, &settingsScreen{}, h.app.current, "a failed save still leaves the editor")
	assert.Contains(t, h.app.View().Content, "settings not saved: disk full")
	assert.Equal(t, "W1XYZ", h.cfg.Settings.Callsign, "the callsign takes effect for this run")
}

var listenMyCalls = drill.Course{Kind: drill.Listen, Material: drill.MyCalls}

func TestMenuMyCallsWithoutCallsigns(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen  ‹ My calls ›       hear your callsigns, type them")
	assert.Contains(t, view, "add your callsign and contacts in settings (O)")

	h.press("l")

	assert.IsType(t, &menu{}, h.app.current)
	assert.Contains(t, h.app.View().Content, "Add your callsign or a contact in settings first: press O.")
	assert.Nil(t, h.cfg.Progress.Find(listenMyCalls))
}

func TestMenuMyCallsProgress(t *testing.T) {
	progress := seenCourses(2)
	progress.Record(listenMyCalls, koch.LCWO).Course.Recent = []bool{true, true, false}
	h := newHarness(t, progress)
	h.cfg.Settings = withCallsigns("W1XYZ", "K2ABC")
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	h.cfg.Settings.Materials.Send = drill.MyCalls

	view := ansi.Strip(h.app.View().Content)

	assert.Contains(t, view, "W1XYZ and 1 contact  (last 3: 66%)")
	assert.Contains(t, view, "W1XYZ and 1 contact  (no answers yet)", "Send keeps a course of its own")
}

func TestListenMyCallsRun(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Callsign = "W1XYZ"
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	h.press("l")
	h.advance()
	d := h.drill()
	var intros string
	for d.phase == phaseIntro {
		intros += d.prompt.Symbol.Text
		h.advance()
	}
	assert.Equal(t, "W1XYZ", intros, "each character comes in before the callsign")
	require.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, "W1XYZ", sentText(d))
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen · My calls   callsigns   0/50")
	assert.NotContains(t, view, "level")

	h.typeText("W1XYZ")
	h.ended()
	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Nil(t, cmd, "the feedback waits for Enter")
	assert.Contains(t, ansi.Strip(h.app.View().Content), "Enter next   Esc pause")
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["listen:mycalls"].Course.Recent)
	assert.NotContains(t, progress.Modes, "listen")
}

func TestListenMyCallsIntroducesMidSession(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "W1XYZ", []string{"K2ABC"}
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	h.cfg.Settings.Session = 12
	h.press("l")
	h.advance()
	d := h.drill()

	var intros string
	calls := map[string]bool{}
	for range 12 {
		for d.phase == phaseIntro {
			intros += d.prompt.Symbol.Text
			h.advance()
		}
		require.Equal(t, phasePrompt, d.phase)
		call := sentText(d)
		for _, r := range call {
			assert.Contains(t, intros, string(r), "%c comes in before %s", r, call)
		}
		calls[call] = true
		h.typeText(call)
		h.ended()
		h.press("enter")
		require.Equal(t, phaseFeedback, d.phase)
		h.nextItem()
	}

	assert.Len(t, calls, 2, "both callsigns came up")
	assert.ElementsMatch(t, []rune("W1XYZK2ABC"), []rune(intros), "each character came in once")
	assert.IsType(t, &results{}, h.app.current)
}

func TestSendMyCallsRun(t *testing.T) {
	h := newHarness(t, seenCourses(41, sendCharacters))
	h.cfg.Settings.Callsign = "W1XYZ"
	h.cfg.Settings.Materials.Send = drill.MyCalls
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, phasePrompt, d.phase, "the send characters course met every character")
	require.Equal(t, "W1XYZ", sentText(d))
	assert.Contains(t, ansi.Strip(h.app.View().Content), "key the callsign shown")

	h.keyItem("W1XYZ", 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a right callsign ends on its own")
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["send:mycalls"].Course.Recent)
	assert.Empty(t, progress.Modes["send"].Course.Recent)
	assert.Contains(t, progress.Modes["send"].Rhythms, keyer.Straight, "the rhythm lives on the characters course")
}

func TestMyCallsResults(t *testing.T) {
	h := newHarness(t, seenCourses(41, listenCharacters))
	h.cfg.Settings.Callsign = "W1XYZ"
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	h.cfg.Settings.Session = 1
	h.press("l")
	h.advance()
	d := h.drill()
	require.Equal(t, phasePrompt, d.phase)
	h.typeText("W1XYZ")
	h.ended()
	h.press("enter")

	h.nextItem()

	require.IsType(t, &results{}, h.app.current)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen · My calls session")
	assert.Contains(t, view, "1 callsign, 1 copied right (100%)")
	assert.Contains(t, view, "W1XYZ  (last 1: 100%)")
	assert.NotContains(t, view, "level")
}
