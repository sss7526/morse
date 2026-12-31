package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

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

func TestTheSendSpeedIsSaved(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Send speed")
	h.press("left")

	assert.Contains(t, h.view(), "Send speed           19 WPM")
	assert.InDelta(t, 19, (*saves)[0].SendWPM, 0)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0)
}

func TestTheFlashSpeedIsSaved(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Flash speed")
	assert.Contains(t, h.view(), "Flash speed          8 WPM")
	h.press("left")

	assert.Contains(t, h.view(), "Flash speed          7 WPM")
	assert.InDelta(t, 7, (*saves)[0].FlashWPM, 0)
	for range store.MaxFlashWPM {
		h.press("left")
	}
	assert.InDelta(t, store.MinFlashWPM, h.cfg.Settings.FlashWPM, 0)
	for range store.MaxFlashWPM {
		h.press("right")
	}
	assert.InDelta(t, store.MaxFlashWPM, h.cfg.Settings.FlashWPM, 0)
}

func TestSettingsKeepFlagOverridesOutOfTheFile(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run
	h.selectRow("Volume")
	h.press("right")
	require.Len(t, *saves, 1)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed goes unsaved")
	assert.InDelta(t, 0.45, (*saves)[0].Volume, 1e-9)

	h.selectRow("Character speed")
	h.press("right")
	assert.InDelta(t, 31, (*saves)[1].WPM, 0, "an edited setting saves its new value")
}

func TestSettingsSaveError(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.store.err = errors.New("disk full")
	h.press("right")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	assert.InDelta(t, 21, h.cfg.Settings.WPM, 0, "the change still applies to this run")

	h.press("down")
	assert.NotContains(t, h.view(), "not saved", "the next key clears the notice")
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

func TestSettingsNoiseChangePlaysASample(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Noise")
	h.press("right")

	assert.Contains(t, h.view(), "> Noise                25%")
	assert.InDelta(t, 0.25, (*saves)[0].Noise, 0)
	assert.InDelta(t, 0.25, h.sound.noise(), 0)
	assert.Equal(t, []play{{toneSample, noiseLead}}, h.sound.plays, "the tone comes in under the hiss")
	first, due, ok := lastTick[noiseOverMsg](h)
	require.True(t, ok)
	assert.Equal(t, noiseSample, due.Sub(h.now))

	stops := h.sound.stops
	h.press("right")
	assert.Greater(t, h.sound.stops, stops, "the first sample's tone does not delay the second's")
	h.send(first)
	assert.InDelta(t, 0.5, h.sound.noise(), 0, "the first sample's end leaves the second playing")
	second, _, _ := lastTick[noiseOverMsg](h)
	h.send(second)
	assert.Zero(t, h.sound.noise())

	h.selectRow("Volume")
	h.press("right")
	assert.Zero(t, h.sound.noise(), "a volume change plays the tone alone")
}

func TestSettingsNoiseAtItsEndPlaysNothing(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Noise")
	h.press("left")
	assert.Empty(t, h.sound.plays)
	assert.Empty(t, h.sound.noises)
}

func TestLeavingTheSettingsStopsTheNoise(t *testing.T) {
	for name, leave := range map[string]func(h *harness){
		"for the menu": func(h *harness) { h.press("esc") },
		"for the callsigns": func(h *harness) {
			h.selectRow("Callsigns")
			h.press("enter")
		},
		"for the resets": func(h *harness) {
			h.selectRow("Reset progress")
			h.press("enter")
		},
	} {
		t.Run(name, func(t *testing.T) {
			h, _ := openSettings(t, nil)
			h.selectRow("Noise")
			h.press("right")
			stops := h.sound.stops

			leave(h)

			_, stayed := h.app.current.(*settingsScreen)
			assert.False(t, stayed)
			assert.Zero(t, h.sound.noise())
			assert.Greater(t, h.sound.stops, stops, "the tone still to come is dropped")
		})
	}
}

func TestTheTimeToAnswerSteps(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Time to answer")
	assert.Contains(t, h.view(), "> Time to answer       off")
	for _, want := range []string{"5 s", "3 s", "2 s", "1.5 s", "1 s", "1 s"} {
		h.press("right")
		assert.Regexp(t, `> Time to answer       `+want+`\s*\n`, h.view())
	}
	assert.Equal(t, 1000, (*saves)[5].AnswerMS)
	for _, want := range []string{"1.5 s", "2 s", "3 s", "5 s", "off", "off"} {
		h.press("left")
		assert.Regexp(t, `> Time to answer       `+want+`\s*\n`, h.view())
	}

	between := store.Settings{AnswerMS: 2500}
	stepAnswerTime(&between, 1)
	assert.Equal(t, 2000, between.AnswerMS)
	between.AnswerMS = 2500
	stepAnswerTime(&between, -1)
	assert.Equal(t, 3000, between.AnswerMS)
	between.AnswerMS = 700
	stepAnswerTime(&between, 1)
	assert.Equal(t, 700, between.AnswerMS, "a flag's shorter time stays")
	between.AnswerMS = 8000
	stepAnswerTime(&between, -1)
	assert.Zero(t, between.AnswerMS)
}

func TestTheTimeToAnswerRowShowsTheLearnersOwn(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Time to answer")
	assert.NotContains(t, h.view(), "You answer in")

	var a store.CharAnswer
	a.Char, a.Correct, a.Response = "K", true, 1800*ms
	h.store.chars = map[drill.Course][]store.CharAnswer{listenCharacters: {a}}
	h.send(current[*settingsScreen](h).init()())

	assert.Contains(t, h.view(), "You answer in 1.8 s in Listen")
	h.selectRow("Colors")
	assert.NotContains(t, h.view(), "You answer in")
}

func TestTheColorsChangeAtOnce(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Colors")
	assert.Contains(t, h.view(), "> Colors               standard")
	standard := h.app.View().Content

	h.press("right")

	assert.Contains(t, h.view(), "> Colors               protanopia and deuteranopia")
	assert.Equal(t, store.RedGreenColors, (*saves)[0].Colors)
	assert.Equal(t, palettes[store.RedGreenColors].dark.accent, titleStyle.GetForeground())

	h.press("left")
	assert.Equal(t, standard, h.app.View().Content)
	h.press("left")
	assert.Equal(t, store.TerminalColors, h.cfg.Settings.Colors, "the modes go round")
}

func TestTheColorsRowShowsASample(t *testing.T) {
	h, _ := openSettings(t, nil)
	const sample = "heading   right   wrong   hint"
	assert.NotContains(t, h.view(), sample)

	h.selectRow("Colors")
	assert.Contains(t, h.view(), sample)
	standard := colorSample()
	assert.Contains(t, h.app.View().Content, standard)

	h.press("right")
	assert.NotEqual(t, standard, colorSample())
	assert.Contains(t, h.app.View().Content, colorSample(), "in the mode's colors")

	h.store.err = errors.New("disk full")
	h.press("right")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	assert.NotContains(t, h.view(), sample, "a notice takes its place")
}

func TestSettingsKeyerOffersEveryKind(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.releases = false
	h.selectRow("Keyer")
	h.press("right")
	assert.Equal(t, keyer.IambicA, h.cfg.Settings.Keyer, "the choice saves for terminals that send releases")
	assert.Contains(t, h.view(), "iambic A  (tap paddle in this terminal)")
	assert.Equal(t, keyer.IambicA, (*saves)[0].Keyer)
}

func TestTheScreenReaderSettingWaitsForTheNextStart(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.selectRow("Screen reader")
	assert.Contains(t, h.view(), "> Screen reader        off")
	h.press("right")
	assert.Contains(t, h.view(), "> Screen reader        on from the next start")
	require.Len(t, *saves, 1)
	assert.True(t, (*saves)[0].ScreenReader)
}

func TestSettingsTogglesTheUpdateCheck(t *testing.T) {
	h, saves := openSettings(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run
	h.selectRow("Check for updates")
	assert.Contains(t, h.view(), "> Check for updates    on")

	h.press("right")

	assert.False(t, h.cfg.Settings.UpdateCheck)
	assert.Contains(t, h.view(), "> Check for updates    off")
	require.Len(t, *saves, 1)
	assert.False(t, (*saves)[0].UpdateCheck)
	assert.InDelta(t, 20, (*saves)[0].WPM, 0, "the flag's speed goes unsaved")

	h.press("left")
	assert.True(t, h.cfg.Settings.UpdateCheck)
	require.Len(t, *saves, 2)
	assert.True(t, (*saves)[1].UpdateCheck)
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

func TestSettingsReturnToTheMenuTheyOpenedFrom(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("down")
	h.press("o")
	h.press("esc")
	assert.Equal(t, 2, current[*menu](h).selected)
}

func TestSettingsIgnoreHeldKeysButTheArrows(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Dit paddle")
	h.press("enter")
	h.send(held("down"))
	assert.Equal(t, "[", h.cfg.Settings.DitKey, "a held key is no new binding")
	h.press("esc")

	h.selectRow("Tone")
	h.send(held("up"))
	assert.Equal(t, "Flash speed", settingRows[current[*settingsScreen](h).selected].label)
	h.send(held("esc"))
	current[*settingsScreen](h)
}

func TestSettingsShowsCurrentValues(t *testing.T) {
	h, _ := openSettings(t, nil)
	view := h.view()
	for _, want := range []string{
		"Character speed      20 WPM",
		"Farnsworth speed     off",
		"Send speed           same as character speed",
		"Flash speed          8 WPM",
		"Tone                 600 Hz",
		"Volume               40%",
		"Noise                off",
		"Answers per session  50",
		"Pause after correct  0.5 s",
		"Keyer                straight key",
		"Straight key         Space",
		"Dit paddle           [",
		"Reset progress",
	} {
		assert.Contains(t, view, want)
	}
	h.press("esc")
	current[*menu](h)
}

func TestSettingsKeepTheirSize(t *testing.T) {
	h, _ := openSettings(t, nil)
	fits := func(what string) {
		t.Helper()
		width, height := lipgloss.Size(h.view())
		assert.Equal(t, statusWidth, width, what)
		assert.Equal(t, 24, height, what)
	}
	for _, r := range settingRows {
		h.selectRow(r.label)
		fits(r.label)
		if r.bind != nil {
			h.press("enter")
			fits(r.label + ", asking")
			h.press("esc")
			fits(r.label + ", canceled")
		}
	}

	h.store.err = errors.New("store: /home/learner/.config/morse/morse.db: disk full")
	h.selectRow("Volume")
	h.press("right")
	assert.Contains(t, h.view(), "settings not saved")
	fits("a wrapped notice")

	h.cfg.releases = false
	h.cfg.Settings.Keyer = keyer.IambicA
	fits("a keyer the terminal cannot serve")
}

func TestSettingsHelpFollowsTheRow(t *testing.T) {
	h, _ := openSettings(t, nil)
	for label, want := range map[string]string{
		"Tone":           "up/down select   left/right change   Esc menu",
		"Dit paddle":     "up/down select   Enter rebind   Esc menu",
		"Callsigns":      "up/down select   Enter edit   Esc menu",
		"Reset progress": "up/down select   Enter open   Esc menu",
	} {
		h.selectRow(label)
		assert.Contains(t, h.view(), want, label)
	}

	h.selectRow("Dit paddle")
	h.press("enter")
	assert.NotContains(t, h.view(), "up/down select", "the question names the keys it takes")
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

	stepNoise(&s, -1)
	assert.Zero(t, s.Noise)
	stepNoise(&s, 1)
	assert.InDelta(t, 0.25, s.Noise, 0)
	s.Noise = 0.6
	stepNoise(&s, 1)
	assert.InDelta(t, 0.75, s.Noise, 0, "a level from the flag moves to a step")
	s.Noise = 2
	stepNoise(&s, 1)
	assert.InDelta(t, 2, s.Noise, 0)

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
	s.PauseMS = 200
	stepPause(&s, 1)
	assert.Equal(t, 300, s.PauseMS)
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

func TestSendSpeedSteps(t *testing.T) {
	s := store.DefaultSettings()
	stepSendWPM(&s, -1)
	assert.InDelta(t, 19, s.SendWPM, 0, "the first step starts from the character speed")
	stepSendWPM(&s, 1)
	assert.Zero(t, s.SendWPM, "back at the character speed it follows again")
	stepSendWPM(&s, 1)
	assert.InDelta(t, 21, s.SendWPM, 0)

	s.SendWPM = store.MinWPM
	stepSendWPM(&s, -1)
	assert.InDelta(t, store.MinWPM, s.SendWPM, 0)

	s.SendWPM = 15
	stepWPM(&s, 1)
	assert.InDelta(t, 15, s.SendWPM, 0, "a chosen Send speed stays when the character speed changes")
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

func TestALongNoticeLeavesTheSettingsTheirHelp(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.resize(fullWidth, fullHeight)
	h.store.err = errors.New("store: " + strings.Repeat("/home/learner/.config/morse", 20) + ": disk full")
	h.selectRow("Volume")
	h.press("right")
	h.fits("a long notice")
	assert.Contains(t, h.view(), "Esc menu")
}

func TestSettingsFitASmallWindow(t *testing.T) {
	for _, size := range smallWindows {
		h, _ := openSettings(t, nil)
		h.cfg.releases = false
		h.resize(size[0], size[1])
		for _, r := range settingRows {
			h.selectRow(r.label)
			h.fits(r.label)
			assert.Contains(t, h.view(), "> "+r.label)
			assert.Contains(t, h.view(), "Esc menu")
			for range store.ColorModes {
				if r.adjust == nil {
					break
				}
				h.press("right")
				h.fits(r.label)
			}
			if r.bind != nil {
				h.press("enter")
				h.fits(r.label + ", asking")
				assert.Contains(t, strings.Join(strings.Fields(h.view()), " "), "Esc cancels.")
				h.press("tab")
				h.fits(r.label + ", refused")
			}
		}
		h.store.err = errors.New("store: " + strings.Repeat("/home/learner/.config/morse", 20) + ": disk full")
		h.selectRow("Volume")
		h.press("right")
		h.fits("a long notice")
		assert.Contains(t, h.view(), "> Volume")
	}
}

func TestTheSmallSettingsShowACutValueAndKeepTheirRows(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.resize(minWidth, minHeight)
	h.selectRow("Send speed")
	assert.Contains(t, h.view(), "> Send speed           same as characte…")
	assert.Contains(t, h.view(), "\nsame as character speed ")

	h.selectRow("Dit paddle")
	before := lineAt(h, "> Dit paddle")
	h.press("enter")
	assert.Equal(t, before, lineAt(h, "> Dit paddle"), "the question leaves the rows in place")
	h.press("esc")

	h.selectRow("Colors")
	h.press("right")
	assert.Contains(t, h.view(), "\nprotanopia and deuteranopia ")
	assert.Contains(t, h.view(), "heading   right   wrong   hint", "the sample stays")
}

func TestSpokenSettings(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "W1XYZ", []string{"K2ABC", "N3DEF"}
	assert.Equal(t, "Settings. Character speed, 20 words per minute.", h.saidFor("o"))
	assert.Equal(t, "21 words per minute.", h.saidFor("right"))

	var rows []string
	for range spokenSettings {
		rows = append(rows, h.saidFor("down"))
	}
	assert.Equal(t, []string{
		"Farnsworth speed, off.",
		"Send speed, same as character speed.",
		"Tone, 600 hertz. Enter plays a sample.",
		"Volume, 40 percent. Enter plays a sample.",
		"Noise, off. Enter plays a sample.",
		"Answers per session, 50.",
		"Pause after correct, 0.5 seconds.",
		"Time to answer, off.",
		"Screen reader, off after this run.",
		"Keyer, tap paddle.",
		"Straight key, Space.",
		"Dit paddle, left bracket.",
		"Dah paddle, right bracket.",
		"Callsigns, W 1 X Y Z and 2 contacts.",
		"Check for updates, on.",
		"Reset progress.",
		"Character speed, 21 words per minute.",
	}, rows)
	assert.Equal(t, "Up or down select. Left or right change. Escape menu. Period says the last line again.", h.saidFor("?"))
	assert.Equal(t, "Menu. Listen, characters, level 2 of 41, not started.", h.saidFor("esc"))
}

func TestSpokenSettingsPlayASampleOnEnter(t *testing.T) {
	h := newSpokenHarness(t)
	h.press("o")
	for !strings.HasPrefix(h.saidFor("down"), "Tone") {
		require.Less(t, len(h.lines), 2*len(settingRows))
	}
	assert.Equal(t, "610 hertz.", h.saidFor("right"))
	assert.Equal(t, [][2]float64{{610, 0.4}}, h.sound.tones)
	assert.Empty(t, h.sound.plays, "no tone under the spoken value")
	assert.Empty(t, h.saidFor("enter"))
	assert.Equal(t, []play{{toneSample, nameLead}}, h.sound.plays, "the tone waits for the name of Enter")
	assert.Equal(t, "Up or down select. Left or right change. Enter play a sample. Escape menu. Period says the last line again.", h.saidFor("?"))

	h.press("down")
	h.press("down")
	assert.Equal(t, "25 percent.", h.saidFor("right"))
	assert.Zero(t, h.sound.noise())
	h.press("enter")
	assert.InDelta(t, 0.25, h.sound.noise(), 0)
	assert.Equal(t, play{toneSample, nameLead}, h.sound.plays[1])
	assert.Equal(t, "50 percent.", h.saidFor("right"))
	assert.Zero(t, h.sound.noise(), "a key ends the sample before the next line")
	h.press("enter")
	assert.NotEmpty(t, h.saidFor("."))
	assert.Zero(t, h.sound.noise())
}

func TestTheSpokenTimeToAnswer(t *testing.T) {
	h := newSpokenHarness(t)
	h.press("o")
	h.send(listenTimeMsg{1800 * ms})
	for h.saidFor("down") != "Time to answer, off. You answer in 1.8 seconds in Listen." {
		require.Less(t, len(h.lines), 2*len(settingRows))
	}
	assert.Equal(t, "5 seconds.", h.saidFor("right"))
	for h.cfg.Settings.AnswerMS != 1000 {
		h.press("right")
	}
	assert.Equal(t, "1 second.", h.lines[len(h.lines)-1])
}

func TestTheEnvironmentKeepsTheScreenReaderMode(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.SayAlways = true
	h.lines = nil
	New(h.cfg).Init()
	assert.NotContains(t, h.lines[0], "To keep this mode")
	assert.Equal(t, "off, but the ACCESSIBLE variable turns the mode on", screenReaderValue(h.cfg))
}

func TestSpokenSettingsWithoutSoundOfferNoSample(t *testing.T) {
	h := newSpokenHarness(t)
	h.mute()
	h.press("o")
	for h.saidFor("down") != "Tone, 600 hertz." {
		require.Less(t, len(h.lines), 2*len(settingRows))
	}
	assert.NotContains(t, h.saidFor("?"), "sample")
	assert.Contains(t, h.saidFor("enter"), "No audio: ")
}

func TestSpokenSettingsSayWhenASpeedEndsFarnsworth(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 12, 10
	h.press("o")
	assert.Equal(t, "11 words per minute.", h.saidFor("left"))
	assert.Equal(t, "10 words per minute. Farnsworth speed, off.", h.saidFor("left"))
	assert.Equal(t, "9 words per minute.", h.saidFor("left"))
}

func TestSpokenSettingsRebindAKey(t *testing.T) {
	h := newSpokenHarness(t)
	h.press("o")
	for h.saidFor("down") != "Dit paddle, left bracket." {
		require.Less(t, len(h.lines), 2*len(settingRows))
	}
	assert.Equal(t, "Press the new key for dit paddle. Escape cancels.", h.saidFor("enter"))
	assert.Equal(t, "Canceled. Dit paddle, left bracket.", h.saidFor("esc"))
	h.press("enter")
	assert.Equal(t, "Right bracket is the dah paddle. Choose another key. Enter asks again.", h.saidFor("]"))
	h.press("enter")
	assert.Equal(t, "Dit paddle, period.", h.saidFor("."), "the question takes the key that repeats a line")
	h.store.err = errors.New("disk full")
	h.press("enter")
	assert.Equal(t, "Dit paddle, z. Settings not saved: disk full.", h.saidFor("z"))
}
