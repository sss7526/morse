package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// ended delivers the end of the group's playback.
func (h *harness) ended() {
	h.t.Helper()
	h.send(endedMsg{current[*drillScreen](h).token})
}

func (h *harness) typeText(text string) {
	h.t.Helper()
	for _, r := range text {
		h.press(string(r))
	}
}

func TestGroupsPlaysAGroupAsOneWord(t *testing.T) {
	h := newHarness(t, seenCourses(4, listenGroups))
	d := h.start(listenGroups)

	require.Len(t, d.prompt.Word, drill.GroupLength)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.prompt.Word}, d.durations), h.sound.plays[0].spans)
	assert.Contains(t, h.view(), "Listen · Groups")
	assert.Contains(t, h.view(), "type the group you hear")
}

func TestGroupsSpaceCharactersAtTheFarnsworthGap(t *testing.T) {
	progress := seenCourses(4, listenGroups)
	h := newHarness(t, progress)
	h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 20, 10
	d := h.start(listenGroups)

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
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	require.Equal(t, phasePrompt, d.phase)

	h.send(tea.KeyPressMsg{Code: 'a', Text: "ab"})

	assert.Empty(t, d.typed)
}

func TestGroupsTypeDuringPlaybackAndSubmitAfter(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	sent := d.prompt.Word.Text()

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
	assert.Contains(t, h.view(), "5 of 5 right")
}

func TestEachMismatchDiffersWithoutColor(t *testing.T) {
	for name, answer := range map[string]func(sent string, h *harness) (typed string, marks []string){
		"a wrong character": func(sent string, h *harness) (string, []string) {
			wrong := h.other(sent[:1])
			return wrong + sent[1:], []string{wrongStyle.Render(wrong)}
		},
		"a missed character": func(sent string, _ *harness) (string, []string) {
			return sent[1:], []string{wrongStyle.Render(gapMark)}
		},
	} {
		h := newHarness(t, seenCourses(2, listenGroups))
		d := h.start(listenGroups)
		sent := d.prompt.Word.Text()
		require.NotEqual(t, sent[0], sent[1], "a repeated first character leaves the missed column open")
		typed, marks := answer(sent, h)

		h.typeText(typed)
		h.ended()
		h.press("enter")

		require.NotNil(t, d.item, name)
		for _, r := range sent[1:] {
			marks = append(marks, goodStyle.Render(string(r)))
		}
		rows := strings.Split(withoutColor(t, d.itemPanel()), "\n")
		require.GreaterOrEqual(t, len(rows), 2, name)
		assert.Equal(t, withoutColor(t, dimStyle.Render("typed ")+strings.Join(marks, " ")), rows[1], name)
	}
	assert.NotEqual(t, withoutColor(t, goodStyle.Render("K")), withoutColor(t, wrongStyle.Render("K")))
}

func TestGroupsBackspaceAndLengthLimit(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)

	h.typeText("KMKMKMK")
	assert.Equal(t, "KMKMK", string(d.typed), "the answer stops at the group's length")
	h.press("backspace")
	h.press("backspace")
	assert.Equal(t, "KMK", string(d.typed))
	h.press("#")
	assert.Equal(t, "KMK", string(d.typed), "# has no Morse pattern")
	assert.Contains(t, h.view(), "K M K "+gapMark+" "+gapMark)

	for range 5 {
		h.press("backspace")
	}
	assert.Empty(t, d.typed)
}

func TestGroupsMissReplaysTheGroup(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	sent := d.prompt.Word.Text()

	h.typeText(sent[:2] + sent[3:])
	h.ended()
	h.press("enter")

	require.NotNil(t, d.item)
	assert.False(t, d.item.Full())
	assert.GreaterOrEqual(t, d.item.Correct(), 4)
	require.Len(t, h.sound.plays, 2)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	view := h.view()
	assert.Contains(t, view, "sent")
	assert.Contains(t, view, "typed")
	assert.Contains(t, view, gapMark)
	assert.Contains(t, view, "4 of 5 right")
}

func TestGroupsEmptyAnswerScoresFiveMisses(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.Zero(t, d.item.Correct())
	assert.Len(t, h.cfg.Progress.Modes["listen:groups"].Course.Recent, drill.GroupLength)
}

func TestGroupsUnlockShowsAndIntroducesTheCharacter(t *testing.T) {
	progress := seenCourses(2, listenGroups)
	testutil.Fill(&progress.Modes["listen:groups"].Course, koch.Window-2)
	h := newHarness(t, progress)
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word.Text())
	h.ended()

	h.press("enter")

	assert.Equal(t, []rune{'U'}, d.item.Unlocked, "the second character fills the window")
	assert.Contains(t, h.view(), "Unlocked U")
	h.advance()
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "U", d.prompt.Word[0].Text)
}

func TestGroupsLeaveTheCharacterCourseAlone(t *testing.T) {
	progress := seenCourses(2, listenGroups)
	chars := progress.Record(listenCharacters)
	chars.Course.Level = 10
	h := newHarness(t, progress)
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word.Text())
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

	d := h.start(listenGroups)
	assert.Equal(t, koch.StartLevel, d.session.Course().Level)
	assert.NotEqual(t, phaseIntro, d.phase, "the character course introduced K and M")
	for _, s := range d.prompt.Word {
		assert.Contains(t, []string{"K", "M"}, s.Text)
	}
	assert.Equal(t, 10, progress.Modes["listen"].Course.Level)
}

func TestGroupsIntroduceUnseenCharacters(t *testing.T) {
	h := newHarness(t, nil)

	d := h.start(listenGroups)
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word[0].Text)
	assert.Len(t, h.sound.plays, introRepeats)
	assert.Contains(t, h.view(), "New character")
}

func TestGroupsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	h.cfg.Settings.Session = 10
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word.Text())
	for range 2 {
		h.ended()
		h.press("enter")
		h.advance()
	}

	r := current[*results](h)
	view := h.view()
	assert.Contains(t, view, "Listen · Groups session")
	assert.Contains(t, view, "10 answers, 5 correct (50%)")
	assert.Contains(t, view, "2 groups, 1 copied without an error")
	assert.NotContains(t, view, "mean response")
	assert.Equal(t, 2, r.summary.Items)
}
