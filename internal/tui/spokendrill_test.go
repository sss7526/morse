package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// startSpoken opens c's drill in the screen reader mode and returns it with the
// line it opened with. The first prompt waits for Enter.
func startSpoken(t *testing.T, progress *store.Progress, c drill.Course) (*harness, *drillScreen, string) {
	t.Helper()
	h := newSpokenHarness(t)
	h.cfg.Progress = progress
	*h.cfg.Settings.Materials.For(c.Skill) = c.Material
	line := h.saidFor(rowKey(t, c.Skill))
	return h, current[*drillScreen](h), line
}

// sendPattern keys pattern on the tap paddle and returns the line the drill
// said once the character ended.
func (h *harness) sendPattern(pattern string) string {
	h.t.Helper()
	d := current[*drillScreen](h)
	for _, e := range pattern {
		h.press(map[rune]string{code.Dit: "[", code.Dah: "]"}[e])
		h.runPaddle(d.keys.keying.Paddle())
	}
	end, ok := d.keys.keying.Deadline()
	require.True(h.t, ok)
	h.now = end
	return h.said(flushMsg{d.token})
}

func TestSpokenListen(t *testing.T) {
	h, d, line := startSpoken(t, seen(2, drill.Listen), listenCharacters)
	assert.Equal(t, "Listen, characters. 50 answers. Press the character you hear. Tab plays it again. Escape pauses. Enter starts.", line)
	assert.Empty(t, h.sound.plays)
	assert.Empty(t, h.ticks, "nothing starts until Enter")

	assert.Empty(t, h.saidFor("enter"))
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, phasePrompt, d.phase)

	assert.Empty(t, h.saidFor(d.prompt.Word()[0].Text), "a right answer says nothing")
	assert.Empty(t, h.said(nextMsg{d.token}))
	require.Len(t, h.sound.plays, 2, "the next prompt plays by itself")

	sent := d.prompt.Word()[0].Text
	stops := h.sound.stops
	assert.Equal(t, "Wrong. It was "+code.Spoken(sent)+". You pressed "+code.Spoken(h.other(sent))+". Tab compares, Enter goes on.",
		h.saidFor(h.other(sent)))
	assert.Greater(t, h.sound.stops, stops, "the prompt ends before the speech")
	assert.Len(t, h.sound.plays, 2)
	assert.Empty(t, h.saidFor("tab"))
	assert.Len(t, h.sound.plays, 4, "the prompt, then the answer")
	assert.Empty(t, h.saidFor("enter"), "Enter works at once")
	assert.Len(t, h.sound.plays, 5)
}

func TestTheHissPlaysOnlyUnderTheMorse(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress, h.cfg.Settings.Noise = seen(2, drill.Listen), 0.5
	h.press("l")
	assert.Zero(t, h.sound.noise(), "the start line speaks")
	h.press("enter")
	assert.InDelta(t, 0.5, h.sound.noise(), 0)
	h.ended()
	assert.Zero(t, h.sound.noise())
	h.press("tab")
	assert.InDelta(t, 0.5, h.sound.noise(), 0)
	h.press(h.other(current[*drillScreen](h).prompt.Word()[0].Text))
	assert.Zero(t, h.sound.noise(), "the correction speaks")
	h.press("enter")
	h.press("esc")
	h.press("enter")
	assert.InDelta(t, 0.5, h.sound.noise(), 0, "the prompt plays again after the pause")

	h.cfg.Progress = store.NewProgress()
	h.press("esc")
	h.press("esc")
	h.press("enter")
	h.press("l")
	h.press("enter")
	assert.Zero(t, h.sound.noise(), "the introduction speaks")
}

func TestSpokenIntroductionsWaitForEnter(t *testing.T) {
	h, d, _ := startSpoken(t, store.NewProgress(), listenCharacters)
	assert.Equal(t, "New character: K, kilo. Dah dit dah. Enter plays it.", h.saidFor("enter"))
	assert.Empty(t, h.sound.plays)
	assert.Empty(t, h.saidFor("enter"))
	assert.Len(t, h.sound.plays, introRepeats)
	assert.Empty(t, h.saidFor("enter"), "a second Enter changes nothing")
	assert.Len(t, h.sound.plays, introRepeats)
	assert.Equal(t, "New character: M, mike. Dah dah. Enter plays it.", h.said(nextMsg{d.token}))

	h.press("esc")
	assert.Equal(t, "New character: M, mike. Dah dah. Enter plays it.", h.saidFor("enter"), "a pause says it again")
}

func TestSpokenSend(t *testing.T) {
	h, d, line := startSpoken(t, seen(2, drill.Send), sendCharacters)
	assert.Equal(t, "Send, characters. 50 answers. Tap paddle: left bracket dit, right bracket dah. Escape pauses. Enter starts.", line)

	prompt := func() code.Symbol { return d.prompt.Word()[0] }
	line = h.saidFor("enter")
	assert.Equal(t, code.Spoken(prompt().Text)+".", line)

	assert.Empty(t, h.sendPattern(prompt().Pattern))
	line = h.said(nextMsg{d.token})
	assert.Equal(t, code.Spoken(prompt().Text)+".", line)

	sent := prompt()
	assert.Equal(t, "Wrong. "+code.Spoken(sent.Text)+", is "+code.SpokenPattern(sent.Pattern)+
		". You sent E, echo, dit. Tab compares, Enter goes on.", h.sendPattern("."))
	assert.Empty(t, h.sound.plays)
	h.press("tab")
	assert.Len(t, h.sound.plays, 1)
	h.press("enter")
	assert.Contains(t, h.sendPattern("......."), "You sent no character, dit dit dit dit dit dit dit.")

	for _, a := range h.store.answers {
		for _, r := range a.Results {
			assert.Zero(t, r.Response, "the length of the speech is unknown")
		}
	}
	h.press("esc")
	assert.Contains(t, h.saidFor("esc"), "Session over. 3 answers, 1 correct, 33 percent. Level 2 of 41, 33 percent. ")
	assert.NotContains(t, h.view(), "mean response")
}

func TestSpokenSendOnAStraightKey(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress = seen(2, drill.Send)
	h.cfg.Settings.Keyer = keyer.Straight
	h.send(tea.KeyboardEnhancementsMsg{Flags: ansi.KittyReportEventTypes})
	assert.Contains(t, h.saidFor("s"), "Straight key: Space key. ")
	h.press("enter")
	d := current[*drillScreen](h)
	pattern := d.prompt.Word()[0].Pattern
	h.keyPattern(pattern, 60*ms)
	msg, due, ok := lastTick[flushMsg](h)
	require.True(t, ok)
	h.now = due
	assert.Empty(t, h.said(msg))
	assert.True(t, d.result.Correct)
}

func TestSpokenProsigns(t *testing.T) {
	h, d, line := startSpoken(t, prosigns(drill.Listen, 2), listenProsigns)
	assert.Equal(t, "Listen, prosigns. 50 answers. Type the letters of the prosign you hear. Tab plays it again. Escape pauses. Enter starts.", line)
	h.press("enter")
	h.typeText(code.Label(d.prompt.Word()[0].Text))
	assert.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.waitsForEnter(), "a right answer says nothing, so nothing waits")
	h.send(nextMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase)
	assert.Contains(t, h.saidFor("0"), "You typed 0. Tab compares, Enter goes on.")
}

func TestASpokenUnlockWaitsForEnter(t *testing.T) {
	progress := seen(2, drill.Listen)
	r := progress.Courses[listenCharacters]
	for _, ch := range r.Standing.Characters() {
		for range drill.HistoryLength {
			r.Note(drill.Sent{Char: ch, Correct: true})
			r.Stats[ch].Results = append(r.Stats[ch].Results[:min(len(r.Stats[ch].Results), drill.HistoryLength-1)], drill.CharResult{Correct: true})
		}
	}
	for range 49 {
		r.Standing.Add(true)
	}
	h, d, _ := startSpoken(t, progress, listenCharacters)
	h.press("enter")
	stops := h.sound.stops
	assert.Equal(t, "Unlocked U, uniform. Enter goes on.", h.saidFor(d.prompt.Word()[0].Text))
	assert.Greater(t, h.sound.stops, stops)
	assert.Equal(t, "New character: U, uniform. Dit dit dah. Enter plays it.", h.saidFor("enter"))
}

func TestASpokenPause(t *testing.T) {
	h, d, _ := startSpoken(t, seen(2, drill.Send), sendCharacters)
	h.press("enter")
	assert.Equal(t, "Paused. 0 of 50 answers. Enter resumes, Escape ends.", h.saidFor("esc"))
	assert.Equal(t, "Enter resume. Escape end session. Period says the last line again.", h.saidFor("?"))
	assert.Equal(t, code.Spoken(d.prompt.Word()[0].Text)+".", h.saidFor("enter"), "the prompt comes again")

	h.sendPattern(d.prompt.Word()[0].Pattern)
	assert.Equal(t, "Paused. 1 of 50 answers, 100 percent. Enter resumes, Escape ends.", h.saidFor("esc"))
}

func TestTheSpeechKeysInADrill(t *testing.T) {
	h, d, line := startSpoken(t, seen(2, drill.Listen), listenCharacters)
	assert.Equal(t, line, h.saidFor("."))
	h.press("enter")
	wrong := h.saidFor(".")
	assert.Contains(t, wrong, "You pressed period.", "in a Listen prompt every key can be an answer")
	assert.Equal(t, wrong, h.saidFor("."))
	assert.Equal(t, "Enter next. Tab replay. Escape pause. Period says the last line again.", h.saidFor("?"))
	h.press("enter")
	h.press(d.prompt.Word()[0].Text)
	assert.Empty(t, h.saidFor("."), "nothing speaks between a right answer and the next prompt")

	h, _, _ = startSpoken(t, seen(2, drill.Send), sendCharacters)
	line = h.saidFor("enter")
	assert.Equal(t, line, h.saidFor("."), "a missed prompt comes again")
	assert.Equal(t, "Left bracket dit. Right bracket dah. Escape pause. Period says the last line again.", h.saidFor("?"))
	h.press("esc")
	h.press("esc")
	h.press("enter")
	h.cfg.Settings.DitKey = "."
	h.press("s")
	h.press("enter")
	assert.Empty(t, h.saidFor("."), "the learner's own key keys")
	assert.Equal(t, ".", h.runPaddle(current[*drillScreen](h).keys.keying.Paddle()))
}

func TestALineAskedForEndsTheSound(t *testing.T) {
	h, d, _ := startSpoken(t, seen(2, drill.Listen), listenCharacters)
	h.press("enter")
	h.press(h.other(d.prompt.Word()[0].Text))
	for _, name := range []string{".", "?"} {
		h.press("tab")
		stops := h.sound.stops
		assert.NotEmpty(t, h.saidFor(name))
		assert.Greater(t, h.sound.stops, stops, name)
	}

	h, d, _ = startSpoken(t, seen(2, drill.Send), sendCharacters)
	line := h.saidFor("enter")
	h.press("]")
	h.press("]")
	assert.Equal(t, line, h.saidFor("."))
	assert.Empty(t, h.runPaddle(d.keys.keying.Paddle()), "the queued elements are gone")
	assert.Empty(t, h.sendPattern(d.prompt.Word()[0].Pattern), "the answer starts over")
}

func TestHelpLeavesOutPeriodWhereItKeys(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress, h.cfg.Settings.DitKey = seen(2, drill.Send), "."
	h.press("s")
	h.press("enter")
	assert.Equal(t, "Period dit. Right bracket dah. Escape pause.", h.saidFor("?"))
}

func TestASpokenPauseBeforeTheStart(t *testing.T) {
	h, d, _ := startSpoken(t, seen(2, drill.Listen), listenCharacters)
	h.press("esc")
	h.press("enter")
	assert.Empty(t, h.sound.plays)
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, readyDelay, due.Sub(h.now))
	h.advance()
	assert.Equal(t, phasePrompt, d.phase)
	assert.Len(t, h.sound.plays, 1)
}

func TestALostSoundIsSpoken(t *testing.T) {
	h, _, _ := startSpoken(t, seen(2, drill.Listen), listenCharacters)
	h.press("enter")
	h.output.err = assert.AnError
	line := h.said(soundCheckMsg{})
	assert.Contains(t, line, "Session over. No answers. Level 2 of 41. Audio stopped: ")
	assert.Contains(t, line, "Enter opens the menu.")
}

func TestSpokenAnswer(t *testing.T) {
	assert.Equal(t, "no character", spokenAnswer(code.Symbol{Pattern: "......."}))
	assert.Equal(t, "K, kilo", spokenAnswer(code.Symbol{Text: "K"}))
	assert.Equal(t, "A X", spokenAnswer(code.Symbol{Text: "AX"}))
}
