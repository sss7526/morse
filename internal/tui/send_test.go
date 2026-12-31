package tui

import (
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
	"github.com/sss7526/morse/internal/store/storetest"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

func TestSendStraightKeyCorrect(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	assert.Contains(t, h.view(), "key the character shown")
	assert.Contains(t, h.view(), "Space key")
	prompt := d.prompt.Word()[0]

	h.now = h.now.Add(400 * ms)
	h.keyStraight(prompt.Pattern)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 400*ms, d.result.Response, "response runs to the first key press")
	assert.Len(t, h.store.answers, 1)
	elements := len(prompt.Pattern)
	require.Len(t, h.sound.keys, 2*elements)
	assert.Equal(t, []bool{true, false}, h.sound.keys[:2])

	view := h.view()
	assert.Contains(t, view, "correct, 0.40 s")
	assert.Contains(t, view, "20 WPM")
	assert.Contains(t, view, "gaps 1.0")
	assert.Contains(t, view, "code  ")
	assert.Contains(t, view, "sent  ")
	assert.Empty(t, h.sound.plays, "a correct answer plays nothing")
}

func TestSendIgnoresRepeatsAndUnboundKeys(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.press("space")
	repeat := keyMsg("space")
	repeat.IsRepeat = true
	h.send(repeat)
	h.press("space") // a second press with no release, as Windows repeats
	h.press("k")
	assert.Equal(t, []bool{true}, h.sound.keys)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendPressAfterTheGapEndsTheCharacter(t *testing.T) {
	// The flush timer has not fired yet, but the press shows the gap passed.
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.press("space")
	h.now = h.now.Add(60 * ms)
	h.release("space")
	h.now = h.now.Add(time.Second)
	h.press("space")
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, ".", d.keys.char.Pattern)
	assert.Equal(t, []bool{true, false}, h.sound.keys, "the late press sounds no sidetone")
}

func TestSendStraightKeyWithoutSound(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.mute()
	d := h.start(sendCharacters)
	h.keyStraight(d.prompt.Word()[0].Pattern)
	assert.True(t, d.result.Correct)
}

func TestSendStraightKeyResumesTheSavedDit(t *testing.T) {
	progress := seen(2, drill.Send)
	profile := progress.Profile()
	profile[keyer.Straight] = &keyer.Hand{Dit: 100 * ms}
	h := newHarness(t, progress)
	d := h.start(sendCharacters)
	require.Equal(t, phasePrompt, d.phase)

	h.keyStraightAt(d.prompt.Word()[0].Pattern, 120*ms)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct, "120 ms dits read as dits from the saved 100 ms, where 20 WPM's 60 ms makes them dahs")
	assert.Greater(t, profile[keyer.Straight].Dit, 100*ms, "the estimate moved toward the 120 ms keyed")
	assert.Equal(t, keyer.Straight, h.store.sitting.Keyer, "the store saves the keying of the keyer in use")
	assert.Len(t, h.store.answers, 1, "the answer saved the new estimate")
}

func TestSendSavesTheKeyerInUse(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.cfg.releases = false
	d := h.start(sendCharacters)
	assert.Equal(t, keyer.Straight, h.cfg.Settings.Keyer)
	assert.Equal(t, keyer.Tap, d.keys.keying.Kind(), "the terminal sends no releases")
	assert.Equal(t, keyer.Tap, d.sitting.Keyer)
}

func TestListenAndSendKeepTheirOwnSpeeds(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen, drill.Send))
	h.useKeyer(keyer.IambicB)
	h.cfg.Settings.WPM, h.cfg.Settings.SendWPM = 25, 15

	for range 2 {
		listen := h.start(listenCharacters)
		assert.Equal(t, 48*ms, listen.durations.Dit)
		h.press("esc")
		h.press("esc")
		h.press("enter")

		send := h.start(sendCharacters)
		assert.Equal(t, 80*ms, send.durations.Dit)
		assert.InDelta(t, 15, send.sitting.Speed.WPM, 0)
		h.press("[")
		mark, space, ok := h.sound.keyer.Next()
		assert.True(t, ok)
		assert.Equal(t, 80*ms, mark)
		assert.Equal(t, 80*ms, space)
		h.press("esc")
		h.press("esc")
		h.press("enter")
	}
}

func TestSendReleaseOutsidePromptStopsSidetone(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.press("space")
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)
	h.release("space")
	assert.Equal(t, []bool{true, false, false}, h.sound.keys)

	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	h.keyStraight(d.prompt.Word()[0].Pattern)
	assert.True(t, d.result.Correct, "the pause discarded the half-keyed character")
}

func TestSendReleaseFindsItsPressUnderAnotherModifier(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.press("space")
	h.send(tea.KeyReleaseMsg{Code: tea.KeySpace, Mod: tea.ModShift})
	assert.Equal(t, []bool{true, false}, h.sound.keys, "Shift pressed meanwhile renames the key")
	assert.Empty(t, d.keys.down)

	h = newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.IambicB)
	d = h.start(sendCharacters)
	h.press("[")
	h.send(tea.KeyReleaseMsg{Code: '[', ShiftedCode: '{', Text: "{", Mod: tea.ModShift})
	d.keys.keying.Paddle().Next()
	_, _, ok := d.keys.keying.Paddle().Next()
	assert.False(t, ok, "the paddle sends one dit and stops")
}

func TestSendWordsTapPaddleHeldPastTheCheck(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.cfg.Settings.Keyer = keyer.Tap
	d := h.start(sendWords)
	require.Equal(t, keyer.Tap, d.keys.keying.Kind())
	require.True(t, h.cfg.releases)
	var last string
	for i, sym := range d.prompt.Word() {
		if i > 0 {
			h.now = h.now.Add(2 * d.durations.Dit)
		}
		for _, e := range sym.Pattern {
			if last != "" {
				h.release(last)
			}
			last = "]"
			if e == '.' {
				last = "["
			}
			h.press(last)
			assert.Equal(t, string(e), h.runPaddle(d.keys.keying.Paddle()))
		}
	}
	msg, due, ok := lastTick[itemCheckMsg](h)
	require.True(t, ok)
	h.now = due
	h.send(msg)
	require.Equal(t, phasePrompt, d.phase, "the last key is still held")

	h.now = h.now.Add(100 * ms)
	h.ticks = nil
	h.release(last)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "the release checks again")
	assert.True(t, d.item.Full())
}

func TestSendTapPaddle(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.cfg.releases = false
	d := h.start(sendCharacters)
	require.Equal(t, keyer.Tap, d.keys.keying.Kind(), "no releases: the drill falls back to the tap paddle")
	require.NotNil(t, h.sound.keyer)
	assert.Contains(t, h.view(), "[ dit   ] dah")

	h.now = h.now.Add(250 * ms)
	for _, e := range d.prompt.Word()[0].Pattern {
		if e == '.' {
			h.press("[")
		} else {
			h.press("]")
		}
	}
	got := h.runPaddle(d.keys.keying.Paddle())
	assert.Equal(t, d.prompt.Word()[0].Pattern, got)
	assert.Equal(t, phasePrompt, d.phase)

	h.now = h.now.Add(119 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "the last element's space and 119 ms are under three dits")
	h.press("[")

	h.now = h.now.Add(ms)
	h.send(flushMsg{d.token})
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	_, _, queued := h.sound.keyer.Next()
	assert.False(t, queued, "the answer drops a press the paddle had yet to send")
	assert.Equal(t, 250*ms, d.result.Response)
	assert.NotContains(t, h.view(), "dah/dit", "keyer timing is exact, so no timing summary")
	assert.NotContains(t, h.cfg.Progress.Profile(), keyer.Straight, "a paddle saves no straight key dit")
}

func TestSendIambicKeysOnPaddleReleases(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.IambicB)
	d := h.start(sendCharacters)
	require.Equal(t, keyer.IambicB, d.keys.keying.Kind())
	h.press("]")
	h.press("[")
	h.release("]")
	h.release("[")
	got := h.runPaddle(d.keys.keying.Paddle())
	assert.Equal(t, "-.", got, "both taps sound, in press order")
}

func TestSendIgnoresStaleElements(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.Tap)
	d := h.start(sendCharacters)
	other, err := keyer.NewKeying(keyer.Tap, d.durations, keyer.Profile{}, keyer.ReadChars)
	require.NoError(t, err)
	cmd := h.send(elementMsg{other.Paddle(), keyer.Dit})
	assert.Nil(t, cmd)
	_, pending := d.keys.keying.Deadline()
	assert.False(t, pending)
}

func TestSendWordsWithAPaddle(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.useKeyer(keyer.IambicB)
	d := h.start(sendWords)
	require.NotNil(t, d.keys.keying.Paddle())
	assert.Contains(t, h.view(), "[ dit   ] dah   Enter done")
	for i, sym := range d.prompt.Word() {
		if i > 0 {
			h.now = h.now.Add(2 * d.durations.Dit)
		}
		for _, e := range sym.Pattern {
			key := "]"
			if e == '.' {
				key = "["
			}
			h.press(key)
			h.release(key)
			assert.Equal(t, string(e), h.runPaddle(d.keys.keying.Paddle()))
		}
	}
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Contains(t, h.cfg.Progress.Profile(), keyer.IambicB)
	assert.NotContains(t, ansi.Strip(d.itemPanel()), "WPM", "paddle timing is exact, so no timing line")
}

func TestSendWordsWithATapPaddleAndNoReleases(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.useKeyer(keyer.Tap)
	d := h.start(sendWords)
	require.False(t, h.cfg.releases)
	for i, sym := range d.prompt.Word() {
		if i > 0 {
			h.now = h.now.Add(2 * d.durations.Dit)
		}
		for _, e := range sym.Pattern {
			if e == '.' {
				h.press("[")
			} else {
				h.press("]")
			}
		}
		assert.Equal(t, sym.Pattern, h.runPaddle(d.keys.keying.Paddle()))
	}
	h.press("[")
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a word ends on its own with no key releases")
	assert.True(t, d.item.Full())
	_, _, queued := h.sound.keyer.Next()
	assert.False(t, queued, "the answer drops a press the paddle had yet to send")
}

func TestSendWordsRightEndsOnItsOwn(t *testing.T) {
	h, d := startSendWords(t)
	word := d.prompt.Word().Text()
	view := h.view()
	assert.Contains(t, view, "Send · Words")
	assert.Contains(t, view, "key the word shown")
	assert.Contains(t, view, "Space key   Enter done   Esc pause")

	h.keyItem(word, 60*ms)
	assert.Equal(t, phasePrompt, d.phase, "the item waits for its last character to end")
	assert.Contains(t, ansi.Strip(d.keyingPanel()), d.prompt.Word().Patterns()[0])

	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, h.cfg.Progress.Courses[sendWords].Standing.Recent)
	assert.Empty(t, h.cfg.Progress.Courses[sendCharacters].Standing.Recent, "the word counts toward its own course")
	view = h.view()
	assert.Contains(t, view, "keyed right")
	assert.Contains(t, view, "keyed ")
	assert.Contains(t, view, "20 WPM")
	assert.Empty(t, h.sound.plays, "a right word plays nothing")
	assert.Len(t, h.store.answers, 1)
}

func TestSendPhraseSubmitsOnSilence(t *testing.T) {
	h, d := startPhrase(t, sendPhrases, "how copy? over to you alone")
	last := d.prompt.Words[len(d.prompt.Words)-1]
	require.Equal(t, code.KN, last[0].Rune())
	h.keyItem(phraseRunes(d.prompt.Words), 60*ms)
	require.Equal(t, phasePrompt, d.phase)

	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "the word gaps end no phrase, and the silence after KN does")
	assert.True(t, d.item.Full())
	assert.Contains(t, h.view(), "keyed right")
	assert.Contains(t, h.view(), "words   5/50")
	rhythm := h.cfg.Progress.Profile()[keyer.Straight].Rhythm
	require.Contains(t, rhythm, keyer.BetweenDah)
	assert.InDelta(t, 3, rhythm[keyer.BetweenDah].Dits, 0.01, "the word gaps teach nothing")
}

func TestSendWordsKeyingOnCancelsTheCheck(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	stale := itemCheckMsg{d.token, d.keys.keying.MarkCount()}

	h.now = h.now.Add(100 * ms)
	h.press("space")
	h.send(stale)
	assert.Equal(t, phasePrompt, d.phase, "a key held keeps the item open")

	h.now = h.now.Add(60 * ms)
	h.release("space")
	h.send(stale)
	assert.Equal(t, phasePrompt, d.phase, "a mark keyed since the check keeps the item open")
}

func TestSendWordsCheckFromBeforeTheLastMarkWaits(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	early := itemCheckMsg{d.token, d.keys.keying.MarkCount() - 1}

	h.send(early)

	assert.Equal(t, phasePrompt, d.phase, "the check that follows the last mark submits the word")
}

func TestSendWordsCheckFromBeforeAPauseWaits(t *testing.T) {
	h, d := startSendWords(t)
	word := d.prompt.Word().Text()
	h.keyItem(word, 60*ms)
	stale, due, ok := lastTick[itemCheckMsg](h)
	require.True(t, ok)
	h.press("esc")
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	h.now = due.Add(-time.Second)
	h.keyItem(word, 60*ms)
	require.Equal(t, stale.marks, d.keys.keying.MarkCount())

	h.send(stale)
	assert.Equal(t, phasePrompt, d.phase, "a check from before the pause submits nothing")

	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestSendWordsMissWaitsForEnter(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem("EEEE", 100*ms)
	h.endItem()
	assert.Equal(t, phasePrompt, d.phase, "a missed word does not end on silence")

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback waits for Enter")
	assert.False(t, d.item.Full())
	assert.Contains(t, h.view(), "missed")
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, d.spans, h.sound.plays[0].spans, "the drill plays the word")
	assert.Equal(t, compareGap, h.sound.plays[0].delay)
	assert.Equal(t, []bool{false}, h.cfg.Progress.Courses[sendWords].Standing.Recent)
	assert.Empty(t, h.cfg.Progress.Profile(), "the drill learns against the word asked for")
}

func TestSendPhraseWithAMistakeWaitsForEnter(t *testing.T) {
	h, d := startPhrase(t, sendPhrases, "please send slower")
	h.keyItem("QRS PSI", 60*ms)
	h.endItem()
	assert.Equal(t, phasePrompt, d.phase)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, []bool{true, false}, d.item.Words)
}

func TestSendWordsEnterWithNothingKeyedWaits(t *testing.T) {
	h, d := startSendWords(t)
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendWordsEnterLeavesOutAHeldMark(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.now = h.now.Add(300 * ms)
	h.press("space")
	h.now = h.now.Add(60 * ms)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full(), "the mark still held is left out")
	require.NotEmpty(t, h.sound.keys)
	assert.False(t, h.sound.keys[len(h.sound.keys)-1], "the sidetone stops")
}

func TestSendWordsWithoutSound(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.mute()
	d := h.start(sendWords)
	require.Equal(t, phasePrompt, d.phase)
	h.keyItem("EEEE", 60*ms)

	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	h.nextItem()

	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendWordsLearnTheRhythm(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 100*ms)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	require.True(t, d.item.Full())

	profile := h.cfg.Progress.Keying
	require.Contains(t, profile, keyer.Straight)
	assert.NotEmpty(t, profile[keyer.Straight].Rhythm)
	assert.Greater(t, profile[keyer.Straight].Dit, 60*ms, "the saved dit moves toward the word's own")
	assert.Len(t, h.store.answers, 1)
}

func TestSendWordsReadTheLearnedRhythm(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords)
	in, between := keyer.Spread{Dits: 1.8, Spread: 0.2}, keyer.Spread{Dits: 7.4, Spread: 0.2}
	rhythm := keyer.Rhythm{
		keyer.InsideDit: in, keyer.InsideDah: in, keyer.BetweenDit: between, keyer.BetweenDah: between,
	}
	progress.Profile()[keyer.Straight] = &keyer.Hand{Rhythm: rhythm}
	h := newHarness(t, progress)
	d := h.start(sendWords)

	// Gaps of 2.5 dits inside letters would end characters on the textbook
	// rhythm; this learner's rhythm keeps them inside.
	word := d.prompt.Word().Text()
	for i, r := range word {
		sym, _ := code.Character(r)
		if i > 0 {
			h.now = h.now.Add(420 * ms)
		}
		for j, e := range sym.Pattern {
			if j > 0 {
				h.now = h.now.Add(150 * ms)
			}
			h.press("space")
			length := 60 * ms
			if e == '-' {
				length = 180 * ms
			}
			h.now = h.now.Add(length)
			h.release("space")
		}
	}
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestSendGroupsCountEachCharacter(t *testing.T) {
	h := newHarness(t, seenCourses(2, sendCharacters, sendGroups))
	d := h.start(sendGroups)
	assert.Contains(t, h.view(), "key the group shown")
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Len(t, h.cfg.Progress.Courses[sendGroups].Standing.Recent, len(d.prompt.Word()))
	assert.Contains(t, ansi.Strip(d.itemPanel()), "5 of 5 right")
}

func TestSendGroupsCountASurplusCharacterAsWrong(t *testing.T) {
	h := newHarness(t, seenCourses(2, sendCharacters, sendGroups))
	d := h.start(sendGroups)
	group := d.prompt.Word().Text()
	h.keyItem(h.other(group[:1])+group, 60*ms)
	h.endItem()
	require.Equal(t, phasePrompt, d.phase, "it reads as no group shown, so it waits for Enter")

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "5 of 6 right")
	assert.Contains(t, h.view(), "correct  83%")
	assert.Len(t, h.cfg.Progress.Courses[sendGroups].Standing.Recent, 6)
	require.Len(t, h.store.answers, 1)
	assert.Equal(t, []bool{true, true, true, true, true, false}, h.store.answers[0].Answers)
}

func TestSendCharactersEndAtTheDeadline(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	start := h.now
	h.press("space")
	h.now = h.now.Add(180 * ms)
	h.release("space")
	end, ok := d.keys.keying.Deadline()
	require.True(t, ok)
	ref, err := keyer.NewKeying(keyer.Straight, timingtest.Durations(t, h.cfg.Settings.Speed()), h.cfg.Progress.Profile(), keyer.ReadChars)
	require.NoError(t, err)
	ref.Down(start)
	ref.Up(start.Add(180 * ms))
	want, _ := ref.Deadline()
	assert.Equal(t, want, end, "the screen keys at the speed of the settings")

	h.now = end.Add(-ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "a flush before the keying's deadline keeps the character open")

	h.now = end
	h.send(flushMsg{d.token})
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, "-", d.keys.char.Pattern)
}

func TestSendCharactersEndAtTheLearnedGap(t *testing.T) {
	progress := seen(2, drill.Send)
	rhythm := keyer.Rhythm{keyer.InsideDah: {Dits: 3, Spread: 0.3}}
	progress.Profile()[keyer.Straight] = &keyer.Hand{Rhythm: rhythm}
	h := newHarness(t, progress)
	d := h.start(sendCharacters)
	require.Equal(t, phasePrompt, d.phase)

	h.press("space")
	h.now = h.now.Add(180 * ms)
	h.release("space")
	end, ok := d.keys.keying.Deadline()
	require.True(t, ok)
	assert.Greater(t, end.Sub(h.now), timing.CharGapDits*d.durations.Dit,
		"gaps of 3 dits inside a character keep it open past the standard gap")

	h.now = end.Add(-ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase)

	h.now = end
	h.send(flushMsg{d.token})
	assert.Equal(t, phaseFeedback, d.phase)
}

func TestSendCharactersLearnTheRhythm(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	pattern := d.prompt.Word()[0].Pattern
	h.keyStraight(pattern)
	require.True(t, d.result.Correct)

	assert.NotEmpty(t, h.cfg.Progress.Profile()[keyer.Straight].Rhythm, "a right answer teaches the straight key's rhythm")
	assert.Len(t, h.store.answers, 1)

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	h.keyStraight(wrongPattern(d.prompt.Word()[0].Pattern))
	require.False(t, d.result.Correct)
	assert.Empty(t, h.cfg.Progress.Profile()[keyer.Straight].Rhythm, "the drill learns against the character asked for")
}

func TestSendKeysAProsign(t *testing.T) {
	h := newHarness(t, prosigns(drill.Send, 2))
	d := h.start(sendProsigns)
	require.Equal(t, phasePrompt, d.phase)
	meaning := d.prompt.Word()[0].Label() + "  " + code.Meaning(d.prompt.Word()[0].Text)
	view := h.view()
	assert.Contains(t, view, meaning)
	assert.Contains(t, view, "key it as one character")

	h.keyStraight(d.prompt.Word()[0].Pattern)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Contains(t, h.view(), meaning)

	h.now = h.now.Add(enterGuard)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	first := map[string]string{ar: ".-", sk: "..."}[d.prompt.Word()[0].Text]

	h.keyStraight(first)

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct, "a gap after the first letter ends the answer there")
	assert.Equal(t, map[string]string{".-": "A", "...": "S"}[first], d.result.Answer.Text)
}

func TestSendWordsPauseClearsTheItem(t *testing.T) {
	h, d := startSendWords(t)
	h.keyPattern("--", 60*ms)
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)
	assert.Zero(t, d.keys.keying.MarkCount())
}

func TestSendWordsEachItemStartsEmpty(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.endItem()
	require.True(t, d.item.Full())

	h.nextItem()
	require.Equal(t, phasePrompt, d.phase)
	assert.Zero(t, d.keys.keying.MarkCount())
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestSendFinishDetachesKeyer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.Tap)
	d := h.start(sendCharacters)
	paddle := d.keys.keying.Paddle()
	h.press("esc")
	h.press("esc")
	current[*results](h)
	assert.Nil(t, h.sound.keyer)
	_, open := <-paddle.Sent()
	assert.False(t, open)
	assert.Contains(t, h.view(), "Send session")
}

func TestSendWordsEndTheSessionMidItem(t *testing.T) {
	h, _ := startSendWords(t)
	h.keyPattern("-.-", 60*ms)
	h.press("esc")
	h.press("esc")
	current[*results](h)
	assert.Contains(t, h.view(), "Send · Words session")
	assert.Empty(t, h.cfg.Progress.Courses[sendWords].Standing.Recent, "the unfinished word counts for nothing")
	assert.Nil(t, h.sound.keyer, "the paddle keyer is detached")
}

func TestSendStraightKeyWrong(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	wrong := wrongPattern(d.prompt.Word()[0].Pattern)
	h.keyStraight(wrong)

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, d.spans, h.sound.plays[0].spans, "the drill plays the character's code")
	assert.Equal(t, compareGap, h.sound.plays[0].delay)
	want, _ := code.Decode(wrong)
	assert.Contains(t, h.view(), "you sent "+want.Text)
}

func TestSendPatternWithNoCharacter(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.keyStraight("........")
	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	assert.Contains(t, h.view(), "you sent ........, no character", "HH is locked")
}

func TestPanelKeepsItsSize(t *testing.T) {
	progress := prosigns(drill.Send, 10)
	storetest.Learn(progress.Courses[sendProsigns], koch.Window-1)
	h := newHarness(t, progress)
	h.cfg.Settings.Materials.Send = drill.Prosigns
	h.press("s")
	ready := panelBox(t, h.view())
	require.Len(t, ready, panelHeight)
	h.advance()

	h.keyStraight("...---...")

	d := current[*drillScreen](h)
	require.Equal(t, phaseFeedback, d.phase)
	require.Equal(t, code.SOS, d.result.Unlocked, "a full window at 98% unlocks SOS")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	for _, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
	}
	assert.Contains(t, strings.Join(box, "\n"), "you sent SOS", "a prosign the course holds reads by name before it unlocks")
	assert.Contains(t, strings.Join(box, "\n"), "gaps 1.0 1.0 1.0 1.0 1.0 1.0 1.0 1.0 dits")
	assert.Contains(t, strings.Join(box, "\n"), "Unlocked SOS")
}

func TestKeyedTiming(t *testing.T) {
	c := keyer.Char{Marks: []keyer.Mark{
		{Element: keyer.Dah, Start: testutil.T0, Length: 180 * ms},
		{Element: keyer.Dit, Start: testutil.T0.Add(240 * ms), Length: 60 * ms},
		{Element: keyer.Dah, Start: testutil.T0.Add(390 * ms), Length: 180 * ms},
	}}
	read := func(ch keyer.Char, r keyer.Rhythm) keyer.Keyed { return keyedOf(t, r, ch.Marks...) }
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "gaps 1.0 1.5 dits"}, keyedTiming(read(c, keyer.Rhythm{}), c))

	dahs := keyer.Char{Marks: []keyer.Mark{{Element: keyer.Dah, Start: testutil.T0, Length: 240 * ms}}}
	assert.Equal(t, []string{"15 WPM"}, keyedTiming(read(dahs, keyer.Rhythm{}), dahs))
	long := keyer.Rhythm{keyer.DahLength: {Dits: 4, Spread: 0.3}}
	assert.Equal(t, []string{"20 WPM"}, keyedTiming(read(dahs, long), dahs), "a dah alone gives the dit at the rhythm's dah ratio")
}

func TestKeyedTimingUsesTheReadDit(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.press("space")
	h.now = h.now.Add(40 * ms)
	h.release("space")
	h.now = h.now.Add(60 * ms)
	h.press("space")
	h.now = h.now.Add(90 * ms)
	h.release("space")
	h.now = h.now.Add(time.Second)
	h.send(flushMsg{d.token})
	require.Equal(t, phaseFeedback, d.phase)
	require.Equal(t, "..", d.keys.char.Pattern)

	view := h.view()
	assert.Contains(t, view, "20 WPM", "the geometric mean of 40 and 90 ms is 60 ms; their average, 65 ms, reads 18 WPM")
	assert.Contains(t, view, "gaps 1.0 dits", "the 60 ms gap in a 65 ms dit reads 0.9")
}

func TestKeyedTimingUsesTheLearnedDahRatio(t *testing.T) {
	progress := seen(2, drill.Send)
	rhythm := keyer.Rhythm{keyer.DahLength: {Dits: 4, Spread: 0.3}}
	progress.Profile()[keyer.Straight] = &keyer.Hand{Rhythm: rhythm}
	h := newHarness(t, progress)
	d := h.start(sendCharacters)
	require.Equal(t, phasePrompt, d.phase)

	h.press("space")
	h.now = h.now.Add(240 * ms)
	h.release("space")
	h.now = h.now.Add(time.Second)
	h.send(flushMsg{d.token})
	require.Equal(t, phaseFeedback, d.phase)
	require.Equal(t, "-", d.keys.char.Pattern)

	assert.Contains(t, h.view(), "20 WPM", "a 240 ms dah at a dah ratio of 4 gives a 60 ms dit")
}
