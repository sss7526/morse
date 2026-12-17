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
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

var (
	readCourse       = drill.Course{Kind: drill.Read, Material: drill.Characters}
	flashCharacters  = drill.Course{Kind: drill.Flash, Material: drill.Characters}
	flashGroupCourse = drill.Course{Kind: drill.Flash, Material: drill.Groups}
)

// flashGroups chooses Groups on the Flash row over progress, with audio or
// without, and starts the session.
func flashGroups(t *testing.T, progress *store.File, sound bool) *harness {
	t.Helper()
	h := newHarness(t, progress)
	if !sound {
		h.cfg.Sound = nil
		h.cfg.SoundError = assert.AnError
	}
	h.cfg.Settings.Materials.Flash = drill.Groups
	h.press("f")
	return h
}

// startFlashGroups starts Flash groups at level 4 with no audio and shows
// the first group.
func startFlashGroups(t *testing.T) (*harness, *drillScreen) {
	t.Helper()
	h := flashGroups(t, seenCourses(4, flashCharacters, flashGroupCourse), false)
	h.advance()
	d := h.drill()
	require.Equal(t, drill.Groups, d.material)
	require.Equal(t, phasePrompt, d.phase)
	return h, d
}

// lineOf returns the index of the first line of box holding text.
func lineOf(t *testing.T, box []string, text string) int {
	t.Helper()
	for i, line := range box {
		if strings.Contains(line, text) {
			return i
		}
	}
	require.FailNow(t, "no line holds "+text)
	return 0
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
	assert.Less(t, lineOf(t, box, "████████████"), lineOf(t, box, "· · · · ·"), "the lamp sits above the cells")

	h.typeText(group)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase, "Enter waits for the lamp to finish")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, slices.Repeat([]bool{true}, drill.GroupLength), progress.Modes["flash:groups"].Course.Recent)
	assert.Empty(t, progress.Modes["flash"].Course.Recent)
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
	h.ended()
	h.send(lampMsg{d.token, true})
	require.True(t, d.played)
	require.True(t, d.lit)
	before := len(h.ticks)
	token := d.token

	h.press("tab")

	assert.Equal(t, phasePrompt, d.phase)
	assert.False(t, d.played, "Enter waits for the new flash")
	assert.False(t, d.lit, "the lamp starts the group dark")
	assert.Equal(t, []rune("KM"), d.typed, "the typed characters stay")
	spans := timing.Timeline([]code.Word{d.sent}, d.durations)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "the lamp keys the group again")
	h.send(lampMsg{token, true})
	assert.False(t, d.lit, "an edge of the first flash is stale")
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase, "Enter during the new flash does nothing")
}

func TestFlashGroupsPlayNoSound(t *testing.T) {
	h := flashGroups(t, seenCourses(4, flashCharacters, flashGroupCourse), true)
	h.advance()
	d := h.drill()
	require.NotEqual(t, "KKKKK", sentText(d))
	h.typeText("KKKKK")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	assert.Empty(t, h.sound.plays, "a missed Flash group plays nothing, even with audio")
}

func TestFlashGroupsIntroduceUnseenCharacters(t *testing.T) {
	h := flashGroups(t, nil, false)
	h.advance()

	d := h.drill()
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Symbol.Text)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "New character")
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(introHold), due)
}

func TestFlashGroupsPauseClearsTheAnswerAndResumeFlashes(t *testing.T) {
	h, d := startFlashGroups(t)
	h.typeText("KM")
	h.send(lampMsg{d.token, true})

	h.press("esc")
	assert.Equal(t, phasePaused, d.phase)
	assert.Empty(t, d.typed)
	assert.False(t, d.lit)
	before := len(h.ticks)
	h.press("enter")

	assert.Equal(t, phasePrompt, d.phase)
	spans := timing.Timeline([]code.Word{d.sent}, d.durations)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "resuming flashes the group again")
}

func TestFlashGroupsSessionRunsToResults(t *testing.T) {
	progress := seenCourses(2, flashCharacters, flashGroupCourse)
	h := newHarness(t, progress)
	h.cfg.Sound = nil
	h.cfg.Settings.Session = 10
	h.cfg.Settings.Materials.Flash = drill.Groups
	h.press("f")
	for i := range 2 {
		h.advance()
		d := h.drill()
		if i == 0 {
			h.typeText(sentText(d))
		}
		h.ended()
		h.press("enter")
	}

	h.advance()

	r, ok := h.app.current.(*results)
	require.True(t, ok)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Flash · Groups session")
	assert.Contains(t, view, "2 groups, 1 copied without an error")
	assert.Equal(t, 2, r.summary.Items)
	assert.Len(t, progress.Modes["flash:groups"].Course.Recent, 10)
}

// rowProgress returns the progress line under the menu row named name.
func rowProgress(t *testing.T, h *harness, name string) string {
	t.Helper()
	lines := strings.Split(ansi.Strip(h.app.View().Content), "\n")
	i := lineOf(t, lines, name)
	require.Less(t, i+1, len(lines))
	return strings.TrimSpace(lines[i+1])
}

func TestFlashRowShowsItsOwnCourses(t *testing.T) {
	progress := seenCourses(5, readCourse)
	progress.Modes["flash"] = seenCourses(3, flashCharacters).Modes["flash"]
	progress.Modes["flash:groups"] = seenCourses(4, flashGroupCourse).Modes["flash:groups"]
	h := newHarness(t, progress)

	assert.Equal(t, "level 5 of 41  K M U R E  (no answers at this level)", rowProgress(t, h, "R  Read"))
	assert.Equal(t, "level 3 of 41  K M U  (no answers at this level)", rowProgress(t, h, "F  Flash"))
	h.cfg.Settings.Materials.Flash = drill.Groups
	assert.Equal(t, "level 4 of 41  K M U R  (no answers at this level)", rowProgress(t, h, "F  Flash"))
}

func TestFlashGroupsKnowFlashCharacters(t *testing.T) {
	for name, tc := range map[string]struct {
		progress *store.File
		intro    bool
	}{
		"Read's answers": {seenCourses(2, readCourse), true},
		"Flash's":        {seenCourses(2, flashCharacters), false},
	} {
		h := flashGroups(t, tc.progress, false)
		h.advance()

		assert.Equal(t, tc.intro, h.drill().phase == phaseIntro, name)
	}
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
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Flash   ‹ Groups ›         watch a lamp key five characters, type them")
	h.press("right")
	assert.Equal(t, drill.Characters, h.cfg.Settings.Materials.Flash, "right wraps around")
}

func TestSettingsResetFlashGroups(t *testing.T) {
	progress := seenCourses(4, flashCharacters, flashGroupCourse)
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
	progress := seenCourses(4, flashCharacters, flashGroupCourse)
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
	progress := seenCourses(4, readCourse, flashCharacters, flashGroupCourse)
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

func TestFlashKeepsItsOwnCourse(t *testing.T) {
	progress := seenCourses(5, readCourse)
	h := newHarness(t, progress)
	h.press("f")
	h.advance()
	d := h.drill()
	var intros string
	for d.phase == phaseIntro {
		intros += d.prompt.Symbol.Text
		h.advance()
	}
	assert.Equal(t, "KM", intros, "Read's answers introduce nothing in Flash")
	require.Equal(t, phasePrompt, d.phase)

	h.press(d.prompt.Symbol.Text)

	require.Contains(t, progress.Modes, "flash")
	assert.Equal(t, []bool{true}, progress.Modes["flash"].Course.Recent)
	assert.Equal(t, 2, progress.Modes["flash"].Course.Level, "Flash starts at K and M")
	assert.Empty(t, progress.Modes["read"].Course.Recent, "the answer leaves Read's course alone")
}
