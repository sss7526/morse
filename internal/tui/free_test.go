package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// startFree opens free keying on k.
func startFree(t *testing.T, k keyer.Kind) (*harness, *freeScreen) {
	t.Helper()
	h := newHarness(t, nil)
	h.useKeyer(k)
	h.cfg.Settings.FreeKeying = true
	h.press(rowKey(t, drill.Send))
	return h, current[*freeScreen](h)
}

// endChar delivers the last charEndMsg scheduled, at the time it falls due.
func endChar(h *harness) {
	h.t.Helper()
	msg, due, ok := lastTick[charEndMsg](h)
	require.True(h.t, ok, "the screen scheduled no end of character")
	h.now = due
	h.send(msg)
}

// keyFree keys text on the straight key at 20 WPM with exact timing, and ends
// its last character.
func keyFree(h *harness, text string) {
	h.t.Helper()
	h.keyItem(text, 60*ms)
	endChar(h)
}

// keyLongTiming gives f's keying the widest figures the timing line shows, 12
// dits between letters and 28 between words.
func keyLongTiming(h *harness, f *freeScreen) {
	for i := range 16 {
		gap := 12 * 60 * ms
		if i%4 == 3 {
			gap = 28 * 60 * ms
		}
		h.now = h.now.Add(gap)
		if f.keys.keying.Paddle() != nil {
			h.send(elementMsg{f.keys.keying.Paddle(), keyer.Dit})
			continue
		}
		h.keyPattern("-.", 60*ms)
	}
	endChar(h)
}

// closed reports whether paddle has closed, without waiting for it.
func closed(paddle keyer.Paddle) bool {
	select {
	case _, open := <-paddle.Sent():
		return !open
	default:
		return false
	}
}

func TestFreeKeyingReadsAStraightKey(t *testing.T) {
	h, f := startFree(t, keyer.Straight)
	assert.Contains(t, h.view(), "Send · Free keying   straight key")
	assert.Contains(t, h.view(), "start keying")

	keyFree(h, "CQ DE K")

	assert.Equal(t, []string{"CQ DE K"}, f.text.lines)
	assert.Contains(t, h.view(), "CQ DE K")
	marks := len("-.-." + "--.-" + "-.." + "." + "-.-")
	require.Len(t, h.sound.keys, 2*marks)
	for i, down := range h.sound.keys {
		assert.Equal(t, i%2 == 0, down, "sidetone change %d", i)
	}
}

func TestFreeKeyingReadsAPaddle(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.FreeKeying, h.cfg.releases = true, false
	h.press("s")
	f := current[*freeScreen](h)
	require.Equal(t, keyer.Tap, f.keys.keying.Kind(), "no releases: the tap paddle stands in")
	require.NotNil(t, h.sound.keyer)

	for _, pattern := range []string{"-.-.", "--.-"} {
		for _, e := range pattern {
			h.press(map[rune]string{'.': "[", '-': "]"}[e])
		}
		assert.Equal(t, pattern, h.runPaddle(f.keys.keying.Paddle()))
		h.now = h.now.Add(120 * ms)
	}
	endChar(h)

	assert.Equal(t, []string{"CQ"}, f.text.lines)
}

func TestFreeKeyingWaitsForEachElement(t *testing.T) {
	h := newHarness(t, nil)
	h.useKeyer(keyer.Tap)
	f, err := newFree(h.cfg)
	require.NoError(t, err)
	wait := f.init()
	for i, want := range []string{"-", "-.", "-.-"} {
		h.now = h.now.Add(120 * ms)
		f.update(keyMsg(map[byte]string{'.': "[", '-': "]"}[want[i]]))
		_, _, ok := h.sound.keyer.Next()
		require.True(t, ok)
		require.NotNil(t, wait, "element %d", i+1)
		msg := wait()
		require.IsType(t, elementMsg{}, msg)
		_, cmd := f.update(msg)
		assert.Equal(t, want, f.keys.keying.Partial())
		batch, ok := cmd().(tea.BatchMsg)
		require.True(t, ok)
		wait = batch[0]
	}
}

func TestFreeKeyingOnAnIambicPaddle(t *testing.T) {
	h, f := startFree(t, keyer.IambicB)
	paddle := f.keys.keying.Paddle()
	h.press("[")
	for range 3 {
		_, _, ok := paddle.Next()
		require.True(t, ok, "a held paddle repeats")
		<-paddle.Sent()
	}
	h.release("[")
	sent := 0
	for range 3 {
		if _, _, ok := paddle.Next(); ok {
			sent++
		}
	}
	assert.Less(t, sent, 3, "a released one stops")
}

func TestFreeKeyingShowsTheMarks(t *testing.T) {
	h, _ := startFree(t, keyer.Straight)
	h.keyPattern("-.", 60*ms)
	assert.Contains(t, h.view(), "-.")
	assert.NotContains(t, h.view(), "start keying")

	h.now = h.now.Add(60 * ms)
	h.keyPattern("-", 60*ms)
	early, _, ok := lastTick[charEndMsg](h)
	require.True(t, ok)
	h.send(early)
	assert.NotContains(t, h.view(), "-.-   K", "a message before the deadline ends nothing")
	endChar(h)

	assert.Contains(t, h.view(), "-.-   K")
}

func TestFreeKeyingNamesProsigns(t *testing.T) {
	for pattern, want := range map[string]string{
		"...-.-":   "SK",
		".-.-.":    "AR",
		"-.--.":    "KN",
		"-...-":    "=",
		"........": "HH",
		"-.-.--":   "!",
		"..--.-.-": "#",
	} {
		h, f := startFree(t, keyer.Straight)
		h.keyPattern(pattern, 60*ms)
		endChar(h)
		assert.Equal(t, []string{want}, f.text.lines, pattern)
		assert.Contains(t, h.view(), pattern+"   "+want)
	}
}

func TestFreeKeyingClear(t *testing.T) {
	h, f := startFree(t, keyer.Straight)
	keyFree(h, "CQ")
	h.now = h.now.Add(420 * ms)
	h.keyPattern("-.", 60*ms)

	h.press("tab")

	assert.Empty(t, f.text.lines)
	assert.Contains(t, h.view(), "start keying")
	h.now = h.now.Add(420 * ms)
	keyFree(h, "K")
	assert.Equal(t, []string{"K"}, f.text.lines, "the half-keyed letter is gone, and the next starts no word")
}

func TestFreeKeyingClearEndsTheTone(t *testing.T) {
	h, _ := startFree(t, keyer.Straight)
	h.press("space")
	h.press("tab")
	assert.Equal(t, []bool{true, false}, h.sound.keys)
	h.release("space")
	assert.Contains(t, h.view(), "start keying", "the release after the clear adds nothing")
}

func TestFreeKeyingEsc(t *testing.T) {
	h, _ := startFree(t, keyer.Straight)
	h.press("space")
	h.press("esc")
	assert.Equal(t, drill.Send, menuItems[current[*menu](h).selected].skill)
	assert.Equal(t, []bool{true, false}, h.sound.keys, "the sidetone ends")

	h, f := startFree(t, keyer.IambicB)
	paddle := f.keys.keying.Paddle()
	require.NotNil(t, h.sound.keyer)
	h.press("esc")
	assert.Nil(t, h.sound.keyer)
	assert.True(t, closed(paddle))
}

func TestFreeKeyingSavesNothing(t *testing.T) {
	h, _ := startFree(t, keyer.Straight)
	keyFree(h, "CQ CQ CQ DE K")
	h.press("esc")

	assert.Empty(t, h.store.answers)
	assert.Empty(t, h.store.settings)
	assert.Empty(t, h.cfg.Progress.Courses)
	assert.Empty(t, h.cfg.Progress.Profile())
}

func TestFreeKeyingLosesItsSound(t *testing.T) {
	h, f := startFree(t, keyer.Tap)
	paddle := f.keys.keying.Paddle()
	h.output.err = errors.New("server gone")
	h.press("[")
	current[*menu](h)
	assert.Contains(t, h.view(), "No audio: server gone")
	assert.True(t, closed(paddle))
	var up error
	h.reopens(&up)
	h.checkSoundNow()
	assert.NotContains(t, h.view(), "No audio")
	assert.Contains(t, h.view(), "Free keying ended: the audio stopped (server gone).", "the reason outlasts the silence")

	h, f = startFree(t, keyer.Straight)
	h.output.err = errors.New("server gone")
	keyFree(h, "K")
	assert.Equal(t, []string{"K"}, f.text.lines, "a straight key keys on without its sidetone")
}

func TestFreeKeyingIgnoresStaleElements(t *testing.T) {
	h, f := startFree(t, keyer.Tap)
	_, other := startFree(t, keyer.Tap)

	assert.Nil(t, h.send(elementMsg{other.keys.keying.Paddle(), keyer.Dit}))

	assert.Empty(t, f.keys.keying.Partial())
}

func TestFreeKeyingIgnoresRepeats(t *testing.T) {
	h, f := startFree(t, keyer.Straight)
	keyFree(h, "K")
	h.send(held("tab"))
	h.send(held("esc"))
	assert.Same(t, f, current[*freeScreen](h))
	assert.Equal(t, []string{"K"}, f.text.lines)
}

func TestFreeKeyingTiming(t *testing.T) {
	h, _ := startFree(t, keyer.Straight)
	keyFree(h, "PARIS PARIS PARIS")
	assert.Contains(t, h.view(), "20 WPM (20)  dah 3.0 (3)  inside 1.0 (1)  letters 3.0 (3)  words 7.0 (7)")
	assert.Contains(t, h.view(), "dahs and gaps in dits, with the target in brackets")

	h, f := startFree(t, keyer.Tap)
	for range 6 {
		h.send(elementMsg{f.keys.keying.Paddle(), keyer.Dit})
		h.now = h.now.Add(600 * ms)
	}
	endChar(h)
	assert.Contains(t, h.view(), "20 WPM  letters 9.0 (3)")
	assert.NotContains(t, h.view(), "inside", "the keyer times the gaps inside characters")
}

func TestFreeKeyingFarnsworthTargets(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.FreeKeying, h.cfg.Settings.WPM, h.cfg.Settings.FWPM = true, 20, 10
	h.press("s")
	f := current[*freeScreen](h)
	want, err := timing.Speed{WPM: 20, FWPM: 10}.Durations()
	require.NoError(t, err)
	assert.Equal(t, want, f.durations)

	keyFree(h, "PARIS PARIS")

	assert.Equal(t, []string{"PARISPARIS"}, f.text.lines, "standard word gaps are short of the set spacing")
	assert.Contains(t, h.view(), "letters 3.0 (11)  words 7.0 (25)")
}

func TestFreeKeyingRunsAtTheSendSpeed(t *testing.T) {
	h := newHarness(t, nil)
	h.useKeyer(keyer.Tap)
	h.cfg.Settings.FreeKeying, h.cfg.Settings.WPM, h.cfg.Settings.SendWPM = true, 25, 15
	h.press("s")
	f := current[*freeScreen](h)
	assert.Equal(t, 80*ms, f.durations.Dit)

	h.send(elementMsg{f.keys.keying.Paddle(), keyer.Dit})
	endChar(h)

	assert.Contains(t, h.view(), "15 WPM")
	assert.NotContains(t, h.view(), "25 WPM")
}

func TestFreeKeyingFits(t *testing.T) {
	for _, k := range keyer.Kinds {
		h, f := startFree(t, k)
		h.cfg.Settings.WPM, h.cfg.Settings.SendWPM = 25, 17.5
		for _, d := range []*time.Duration{&f.durations.CharGap, &f.durations.WordGap} {
			*d *= 20
		}
		empty := h.view()
		for range 200 {
			f.text.add("W", true)
			f.text.add("W", false)
		}
		keyLongTiming(h, f)
		f.last = strings.Repeat("-.", 60)
		full := h.view()
		assert.Len(t, f.text.lines, textLines)
		for _, view := range []string{empty, full} {
			assert.LessOrEqual(t, lipgloss.Width(view), 80, k)
			assert.LessOrEqual(t, lipgloss.Height(view), 24, k)
		}
		assert.Equal(t, lipgloss.Height(empty), lipgloss.Height(full), k)
		assert.Equal(t, lipgloss.Width(empty), lipgloss.Width(full), k)
	}
}

func TestKeyedTextWraps(t *testing.T) {
	text := keyedText{width: textWidth, height: textLines}
	for range textWidth - 3 {
		text.add("E", false)
	}
	text.add("T", true)
	text.add("T", false)
	require.Len(t, text.lines, 1, "the line is full")
	text.add("SK", false)
	assert.Equal(t, []string{strings.Repeat("E", textWidth-3), "TTSK"}, text.lines, "the word moves whole")

	text.clear()
	for range textWidth + 1 {
		text.add("E", false)
	}
	assert.Equal(t, []string{strings.Repeat("E", textWidth), "E"}, text.lines, "a word wider than the line breaks")

	text.clear()
	for i := range textLines + 1 {
		for range textWidth {
			text.add(string(rune('A'+i)), false)
		}
	}
	require.Len(t, text.lines, textLines)
	assert.Equal(t, strings.Repeat("B", textWidth), text.lines[0], "the oldest line dropped off")
}

func TestFreeKeyingFitsASmallWindow(t *testing.T) {
	for _, k := range keyer.Kinds {
		for _, size := range smallWindows {
			h, f := startFree(t, k)
			h.resize(size[0], size[1])
			h.cfg.Settings.WPM, h.cfg.Settings.SendWPM = 25, 17.5
			h.fits("empty")
			keyLongTiming(h, f)
			for range 200 {
				f.text.add("W", true)
			}
			f.last = strings.Repeat("-.", 60)
			h.fits("full")
			assert.Regexp(t, `words 2\d \(7\)`, h.view())
			assert.Contains(t, h.view(), "in dits, with the target in brackets")
			assert.Contains(t, h.view(), "Tab clear")
		}
	}
}

func TestKeyedTextFitsAnotherWindow(t *testing.T) {
	text := keyedText{width: 9, height: 2}
	for _, word := range []string{"CQ", "DE", "W1", "K"} {
		for i, r := range word {
			text.add(string(r), i == 0)
		}
	}
	require.Equal(t, []string{"CQ DE W1", "K"}, text.lines)

	text.fit(5, 3)
	assert.Equal(t, []string{"CQ DE", "W1 K"}, text.lines)
	text.fit(20, 3)
	assert.Equal(t, []string{"CQ DE W1 K"}, text.lines, "a wider window joins the words again")
}

func TestSpokenKeyingSpellsWhatALineWouldTranslate(t *testing.T) {
	var text keyedText
	for _, word := range []string{"UR", "WPM"} {
		for i, r := range word {
			text.add(string(r), i == 0)
		}
	}
	assert.Equal(t, "UR W P M", text.spoken())
}

func TestSpokenFreeKeying(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.FreeKeying = true
	h.useKeyer(keyer.Straight)
	assert.Equal(t, "Free keying. Straight key: Space key. Enter says what you keyed. Tab clears it. Escape opens the menu.", h.saidFor("s"))
	assert.Equal(t, "Nothing keyed yet.", h.saidFor("enter"))

	lines := len(h.lines)
	h.keyItem("PARIS PARIS", 60*ms)
	h.now = h.now.Add(420 * ms)
	h.keyPattern(".......", 60*ms)
	endChar(h)
	assert.Len(t, h.lines, lines, "nothing speaks while the learner keys")
	assert.Equal(t, "You keyed PARIS PARIS unreadable. 20 words per minute, target 20. "+
		"In dits: dah 3.0, target 3; gap inside a character 1.0, target 1; gap between letters 3.0, target 3; "+
		"gap between words 7.0, target 7.", h.saidFor("enter"))
	assert.Equal(t, "Space key. Enter says what you keyed. Tab clear. Escape menu. Period says the last line again.", h.saidFor("?"))

	assert.Equal(t, "Cleared.", h.saidFor("tab"))
	assert.Equal(t, "Nothing keyed yet.", h.saidFor("enter"))
	assert.Equal(t, "Menu. Send, free keying, no prompts and no score.", h.saidFor("esc"))
}

func TestSpokenFreeKeyingWaitsForTheLastCharacter(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Settings.FreeKeying = true
	h.press("s")
	f := current[*freeScreen](h)
	h.press("]")
	h.press("[")
	h.press("]")
	assert.Empty(t, h.saidFor("enter"), "the paddle has yet to send them")
	h.runPaddle(f.keys.keying.Paddle())
	msg, due, ok := lastTick[charEndMsg](h)
	require.True(t, ok)
	h.now = due
	assert.Contains(t, h.said(msg), "You keyed K. ")

	h.press("[")
	h.press("enter")
	h.press("[")
	h.runPaddle(f.keys.keying.Paddle())
	msg, due, _ = lastTick[charEndMsg](h)
	h.now = due
	assert.Empty(t, h.said(msg), "a learner who keys on is not interrupted")

	h.press("[")
	h.press("enter")
	assert.NotEmpty(t, h.saidFor("enter"), "a second Enter waits no longer")
	assert.Empty(t, h.runPaddle(f.keys.keying.Paddle()))
}

func TestSpokenKeyedText(t *testing.T) {
	text := keyedText{width: textWidth, height: textLines}
	for _, k := range []keyedLabel{{"K", true}, {"W", true}, {"1", false}, {"/", false}, {"P", false}, {"SK", true}, {"#", false}, {"E", false}} {
		text.add(k.label, k.wordStart)
	}
	assert.Equal(t, "K W1 slash P prosign S K unreadable E", text.spoken())
	for range spokenKeyed {
		text.add("E", true)
	}
	assert.Len(t, strings.Fields(text.spoken()), spokenKeyed)
}
