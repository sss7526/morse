package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

const ms = time.Millisecond

// view returns the screen without styling.
func (h *harness) view() string {
	return ansi.Strip(h.app.View().Content)
}

func (h *harness) release(key string) tea.Cmd {
	h.t.Helper()
	return h.send(tea.KeyReleaseMsg(keyMsg(key)))
}

// sendDrill opens a send drill on its first prompt.
func sendDrill(t *testing.T, kind keyer.Kind, releases bool) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, seen(2, drill.Send))
	h.cfg.Keying.Keyer = kind
	h.cfg.Keying.Releases = releases
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, phasePrompt, d.phase)
	h.sound.keys = nil
	return h, d
}

// keyStraight keys pattern on the straight key at 20 WPM with exact timing,
// then lets the character gap pass and delivers the flush.
func (h *harness) keyStraight(pattern string) {
	h.t.Helper()
	for i, e := range pattern {
		if i > 0 {
			h.now = h.now.Add(60 * ms)
		}
		h.press("space")
		length := 60 * ms
		if e == '-' {
			length = 180 * ms
		}
		h.now = h.now.Add(length)
		h.release("space")
	}
	h.now = h.now.Add(200 * ms)
	h.send(flushMsg{h.drill().token})
}

func TestSendStraightKeyCorrect(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, true)
	assert.Contains(t, h.view(), "key the character shown")
	assert.Contains(t, h.view(), "Space key")
	prompt := d.prompt.Symbol

	h.now = h.now.Add(400 * ms)
	h.keyStraight(prompt.Pattern)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 400*ms, d.result.Response, "response runs to the first key press")
	assert.Equal(t, 1, h.saves)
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

func TestSendStraightKeyWrong(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, true)
	wrong := "--"
	if d.prompt.Symbol.Pattern == "--" {
		wrong = "-.-"
	}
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
	h, d := sendDrill(t, keyer.Straight, true)
	h.keyStraight("........")
	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	assert.Contains(t, h.view(), "you sent ........, no character")
}

func TestSendCharacterEndsOnlyAfterTheGap(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, true)
	h.press("space")
	h.now = h.now.Add(180 * ms)
	h.release("space")
	h.now = h.now.Add(100 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "100 ms is under two dits")

	h.now = h.now.Add(20 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, "-", d.keys.char.Pattern)
}

func TestSendPressAfterTheGapEndsTheCharacter(t *testing.T) {
	// The flush timer has not fired yet, but the press shows the gap passed.
	h, d := sendDrill(t, keyer.Straight, true)
	h.press("space")
	h.now = h.now.Add(60 * ms)
	h.release("space")
	h.now = h.now.Add(time.Second)
	h.press("space")
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, ".", d.keys.char.Pattern)
	assert.Equal(t, []bool{true, false}, h.sound.keys, "the late press sounds no sidetone")
}

func TestSendIgnoresRepeatsAndUnboundKeys(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, true)
	h.press("space")
	repeat := keyMsg("space")
	repeat.IsRepeat = true
	h.send(repeat)
	h.press("space") // a second press with no release, as Windows repeats
	h.press("k")
	assert.Equal(t, []bool{true}, h.sound.keys)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendReleaseOutsidePromptStopsSidetone(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, true)
	h.press("space")
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)
	h.release("space")
	assert.Equal(t, []bool{true, false, false}, h.sound.keys)

	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	h.keyStraight(d.prompt.Symbol.Pattern)
	assert.True(t, d.result.Correct, "the pause discarded the half-keyed character")
}

func TestSendStraightKeyWithoutSound(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.cfg.Sound = nil
	h.press("s")
	h.advance()
	d := h.drill()
	h.keyStraight(d.prompt.Symbol.Pattern)
	assert.True(t, d.result.Correct)
}

// runPaddle stands in for the synthesizer: it asks the keyer for elements
// until it has none, delivers each as the drill's elementMsg at its start
// time, and returns the elements.
func (h *harness) runPaddle(p keyer.Paddle) string {
	h.t.Helper()
	var sent strings.Builder
	for {
		mark, space, ok := h.sound.keyer.Next()
		if !ok {
			return sent.String()
		}
		e := <-p.Sent()
		sent.WriteByte(byte(e))
		h.send(elementMsg{p, e})
		h.now = h.now.Add(mark + space)
	}
}

func TestSendTapPaddle(t *testing.T) {
	h, d := sendDrill(t, keyer.Straight, false)
	require.Equal(t, keyer.Tap, d.keys.kind, "no releases: the drill falls back to the tap paddle")
	require.NotNil(t, h.sound.keyer)
	assert.Contains(t, h.view(), "[ dit   ] dah")

	h.now = h.now.Add(250 * ms)
	for _, e := range d.prompt.Symbol.Pattern {
		if e == '.' {
			h.press("[")
		} else {
			h.press("]")
		}
	}
	got := h.runPaddle(d.keys.paddle)
	assert.Equal(t, d.prompt.Symbol.Pattern, got)
	assert.Equal(t, phasePrompt, d.phase)

	h.now = h.now.Add(100 * ms)
	h.send(flushMsg{d.token})
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 250*ms, d.result.Response)
	assert.NotContains(t, h.view(), "dah/dit", "keyer timing is exact, so no timing summary")
}

func TestSendIambicKeysOnPaddleReleases(t *testing.T) {
	h, d := sendDrill(t, keyer.IambicB, true)
	require.Equal(t, keyer.IambicB, d.keys.kind)
	h.press("]")
	h.press("[")
	h.release("]")
	h.release("[")
	got := h.runPaddle(d.keys.paddle)
	assert.Equal(t, "-.", got, "both taps sound, in press order")
}

func TestSendIgnoresStaleElements(t *testing.T) {
	h, d := sendDrill(t, keyer.Tap, false)
	other, err := keyer.NewPaddle(keyer.Tap, d.durations)
	require.NoError(t, err)
	cmd := h.send(elementMsg{other, keyer.Dit})
	assert.Nil(t, cmd)
	_, pending := d.keys.decoder.Deadline()
	assert.False(t, pending)
}

func TestSendFinishDetachesKeyer(t *testing.T) {
	h, d := sendDrill(t, keyer.Tap, false)
	paddle := d.keys.paddle
	h.press("esc")
	h.press("esc")
	assert.IsType(t, &results{}, h.app.current)
	assert.Nil(t, h.sound.keyer)
	_, open := <-paddle.Sent()
	assert.False(t, open)
	assert.Contains(t, h.view(), "Send session")
}

func TestSendIntroShowsAndPlaysTheCode(t *testing.T) {
	h := newHarness(t, nil)
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, phaseIntro, d.phase)
	assert.Contains(t, h.view(), "New character")
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, d.spans, h.sound.plays[0].spans)
	h.sound.keys = nil
	h.press("space")
	assert.Empty(t, h.sound.keys, "keys do nothing during an introduction")
}

func TestMenuKeyerChoice(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Keying.Releases = false
	view := h.view()
	assert.Contains(t, view, "tap paddle on [ dit  ] dah")
	assert.Contains(t, view, "Straight key and iambic need key release events,")
	h.press("right")
	assert.Equal(t, keyer.Tap, h.cfg.Keying.Keyer, "tap is the only choice without releases")

	h.send(tea.KeyboardEnhancementsMsg{Flags: 3})
	assert.True(t, h.cfg.Keying.Releases)
	h.cfg.Keying.Keyer = keyer.Straight
	view = h.view()
	assert.Contains(t, view, "straight key on Space")
	assert.NotContains(t, view, "need key release events")

	var seenKinds []keyer.Kind
	for range keyer.Kinds {
		h.press("right")
		seenKinds = append(seenKinds, h.cfg.Keying.Keyer)
	}
	assert.Equal(t, []keyer.Kind{keyer.IambicA, keyer.IambicB, keyer.Tap, keyer.Straight}, seenKinds)
	h.press("left")
	assert.Equal(t, keyer.Tap, h.cfg.Keying.Keyer)
}

func TestReleaseEventMarksReleasesSupported(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Keying.Releases = false
	h.send(tea.KeyboardEnhancementsMsg{Flags: 1})
	assert.False(t, h.cfg.Keying.Releases, "disambiguation alone reports no releases")
	h.release("x")
	assert.True(t, h.cfg.Keying.Releases)
}

func TestMenuPaddleNeedsSound(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Sound = nil
	h.cfg.SoundError = assert.AnError
	h.cfg.Keying.Keyer = keyer.IambicA
	h.press("s")
	assert.IsType(t, &menu{}, h.app.current)
	assert.Contains(t, h.view(), "The iambic A needs audio to time its elements")
}

func TestStripAlignsRowsOnOneScale(t *testing.T) {
	d, err := timing.Speed{WPM: 20}.Durations()
	require.NoError(t, err)
	k, _ := code.Character('K')
	ideal := timing.Timeline([]code.Word{{k}}, d)
	keyed := []timing.Span{{Down: true, Duration: 150 * ms}, {Duration: 90 * ms}, {Down: true, Duration: 60 * ms}}

	rows := strip([][]timing.Span{ideal, keyed}, d.Dit, 40)

	assert.Equal(t, "▄▄▄▄▄▄  ▄▄  ▄▄▄▄▄▄", rows[0])
	assert.Equal(t, "▄▄▄▄▄   ▄▄        ", rows[1])
}

func TestStripNarrowsToFit(t *testing.T) {
	long := []timing.Span{{Down: true, Duration: 4 * time.Second}}
	rows := strip([][]timing.Span{long}, 60*ms, 32)
	assert.Equal(t, strings.Repeat("▄", 32), rows[0])
}

func TestStripKeepsShortSpans(t *testing.T) {
	spans := []timing.Span{{Down: true, Duration: 5 * ms}, {Duration: 5 * ms}, {Down: true, Duration: 5 * ms}}
	assert.Equal(t, []string{"▄ ▄"}, strip([][]timing.Span{spans}, 60*ms, 40))
}

func TestKeyedTiming(t *testing.T) {
	t0 := time.Time{}
	c := keyer.Char{Marks: []keyer.Mark{
		{Element: keyer.Dah, Start: t0, Length: 180 * ms},
		{Element: keyer.Dit, Start: t0.Add(240 * ms), Length: 60 * ms},
		{Element: keyer.Dah, Start: t0.Add(390 * ms), Length: 180 * ms},
	}}
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "gaps 1.0 1.5 dits"}, keyedTiming(c))

	dahs := keyer.Char{Marks: []keyer.Mark{{Element: keyer.Dah, Start: t0, Length: 240 * ms}}}
	assert.Equal(t, []string{"15 WPM"}, keyedTiming(dahs))
	assert.Empty(t, keyedTiming(keyer.Char{}))
}

func TestResultsNameWhereResponseStarts(t *testing.T) {
	assert.Equal(t, "after the character ended", responseFrom(presentListen))
	assert.Equal(t, "after the character ended", responseFrom(presentFlash))
	assert.Equal(t, "after the pattern appeared", responseFrom(presentPattern))
	assert.Equal(t, "from the character appearing to the first key press", responseFrom(presentSend))
}
