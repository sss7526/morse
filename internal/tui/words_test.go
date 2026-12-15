package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

var listenCharacters = drill.Course{Kind: drill.Listen, Material: drill.Characters}

// seenWords returns progress with the Listen character and words courses at
// level 8, every unlocked character answered in both.
func seenWords() *store.File { return seenCourses(8, listenCharacters, listenWords) }

// startWords chooses Words on the Listen row, starts it on progress, and
// plays the first word.
func startWords(t *testing.T, progress *store.File) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, progress)
	h.cfg.Settings.Materials.Listen = drill.Words
	h.press("l")
	h.advance()
	d := h.drill()
	require.Equal(t, drill.Words, d.material)
	require.Equal(t, phasePrompt, d.phase)
	return h, d
}

func TestWordsPlayAWordAsOneWord(t *testing.T) {
	h, d := startWords(t, seenWords())

	assert.Regexp(t, `^[KMURESNA]+$`, sentText(d))
	assert.Contains(t, content.Words.All(), sentText(d))
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.sent}, d.durations), h.sound.plays[0].spans)
	view := h.app.View().Content
	assert.Contains(t, view, "Listen · Words")
	assert.Contains(t, view, "words   0/50")
	assert.Contains(t, view, "type the word you hear")
}

func TestWordsTypingShowsNoLength(t *testing.T) {
	h, d := startWords(t, seenWords())

	h.typeText("ma")

	panel := ansi.Strip(d.typingPanel())
	assert.Contains(t, panel, "MA_")
	assert.NotContains(t, panel, gapMark)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "MA_")
}

func TestWordsRightCopyCountsOneAnswer(t *testing.T) {
	progress := seenWords()
	h, d := startWords(t, progress)
	h.typeText(sentText(d))
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, progress.Modes["listen:words"].Course.Recent)
	assert.Empty(t, progress.Modes["listen"].Course.Recent)
	assert.Len(t, h.sound.plays, 1, "a right copy replays nothing")
	assert.Contains(t, h.app.View().Content, "copied right")
	assert.Contains(t, h.app.View().Content, "words   1/50")
}

func TestWordsMissReplaysTheWord(t *testing.T) {
	h, d := startWords(t, seenWords())
	sent := sentText(d)
	h.typeText(sent[:len(sent)-1])
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.False(t, d.item.Full())
	require.Len(t, h.sound.plays, 2)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	assert.Contains(t, h.app.View().Content, "missed")
	assert.Equal(t, []bool{false}, h.cfg.Progress.Modes["listen:words"].Course.Recent)
}

func TestWordsAnswerStopsAtMaxTyped(t *testing.T) {
	h, d := startWords(t, seenWords())

	h.typeText(strings.Repeat("M", drill.MaxTyped+4))

	assert.Len(t, d.typed, drill.MaxTyped)
}

func TestWordsSkipIntroductionsTheCharacterCourseGave(t *testing.T) {
	progress := seen(10, drill.Listen)

	_, d := startWords(t, progress)

	assert.Equal(t, koch.Progress{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, d.session.Course())
	assert.Regexp(t, `^[KMURESNA]+$`, sentText(d))
	assert.Equal(t, 10, progress.Modes["listen"].Course.Level)
}

func TestWordsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenWords())
	h.cfg.Settings.Session = 2
	h.cfg.Settings.Materials.Listen = drill.Words
	h.press("l")
	letters := 0
	for i := range 2 {
		h.advance()
		d := h.drill()
		letters += len(d.sent)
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
	assert.Contains(t, view, "Listen · Words session")
	assert.Contains(t, view, "2 words, 1 copied right (50%)")
	assert.NotContains(t, view, "answers")
	assert.NotContains(t, view, "mean response")
	answered := 0
	for _, c := range r.summary.Chars {
		answered += c.Answers
	}
	assert.Equal(t, letters, answered, "a row per sent letter")
}

func TestWordsUnlockShowsAndIntroducesTheLetter(t *testing.T) {
	progress := seenWords()
	for range koch.Window - 1 {
		progress.Modes["listen:words"].Course.Record(true)
	}
	h, d := startWords(t, progress)
	h.typeText(sentText(d))
	h.ended()

	h.press("enter")

	assert.Equal(t, []rune{'P'}, d.item.Unlocked)
	assert.Contains(t, h.app.View().Content, "Unlocked P")
	h.advance()
	assert.Equal(t, phaseIntro, d.phase, "the character course has not met P")
	assert.Equal(t, "P", d.prompt.Symbol.Text)
}

func TestWordsTabReplayKeepsTheAnswer(t *testing.T) {
	h, d := startWords(t, seenWords())
	h.typeText("MA")
	h.ended()

	h.press("tab")

	assert.Len(t, h.sound.plays, 2)
	assert.Equal(t, "MA", string(d.typed))
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase, "the replay has not ended")
	h.ended()
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase)
}

func TestWordsPauseClearsTheAnswerAndResumeReplays(t *testing.T) {
	h, d := startWords(t, seenWords())
	h.typeText("MA")

	h.press("esc")
	assert.Equal(t, phasePaused, d.phase)
	h.press("enter")

	assert.Equal(t, phasePrompt, d.phase)
	assert.Empty(t, d.typed)
	assert.Len(t, h.sound.plays, 2, "resuming plays the word again")
}
