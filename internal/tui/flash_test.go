package tui

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/timing"
)

var (
	readCharacters = drill.Course{Kind: drill.Read, Material: drill.Characters}
	readGroups     = drill.Course{Kind: drill.Read, Material: drill.Groups}
)

// startFlashGroups chooses Groups on the Flash row at level 4, with no
// audio, and shows the first group.
func startFlashGroups(t *testing.T) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, seenCourses(4, readCharacters, readGroups))
	h.cfg.Sound = nil
	h.cfg.SoundError = assert.AnError
	h.cfg.Settings.Materials.Flash = drill.Groups
	h.press("f")
	h.advance()
	d := h.drill()
	require.Equal(t, drill.Groups, d.material)
	require.Equal(t, phasePrompt, d.phase)
	return h, d
}

// lampEdges returns the lamp edges scheduled since from, in order.
func lampEdges(h *harness, from int) []scheduled {
	var out []scheduled
	for _, s := range h.ticks[from:] {
		if _, ok := s.msg.(lampMsg); ok {
			out = append(out, s)
		}
	}
	return out
}

func TestFlashGroupsRun(t *testing.T) {
	h, d := startFlashGroups(t)
	group := sentText(d)
	require.Len(t, group, drill.GroupLength)
	spans := timing.Timeline([]code.Word{d.sent}, d.durations)
	edges := lampEdges(h, 0)
	require.Len(t, edges, len(spans)+1, "an edge per span, then the lamp goes dark")
	lit := 0
	for _, e := range edges {
		if e.msg.(lampMsg).lit {
			lit++
		}
	}
	elements := 0
	for _, sym := range d.sent {
		elements += len(sym.Pattern)
	}
	assert.Equal(t, elements, lit, "the lamp lights once per element of the five characters")
	_, end, ok := lastTick[endedMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(timing.Total(spans)), end, "the lamp keys the group as one timeline")

	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Flash · Groups")
	assert.Contains(t, view, "type the group you see")
	assert.Contains(t, view, "Enter submit   Backspace delete   Tab replay   Esc pause")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)

	h.typeText(group)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase, "Enter waits for the lamp to finish")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, slices.Repeat([]bool{true}, drill.GroupLength), progress.Modes["read:groups"].Course.Recent)
	assert.Empty(t, progress.Modes["read"].Course.Recent)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "5 of 5 right")
	next, due, ok := lastTick[nextMsg](h)
	require.True(t, ok, "the feedback moves on by itself")
	assert.Equal(t, d.token, next.token)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due)
}

func TestFlashGroupsMissHoldsAsLongAsAReplay(t *testing.T) {
	h, d := startFlashGroups(t)
	spans := timing.Timeline([]code.Word{d.sent}, d.durations)
	require.NotEqual(t, "KKKKK", sentText(d))
	h.typeText("KKKKK")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	assert.Contains(t, ansi.Strip(h.app.View().Content), "sent  "+strings.Join(strings.Split(sentText(d), ""), " "))
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(compareGap+timing.Total(spans)+h.cfg.Settings.Pause()), due)
}

func TestFlashGroupsReplay(t *testing.T) {
	h, d := startFlashGroups(t)
	h.typeText("KM")
	before := len(h.ticks)
	token := d.token

	h.press("tab")

	assert.Equal(t, phasePrompt, d.phase)
	assert.Greater(t, d.token, token, "the old lamp edges go stale")
	assert.False(t, d.played, "Enter waits for the new flash")
	assert.Equal(t, []rune("KM"), d.typed, "the typed characters stay")
	spans := timing.Timeline([]code.Word{d.sent}, d.durations)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "the lamp keys the group again")
}

func TestMenuCyclesFlashMaterial(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("right")
	assert.Equal(t, drill.Material(""), h.cfg.Settings.Materials.Read, "Read offers only characters")
	h.press("down")

	h.press("right")

	assert.Equal(t, drill.Groups, h.cfg.Settings.Materials.Flash)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Flash   ‹ Groups ›         watch a lamp key five characters, type them")
	assert.Contains(t, view, "level 2 of 41", "the row shows the read groups course")
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Flash, "right wraps around")
}

func TestSettingsResetReadGroups(t *testing.T) {
	progress := seenCourses(4, readCharacters, readGroups)
	h, _ := openSettings(t, progress)
	h.selectRow("Reset read and flash progress")
	h.press("left")
	assert.Contains(t, h.view(), "Reset read and flash progress  ‹ Groups ›")
	h.press("enter")
	assert.Contains(t, h.view(), "Reset read and flash groups progress? Y resets")
	h.press("y")
	assert.Equal(t, []string{"read"}, slices.Collect(maps.Keys(progress.Modes)))
	assert.Contains(t, h.view(), "Read and flash groups progress reset.")
}
