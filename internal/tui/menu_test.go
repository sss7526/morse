package tui

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/store/storetest"
)

// rowProgress returns the progress line under the menu row named name.
func rowProgress(t *testing.T, h *harness, name string) string {
	t.Helper()
	lines := strings.Split(h.view(), "\n")
	i := lineOf(t, lines, name)
	require.Less(t, i+1, len(lines))
	return strings.TrimSpace(lines[i+1])
}

func materialsOf(item menuItem) []drill.Material {
	out := make([]drill.Material, len(item.materials))
	for i, c := range item.materials {
		out[i] = c.material
	}
	return out
}

func TestTheMenuAsksForTheBackgroundAgain(t *testing.T) {
	h := newHarness(t, nil)
	h.openOverview()

	assert.Contains(t, messagesOf(h.press("esc")), tea.RequestBackgroundColor())
}

func TestEveryMenuRowHasADescription(t *testing.T) {
	require.Len(t, menuItems, len(drill.Skills))
	choices := 0
	for _, item := range menuItems {
		assert.NotEmpty(t, item.key, item.skill)
		assert.Equal(t, drill.Offers(item.skill), materialsOf(item), item.skill)
		for _, c := range item.materials {
			assert.NotEmpty(t, c.about, "%s %s", item.skill, c.material)
			choices++
		}
	}
	assert.Len(t, about, choices, "every description has its row")
}

func TestMenuNavigation(t *testing.T) {
	h := newHarness(t, nil)

	h.press("down")
	h.press("j")
	h.press("enter")

	assert.Equal(t, drill.Flash, current[*drillScreen](h).course.Skill)
}

func TestMenuIgnoresHeldKeysButTheArrows(t *testing.T) {
	h := newHarness(t, nil)

	for _, key := range []string{"esc", "q", "enter", "space", "o", "s"} {
		assert.Nil(t, h.send(held(key)), key)
	}
	assert.Zero(t, current[*menu](h).selected)

	h.send(held("down"))
	assert.Equal(t, 1, current[*menu](h).selected)
}

func TestMenuCyclesAndSavesListenMaterial(t *testing.T) {
	h := newHarness(t, nil)
	assert.Contains(t, h.view(), "Listen  ‹ Characters ›     hear a character")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen)
	require.Len(t, h.store.settings, 1)
	assert.Equal(t, drill.Groups, h.store.settings[0].Materials.Listen)
	view := h.view()
	assert.Contains(t, view, "Listen  ‹ Groups ›         hear groups of five characters, type them")
	assert.Contains(t, view, "Read      Characters       see a character's pattern")

	h.press("right")
	assert.Equal(t, drill.Prosigns, h.cfg.Settings.Materials.Listen)
	view = h.view()
	assert.Contains(t, view, "Listen  ‹ Prosigns ›       hear a prosign, type its letters")
	assert.Contains(t, view, "level 2 of 11  AR SK  (not started)", "open from the start")
	h.press("right")
	assert.Equal(t, drill.Words, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Callsigns, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.MyCalls, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.QCodes, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Abbreviations, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Phrases, h.cfg.Settings.Materials.Listen)
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Listen, "right wraps around")
	h.press("left")
	assert.Equal(t, drill.Phrases, h.cfg.Settings.Materials.Listen)
	assert.Len(t, h.store.settings, 10)
}

func TestMenuCyclesFlashMaterial(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Read, "Read offers only characters")
	h.press("down")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Flash)
	want := store.DefaultSettings().Materials
	want.Flash = drill.Groups
	assert.Equal(t, want, h.cfg.Saved.Materials, "the saved settings change the Flash row alone")
	view := h.view()
	assert.Contains(t, view, "Flash   ‹ Groups ›         watch a lamp, type five characters")
	h.press("right")
	assert.Equal(t, drill.Prosigns, h.cfg.Settings.Materials.Flash)
	assert.Contains(t, h.view(), "Flash   ‹ Prosigns ›       watch a lamp, type its letters")
	h.press("right")
	assert.Equal(t, drill.Words, h.cfg.Settings.Materials.Flash)
	assert.Equal(t, "watch a lamp, type the word", about[flashWords])
	h.press("right")
	assert.Equal(t, drill.Callsigns, h.cfg.Settings.Materials.Flash)
	assert.Equal(t, "watch a lamp, type the callsign", about[flashCallsigns])
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Flash, "right wraps around")
}

func TestMenuOffersProsignsOnSend(t *testing.T) {
	h := newHarness(t, nil)
	for range 3 {
		h.press("down")
	}
	h.press("right")
	h.press("right")

	assert.Equal(t, drill.Prosigns, h.cfg.Settings.Materials.Send)
	view := h.view()
	assert.Contains(t, view, "Send    ‹ Prosigns ›       see a prosign, key it as one character")
	assert.Contains(t, view, "level 2 of 11  AR SK  (not started)")
}

func TestMenuOffersFreeKeyingOnSend(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Listen = drill.Words
	h.press("up")
	h.press("left")

	assert.True(t, h.cfg.Settings.FreeKeying)
	require.Len(t, h.store.settings, 1)
	assert.True(t, h.store.settings[0].FreeKeying)
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Send, "the row's material stays")
	assert.Contains(t, h.view(), "Send    ‹ Free keying ›    key anything, see how it reads")
	assert.Equal(t, "no prompts and no score", rowProgress(t, h, "Free keying"))
	assert.Contains(t, h.view(), "keyer: straight key on Space")

	h.press("up")
	h.press("right")
	assert.True(t, h.cfg.Settings.FreeKeying, "another row's choice leaves it alone")

	h.press("down")
	h.press("left")
	assert.False(t, h.cfg.Settings.FreeKeying)
	assert.Equal(t, drill.Phrases, h.cfg.Settings.Materials.Send)
	h.press("right")
	h.press("right")
	assert.False(t, h.cfg.Settings.FreeKeying)
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Send)
}

func TestMenuOpensFreeKeying(t *testing.T) {
	for _, key := range []string{"s", "enter"} {
		h := newHarness(t, nil)
		h.cfg.Settings.Materials.Send = drill.Phrases // locked on new progress
		h.cfg.Settings.FreeKeying = true
		h.press("up")
		h.press(key)
		current[*freeScreen](h, key)
	}
}

func TestMenuRowWithOneMaterialIgnoresLeftAndRight(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")

	h.press("right")
	h.press("left")

	assert.Equal(t, store.DefaultSettings().Materials, h.cfg.Settings.Materials)
	assert.Empty(t, h.store.settings)
	assert.NotContains(t, h.view(), "‹")
}

func TestMenuCycleKeepsAFlagOverride(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run

	h.press("right")

	require.Len(t, h.store.settings, 1)
	assert.Equal(t, drill.Groups, h.store.settings[0].Materials.Listen)
	assert.InDelta(t, 20, h.store.settings[0].WPM, 0, "the flag's speed goes unsaved")
	assert.InDelta(t, 30, h.cfg.Settings.WPM, 0, "and stays in effect")
}

func TestMenuCycleReportsAFailedSave(t *testing.T) {
	h := newHarness(t, nil)
	h.store.err = errors.New("disk full")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen, "the choice holds for this run")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	h.store.err = nil
	h.press("right")
	assert.NotContains(t, h.view(), "settings not saved", "a later save clears the notice")
}

func TestMenuStartsListenDrill(t *testing.T) {
	h := newHarness(t, nil)
	assert.Contains(t, h.view(), "level 2 of 41")

	cmd := h.press("l")

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Listen, d.course.Skill)
	assert.Equal(t, phaseReady, d.phase)
	assert.NotNil(t, cmd)
	assert.Contains(t, h.view(), "Get ready")
}

func TestMenuStartsTheSavedMaterial(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Groups

	h.press("l")
	h.advance()

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Groups, d.course.Material)
}

func TestMenuShowsCharactersForAMaterialTheRowLacks(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	h.cfg.Settings.Materials.Read = drill.Groups

	h.press("r")
	h.advance()

	assert.Equal(t, drill.Characters, current[*drillScreen](h).course.Material)
}

func TestMenuEntersAStartedCourseBelowItsLevel(t *testing.T) {
	h := newHarness(t, seenCourses(8, listenWords))
	h.cfg.Settings.Materials.Listen = drill.Words

	assert.NotContains(t, h.view(), "locked until")
	h.press("l")

	assert.Equal(t, drill.Words, current[*drillScreen](h).course.Material)
}

func TestMenuLocksMaterialsBelowTheirLevel(t *testing.T) {
	for _, tc := range []struct {
		course      drill.Course
		level       int
		row, locked string
		notice      string
	}{
		{listenWords, 7, "Listen  ‹ Words ›          opens at Listen level 8", "locked until characters reach level 8 (now 7)", "Words open when Listen characters reach level 8."},
		{listenCallsigns, 23, "Listen  ‹ Callsigns ›      opens at Listen level 24", "locked until characters reach level 24 (now 23)", "Callsigns open when Listen characters reach level 24."},
		{listenQCodes, 25, "Listen  ‹ Q-codes ›        opens at Listen level 26", "locked until characters reach level 26 (now 25)", "Q-codes open when Listen characters reach level 26."},
		{listenPhrases, 31, "Listen  ‹ Phrases ›        opens at Listen level 32", "locked until characters reach level 32 (now 31)", "Phrases open when Listen characters reach level 32."},
		{flashWords, 7, "Flash     Words            opens at Flash level 8", "locked until characters reach level 8 (now 7)", "Words open when Flash characters reach level 8."},
		{flashCallsigns, 23, "Flash     Callsigns        opens at Flash level 24", "locked until characters reach level 24 (now 23)", "Callsigns open when Flash characters reach level 24."},
		{sendWords, 7, "Send      Words            opens at Send level 8", "locked until characters reach level 8 (now 7)", "Words open when Send characters reach level 8."},
	} {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seen(tc.level, tc.course.Skill))
			*h.cfg.Settings.Materials.For(tc.course.Skill) = tc.course.Material
			view := h.view()
			assert.Contains(t, view, tc.row)
			assert.Contains(t, view, tc.locked)

			h.press(rowKey(t, tc.course.Skill))

			current[*menu](h, "the menu stays open")
			assert.Contains(t, h.view(), tc.notice)
			assert.NotContains(t, h.cfg.Progress.Courses, tc.course, "a locked course starts no record")
		})
	}
}

func TestMenuMyCallsWithoutCallsigns(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	view := h.view()
	assert.Contains(t, view, "Listen  ‹ My calls ›       hear your callsigns, type them")
	assert.Contains(t, view, "add your callsign and contacts in settings (O)")

	h.press("l")

	current[*menu](h)
	assert.Contains(t, h.view(), "Add your callsign or a contact in settings first: press O.")
	assert.NotContains(t, h.cfg.Progress.Courses, listenMyCalls, "an empty list starts no record")
}

func TestListenNeedsSound(t *testing.T) {
	for _, m := range []drill.Material{drill.Characters, drill.Groups, drill.Prosigns} {
		h := newHarness(t, nil)
		h.mute()
		h.cfg.Settings.Materials.Listen = m

		h.press("l")

		current[*menu](h, m)
		assert.Contains(t, h.view(), "Listen needs audio", m)
	}
}

func TestMenuPaddleNeedsSound(t *testing.T) {
	h := newHarness(t, nil)
	h.mute()
	h.cfg.Settings.Keyer = keyer.IambicA
	h.press("s")
	current[*menu](h)
	assert.Contains(t, h.view(), "The iambic A needs audio to time its elements")

	h.cfg.Settings.FreeKeying = true
	h.press("s")
	current[*menu](h)
	assert.Contains(t, h.view(), "The iambic A needs audio to time its elements")

	h.cfg.Settings.Keyer = keyer.Straight
	h.press("s")
	current[*freeScreen](h, "a straight key needs no sound")
}

func TestMenuDoesNotCreateACourse(t *testing.T) {
	h := newHarness(t, nil)

	h.press("right")
	_ = h.app.View()

	assert.Empty(t, h.cfg.Progress.Courses)
}

func TestMenuShowsTheSessionLength(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Session = 1
	assert.Contains(t, h.view(), "1 answer per session")
	h.cfg.Settings.Session = 1000
	assert.Contains(t, h.view(), "1000 answers per session", "the -session flag allows more than the settings screen's 500")
}

func TestMenuShowsTheNoise(t *testing.T) {
	h := newHarness(t, nil)
	assert.Contains(t, h.view(), "20 WPM   50 answers per session")

	h.cfg.Settings.Noise = 0.5
	assert.Contains(t, h.view(), "20 WPM   noise 50%   50 answers per session")

	h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 60, 59
	h.cfg.Settings.Noise, h.cfg.Settings.Session = 2, 500
	assert.Contains(t, h.view(), "60 WPM, Farnsworth 59 WPM   noise 200%   500 answers per session")
	assert.LessOrEqual(t, lipgloss.Width(h.view()), 80)
}

func TestMenuProgressFollowsTheMaterial(t *testing.T) {
	progress := seen(10, drill.Listen)
	storetest.Record(progress, listenGroups).Standing.Level = 3
	h := newHarness(t, progress)
	assert.Contains(t, h.view(), "level 10 of 41")

	h.press("right")

	assert.Contains(t, h.view(), "level 3 of 41")
	assert.NotContains(t, h.view(), "level 10 of 41")
}

func TestFlashRowShowsItsOwnCourses(t *testing.T) {
	progress := seenCourses(5, readCharacters)
	progress.Courses[flashCharacters] = seenCourses(3, flashCharacters).Courses[flashCharacters]
	progress.Courses[flashGroups] = seenCourses(4, flashGroups).Courses[flashGroups]
	h := newHarness(t, progress)

	assert.Equal(t, "level 5 of 41  K M U R E", rowProgress(t, h, "R  Read"))
	assert.Equal(t, "level 3 of 41  K M U", rowProgress(t, h, "F  Flash"))
	h.cfg.Settings.Materials.Flash = drill.Groups
	assert.Equal(t, "level 4 of 41  K M U R", rowProgress(t, h, "F  Flash"))
}

func TestMenuMyCallsProgress(t *testing.T) {
	progress := seenCourses(2)
	storetest.Record(progress, listenMyCalls).Standing.Recent = []bool{true, true, false}
	h := newHarness(t, progress)
	h.cfg.Settings = withCallsigns("W1XYZ", "K2ABC")
	h.cfg.Settings.Materials.Listen = drill.MyCalls
	h.cfg.Settings.Materials.Send = drill.MyCalls

	view := h.view()

	assert.Contains(t, view, "W1XYZ and 1 contact  (last 3: 66%)")
	assert.Contains(t, view, "W1XYZ and 1 contact  (not started)", "Send keeps a course of its own")
}

func TestMenuFitsACompleteCourse(t *testing.T) {
	progress := seen(41, drill.Listen)
	kochtest.Fill(&progress.Courses[listenCharacters].Standing, koch.Window)
	h := newHarness(t, progress)

	for line := range strings.SplitSeq(h.view(), "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestMenuFitsTheVocabulary(t *testing.T) {
	h := newHarness(t, seen(26, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Abbreviations
	h.cfg.Settings.Materials.Send = drill.QCodes
	view := h.view()

	assert.Contains(t, view, "Listen  ‹ Abbreviations ›  hear an abbreviation, type it")
	assert.Contains(t, view, "Flash     Characters       watch a lamp, press its key")
	assert.Contains(t, view, "Send      Q-codes          opens at Send level 26")
	for line := range strings.SplitSeq(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestTheMenuWrapsAWideNotice(t *testing.T) {
	h := newHarness(t, nil)
	width := lipgloss.Width(h.view())
	h.cfg.Sound, h.cfg.SoundError = nil, errors.New("no device at /run/user/1000/pulse/native "+strings.Repeat("x", 120))
	h.cfg.Notice = "/home/learner/.config/morse/morse.db.lock: permission denied " + strings.Repeat("y", 120)
	h.cfg.ReleasePage = "https://example.com/" + strings.Repeat("z", 120)
	h.app = New(h.cfg)
	h.send(releaseMsg("v9.0.0"))

	assert.Equal(t, width, lipgloss.Width(h.view()), "the warnings and the release wrap to the menu's width")
	assert.Contains(t, h.view(), "permission denied")
	assert.Contains(t, strings.ReplaceAll(h.view(), "\n", ""), strings.Repeat("x", 30), "the audio error wraps too")
	assert.Contains(t, strings.ReplaceAll(h.view(), "\n", ""), strings.Repeat("z", 30), "the release page wraps too")
}

func TestMenuHidesTheReleaseWhenTheCheckIsOff(t *testing.T) {
	h := newHarness(t, nil)
	h.send(releaseMsg("v9.0.0"))
	require.Contains(t, h.view(), "morse v9.0.0 is available")

	h.cfg.Settings.UpdateCheck = false

	assert.NotContains(t, h.view(), "is available")
}

func TestMenuShowsKeyer(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.releases = false
	view := h.view()
	lines := strings.Split(view, "\n")
	send := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "S  Send") })
	require.GreaterOrEqual(t, send, 0)
	require.Greater(t, len(lines), send+2)
	assert.Contains(t, lines[send+2], "keyer:", "the keyer lines follow the Send row and its progress line")
	assert.Contains(t, view, "tap paddle on [ dit   ] dah")
	assert.Contains(t, view, "Your keyer is set to straight key, but this terminal")

	h.send(tea.KeyboardEnhancementsMsg{Flags: 3})
	assert.True(t, h.cfg.releases)
	view = h.view()
	assert.Contains(t, view, "straight key on Space")
	assert.NotContains(t, view, "Your keyer is set to")
}

func TestMenuShowsASendSpeedOfItsOwn(t *testing.T) {
	h := newHarness(t, nil)
	assert.NotContains(t, h.view(), " at 20 WPM")
	h.useKeyer(keyer.IambicB)
	h.cfg.Settings.SendWPM = 15
	assert.Contains(t, h.view(), "keyer: iambic B on [ dit   ] dah at 15 WPM")
}

func TestMenuShowsTheDefaultKeyerWithoutAnExplanation(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings = store.DefaultSettings()
	h.cfg.releases = false
	view := h.view()
	assert.Contains(t, view, "tap paddle on [ dit   ] dah")
	assert.NotContains(t, view, "Your keyer is set to")
}

func TestMenuFitsASmallWindow(t *testing.T) {
	for name, progress := range map[string]*store.Progress{"new": nil, "late": seen(41, drill.Skills...)} {
		for _, size := range smallWindows {
			h := newHarness(t, progress)
			h.cfg.releases = false
			h.resize(size[0], size[1])
			for i, item := range menuItems {
				for range len(item.materials) + 1 {
					h.fits(name)
					assert.Contains(t, h.view(), "> "+strings.ToUpper(item.key)+" "+item.skill.Label())
					assert.Contains(t, h.view(), "Q quit")
					h.press("right")
				}
				h.press("down")
				assert.Equal(t, (i+1)%len(menuItems), current[*menu](h).selected)
			}
		}
	}
}

func TestTheSmallMenuShowsTheLevelsAndTheSelectedRow(t *testing.T) {
	h := newHarness(t, seen(10, drill.Listen))
	h.cfg.Settings.Materials.Flash = drill.Callsigns
	h.resize(minWidth, minHeight)

	assert.Contains(t, h.view(), "> L Listen ‹Characters›     10/41")
	assert.Regexp(t, `F Flash +Callsigns +locked`, h.view())
	assert.Contains(t, h.view(), "hear a character, press its key")

	h.press("down")
	assert.NotContains(t, h.view(), "hear a character, press its key")
	assert.Contains(t, h.view(), "see a character's pattern, press its key")
}

func TestTheSmallMenuPutsNoticesFirst(t *testing.T) {
	h := newHarness(t, nil)
	h.resize(minWidth, minHeight)
	h.cfg.Settings.Materials.Listen = drill.Callsigns
	h.press("l")
	text := strings.Join(strings.Fields(h.view()), " ")
	assert.Contains(t, text, "Callsigns open when Listen characters reach level")
	h.fits("a notice")

	h.mute()
	h.cfg.SoundError = errors.New(strings.Repeat("the server refused ", 20))
	h.fits("a long error")
	assert.Contains(t, h.view(), "Callsigns open when")
	assert.Contains(t, h.view(), "…")
	assert.Contains(t, h.view(), "Q quit")
}

func TestSpokenMenu(t *testing.T) {
	h := newSpokenHarness(t)
	assert.Equal(t, []string{"Morse, for screen readers. Question mark says the keys. Period says the last line again. " +
		"To keep this mode, press O and turn on Screen reader. Menu. Listen, characters, level 2 of 41, not started."}, h.lines)

	assert.Equal(t, "Send, characters, level 2 of 41, not started.", h.saidFor("down"))
	assert.Equal(t, "Groups, level 2 of 41, not started.", h.saidFor("right"))
	assert.Equal(t, "Groups, level 2 of 41, not started.", h.saidFor("."))
	h.press("left")
	assert.Equal(t, "Free keying, no prompts and no score.", h.saidFor("left"))
	h.press("right")
	assert.Equal(t, "Listen, characters, level 2 of 41, not started.", h.saidFor("down"), "Read and Flash need eyes")
	assert.Equal(t, "Arrows choose. Enter start the chosen one. L S start. P progress. O settings. Q quit. Period says the last line again.", h.saidFor("?"))
	assert.Empty(t, h.saidFor("r"))
}

func TestTheSpokenMenuSaysWhatWentWrong(t *testing.T) {
	h := newSpokenHarness(t)
	h.mute()
	assert.Contains(t, h.saidFor("l"), "Listen needs audio: ")
	h.press("o")
	assert.Contains(t, h.saidFor("esc"), "No audio: ")
	h.store.err = errors.New("disk full")
	assert.Contains(t, h.saidFor("right"), "Settings not saved: disk full.")
}

func TestTheSpokenMenuSaysWhatIsLocked(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.Materials.Listen = drill.Words
	h.cfg.Settings.FreeKeying = true
	h.press("o")
	assert.Equal(t, "Menu. Listen, words, locked until characters reach level 8, now 2.", h.saidFor("esc"))
	assert.Equal(t, "Words open when Listen characters reach level 8.", h.saidFor("l"))
	assert.Equal(t, "Send, free keying, no prompts and no score.", h.saidFor("down"))
}

func TestTheSpokenMenuSaysWhatChanges(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.UpdateCheck = true
	h.cfg.ReleasePage = "example.com/morse"
	assert.Equal(t, "Morse v9.9.9 is available: example.com/morse.", h.said(releaseMsg("v9.9.9")))

	h.output.err = errors.New("server gone")
	assert.Equal(t, "No audio: server gone.", h.said(soundCheckMsg{}))
	assert.Empty(t, h.said(soundCheckMsg{}), "once")
	assert.Equal(t, "The audio is back.", h.said(soundOpenMsg{sound: &fakeSound{}, output: &fakeOutput{}}))

	h.press("o")
	assert.Empty(t, h.said(releaseMsg("v9.9.9")), "the menu says it on return")
}
