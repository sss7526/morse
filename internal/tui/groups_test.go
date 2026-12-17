package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// startListenGroups chooses groups on the Listen row and starts it.
func (h *harness) startListenGroups() {
	h.t.Helper()
	h.press("right")
	h.press("l")
}

// startGroups opens group copy on progress and plays the first group.
func startGroups(t *testing.T, progress *store.File) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, progress)
	h.startListenGroups()
	h.advance()
	d := h.drill()
	require.Equal(t, drill.Listen, d.kind)
	require.Equal(t, drill.Groups, d.material)
	require.Equal(t, phasePrompt, d.phase)
	return h, d
}

// ended delivers the end of the group's playback.
func (h *harness) ended() {
	h.t.Helper()
	h.send(endedMsg{h.drill().token})
}

func (h *harness) typeText(text string) {
	h.t.Helper()
	for _, r := range text {
		h.press(string(r))
	}
}

func sentText(d *drillScreen) string { return symbolText(d.sent) }

func TestGroupsPlaysAGroupAsOneWord(t *testing.T) {
	h, d := startGroups(t, seenCourses(4, listenGroups))

	require.Len(t, d.sent, drill.GroupLength)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.sent}, d.durations), h.sound.plays[0].spans)
	assert.Contains(t, h.app.View().Content, "Listen · Groups")
	assert.Contains(t, h.app.View().Content, "type the group you hear")
}

func TestGroupsSpaceCharactersAtTheFarnsworthGap(t *testing.T) {
	progress := seenCourses(4, listenGroups)
	h := newHarness(t, progress)
	h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 20, 10
	h.startListenGroups()
	h.advance()
	d := h.drill()

	require.Greater(t, d.durations.CharGap, 3*d.durations.Dit)
	gaps := 0
	for _, s := range h.sound.plays[0].spans {
		if !s.Down && s.Duration == d.durations.CharGap {
			gaps++
		}
	}
	assert.Equal(t, drill.GroupLength-1, gaps)
}

func TestGroupsIgnoreTextOfSeveralCharacters(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))

	h.send(tea.KeyPressMsg{Code: 'a', Text: "ab"})

	assert.Empty(t, d.typed)
}

func TestGroupsTypeDuringPlaybackAndSubmitAfter(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))
	sent := sentText(d)

	h.typeText(strings.ToLower(sent))
	assert.Equal(t, sent, string(d.typed), "typing during playback, folded to upper case")
	h.press("enter")
	h.press("space")
	assert.Equal(t, phasePrompt, d.phase, "Enter and Space wait for the group to end")
	assert.Nil(t, d.item)

	h.ended()
	h.press("space")

	assert.Equal(t, phaseFeedback, d.phase)
	require.NotNil(t, d.item)
	assert.True(t, d.item.Full())
	assert.Equal(t, 1, h.saves)
	assert.Len(t, h.sound.plays, 1, "a full copy replays nothing")
	assert.Contains(t, h.app.View().Content, "5 of 5 right")
}

func TestGroupsBackspaceAndLengthLimit(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))

	h.typeText("KMKMKMK")
	assert.Equal(t, "KMKMK", string(d.typed), "the answer stops at the group's length")
	h.press("backspace")
	h.press("backspace")
	assert.Equal(t, "KMK", string(d.typed))
	h.press("#")
	assert.Equal(t, "KMK", string(d.typed), "# has no Morse pattern")
	assert.Contains(t, ansi.Strip(h.app.View().Content), "K M K "+gapMark+" "+gapMark)

	for range 5 {
		h.press("backspace")
	}
	assert.Empty(t, d.typed)
}

func TestGroupsMissReplaysTheGroup(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))
	sent := sentText(d)

	h.typeText(sent[:2] + sent[3:])
	h.ended()
	h.press("enter")

	require.NotNil(t, d.item)
	assert.False(t, d.item.Full())
	assert.GreaterOrEqual(t, d.item.Correct(), 4)
	require.Len(t, h.sound.plays, 2)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	view := h.app.View().Content
	assert.Contains(t, view, "sent")
	assert.Contains(t, view, "typed")
	assert.Contains(t, view, gapMark)
	assert.Contains(t, view, "4 of 5 right")
}

func TestGroupsEmptyAnswerScoresFiveMisses(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.Zero(t, d.item.Correct())
	assert.Len(t, h.cfg.Progress.Modes["listen:groups"].Course.Recent, drill.GroupLength)
}

func TestGroupsUnlockShowsAndIntroducesTheCharacter(t *testing.T) {
	progress := seenCourses(2, listenGroups)
	for range koch.Window - 2 {
		progress.Modes["listen:groups"].Course.Record(true)
	}
	h, d := startGroups(t, progress)
	h.typeText(sentText(d))
	h.ended()

	h.press("enter")

	assert.Equal(t, []rune{'U'}, d.item.Unlocked, "the second character fills the window")
	assert.Contains(t, h.app.View().Content, "Unlocked U")
	h.advance()
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "U", d.prompt.Symbol.Text)
}

func TestGroupsLeaveTheCharacterCourseAlone(t *testing.T) {
	progress := seenCourses(2, listenGroups)
	chars := progress.Record(drill.Course{Kind: drill.Listen, Material: drill.Characters}, koch.LCWO)
	chars.Course.Level = 10
	h, d := startGroups(t, progress)
	h.typeText(sentText(d))
	h.ended()

	h.press("enter")

	assert.Equal(t, drill.GroupLength, d.item.Correct())
	assert.Empty(t, chars.Course.Recent)
	assert.Empty(t, chars.Stats)
	assert.Len(t, progress.Modes["listen:groups"].Course.Recent, drill.GroupLength)
}

func TestGroupsStartAtTheBottomOfTheirCourse(t *testing.T) {
	progress := seen(10, drill.Listen)
	h := newHarness(t, progress)
	h.startListenGroups()

	h.advance()

	d := h.drill()
	assert.Equal(t, koch.StartLevel, d.session.Course().Level)
	assert.NotEqual(t, phaseIntro, d.phase, "the character course introduced K and M")
	for _, s := range d.sent {
		assert.Contains(t, []string{"K", "M"}, s.Text)
	}
	assert.Equal(t, 10, progress.Modes["listen"].Course.Level)
}

func TestGroupsTabReplayKeepsTheAnswer(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))
	h.typeText("KM")
	h.ended()

	h.press("tab")

	assert.Len(t, h.sound.plays, 2)
	assert.Equal(t, "KM", string(d.typed))
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase, "the replay has not ended")
	h.ended()
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase)
}

func TestGroupsPauseClearsTheAnswerAndResumeReplays(t *testing.T) {
	h, d := startGroups(t, seenCourses(2, listenGroups))
	h.typeText("KM")

	h.press("esc")
	assert.Equal(t, phasePaused, d.phase)
	h.press("enter")

	assert.Equal(t, phasePrompt, d.phase)
	assert.Empty(t, d.typed)
	assert.Len(t, h.sound.plays, 2, "resuming plays the group again")
}

func TestGroupsIntroduceUnseenCharacters(t *testing.T) {
	h := newHarness(t, nil)
	h.startListenGroups()

	h.advance()

	d := h.drill()
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Symbol.Text)
	assert.Len(t, h.sound.plays, introRepeats)
	assert.Contains(t, h.app.View().Content, "New character")
}

func TestGroupsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	h.cfg.Settings.Session = 10
	h.startListenGroups()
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
	view := h.app.View().Content
	assert.Contains(t, view, "Listen · Groups session")
	assert.Contains(t, view, "10 answers, 5 correct (50%)")
	assert.Contains(t, view, "2 groups, 1 copied without an error")
	assert.NotContains(t, view, "mean response")
	assert.Equal(t, 2, r.summary.Items)
}

func TestGroupsNeedSound(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Sound = nil
	h.cfg.SoundError = assert.AnError

	h.startListenGroups()

	_, ok := h.app.current.(*menu)
	assert.True(t, ok)
	assert.Contains(t, h.app.View().Content, "Listen needs audio")
}
