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

func TestEveryMenuRowHasADescription(t *testing.T) {
	require.Len(t, menuItems, len(drill.Kinds))
	choices := 0
	for _, item := range menuItems {
		assert.NotEmpty(t, item.key, item.kind)
		assert.Equal(t, drill.Offers(item.kind), materialsOf(item), item.kind)
		for _, c := range item.materials {
			assert.NotEmpty(t, c.about, "%s %s", item.kind, c.material)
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

	assert.Equal(t, drill.Flash, current[*drillScreen](h).kind)
}

func TestMenuIgnoresHeldQuitKeys(t *testing.T) {
	h := newHarness(t, nil)

	for _, key := range []string{"esc", "q"} {
		assert.Nil(t, h.send(held(key)), key)
	}

	current[*menu](h)
}

func TestMenuCyclesAndSavesListenMaterial(t *testing.T) {
	h := newHarness(t, nil)
	var saved []store.Settings
	h.cfg.SaveSettings = func(s store.Settings) error { saved = append(saved, s); return nil }
	assert.Contains(t, h.view(), "Listen  ‹ Characters ›     hear a character")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen)
	require.Len(t, saved, 1)
	assert.Equal(t, drill.Groups, saved[0].Materials.Listen)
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
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Listen, "right wraps around")
	h.press("left")
	assert.Equal(t, drill.Abbreviations, h.cfg.Settings.Materials.Listen)
	assert.Len(t, saved, 9)
}

func TestMenuCyclesFlashMaterial(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("right")
	assert.Equal(t, drill.Material(""), h.cfg.Settings.Materials.Read, "Read offers only characters")
	h.press("down")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Flash)
	assert.Equal(t, store.Materials{Flash: drill.Groups}, h.cfg.Saved.Materials, "the saved settings change the Flash row alone")
	view := h.view()
	assert.Contains(t, view, "Flash   ‹ Groups ›         watch a lamp key five characters, type them")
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

func TestMenuRowWithOneMaterialIgnoresLeftAndRight(t *testing.T) {
	h := newHarness(t, nil)
	saves := 0
	h.cfg.SaveSettings = func(store.Settings) error { saves++; return nil }
	h.press("down")

	h.press("right")
	h.press("left")

	assert.Equal(t, store.Materials{}, h.cfg.Settings.Materials)
	assert.Zero(t, saves)
	assert.NotContains(t, h.view(), "‹")
}

func TestMenuCycleKeepsAFlagOverride(t *testing.T) {
	h := newHarness(t, nil)
	var saved []store.Settings
	h.cfg.SaveSettings = func(s store.Settings) error { saved = append(saved, s); return nil }
	h.cfg.Settings.WPM = 30 // as -wpm 30 sets it for one run

	h.press("right")

	require.Len(t, saved, 1)
	assert.Equal(t, drill.Groups, saved[0].Materials.Listen)
	assert.InDelta(t, 20, saved[0].WPM, 0, "the flag's speed stays out of the file")
	assert.InDelta(t, 30, h.cfg.Settings.WPM, 0, "and stays in effect")
}

func TestMenuCycleReportsAFailedSave(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.SaveSettings = func(store.Settings) error { return errors.New("disk full") }

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Listen, "the choice holds for this run")
	assert.Contains(t, h.view(), "settings not saved: disk full")
	h.cfg.SaveSettings = func(store.Settings) error { return nil }
	h.press("right")
	assert.NotContains(t, h.view(), "settings not saved", "a later save clears the notice")
}

func TestMenuStartsListenDrill(t *testing.T) {
	h := newHarness(t, nil)
	assert.Contains(t, h.view(), "level 2 of 41")

	cmd := h.press("l")

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Listen, d.kind)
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
	assert.Equal(t, drill.Groups, d.material)
}

func TestMenuShowsCharactersForAMaterialTheRowLacks(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	h.cfg.Settings.Materials.Read = drill.Groups

	h.press("r")
	h.advance()

	assert.Equal(t, drill.Characters, current[*drillScreen](h).material)
}

func TestMenuEntersAStartedCourseBelowItsLevel(t *testing.T) {
	h := newHarness(t, seenCourses(8, listenWords))
	h.cfg.Settings.Materials.Listen = drill.Words

	assert.NotContains(t, h.view(), "locked until")
	h.press("l")

	assert.Equal(t, drill.Words, current[*drillScreen](h).material)
}

func TestMenuOpensWordsAtTheirLevel(t *testing.T) {
	h := newHarness(t, seen(8, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Words
	view := h.view()
	assert.Contains(t, view, "Listen  ‹ Words ›          hear a word, type it")
	assert.Contains(t, view, "level 8 of 26")

	h.press("l")

	d := current[*drillScreen](h)
	assert.Equal(t, drill.Words, d.material)
	assert.Equal(t, koch.Standing{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, d.session.Standing())
}

func TestMenuLocksWordsWithoutACharacterCourse(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Listen = drill.Words

	h.press("l")

	assert.Contains(t, h.view(), "locked until characters reach level 8 (now 2)")
	assert.Empty(t, h.cfg.Progress.Courses)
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
		{sendWords, 7, "Send      Words            opens at Send level 8", "locked until characters reach level 8 (now 7)", "Words open when Send characters reach level 8."},
	} {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seen(tc.level, tc.course.Kind))
			*h.cfg.Settings.Materials.For(tc.course.Kind) = tc.course.Material
			view := h.view()
			assert.Contains(t, view, tc.row)
			assert.Contains(t, view, tc.locked)

			h.press(rowKey(t, tc.course.Kind))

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
	assert.Contains(t, view, "Flash     Characters       watch a lamp key a character, press its key")
	assert.Contains(t, view, "Send      Q-codes          opens at Send level 26")
	for line := range strings.SplitSeq(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestTheMenuWrapsAWideNotice(t *testing.T) {
	h := newHarness(t, nil)
	width := lipgloss.Width(h.view())
	h.cfg.Sound, h.cfg.SoundError = nil, errors.New("no device at /run/user/1000/pulse/native "+strings.Repeat("x", 120))
	h.cfg.Notice = "/home/learner/.config/morse/settings.json: unknown setting " + strings.Repeat("y", 120)
	h.cfg.ReleasePage = "https://example.com/" + strings.Repeat("z", 120)
	h.app = New(h.cfg)
	h.send(releaseMsg("v9.0.0"))

	assert.Equal(t, width, lipgloss.Width(h.view()), "the warnings and the release wrap to the menu's width")
	assert.Contains(t, h.view(), "unknown setting")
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
	assert.Contains(t, view, "Straight key and iambic need key release events,")

	h.send(tea.KeyboardEnhancementsMsg{Flags: 3})
	assert.True(t, h.cfg.releases)
	view = h.view()
	assert.Contains(t, view, "straight key on Space")
	assert.NotContains(t, view, "need key release events")
}
