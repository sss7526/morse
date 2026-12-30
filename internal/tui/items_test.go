package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/store/storetest"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

// listenItems holds two Listen materials whose answer is a typed item, each
// with progress that opens it and an answer to type.
var listenItems = []struct {
	course   drill.Course
	progress func() *store.Progress
	answer   string
}{
	{listenGroups, func() *store.Progress { return seenCourses(2, listenGroups) }, "KM"},
	{listenWords, seenWords, "MA"},
}

// meaningUnder checks that a feedback panel keeps its size, that its two
// rows line up, and that meaning stands alone on the line under them.
func meaningUnder(t *testing.T, box []string, answer, meaning string) {
	t.Helper()
	assert.Len(t, box, panelHeight)
	var rows []int
	for i, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
		text := strings.Trim(line, "│ ")
		if strings.HasPrefix(text, "sent  ") || strings.HasPrefix(text, answer+" ") {
			rows = append(rows, i)
		}
	}
	require.Len(t, rows, 2)
	assert.NotContains(t, box[rows[0]], meaning)
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, answer+" "))
	assert.Equal(t, meaning, strings.Trim(box[rows[1]+1], "│ "))
}

func TestGroupsPlaysAGroupAsOneWord(t *testing.T) {
	h := newHarness(t, seenCourses(4, listenGroups))
	d := h.start(listenGroups)

	require.Greater(t, len(d.prompt.Word()), 1)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.prompt.Word()}, d.durations), h.sound.plays[0].spans)
	assert.Contains(t, h.view(), "Listen · Groups")
	assert.Contains(t, h.view(), "type the group you hear")
}

func TestGroupsSpaceCharactersAtTheFarnsworthGap(t *testing.T) {
	progress := seenCourses(4, listenGroups)
	h := newHarness(t, progress)
	h.cfg.Settings.WPM, h.cfg.Settings.FWPM = 20, 10
	d := h.start(listenGroups)
	require.Greater(t, len(d.prompt.Word()), 1)

	gaps := 0
	for _, s := range h.sound.plays[0].spans {
		// Only a Farnsworth gap lasts longer than the standard gap between
		// characters.
		if !s.Down && s.Duration > timing.CharGapDits*d.durations.Dit {
			gaps++
		}
	}
	assert.Equal(t, len(d.prompt.Word())-1, gaps)
}

func TestWordsPlayAWordAsOneWord(t *testing.T) {
	h := newHarness(t, seenWords())
	d := h.start(listenWords)

	assert.Regexp(t, `^[KMURESNA]+$`, d.prompt.Word().Text())
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.prompt.Word()}, d.durations), h.sound.plays[0].spans)
	view := h.view()
	assert.Contains(t, view, "Listen · Words")
	assert.Contains(t, view, "words   0/50")
	assert.Contains(t, view, "type the word you hear")
}

func TestListenPhrasePlaysWordGaps(t *testing.T) {
	h, d := startPhrase(t, listenPhrases, "best regards, signing off")

	require.Len(t, d.prompt.Words, 5)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline(d.prompt.Words, d.durations), h.sound.plays[0].spans)
	gaps := 0
	for _, s := range h.sound.plays[0].spans {
		if !s.Down && s.Duration > timing.CharGapDits*d.durations.Dit {
			gaps++
		}
	}
	assert.Equal(t, 4, gaps)
	view := h.view()
	assert.Contains(t, view, "Listen · Phrases")
	assert.Contains(t, view, "words   0/50")
	assert.Contains(t, view, "type the phrase you hear")
	assert.NotContains(t, view, "signing off", "the prompt keeps the meaning back")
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
	sent := d.prompt.Word().Text()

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
	assert.Len(t, h.store.answers, 1)
	assert.Len(t, h.sound.plays, 1, "a full copy replays nothing")
	assert.Contains(t, h.view(), "5 of 5 right")
}

func TestEachGroupWaitsForItsOwnEnd(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word().Text())
	h.ended()
	h.press("enter")
	h.advance()
	require.Equal(t, phasePrompt, d.phase)

	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase, "the second group is still playing")

	h.ended()
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase)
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

func TestWordsAnswerStopsAtMaxTyped(t *testing.T) {
	h := newHarness(t, seenWords())
	d := h.start(listenWords)

	h.typeText(strings.Repeat("M", d.session.MaxTyped()+4))

	assert.Len(t, d.typed, d.session.MaxTyped())
}

func TestPhraseTypingTakesSpaces(t *testing.T) {
	h, d := startPhrase(t, listenPhrases, "please send slower")

	h.press("space")
	assert.Empty(t, d.typed, "no space comes first")
	h.typeText("qrs  ")
	assert.Equal(t, "QRS ", string(d.typed), "no space follows a space")
	assert.Contains(t, h.view(), "QRS _")
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase, "the phrase has not played through")

	h.ended()
	h.press("space")
	assert.Equal(t, phasePrompt, d.phase, "Space never submits a phrase")
	h.typeText("pse")
	assert.Contains(t, h.view(), "Enter submit")
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestItemTabReplayKeepsTheAnswer(t *testing.T) {
	for _, tc := range listenItems {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, tc.progress())
			d := h.start(tc.course)
			h.typeText(tc.answer)
			h.ended()

			h.press("tab")

			assert.Len(t, h.sound.plays, 2)
			assert.Equal(t, tc.answer, string(d.typed))
			stops := h.sound.stops
			h.press("enter")
			assert.Equal(t, phaseFeedback, d.phase, "the item has played through once")
			assert.Equal(t, stops+1, h.sound.stops, "the answer ends the replay")
		})
	}
}

func TestItemPauseClearsTheAnswerAndResumeReplays(t *testing.T) {
	for _, tc := range listenItems {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, tc.progress())
			d := h.start(tc.course)
			h.typeText(tc.answer)
			h.ended()

			h.press("esc")
			assert.Equal(t, phasePaused, d.phase)
			h.press("enter")

			assert.Equal(t, phasePrompt, d.phase)
			assert.Empty(t, d.typed)
			assert.Len(t, h.sound.plays, 2, "resuming plays the item again")
			h.press("enter")
			assert.Equal(t, phasePrompt, d.phase, "the emptied answer waits for that playing to end")
		})
	}
}

func TestFlashWholeItemsReplay(t *testing.T) {
	for _, tc := range flashWholeItems {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seenCourses(tc.level, flashCharacters, tc.course))
			d := h.start(tc.course)
			h.typeText("KM")
			h.ended()
			before := len(h.ticks)

			h.press("tab")

			assert.Len(t, lampEdges(h, before), len(d.spans)+1, "Tab shows the item again")
			assert.Equal(t, "KM", string(d.typed))

			h.press("esc")
			h.press("enter")
			require.Equal(t, phasePrompt, d.phase)
			assert.Empty(t, d.typed)
			h.press("enter")
			assert.Equal(t, phasePrompt, d.phase, "after a pause the answer waits for the lamp to finish again")
		})
	}
}

func TestWordsRightCopyCountsOneAnswer(t *testing.T) {
	progress := seenWords()
	h := newHarness(t, progress)
	d := h.start(listenWords)
	h.typeText(d.prompt.Word().Text())
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, progress.Courses[listenWords].Standing.Recent)
	assert.Empty(t, progress.Courses[listenCharacters].Standing.Recent)
	assert.Len(t, h.sound.plays, 1, "a right copy replays nothing")
	assert.Contains(t, h.view(), "copied right")
	assert.Contains(t, h.view(), "words   1/50")
}

func TestGroupsEmptyAnswerScoresFiveMisses(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	right, _ := d.item.Score()
	assert.Zero(t, right)
	assert.Len(t, h.cfg.Progress.Courses[listenGroups].Standing.Recent, len(d.prompt.Word()))
}

func TestGroupsMissReplaysTheGroup(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenGroups))
	d := h.start(listenGroups)
	sent := d.prompt.Word().Text()

	h.typeText(sent[:2] + sent[3:])
	h.ended()
	h.press("enter")

	require.NotNil(t, d.item)
	assert.False(t, d.item.Full())
	right, _ := d.item.Score()
	assert.GreaterOrEqual(t, right, 4)
	require.Len(t, h.sound.plays, 2)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	view := h.view()
	assert.Contains(t, view, "sent")
	assert.Contains(t, view, "typed")
	assert.Contains(t, view, gapMark)
	assert.Contains(t, view, "4 of 5 right")
}

func TestWordsMissReplaysTheWord(t *testing.T) {
	h := newHarness(t, seenWords())
	d := h.start(listenWords)
	sent := d.prompt.Word().Text()
	h.typeText(sent[:len(sent)-1])
	h.ended()

	h.press("enter")

	require.NotNil(t, d.item)
	assert.False(t, d.item.Full())
	require.Len(t, h.sound.plays, 2)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	assert.Contains(t, h.view(), "missed")
	assert.Equal(t, []bool{false}, h.cfg.Progress.Courses[listenWords].Standing.Recent)
}

func TestFlashGroupsShowAMissAgain(t *testing.T) {
	h := newHarness(t, seenCourses(4, flashCharacters, flashGroups))
	h.mute()
	d := h.start(flashGroups)
	spans := timing.Timeline([]code.Word{d.prompt.Word()}, d.durations)
	require.NotEqual(t, "KKKKK", d.prompt.Word().Text())
	h.typeText("KKKKK")
	h.ended()
	before := len(h.ticks)
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	assert.Contains(t, h.view(), "sent  "+strings.Join(strings.Split(d.prompt.Word().Text(), ""), " "))
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(compareGap+timing.Total(spans)+h.cfg.Settings.Pause()), due)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "the lamp shows the group again")
	assert.Contains(t, h.view(), strings.Repeat("░", fullPanel.lampWidth))

	h.nextItem()
	assert.Equal(t, phasePrompt, d.phase, "Enter ends the replay")
	assert.False(t, d.lit)
}

func TestFlashGroupsPlayNoSound(t *testing.T) {
	h := newHarness(t, seenCourses(4, flashCharacters, flashGroups))
	d := h.start(flashGroups)
	require.NotEqual(t, "KKKKK", d.prompt.Word().Text())
	h.typeText("KKKKK")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	assert.Empty(t, h.sound.plays, "a missed Flash group plays nothing, even with audio")
}

func TestFlashWholeItemsMoveOnFromARightAnswer(t *testing.T) {
	for _, tc := range flashWholeItems {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seenCourses(tc.level, flashCharacters, tc.course))
			d := h.start(tc.course)
			h.typeText(d.prompt.Word().Text())
			h.press("enter")
			require.Equal(t, phasePrompt, d.phase, "the lamp has yet to finish the item")
			h.ended()
			before := len(h.ticks)

			h.press("enter")

			require.Equal(t, phaseFeedback, d.phase)
			require.True(t, d.item.Full())
			assert.Empty(t, lampEdges(h, before))
			assert.NotContains(t, h.view(), "Enter next")
			_, due, ok := lastTick[nextMsg](h)
			require.True(t, ok)
			assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due)
		})
	}
}

func TestFlashWholeItemsShowAMissAgain(t *testing.T) {
	for _, tc := range flashWholeItems {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seenCourses(tc.level, flashCharacters, tc.course))
			d := h.start(tc.course)
			h.typeText("EE")
			h.ended()
			before := len(h.ticks)

			h.press("enter")

			require.Equal(t, phaseFeedback, d.phase)
			require.False(t, d.item.Full())
			assert.Len(t, lampEdges(h, before), len(d.spans)+1, "the lamp shows the item again")
			_, due, ok := lastTick[nextMsg](h)
			require.True(t, ok)
			assert.Equal(t, h.now.Add(d.reflashHold()), due, "the next item comes without Enter")
			assert.Contains(t, h.view(), strings.Repeat("░", fullPanel.lampWidth))
			assert.Contains(t, h.view(), "missed")
			h.send(lampMsg{d.token, true})
			assert.Contains(t, h.view(), strings.Repeat("█", fullPanel.lampWidth))

			h.nextItem()
			assert.Equal(t, phasePrompt, d.phase, "Enter ends the replay")
			assert.Empty(t, h.sound.plays, "Flash plays nothing, even with audio")
		})
	}
}

func TestListenWordsMoveOnWithoutEnter(t *testing.T) {
	h := newHarness(t, seenWords())
	d := h.start(listenWords)
	h.typeText(d.prompt.Word().Text())
	h.ended()

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.NotNil(t, cmd, "the feedback schedules the next word")
	assert.NotContains(t, h.view(), "Enter next")
	h.now = h.now.Add(enterGuard)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "Enter leaves the feedback alone")
}

func TestListenCallsignsFeedbackWaitsForEnter(t *testing.T) {
	h := newHarness(t, seenCourses(24, listenCharacters, listenCallsigns))
	d := h.start(listenCallsigns)
	h.typeText(d.prompt.Word().Text())
	h.ended()

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback schedules no next callsign")
	assert.Contains(t, h.view(), "Enter next   Esc pause")
	h.now = h.now.Add(enterGuard - ms)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "a second Enter right after the first leaves the feedback up")

	h.now = h.now.Add(ms)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	assert.Len(t, h.sound.plays, 2, "the next callsign plays")
}

func TestListenCallsignsMissWaitsForEnter(t *testing.T) {
	h := newHarness(t, seenCourses(24, listenCharacters, listenCallsigns))
	d := h.start(listenCallsigns)
	h.typeText("EE")
	h.ended()

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback schedules no next callsign")
	require.Len(t, h.sound.plays, 2, "a miss plays the callsign again")
	stops := h.sound.stops
	h.nextItem()
	require.Equal(t, phasePrompt, d.phase)
	assert.Greater(t, h.sound.stops, stops, "the replay stops for the next callsign")
}

func TestSendWordsFeedbackWaitsForEnter(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	cmd := h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback schedules no next word")
	assert.Contains(t, h.view(), "Enter next   Esc pause")

	h.now = h.now.Add(enterGuard - ms)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "an Enter as the word ends leaves the feedback up")

	h.now = h.now.Add(ms)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	assert.Nil(t, d.item)
	assert.Contains(t, h.view(), "key the word shown")
}

func TestGroupsUnlockShowsAndIntroducesTheCharacter(t *testing.T) {
	progress := seenCourses(2, listenGroups)
	storetest.Learn(progress.Courses[listenGroups], koch.Window-2)
	h := newHarness(t, progress)
	d := h.start(listenGroups)
	h.typeText(d.prompt.Word().Text())
	h.ended()

	h.press("enter")

	assert.Equal(t, 'U', d.item.Unlocked)
	assert.Contains(t, h.view(), "Unlocked U")
	h.advance()
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "U", d.prompt.Word()[0].Text)
}

func TestWordsTypingShowsNoLength(t *testing.T) {
	h := newHarness(t, seenWords())
	d := h.start(listenWords)

	h.typeText("ma")

	panel := ansi.Strip(d.typingPanel())
	assert.Contains(t, panel, "MA_")
	assert.NotContains(t, panel, gapMark)
	assert.Contains(t, h.view(), "MA_")
}

func TestFlashTypingShowsTheLampAndNoLength(t *testing.T) {
	for _, tc := range []struct {
		level     int
		course    drill.Course
		item, ask string
	}{
		{26, flashWords, "CONGRATULATIONS", "type the word you see"},
		{37, flashCallsigns, "JQ0RLJ/P", "type the callsign you see"},
	} {
		t.Run(tc.course.Name(), func(t *testing.T) {
			h := newHarness(t, seenCourses(tc.level, flashCharacters, tc.course))
			d := h.start(tc.course)
			words, err := code.Encode(tc.item)
			require.NoError(t, err)
			d.prompt = drill.Prompt{Words: words}
			h.send(lampMsg{d.token, true})

			empty := ansi.Strip(d.typingPanel())
			assert.Contains(t, empty, strings.Repeat("█", fullPanel.lampWidth))
			assert.Contains(t, empty, tc.ask)
			assert.NotContains(t, empty, gapMark)

			h.typeText(tc.item)
			full := h.view()
			assert.Contains(t, full, tc.item+"_")
			assert.Contains(t, full, strings.Repeat("█", fullPanel.lampWidth))
			assert.Len(t, panelBox(t, full), panelHeight)
		})
	}
}

func TestSendPhraseShowsTheTextRead(t *testing.T) {
	h, d := startPhrase(t, sendPhrases, "how do you copy?")
	view := h.view()
	assert.Contains(t, view, "HW CPY? AR")
	assert.Contains(t, view, "how do you copy?")
	assert.Contains(t, view, "key the phrase shown")

	h.keyItem("HW CPY", 60*ms)
	h.now = h.now.Add(timing.CharGapDits * 60 * ms)
	h.keyPattern("......-", 60*ms)
	assert.Contains(t, h.view(), " HW CPY# ")
	h.now = h.now.Add(timing.CharGapDits * 60 * ms)
	h.keyItem(ar, 60*ms)
	assert.Contains(t, h.view(), " HW CPY#AR ")

	assert.NotContains(t, ansi.Strip(d.keyingPanel()), ".-.-.", "a phrase's marks run wider than the panel")
}

func TestSendPhraseShowsWordsKeyedOnTheTapPaddle(t *testing.T) {
	h := newHarness(t, seenCourses(42, sendPhrases))
	h.useKeyer(keyer.Tap)
	d := h.start(sendPhrases)
	require.Equal(t, keyer.Tap, d.keys.keying.Kind())
	// runPaddle leaves the clock a dit after the last mark.
	gap := time.Duration(0)
	for _, w := range d.prompt.Words {
		for _, pattern := range w.Patterns() {
			h.now = h.now.Add(gap * 60 * ms)
			for _, e := range pattern {
				h.press(map[rune]string{'.': "[", '-': "]"}[e])
			}
			h.runPaddle(d.keys.keying.Paddle())
			gap = 2
		}
		gap = 6
	}

	text := phraseText(d.prompt.Words)
	assert.Equal(t, 2, strings.Count(h.view(), text), "the phrase and the text read, both in words:\n%s", h.view())
}

func TestItemPanelsShowThePromptsMeaning(t *testing.T) {
	const meaning = "a meaning no list holds"

	h := newHarness(t, seenWords())
	d := h.start(listenWords)
	d.prompt.Meaning = meaning
	h.typeText(d.prompt.Word().Text())
	h.ended()
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(d.itemPanel()), meaning)

	_, d = startSendWords(t)
	d.prompt.Meaning = meaning
	assert.Contains(t, ansi.Strip(d.keyingPanel()), meaning)
}

func TestSendItemWithoutMeaning(t *testing.T) {
	h, d := startSendWords(t)
	panel := strings.Split(ansi.Strip(d.keyingPanel()), "\n")
	require.GreaterOrEqual(t, len(panel), 2)
	assert.Empty(t, panel[1], "a word has no meaning line")

	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.endItem()

	box := panelBox(t, h.view())
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "))
}

func TestPhraseFeedbackShowsMeaning(t *testing.T) {
	const meaning = "thank you, best regards, end"
	h, d := startPhrase(t, listenPhrases, meaning)
	h.typeText("TU 73 SK")
	h.ended()

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback waits for Enter")
	view := h.view()
	assert.Contains(t, view, "sent  TU 73 SK ")
	assert.Contains(t, view, "typed TU 73 SK ")
	assert.Contains(t, view, meaning)
	assert.Contains(t, view, "copied right")
	assert.Contains(t, view, "words   3/50")
	assert.Contains(t, view, "Enter next")
	assert.Len(t, h.sound.plays, 1)
}

func TestPhraseMeaningTakesItsOwnLine(t *testing.T) {
	h, _ := startPhrase(t, listenPhrases, "my antenna")
	h.typeText("ANT E")
	h.ended()
	h.press("enter")

	box := panelBox(t, h.view())
	assert.Equal(t, "my antenna", strings.Trim(box[lineOf(t, box, "typed ")+1], "│ "), "though it fits beside the phrase")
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
		sent := d.prompt.Word().Text()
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

func TestSendWordsUnreadableShowsHash(t *testing.T) {
	h, d := startSendWords(t)
	h.keyPattern("........", 60*ms)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(d.itemPanel()), "#")
}

func TestSendWordsMissShowsThePatterns(t *testing.T) {
	h, d := startSendWords(t)
	first := d.prompt.Word()[0]
	wrong, ok := code.Character([]rune(h.other(first.Text))[0])
	require.True(t, ok)
	h.keyItem(wrong.Text+d.prompt.Word().Text()[1:], 60*ms)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(),
		first.Text+" "+first.Pattern+"   keyed "+wrong.Pattern)
}

func TestItemPanelKeepsItsSize(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords)
	storetest.Learn(progress.Courses[sendWords], koch.Window-1)
	h := newHarness(t, progress)
	d := h.start(sendWords)
	h.keyItem("EEEE", 60*ms)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.NotZero(t, d.item.Unlocked)
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	assert.Contains(t, strings.Join(box, "\n"), "keyed", "the missed word spells out a wrong character")
	assert.Contains(t, strings.Join(box, "\n"), "Unlocked ")
}

func TestItemPanelCutsRowsPastItsWidth(t *testing.T) {
	for _, course := range []drill.Course{listenWords, flashWords} {
		t.Run(course.Name(), func(t *testing.T) {
			h := newHarness(t, seenCourses(26, listenCharacters, flashCharacters, listenWords, flashWords))
			d := h.start(course)
			d.item = &drill.ItemResult{Pairs: slices.Repeat([]drill.Pair{{Typed: 'E'}, {Sent: 'S', Typed: 'S'}}, 12), Unlocked: 'Q'}
			d.phase = phaseFeedback

			box := panelBox(t, h.view())

			assert.Len(t, box, panelHeight)
			assert.Equal(t, rowColumn(t, box, "sent"), rowColumn(t, box, "typed"))
			assert.Contains(t, box[lineOf(t, box, "sent")], "…")
		})
	}
}

func TestVocabularyPanelKeepsItsSize(t *testing.T) {
	progress := func() *store.Progress {
		f := vocabularyProgress(sendQCodes)
		storetest.Learn(f.Courses[sendQCodes], koch.Window-1)
		return f
	}
	h, d := startItem(t, progress, sendQCodes, "QRM")
	h.keyItem("QTN", 60*ms)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	require.NotZero(t, d.item.Unlocked, "a full window at 98% unlocks the next character")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	for _, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
	}
	text := strings.Join(box, "\n")
	assert.Contains(t, text, "sent  Q R M   interference from stations")
	assert.Contains(t, text, "Unlocked H")
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "))
}

func TestListenLongAnswerMovesTheMeaning(t *testing.T) {
	h, d := startItem(t, func() *store.Progress { return vocabularyProgress(listenQCodes) }, listenQCodes, "QRM")
	h.typeText("TTARM")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, d.item.Pairs, 5, "QRM against TTARM takes five columns")
	meaningUnder(t, panelBox(t, h.view()), "typed", "interference from stations")
}

func TestSendLongAnswerMovesTheMeaning(t *testing.T) {
	progress := func() *store.Progress {
		f := vocabularyProgress(sendQCodes)
		storetest.Learn(f.Courses[sendQCodes], koch.Window-1)
		return f
	}
	h, d := startItem(t, progress, sendQCodes, "QRM")
	h.keyItem("TTNRM", 60*ms)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, d.item.Pairs, 5)
	require.NotZero(t, d.item.Unlocked)
	meaningUnder(t, panelBox(t, h.view()), "keyed", "interference from stations")
}

func TestSendWordsMissKeepsThePanelHeight(t *testing.T) {
	h, d := startSendWords(t)
	rows := strings.Count(h.view(), "\n")
	h.keyItem("EEEEEEEE", 60*ms)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, wrongPatterns(d.item.Pairs, d.keys.keyedItem.Patterns(), panelInner), maxWrongLines)
	assert.Equal(t, rows, strings.Count(h.view(), "\n"))
}

func TestPhraseFeedbackFits(t *testing.T) {
	h := newHarness(t, seenCourses(42, listenPhrases))
	d := h.start(listenPhrases)
	words, err := code.Encode("VE3QRS/P DE W1XYZ/M W1XYZ/M <AR>")
	require.NoError(t, err)
	d.prompt = drill.Prompt{Words: words, Meaning: "thanks for the contact, best regards, end"}
	var pairs []drill.Pair
	for _, sym := range d.prompt.Word() {
		pairs = append(pairs, drill.Pair{Sent: sym.Rune(), Typed: 'E'})
	}
	d.phase, d.item = phaseFeedback, &drill.ItemResult{Pairs: pairs, Words: make([]bool, 5)}
	lines := strings.Split(ansi.Strip(d.itemPanel()), "\n")
	assert.Equal(t, "VE3QRS/P DE W1XYZ/M W1XYZ/M AR", lines[0][len("sent  "):], "a phrase of 30 columns keeps its label")

	for range 8 {
		pairs = append(pairs, drill.Pair{Typed: 'E'})
	}
	d.item.Pairs, d.item.Unlocked = pairs, 'X'
	lines = strings.Split(ansi.Strip(d.itemPanel()), "\n")
	assert.Equal(t, "VE3QRS/P DE W1XYZ/M W1XYZ/M AR"+strings.Repeat(gapMark, 8), lines[0], "a wider row drops its label")

	for range 8 {
		pairs = append(pairs, drill.Pair{Typed: 'E'})
	}
	d.item.Pairs = pairs
	lines = strings.Split(ansi.Strip(d.itemPanel()), "\n")
	for _, row := range lines[:2] {
		assert.Equal(t, panelInner, lipgloss.Width(row), row)
		assert.True(t, strings.HasSuffix(row, "…"), row)
	}
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	for _, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
	}
}

func TestSendPhraseFeedbackFits(t *testing.T) {
	progress := seenCourses(26, sendCharacters, sendPhrases)
	storetest.Learn(progress.Courses[sendPhrases], koch.Window-1)
	h := newHarness(t, progress)
	d := h.start(sendPhrases)
	// Every word but the first is right, so the newest character's own
	// answers still pass.
	text := phraseRunes(d.prompt.Words)
	h.keyItem("EE"+text, 60*ms)
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	require.NotZero(t, d.item.Unlocked)
	assert.Len(t, strings.Split(d.itemPanel(), "\n"), panelHeight-4, "the panel is full")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	for _, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
	}
}

func TestSendPhraseTimingShowsWordGaps(t *testing.T) {
	h, d := startPhrase(t, sendPhrases, "please send slower")
	h.keyItem(phraseRunes(d.prompt.Words), 60*ms)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "inside 1.0   between 3.0   words 7.0 dits")

	h, d = startPhrase(t, sendPhrases, "please send slower")
	h.keyItem("QRS PSI", 60*ms)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "inside 1.0 dits")
	assert.NotContains(t, h.view(), "between", "nothing tells a missed phrase's word gaps from the rest")
	assert.Contains(t, h.view(), "2 words right")
}

func TestPhraseMissCountsTheWordsRight(t *testing.T) {
	h, d := startPhrase(t, listenPhrases, "please repeat the signal report")
	h.typeText("PSE RPT RSN")
	h.ended()
	h.press("enter")

	assert.Contains(t, h.view(), "2 of 3 words right")
	require.Len(t, h.sound.plays, 2, "a missed phrase plays again")
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
}

func TestTailText(t *testing.T) {
	assert.Equal(t, strings.Repeat("K", panelInner), tailText(strings.Repeat("K", panelInner), panelInner))
	assert.Equal(t, "…"+strings.Repeat("K", panelInner-3)+"AR", tailText(strings.Repeat("K", panelInner)+"AR", panelInner))
}

func TestPhraseRowsMarkWords(t *testing.T) {
	pair := func(sent, typed rune) drill.Pair { return drill.Pair{Sent: sent, Typed: typed} }
	k, _ := code.Character('K')
	end, _ := code.Character(code.AR)
	words := []code.Word{{k, k}, {k}, {end}}

	sent, typed := phraseRows([]drill.Pair{
		pair('K', 'K'), pair('K', 0), pair(0, 'E'), pair('K', code.AR), pair(code.AR, 'R'),
	}, words)

	assert.Equal(t, "KK· K· AR", ansi.Strip(sent), "an extra character stays with the word before it")
	assert.Equal(t, "K·E AR R·", ansi.Strip(typed), "a mark fills the column beside a narrower label")
}

func TestWrongPatterns(t *testing.T) {
	assert.Empty(t, wrongPatterns([]drill.Pair{{Sent: 'M', Typed: 'M'}, {Sent: 'E', Typed: 'E'}}, []string{"--", "."}, panelInner),
		"a right item")
	assert.Equal(t, []string{"K -.-   keyed .-."},
		wrongPatterns([]drill.Pair{{Sent: 'M', Typed: 'M'}, {Sent: 'K', Typed: 'R'}}, []string{"--", ".-."}, panelInner),
		"a wrong character")
	assert.Equal(t, []string{"K -.-   keyed nothing"},
		wrongPatterns([]drill.Pair{{Sent: 'K'}, {Sent: 'E', Typed: 'E'}}, []string{"."}, panelInner),
		"a character left out")
	assert.Equal(t, []string{"extra   keyed .-."},
		wrongPatterns([]drill.Pair{{Sent: 'E', Typed: 'E'}, {Typed: 'R'}}, []string{".", ".-."}, panelInner),
		"a character in excess")
	assert.Equal(t, []string{"K -.-   keyed ........"},
		wrongPatterns([]drill.Pair{{Sent: 'K', Typed: code.Unreadable}}, []string{"........"}, panelInner),
		"an unreadable pattern")
	assert.Equal(t, []string{"AR .-.-.   keyed .-."},
		wrongPatterns([]drill.Pair{{Sent: code.AR, Typed: 'R'}}, []string{".-."}, panelInner),
		"a prosign by name")

	var five []drill.Pair
	for _, r := range "KMRSA" {
		five = append(five, drill.Pair{Sent: r, Typed: 'E'})
	}
	assert.Equal(t, []string{"K -.-   keyed .", "M --    keyed ."},
		wrongPatterns(five, []string{".", ".", ".", ".", "."}, panelInner),
		"five wrong columns show the first two, padded to one width")
	assert.Equal(t, []string{"K -.-   keyed nothing", "extra   keyed .-.    "},
		wrongPatterns([]drill.Pair{{Sent: 'K'}, {Typed: 'R'}}, []string{".-."}, panelInner),
		"lines of one width")
}

func TestWrongPatternsFitThePanel(t *testing.T) {
	lines := wrongPatterns([]drill.Pair{{Sent: code.AR, Typed: code.Unreadable}}, []string{strings.Repeat(".-", 30)}, panelInner)

	require.Len(t, lines, 1)
	assert.Equal(t, panelInner, lipgloss.Width(lines[0]))
	assert.True(t, strings.HasSuffix(lines[0], "…"), lines[0])
}

func TestItemTimingLeavesOutWhatTheItemLacks(t *testing.T) {
	mark := func(start, length int) keyer.Mark {
		return keyer.Mark{Start: testutil.T0.Add(time.Duration(start) * ms), Length: time.Duration(length) * ms}
	}
	read := func(marks ...keyer.Mark) []string {
		return itemTiming(keyedOf(t, keyer.Rhythm{}, marks...), make([]code.Word, 1))
	}

	assert.Equal(t, []string{"20 WPM"}, read(mark(0, 60)), "E has no dah and no gap")
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "inside 1.0 dits"},
		read(mark(0, 180), mark(240, 60)), "N has no gap between characters")
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "inside 1.0   between 3.0 dits"},
		read(mark(0, 180), mark(240, 60), mark(480, 60)), "NE")
}

func TestGapText(t *testing.T) {
	assert.Equal(t, "9.9", gapText(9.94))
	assert.Equal(t, "10", gapText(9.95))
	assert.Equal(t, "23", gapText(23.4))
}
