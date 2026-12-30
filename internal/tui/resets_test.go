package tui

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store/storetest"
)

func TestSettingsOpenTheResets(t *testing.T) {
	h, _ := openSettings(t, nil)
	h.selectRow("Reset progress")
	h.press("enter")
	h.send(held("enter"))
	assert.False(t, current[*resetsScreen](h).confirm, "the Enter that opened the screen, held, asks nothing")

	h.press("esc")
	h.send(held("esc"))
	assert.Equal(t, "Reset progress", settingRows[current[*settingsScreen](h).selected].label)
}

func TestResetNeedsConfirmation(t *testing.T) {
	progress := seen(4, drill.Listen, drill.Read, drill.Send)
	h := openResets(t, progress)
	h.selectReset("Send")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset send progress? Y resets, any other key cancels.")
	h.press("n")
	assert.Contains(t, h.view(), "Reset canceled.")
	assert.Contains(t, progress.Courses, sendCharacters)
	assert.Empty(t, h.store.cleared)

	h.press("enter")
	h.press("y")
	assert.NotContains(t, progress.Courses, sendCharacters)
	assert.Contains(t, progress.Courses, listenCharacters)
	assert.Equal(t, []drill.Course{{Skill: drill.Send}}, h.store.cleared)
	assert.Contains(t, h.view(), "Send progress reset.")
	h.press("up")
	assert.NotContains(t, h.view(), "progress reset.", "the next key clears the notice")

	progress.Profile()[keyer.Straight] = &keyer.Hand{Dit: 100 * ms}
	h.selectReset("All skills")
	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Courses)
	assert.Nil(t, progress.Keying)
	assert.Equal(t, 1, h.store.resets)
	assert.Contains(t, h.view(), "All progress reset.")

	h.press("esc")
	h.press("esc")
	assert.Contains(t, h.view(), "level 2 of 41", "the menu shows the reset")
}

func TestResetsIgnoreHeldKeysButTheArrows(t *testing.T) {
	h := openResets(t, nil)
	h.send(held("down"))
	h.send(held("down"))
	assert.Equal(t, "Flash", resetRows[current[*resetsScreen](h).selected].label)
	h.send(held("right"))
	assert.Contains(t, h.view(), "> Flash  ‹ Characters ›")

	h.press("enter")
	h.send(held("enter"))
	h.send(held("up"))
	assert.Contains(t, h.view(), "Reset flash characters progress? Y resets", "the Enter that asked, held, does not answer")
}

func TestResetReportsAFailedSave(t *testing.T) {
	h := openResets(t, seen(2, drill.Listen))
	h.store.err = errors.New("disk full")
	h.selectReset("Listen")
	h.press("enter")
	h.press("y")

	assert.Contains(t, h.view(), "progress not reset: disk full")
	assert.NotContains(t, h.view(), "progress reset.")
	assert.True(t, h.cfg.Progress.Started(drill.Course{Skill: drill.Listen, Material: drill.Characters}), "the progress stays, as the store's does")
}

func TestResetOneListenMaterial(t *testing.T) {
	progress := seenCourses(4, listenGroups)
	storetest.Record(progress, listenCharacters)
	storetest.Record(progress, readCharacters)
	h := openResets(t, progress)
	h.selectReset("Listen")
	assert.Contains(t, h.view(), "Listen  ‹ All ›")

	h.press("left")
	assert.Contains(t, h.view(), "‹ Phrases ›", "left wraps around")
	h.press("left")
	assert.Contains(t, h.view(), "‹ Abbreviations ›")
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

	assert.ElementsMatch(t, []drill.Course{listenCharacters, readCharacters}, slices.Collect(maps.Keys(progress.Courses)))
	assert.Contains(t, h.view(), "Listen groups progress reset.")
	assert.Equal(t, []drill.Course{listenGroups}, h.store.cleared)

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
	assert.Contains(t, h.view(), "‹ Phrases ›")
	h.press("right")
	assert.Contains(t, h.view(), "‹ All ›")
	h.press("right")
	h.press("enter")
	h.press("y")
	assert.Equal(t, []drill.Course{readCharacters}, slices.Collect(maps.Keys(progress.Courses)))
	assert.Contains(t, h.view(), "Listen characters progress reset.")
}

func TestResetFlashScopes(t *testing.T) {
	progress := seenCourses(4, flashCharacters, flashGroups)
	h := openResets(t, progress)
	h.selectReset("Flash")
	h.press("right")
	assert.Contains(t, h.view(), "Flash  ‹ Characters ›")
	h.press("enter")
	h.press("y")
	assert.Equal(t, []drill.Course{flashGroups}, slices.Collect(maps.Keys(progress.Courses)), "the characters scope keeps the groups")

	h.press("left")
	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Courses, "All clears the groups too")
}

func TestResetReadKeepsFlash(t *testing.T) {
	progress := seenCourses(4, readCharacters, flashCharacters, flashGroups)
	h := openResets(t, progress)
	h.selectReset("Read")
	h.press("right")
	assert.NotContains(t, h.view(), "‹", "Read has one material, so the row offers no choice")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset read progress? Y resets")
	h.press("y")

	assert.ElementsMatch(t, []drill.Course{flashCharacters, flashGroups}, slices.Collect(maps.Keys(progress.Courses)))
	assert.Contains(t, h.view(), "Read progress reset.")
}

func TestResetScopeStartsAtAll(t *testing.T) {
	progress := seenCourses(4, flashGroups)
	storetest.Record(progress, flashCharacters)
	h := openResets(t, progress)
	h.selectReset("All skills")
	assert.NotContains(t, h.view(), "‹", "a row over every skill offers no choice")
	h.selectReset("Flash")
	h.press("right")
	h.press("down")
	assert.Contains(t, h.view(), "> Send  ‹ All ›", "the next row starts at All")
	h.press("up")
	assert.Contains(t, h.view(), "> Flash  ‹ All ›", "and so does a row left on another scope")
	h.press("down")
	h.press("right")
	for range len(resetRows) - 1 {
		h.press("down")
	}
	assert.Contains(t, h.view(), "‹ All ›", "down all the way around")
	h.press("right")
	for range len(resetRows) {
		h.press("up")
	}
	assert.Contains(t, h.view(), "‹ All ›", "up all the way around")

	h.press("enter")
	h.press("y")
	assert.Empty(t, progress.Courses)
	assert.Contains(t, h.view(), "Flash progress reset.")
}

func TestResetsKeepTheirSize(t *testing.T) {
	h := openResets(t, nil)
	fits := func(what string) {
		t.Helper()
		width, height := lipgloss.Size(h.view())
		assert.Equal(t, statusWidth, width, what)
		assert.Equal(t, 11, height, what)
	}
	for _, r := range resetRows {
		h.selectReset(r.label)
		for range max(1, len(r.scopes())) {
			fits(r.label)
			h.press("enter")
			fits(r.label + ", asking")
			h.press("n")
			fits(r.label + ", canceled")
			h.press("right")
		}
	}

	h.store.err = errors.New("store: /home/learner/.config/morse/morse.db: disk full")
	h.press("enter")
	h.press("y")
	assert.Contains(t, h.view(), "progress not reset")
	fits("a wrapped notice")
}

func TestResetsHelpFollowsTheRow(t *testing.T) {
	h := openResets(t, nil)
	for label, want := range map[string]string{
		"Listen":     "up/down select   left/right material   Enter reset   Esc settings",
		"Read":       "up/down select   Enter reset   Esc settings",
		"All skills": "up/down select   Enter reset   Esc settings",
	} {
		h.selectReset(label)
		assert.Equal(t, want, h.lastLine(), label)
	}

	h.press("enter")
	assert.NotContains(t, h.view(), "up/down select", "the question names the keys it takes")
}

func TestResetScopesFollowTheMenu(t *testing.T) {
	rows := 0
	for _, r := range resetRows {
		if len(drill.Offers(r.skill)) < 2 {
			assert.Nil(t, r.scopes(), r.label)
			continue
		}
		rows++
		assert.Equal(t, append([]drill.Material{""}, drill.Offers(r.skill)...), r.scopes(), r.label)
	}
	assert.Equal(t, 3, rows, "listen, flash and send offer scopes")
}

func TestResetsFitASmallWindow(t *testing.T) {
	for _, size := range smallWindows {
		h := openResets(t, nil)
		h.resize(size[0], size[1])
		for _, r := range resetRows {
			h.selectReset(r.label)
			for range max(1, len(r.scopes())) {
				h.fits(r.label)
				assert.Contains(t, h.view(), "> "+r.label)
				assert.Contains(t, h.view(), "Esc settings")
				h.press("enter")
				h.fits(r.label + ", asking")
				assert.Contains(t, strings.Join(strings.Fields(h.view()), " "), "Y resets, any other key cancels.")
				h.press("n")
				h.press("right")
			}
		}
	}
}

func TestSpokenResets(t *testing.T) {
	h := newSpokenHarness(t)
	h.press("o")
	h.press("up")
	assert.Equal(t, "Reset progress. Listen, all materials.", h.saidFor("enter"))
	assert.Equal(t, "Characters.", h.saidFor("right"))
	assert.Equal(t, "Reset listen characters progress? Y resets, any other key cancels.", h.saidFor("enter"))
	assert.Equal(t, "Reset canceled.", h.saidFor("?"), "the question takes every key")
	h.press("enter")
	assert.Equal(t, "Listen characters progress reset.", h.saidFor("y"))
	assert.Equal(t, "Read.", h.saidFor("down"))
	assert.Equal(t, "Settings. Reset progress.", h.saidFor("esc"))
}
