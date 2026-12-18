package tui

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// openSettings opens the settings screen and records each save.
func openSettings(t *testing.T, progress *store.File) (*harness, *[]store.Settings) {
	t.Helper()
	h := newHarness(t, progress)
	var saves []store.Settings
	h.cfg.SaveSettings = func(s store.Settings) error {
		saves = append(saves, s)
		return nil
	}
	h.press("o")
	current[*settingsScreen](h)
	return h, &saves
}

// selectRow moves the cursor to the row labeled label.
func (h *harness) selectRow(label string) {
	h.t.Helper()
	for range settingRows {
		s := current[*settingsScreen](h)
		if settingRows[s.selected].label == label {
			return
		}
		h.press("down")
	}
	require.FailNow(h.t, "no settings row "+label)
}

// selectScope moves the selected reset row to the scope labeled label.
func (h *harness) selectScope(label string) {
	h.t.Helper()
	s := current[*settingsScreen](h)
	scopes := settingRows[s.selected].scopes()
	for range scopes {
		if scopeLabel(scopes[s.scope]) == label {
			return
		}
		h.press("right")
	}
	require.FailNow(h.t, "no scope "+label)
}

func TestSettingsShowsCurrentValues(t *testing.T) {
	h, _ := openSettings(t, nil)
	view := h.view()
	for _, want := range []string{
		"Character speed      20 WPM",
		"Farnsworth speed     off",
		"Tone                 600 Hz",
		"Volume               40%",
		"Answers per session  50",
		"Pause after correct  0.5 s",
		"Keyer                straight key",
		"Straight key         Space",
		"Dit paddle           [",
		"Reset all progress",
	} {
		assert.Contains(t, view, want)
	}
	h.press("esc")
	current[*menu](h)
}

func TestSettingsAdjustSavesAtOnce(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.press("right")
	h.press("l")
	assert.InDelta(t, 22, h.cfg.Settings.WPM, 0)
	require.Len(t, *saves, 2)
	assert.InDelta(t, 22, (*saves)[1].WPM, 0)
	assert.Contains(t, h.view(), "22 WPM")

	h.press("left")
	assert.InDelta(t, 21, h.cfg.Settings.WPM, 0)
}

func TestSettingsKeepFlagOverridesOutOfTheFile(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run
	h.selectRow("Volume")
	h.press("right")
	require.Len(t, *saves, 1)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed stays out of the file")
	assert.InDelta(t, 0.45, (*saves)[0].Volume, 1e-9)

	h.selectRow("Character speed")
	h.press("right")
	assert.InDelta(t, 31, (*saves)[1].WPM, 0, "an edited setting saves its new value")
}

func TestCarryCoversEverySetting(t *testing.T) {
	before := store.DefaultSettings()
	typ := reflect.TypeFor[store.Settings]()
	version, _ := typ.FieldByName("Version")
	var paths [][]int
	for _, path := range leafFields(typ, nil) {
		f := typ.FieldByIndex(path)
		require.True(t, f.IsExported(), "carry cannot reach the unexported %s", f.Name)
		if !slices.Equal(path, version.Index) {
			paths = append(paths, path)
		}
	}
	// file differs from before in every setting, as the file differs from
	// the settings in effect when a flag overrides each of them.
	file := before
	for _, path := range paths {
		changeField(t, field(&file, path))
	}
	for _, path := range paths {
		name := typ.FieldByIndex(path).Name
		after := before
		changeField(t, field(&after, path))

		saved := before
		carry(&saved, before, after)
		assert.Equal(t, after, saved, "carry copies a change to %s", name)
		if v := field(&saved, path); v.Kind() == reflect.Slice {
			assert.NotEqual(t, field(&after, path).Pointer(), v.Pointer(), "carry clones %s", name)
		}

		saved = file
		want := file
		field(&want, path).Set(field(&after, path))
		carry(&saved, before, after)
		assert.Equal(t, want, saved, "carry copies nothing but %s", name)
	}
}

func field(s *store.Settings, path []int) reflect.Value {
	return reflect.ValueOf(s).Elem().FieldByIndex(path)
}

// leafFields returns the index path of each field of typ that is not itself
// a struct, descending into those that are.
func leafFields(typ reflect.Type, prefix []int) [][]int {
	var out [][]int
	for i := range typ.NumField() {
		path := append(slices.Clone(prefix), i)
		if f := typ.Field(i); f.Type.Kind() == reflect.Struct {
			out = append(out, leafFields(f.Type, path)...)
		} else {
			out = append(out, path)
		}
	}
	return out
}

// changeField sets v to a value that differs from the one it holds.
func changeField(t *testing.T, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.Float64:
		v.SetFloat(v.Float() + 1)
	case reflect.Int:
		v.SetInt(v.Int() + 1)
	case reflect.String:
		v.SetString(v.String() + "x")
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Slice:
		v.Set(reflect.Append(v, reflect.Zero(v.Type().Elem())))
	default:
		require.FailNow(t, "changeField cannot change a "+v.Type().String())
	}
}

func TestCarryCopiesCallsigns(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run

	notice, applied := h.cfg.change(func(s *store.Settings) { s.Callsign, s.Contacts = "W1XYZ", []string{"K2ABC"} })

	assert.Empty(t, notice)
	assert.True(t, applied)
	require.Len(t, *saves, 1)
	assert.Equal(t, "W1XYZ", (*saves)[0].Callsign)
	assert.Equal(t, []string{"K2ABC"}, (*saves)[0].Contacts)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed stays out of the file")
	assert.Equal(t, "W1XYZ", h.cfg.Settings.Callsign)

	h.cfg.Settings.Contacts[0] = "N3DEF"
	assert.Equal(t, []string{"K2ABC"}, h.cfg.Saved.Contacts, "the saved contacts share no array with those in effect")
}

func TestChangeAppliesBeforeAToneError(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.sound.toneErr = errors.New("device gone")

	notice, applied := h.cfg.change(func(s *store.Settings) { s.Tone = 700 })

	assert.Equal(t, "device gone", notice)
	assert.True(t, applied)
	assert.InDelta(t, 700, h.cfg.Settings.Tone, 0)
	assert.Len(t, *saves, 1)
}

func TestSettingsToneChangePlaysASample(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Tone")
	h.press("right")
	assert.Equal(t, [][2]float64{{610, 0.4}}, h.sound.tones)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, toneSample, h.sound.plays[0].spans)

	h.selectRow("Answers per session")
	h.press("right")
	assert.Len(t, h.sound.plays, 1, "other settings play nothing")
}

func TestSettingsSteps(t *testing.T) {
	s := store.DefaultSettings()
	stepFWPM(&s, -1)
	assert.Zero(t, s.FWPM)
	stepFWPM(&s, 1)
	assert.InDelta(t, 5, s.FWPM, 0)
	stepFWPM(&s, -1)
	assert.Zero(t, s.FWPM, "a step down from 5 WPM turns Farnsworth off")
	s.FWPM = 19
	stepFWPM(&s, 1)
	assert.InDelta(t, 19, s.FWPM, 0, "Farnsworth stays below the character speed")
	stepWPM(&s, -1)
	assert.Zero(t, s.FWPM, "lowering the character speed to the Farnsworth speed turns it off")

	s.WPM = 60
	stepWPM(&s, 1)
	assert.InDelta(t, 60, s.WPM, 0)
	s.WPM, s.FWPM = 5, 0
	stepWPM(&s, -1)
	assert.InDelta(t, 5, s.WPM, 0)

	s.Tone = 3000
	stepTone(&s, 1)
	assert.InDelta(t, 3000, s.Tone, 0)
	s.Tone = 100
	stepTone(&s, -1)
	assert.InDelta(t, 100, s.Tone, 0)
	s.Tone = 605
	stepTone(&s, -1)
	assert.InDelta(t, 600, s.Tone, 0)

	s.Volume = 1
	stepVolume(&s, 1)
	assert.InDelta(t, 1, s.Volume, 0)
	for range 25 {
		stepVolume(&s, -1)
	}
	assert.Zero(t, s.Volume)

	s.Session = 3
	stepSession(&s, 1)
	assert.Equal(t, 5, s.Session)
	s.Session = 52
	stepSession(&s, -1)
	assert.Equal(t, 50, s.Session)
	stepSession(&s, 1)
	assert.Equal(t, 55, s.Session)
	s.Session = 500
	stepSession(&s, 1)
	assert.Equal(t, 500, s.Session)
	s.Session = 5
	stepSession(&s, -1)
	assert.Equal(t, 5, s.Session)

	s.PauseMS = 0
	stepPause(&s, -1)
	assert.Zero(t, s.PauseMS)
	s.PauseMS = 250
	stepPause(&s, 1)
	assert.Equal(t, 300, s.PauseMS)
	s.PauseMS = 3000
	stepPause(&s, 1)
	assert.Equal(t, 3000, s.PauseMS)

	s.Keyer = keyer.Tap
	stepKeyer(&s, 1)
	assert.Equal(t, keyer.Straight, s.Keyer)
	stepKeyer(&s, -1)
	assert.Equal(t, keyer.Tap, s.Keyer)
}

func TestSettingsKeyerOffersEveryKind(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.releases = false
	h.selectRow("Keyer")
	h.press("right")
	assert.Equal(t, keyer.IambicA, h.cfg.Settings.Keyer, "the choice saves for terminals that send releases")
	assert.Contains(t, h.view(), "iambic A  (tap paddle here: no key releases)")
	assert.Equal(t, keyer.IambicA, (*saves)[0].Keyer)
}

func TestBindingConflictNamesOnlyReservedKeysAndClashes(t *testing.T) {
	s := store.DefaultSettings()
	for _, r := range settingRows {
		if r.bind == nil {
			continue
		}
		assert.Empty(t, bindingConflict(s, r, ""), "%s: an empty key name is no clash; Validate's own message refuses it", r.label)
		assert.Equal(t, "tab controls the drills. Choose another key.", bindingConflict(s, r, "tab"), r.label)
	}
}

func TestSettingsRebind(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Dit paddle")
	h.press("enter")
	assert.Contains(t, h.view(), "Press the new key for dit paddle. Esc cancels.")
	h.press("z")
	assert.Equal(t, "z", h.cfg.Settings.DitKey)
	require.Len(t, *saves, 1)
	assert.Contains(t, h.view(), "Dit paddle           z")

	h.press("enter")
	h.press("esc")
	assert.Equal(t, "z", h.cfg.Settings.DitKey, "Esc cancels the rebind")
	current[*settingsScreen](h, "and stays on the screen")

	h.press("enter")
	h.press("]")
	assert.Equal(t, "z", h.cfg.Settings.DitKey)
	assert.Contains(t, h.view(), "] is the dah paddle. Choose another key.")

	h.selectRow("Dah paddle")
	h.press("enter")
	h.press("z")
	assert.Contains(t, h.view(), "z is the dit paddle. Choose another key.")

	h.press("enter")
	h.press("tab")
	assert.Contains(t, h.view(), "tab controls the drills. Choose another key.")
	assert.Equal(t, "]", h.cfg.Settings.DahKey)

	h.selectRow("Straight key")
	h.press("enter")
	h.press("z")
	assert.Equal(t, "z", h.cfg.Settings.StraightKey, "the straight key may share a paddle's key")
	assert.Len(t, *saves, 2)
}

func TestSettingsResetNeedsConfirmation(t *testing.T) {
	progress := seen(4, drill.Listen, drill.Read, drill.Send)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset send progress")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset send progress? Y resets, any other key cancels.")
	h.press("n")
	assert.Contains(t, h.view(), "Reset canceled.")
	assert.Contains(t, progress.Modes, "send")
	assert.Zero(t, h.saves)

	h.press("enter")
	h.press("y")
	assert.NotContains(t, progress.Modes, "send")
	assert.Contains(t, progress.Modes, "listen")
	assert.Equal(t, 1, h.saves)
	assert.Contains(t, h.view(), "Send progress reset.")

	progress.Profile().StraightDit = 100 * ms
	h.selectRow("Reset all progress")
	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Modes)
	assert.Nil(t, progress.Keying)
	assert.Contains(t, h.view(), "All progress reset.")

	h.press("esc")
	assert.Contains(t, h.view(), "level 2 of 41")
}

func TestSettingsResetOneListenMaterial(t *testing.T) {
	progress := seenCourses(4, listenGroups)
	progress.Record(listenCharacters)
	progress.Record(readCharacters)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset listen progress")
	assert.Contains(t, h.view(), "Reset listen progress  ‹ All ›")

	h.press("left")
	assert.Contains(t, h.view(), "‹ Abbreviations ›", "left wraps around")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Q-codes ›")
	h.press("left")
	assert.Contains(t, h.view(), "‹ My calls ›")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Callsigns ›")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Words ›")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Prosigns ›")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Groups ›")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset listen groups progress? Y resets")
	h.press("y")

	assert.ElementsMatch(t, []string{"listen", "read"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Listen groups progress reset.")
	assert.Equal(t, 1, h.saves)

	h.press("right")
	assert.Contains(t, h.view(), "‹ Prosigns ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ Words ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ Callsigns ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ My calls ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ Q-codes ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ Abbreviations ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ All ›")
	h.press("right")
	h.press("enter")
	h.press("y")
	assert.Equal(t, []string{"read"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Listen characters progress reset.")
}

func TestSettingsResetReportsAFailedSave(t *testing.T) {
	h, _ := openSettings(t, seen(2, drill.Listen))
	h.cfg.Save = func(*store.File) error { return errors.New("disk full") }
	h.selectRow("Reset listen progress")
	h.press("enter")
	h.press("y")

	assert.Contains(t, h.view(), "progress not saved: disk full")
	assert.NotContains(t, h.view(), "progress reset.")
}

func TestSettingsResetNamesQCodes(t *testing.T) {
	progress := vocabularyProgress(listenQCodes)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset listen progress")
	h.selectScope("Q-codes")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset listen Q-codes progress? Y resets")
	h.press("y")
	assert.Contains(t, h.view(), "Listen Q-codes progress reset.")
	assert.Equal(t, []string{"listen"}, slices.Collect(maps.Keys(progress.Modes)))
}

func TestSettingsResetListenWords(t *testing.T) {
	progress := seenCourses(8, listenGroups, listenWords)
	progress.Record(listenCharacters)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset listen progress")
	h.selectScope("Words")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset listen words progress? Y resets")
	h.press("y")

	assert.ElementsMatch(t, []string{"listen", "listen:groups"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Listen words progress reset.")
}

func TestSettingsResetOfOneSendCourseKeepsTheKeying(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords)
	profile := progress.Profile()
	profile.StraightDit = 100 * ms
	h, _ := openSettings(t, progress)
	h.selectRow("Reset send progress")
	h.selectScope("Characters")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset send characters progress? Y resets")
	h.press("y")

	assert.Equal(t, []string{"send:words"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Same(t, profile, progress.Keying, "the keying belongs to the learner")
	assert.Equal(t, 100*ms, progress.Keying.StraightDit)
}

func TestSettingsResetOfAllSendForgetsTheKeying(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords, listenCharacters)
	progress.Profile().StraightDit = 100 * ms
	h, _ := openSettings(t, progress)
	h.selectRow("Reset send progress")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset send progress? Y resets")
	h.press("y")

	assert.Equal(t, []string{"listen"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Nil(t, progress.Keying)
	assert.Equal(t, 1, h.saves)
}

func TestResetScopesFollowTheMenu(t *testing.T) {
	rows := 0
	for _, r := range settingRows {
		if !r.isReset() || r.reset == "" || len(drill.Offers(r.reset)) < 2 {
			assert.Nil(t, r.scopes(), r.label)
			continue
		}
		rows++
		assert.Equal(t, append([]drill.Material{""}, drill.Offers(r.reset)...), r.scopes(), r.label)
	}
	assert.Equal(t, 3, rows, "listen, flash and send offer scopes")
}

func TestSettingsResetSendProsigns(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendProsigns)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset send progress")
	h.selectScope("Prosigns")
	assert.Equal(t, 3, current[*settingsScreen](h).scope, "after All, Characters and Groups")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset send prosigns progress? Y resets")
	h.press("y")

	assert.Equal(t, []string{"send"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Send prosigns progress reset.")
}

func TestSettingsResetRowScopeStartsAtAll(t *testing.T) {
	progress := seenCourses(4, flashGroups)
	progress.Record(flashCharacters)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset all progress")
	assert.NotContains(t, h.view(), "‹", "a row over every skill offers no choice")
	h.selectRow("Reset flash progress")
	h.press("right")
	h.press("down")
	assert.Contains(t, h.view(), "> Reset send progress  ‹ All ›", "the next row starts at All")
	h.press("up")
	assert.Contains(t, h.view(), "> Reset flash progress  ‹ All ›", "and so does a row left on another scope")
	h.press("down")
	h.press("right")
	for range len(settingRows) - 1 {
		h.press("down")
	}
	assert.Contains(t, h.view(), "‹ All ›", "down all the way around")
	h.press("right")
	for range len(settingRows) {
		h.press("up")
	}
	assert.Contains(t, h.view(), "‹ All ›", "up all the way around")

	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Modes)
	assert.Contains(t, h.view(), "Flash progress reset.")
}

func TestSettingsSaveError(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.cfg.SaveSettings = func(store.Settings) error { return errors.New("disk full") }
	h.press("right")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	assert.InDelta(t, 21, h.cfg.Settings.WPM, 0, "the change still applies to this run")
}

func TestSettingsTogglesTheUpdateCheck(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run
	h.selectRow("Check for updates")
	assert.Contains(t, h.view(), "> Check for updates    on")
	assert.Contains(t, h.view(), "Left and right turn it on or off. morse asks GitHub when it starts.")

	h.press("right")

	assert.False(t, h.cfg.Settings.UpdateCheck)
	assert.Contains(t, h.view(), "> Check for updates    off")
	require.Len(t, *saves, 1)
	assert.False(t, (*saves)[0].UpdateCheck)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed stays out of the file")

	h.press("left")
	assert.True(t, h.cfg.Settings.UpdateCheck)
	require.Len(t, *saves, 2)
	assert.True(t, (*saves)[1].UpdateCheck)
}

func TestSettingsFitTheScreen(t *testing.T) {
	h, _ := openSettings(t, nil)

	assert.LessOrEqual(t, len(strings.Split(h.view(), "\n")), 24)
}

func TestSettingsResetFlashGroups(t *testing.T) {
	progress := seenCourses(4, flashCharacters, flashGroups)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset flash progress")
	h.press("left")
	assert.Contains(t, h.view(), "Reset flash progress  ‹ Groups ›")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset flash groups progress? Y resets")
	h.press("y")
	assert.Equal(t, []string{"flash"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Flash groups progress reset.")
}

func TestSettingsResetFlashScopes(t *testing.T) {
	progress := seenCourses(4, flashCharacters, flashGroups)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset flash progress")
	h.press("right")
	assert.Contains(t, h.view(), "Reset flash progress  ‹ Characters ›")
	h.press("enter")
	h.press("y")
	assert.Equal(t, []string{"flash:groups"}, slices.Collect(maps.Keys(progress.Modes)), "the characters scope keeps the groups")

	h.press("left")
	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Modes, "All clears the groups too")
}

func TestSettingsResetReadKeepsFlash(t *testing.T) {
	progress := seenCourses(4, readCharacters, flashCharacters, flashGroups)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset read progress")
	h.press("right")
	assert.NotContains(t, h.view(), "‹", "Read has one material, so the row offers no choice")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset read progress? Y resets")
	h.press("y")

	assert.ElementsMatch(t, []string{"flash", "flash:groups"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Read progress reset.")
}

func TestFarnsworthShowsOnlyWhenItStretchesTheGaps(t *testing.T) {
	for fwpm, shown := range map[float64]bool{0: false, 10: true, 15: true, 20: false} {
		h := newHarness(t, nil)
		h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 20, fwpm
		if shown {
			assert.Contains(t, h.view(), fmt.Sprintf("20 WPM, Farnsworth %v WPM", fwpm), "the menu at FWPM %v", fwpm)
			assert.Equal(t, fmt.Sprintf("%v WPM", fwpm), farnsworthValue(h.cfg), "the settings row at FWPM %v", fwpm)
		} else {
			assert.NotContains(t, h.view(), "Farnsworth", "the menu at FWPM %v", fwpm)
			assert.Equal(t, "off", farnsworthValue(h.cfg), "the settings row at FWPM %v", fwpm)
		}
	}
}
