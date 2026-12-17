package tui

import (
	"math"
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

// keyStraight keys pattern on the straight key at 20 WPM with exact timing,
// then lets the decoder's end of character pass and delivers the flush.
func (h *harness) keyStraight(pattern string) {
	h.t.Helper()
	h.keyStraightAt(pattern, 60*ms)
}

// keyStraightAt keys pattern with exact timing for a dit of dit.
func (h *harness) keyStraightAt(pattern string, dit time.Duration) {
	h.t.Helper()
	for i, e := range pattern {
		if i > 0 {
			h.now = h.now.Add(dit)
		}
		h.press("space")
		length := dit
		if e == '-' {
			length = 3 * dit
		}
		h.now = h.now.Add(length)
		h.release("space")
	}
	end, ok := h.drill().keys.decoder.Deadline()
	require.True(h.t, ok)
	h.now = end
	h.send(flushMsg{h.drill().token})
}

func TestSendStraightKeyCorrect(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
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
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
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
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.keyStraight("........")
	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	assert.Contains(t, h.view(), "you sent ........, no character", "HH is locked")
}

// panelBox returns the drill panel's lines, border included.
func panelBox(t *testing.T, view string) []string {
	t.Helper()
	var box []string
	for line := range strings.SplitSeq(ansi.Strip(view), "\n") {
		if strings.Contains(line, "╭") || len(box) > 0 {
			box = append(box, strings.TrimSpace(line))
		}
		if strings.Contains(line, "╰") {
			break
		}
	}
	require.NotEmpty(t, box)
	return box
}

func TestPanelKeepsItsSize(t *testing.T) {
	progress := prosigns(drill.Send, 10)
	progress.Modes["send:prosigns"].Course.Recent = slices.Repeat([]bool{true}, koch.Window-1)
	h := newHarness(t, progress)
	h.cfg.Settings.Materials.Send = drill.Prosigns
	h.cfg.Settings.Keyer = keyer.Straight
	h.cfg.Releases = true
	h.press("s")
	ready := panelBox(t, h.view())
	require.Len(t, ready, panelHeight)
	h.advance()

	h.keyStraight("...---...")

	d := h.drill()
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

func TestSendCharactersWaitTheStandardGap(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	require.Less(t, keyer.Textbook().CharEnd(keyer.Dah), 3.0)
	h.press("space")
	h.now = h.now.Add(180 * ms)
	h.release("space")
	h.now = h.now.Add(179 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "179 ms is under the standard 3 dits")

	h.now = h.now.Add(ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, "-", d.keys.char.Pattern)
}

func TestSendCharactersEndAtTheLearnedGap(t *testing.T) {
	progress := seen(2, drill.Send)
	rhythm := keyer.Textbook()
	rhythm.Inside[1].Mean = math.Log(4) - 3*math.Sqrt(rhythm.Inside[1].Var)
	require.InDelta(t, 4, rhythm.CharEnd(keyer.Dah), 1e-9)
	progress.Modes["send"].Rhythms = map[keyer.Kind]keyer.Rhythm{keyer.Straight: rhythm}
	h := newHarness(t, progress)
	h.cfg.Settings.Keyer = keyer.Straight
	d := h.start(sendCharacters)
	require.Equal(t, phasePrompt, d.phase)

	h.press("space")
	h.now = h.now.Add(180 * ms)
	h.release("space")
	h.now = h.now.Add(210 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "3.5 dits after a dah keeps the character open")

	h.now = h.now.Add(30 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phaseFeedback, d.phase)
}

func TestSendCharactersClipAGlitchInTheDahRatio(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	for range 20 {
		if p := d.prompt.Symbol.Pattern; strings.Contains(p, ".") && strings.Contains(p, "-") {
			break
		}
		h.keyStraight(d.prompt.Symbol.Pattern)
		h.advance()
	}
	pattern := d.prompt.Symbol.Pattern
	require.Contains(t, pattern, ".")
	require.Contains(t, pattern, "-")

	glitch := strings.Index(pattern, ".")
	for i, e := range pattern {
		if i > 0 {
			h.now = h.now.Add(60 * ms)
		}
		h.press("space")
		switch {
		case i == glitch: // the press and release arrive together
		case e == '-':
			h.now = h.now.Add(180 * ms)
		default:
			h.now = h.now.Add(60 * ms)
		}
		h.release("space")
	}
	h.now = h.now.Add(time.Second)
	h.send(flushMsg{d.token})
	require.True(t, d.result.Correct)

	rhythm, ok := h.cfg.Progress.Modes["send"].Rhythms[keyer.Straight]
	require.True(t, ok, "the right answer teaches the rhythm")
	assert.Greater(t, rhythm.Dah, 3.0)
	assert.Less(t, rhythm.Dah, 4.0, "one answer moves the dah ratio one clipped step")
}

func TestSendCharactersLearnTheRhythm(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	pattern := d.prompt.Symbol.Pattern
	h.keyStraight(pattern)
	require.True(t, d.result.Correct)

	rhythm, ok := h.cfg.Progress.Modes["send"].Rhythms[keyer.Straight]
	require.True(t, ok, "a right answer teaches the straight key's rhythm")
	learned := rhythm.Inside[0].N + rhythm.Inside[1].N
	assert.Equal(t, len(pattern)-1, learned, "one gap inside the character per pair of marks")
	assert.Zero(t, rhythm.Between[0].N+rhythm.Between[1].N)
	assert.Equal(t, 1, h.saves)

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	wrong := "--"
	if d.prompt.Symbol.Pattern == "--" {
		wrong = "-.-"
	}
	h.keyStraight(wrong)
	require.False(t, d.result.Correct)
	assert.NotContains(t, h.cfg.Progress.Modes["send"].Rhythms, keyer.Straight, "a wrong answer teaches nothing")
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
	h.keyStraight(d.prompt.Symbol.Pattern)
	assert.True(t, d.result.Correct, "the pause discarded the half-keyed character")
}

func TestSendStraightKeyResumesTheSavedDit(t *testing.T) {
	progress := seen(2, drill.Send)
	record := progress.Modes["send"]
	record.StraightDit = 100 * ms
	h := newHarness(t, progress)
	h.cfg.Settings.Keyer = keyer.Straight
	d := h.start(sendCharacters)
	require.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, 100*ms, d.keys.decoder.Dit(), "the saved dit, not the 60 ms of 20 WPM")

	h.keyStraightAt(d.prompt.Symbol.Pattern, 120*ms)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Greater(t, record.StraightDit, 100*ms, "the estimate moved toward the 120 ms keyed")
	assert.Equal(t, d.keys.decoder.Dit(), record.StraightDit)
	assert.Equal(t, 1, h.saves, "the answer saved the new estimate")
}

func TestSendStraightKeyWithoutSound(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.mute()
	d := h.start(sendCharacters)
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
	h := newHarness(t, seen(2, drill.Send))
	h.cfg.Releases = false
	d := h.start(sendCharacters)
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

	h.now = h.now.Add(119 * ms)
	h.send(flushMsg{d.token})
	assert.Equal(t, phasePrompt, d.phase, "the last element's space and 119 ms are under three dits")

	h.now = h.now.Add(ms)
	h.send(flushMsg{d.token})
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 250*ms, d.result.Response)
	assert.NotContains(t, h.view(), "dah/dit", "keyer timing is exact, so no timing summary")
	assert.Zero(t, h.cfg.Progress.Modes["send"].StraightDit, "a paddle saves no straight key dit")
}

func TestSendIambicKeysOnPaddleReleases(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.IambicB)
	d := h.start(sendCharacters)
	require.Equal(t, keyer.IambicB, d.keys.kind)
	h.press("]")
	h.press("[")
	h.release("]")
	h.release("[")
	got := h.runPaddle(d.keys.paddle)
	assert.Equal(t, "-.", got, "both taps sound, in press order")
}

func TestSendIgnoresStaleElements(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.Tap)
	d := h.start(sendCharacters)
	other, err := keyer.NewPaddle(keyer.Tap, d.durations)
	require.NoError(t, err)
	cmd := h.send(elementMsg{other, keyer.Dit})
	assert.Nil(t, cmd)
	_, pending := d.keys.decoder.Deadline()
	assert.False(t, pending)
}

func TestSendFinishDetachesKeyer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	h.useKeyer(keyer.Tap)
	d := h.start(sendCharacters)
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
	d := h.start(sendCharacters)
	require.Equal(t, phaseIntro, d.phase)
	assert.Contains(t, h.view(), "New character")
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, d.spans, h.sound.plays[0].spans)
	h.sound.keys = nil
	h.press("space")
	assert.Empty(t, h.sound.keys, "keys do nothing during an introduction")
}

func TestMenuShowsKeyer(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Releases = false
	view := h.view()
	lines := strings.Split(view, "\n")
	send := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "S  Send") })
	require.GreaterOrEqual(t, send, 0)
	require.Greater(t, len(lines), send+2)
	assert.Contains(t, lines[send+2], "keyer:", "the keyer lines follow the Send row and its progress line")
	assert.Contains(t, view, "tap paddle on [ dit   ] dah")
	assert.Contains(t, view, "Straight key and iambic need key release events,")

	h.send(tea.KeyboardEnhancementsMsg{Flags: 3})
	assert.True(t, h.cfg.Releases)
	view = h.view()
	assert.Contains(t, view, "straight key on Space")
	assert.NotContains(t, view, "need key release events")
}

func TestReleaseEventMarksReleasesSupported(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Releases = false
	h.send(tea.KeyboardEnhancementsMsg{Flags: 1})
	assert.False(t, h.cfg.Releases, "disambiguation alone reports no releases")
	h.release("x")
	assert.True(t, h.cfg.Releases)
}

func TestMenuPaddleNeedsSound(t *testing.T) {
	h := newHarness(t, nil)
	h.mute()
	h.cfg.Settings.Keyer = keyer.IambicA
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
	read := func(ch keyer.Char, r keyer.Rhythm) keyer.Keyed { return keyer.Read(ch.Marks, 60*ms, r) }
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "gaps 1.0 1.5 dits"}, keyedTiming(read(c, keyer.Textbook()), c))

	dahs := keyer.Char{Marks: []keyer.Mark{{Element: keyer.Dah, Start: t0, Length: 240 * ms}}}
	assert.Equal(t, []string{"15 WPM"}, keyedTiming(read(dahs, keyer.Textbook()), dahs))
	long := keyer.Textbook()
	long.Dah = 4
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
	rhythm := keyer.Textbook()
	rhythm.Dah = 4
	progress.Modes["send"].Rhythms = map[keyer.Kind]keyer.Rhythm{keyer.Straight: rhythm}
	h := newHarness(t, progress)
	h.cfg.Settings.Keyer = keyer.Straight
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

func TestResultsNameWhereResponseStarts(t *testing.T) {
	assert.Equal(t, "after the character ended", responseFrom(drill.Listen))
	assert.Equal(t, "after the character ended", responseFrom(drill.Flash))
	assert.Equal(t, "after the pattern appeared", responseFrom(drill.Read))
	assert.Equal(t, "from the character appearing to the first key press", responseFrom(drill.Send))
}

func TestResultsFollowTheSummarysMode(t *testing.T) {
	h := newHarness(t, nil)
	course := koch.Progress{Order: koch.LCWO, Level: 2}
	read := drill.Summary{Kind: drill.Read, Answers: 10, Correct: 9, MeanResponse: 800 * ms, Course: course}
	view := ansi.Strip(newResults(h.cfg, read, drill.Characters, "").view())
	assert.Contains(t, view, "Read session")
	assert.Contains(t, view, "mean response 0.80 s after the pattern appeared")

	groups := drill.Summary{Kind: drill.Send, Answers: 50, Correct: 45, Items: 10, FullItems: 7, Course: course}
	view = ansi.Strip(newResults(h.cfg, groups, drill.Groups, "").view())
	assert.Contains(t, view, "Send · Groups session")
	assert.Contains(t, view, "10 groups, 7 keyed without an error")
}

func TestSendCharactersMoveOnWithoutEnter(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.keyStraight(d.prompt.Symbol.Pattern)
	require.Equal(t, phaseFeedback, d.phase)
	msg, _, ok := lastTick[nextMsg](h)
	require.True(t, ok, "the feedback schedules the next character")
	assert.NotContains(t, h.view(), "Enter next")

	h.now = h.now.Add(enterGuard)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "Enter leaves the feedback alone")

	h.send(msg)
	assert.Equal(t, phasePrompt, d.phase)
}
