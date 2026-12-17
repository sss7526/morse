package tui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

var (
	ar = string(code.AR)
	sk = string(code.SK)
)

// progressOver returns progress whose course c runs over order with every
// character unlocked, and answered unless listed in unseen.
func progressOver(c drill.Course, order string, unseen ...rune) *store.File {
	r := drill.NewRecord(order)
	r.Course.Level = len([]rune(order))
	for _, ch := range order {
		if !slices.Contains(unseen, ch) {
			r.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
	}
	return &store.File{Version: store.Version, Modes: map[string]*drill.Record{c.Key(): r}}
}

// prosigns returns progress whose prosigns course in kind is at level, with
// every prosign there answered unless listed in unseen.
func prosigns(kind drill.Kind, level int, unseen ...rune) *store.File {
	c := drill.Course{Kind: kind, Material: drill.Prosigns}
	r := drill.NewCourseRecord(c, koch.LCWO)
	r.Course.Level = level
	for _, ch := range r.Course.Characters() {
		if !slices.Contains(unseen, ch) {
			r.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
	}
	return &store.File{Version: store.Version, Modes: map[string]*drill.Record{c.Key(): r}}
}

// startProsigns starts the prosigns drill on row key, l or s, over progress,
// with the straight key.
func startProsigns(t *testing.T, progress *store.File, key string) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, progress)
	h.cfg.Settings.Materials.Listen = drill.Prosigns
	h.cfg.Settings.Materials.Send = drill.Prosigns
	h.cfg.Settings.Keyer = keyer.Straight
	d := h.start(key)
	require.Equal(t, drill.Prosigns, d.material)
	return h, d
}

// start begins the drill on row key and shows its first prompt or
// introduction.
func (h *harness) start(key string) *drillScreen {
	h.t.Helper()
	h.press(key)
	h.advance()
	return h.drill()
}

// typeAnswer types the right answer to sym: a prosign as its letters.
func (h *harness) typeAnswer(sym code.Symbol) {
	h.t.Helper()
	for _, r := range sym.Label() {
		h.press(string(r))
	}
}

// promptFor answers prompts right until the drill asks for text.
func (h *harness) promptFor(text string) *drillScreen {
	h.t.Helper()
	for range 20 {
		d := h.drill()
		require.Equal(h.t, phasePrompt, d.phase)
		if d.prompt.Symbol.Text == text {
			return d
		}
		h.typeAnswer(d.prompt.Symbol)
		if d.waitsForEnter() {
			h.now = h.now.Add(enterGuard)
			h.press("enter")
		} else {
			h.advance()
		}
	}
	require.FailNow(h.t, "no prompt for "+text)
	return nil
}

// panelText returns the panel's lines without the border or padding.
func panelText(t *testing.T, view string) []string {
	t.Helper()
	var inner []string
	for _, line := range panelBox(t, view) {
		inner = append(inner, strings.TrimSpace(strings.Trim(line, "│")))
	}
	return inner
}

func TestListenTypesAProsign(t *testing.T) {
	h, _ := startProsigns(t, prosigns(drill.Listen, 2), "l")
	d := h.promptFor(ar)
	view := ansi.Strip(h.view())
	assert.Contains(t, view, "type the prosign you hear")
	assert.Contains(t, view, "Tab replay   Esc pause")
	assert.NotContains(t, view, "Backspace", "nothing typed yet")
	assert.NotContains(t, view, "end of message", "the prompt holds the meaning back")
	h.send(endedMsg{d.token})

	h.now = h.now.Add(400 * time.Millisecond)
	h.press("a")
	assert.Equal(t, phasePrompt, d.phase)
	assert.Contains(t, panelText(t, h.view()), "A", "the panel shows the letters so far")
	assert.Contains(t, h.view(), "Backspace delete   Tab replay   Esc pause")
	h.now = h.now.Add(time.Second)
	h.press("r")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 400*time.Millisecond, d.result.Response, "the time runs to the first letter")
	assert.Contains(t, ansi.Strip(h.view()), "AR  end of message")
}

func TestProsignEntryEndsOnAStrayKey(t *testing.T) {
	for _, tt := range []struct {
		keys    string
		answer  string
		correct bool
		plays   int
	}{
		{"x", "X", false, 2},
		{"sq", "SQ", false, 1},
		{"as", "AS", false, 2},
		{"+", "+", true, 0},
	} {
		h, _ := startProsigns(t, prosigns(drill.Listen, 2), "l")
		d := h.promptFor(ar)
		h.sound.plays = nil

		for _, r := range tt.keys {
			h.press(string(r))
		}

		require.Equal(t, phaseFeedback, d.phase, tt.keys)
		assert.Equal(t, tt.answer, d.result.Answer.Label(), tt.keys)
		assert.Equal(t, tt.correct, d.result.Correct, tt.keys)
		assert.Len(t, h.sound.plays, tt.plays, "%s: the prompt again, then the answer when it has a pattern", tt.keys)
		if !tt.correct {
			assert.Contains(t, ansi.Strip(h.view()), "you typed "+tt.answer, tt.keys)
		}
	}
}

func TestProsignEntryIgnoresKeysWithoutMorse(t *testing.T) {
	h, d := startProsigns(t, prosigns(drill.Listen, 2), "l")
	for _, key := range []string{"#", "space", "enter", "s", "~"} {
		h.press(key)
	}
	assert.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, "S", d.entry)
}

func TestProsignEntryBackspace(t *testing.T) {
	h, d := startProsigns(t, prosigns(drill.Listen, 2), "l")
	h.press("backspace")
	assert.Empty(t, d.entry, "Backspace with nothing typed does nothing")
	h.press("s")
	h.press("o")
	h.press("backspace")
	assert.Equal(t, "S", d.entry)
	h.press("backspace")
	assert.Empty(t, d.entry)
	assert.Contains(t, h.view(), "type the prosign you hear")

	h.press("s")
	h.press("k")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Equal(t, sk, d.result.Answer.Text)
}

func TestTabClearsTheProsignEntry(t *testing.T) {
	h, d := startProsigns(t, prosigns(drill.Listen, 2), "l")
	h.press("s")
	plays := len(h.sound.plays)

	h.press("tab")

	assert.Empty(t, d.entry, "the replay starts the answer again")
	assert.Len(t, h.sound.plays, plays+1)
	assert.Contains(t, h.view(), "type the prosign you hear")
}

func TestPauseDropsTheProsignEntry(t *testing.T) {
	h, d := startProsigns(t, prosigns(drill.Listen, 2), "l")
	h.press("s")

	h.press("esc")
	h.press("enter")

	assert.Empty(t, d.entry)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestCharactersIgnoreLessThan(t *testing.T) {
	h := newHarness(t, seen(41, drill.Listen))
	d := h.start("l")

	h.press("<")
	assert.Equal(t, phasePrompt, d.phase, "< has no Morse code")
	h.press(d.prompt.Symbol.Text)

	require.Equal(t, phaseFeedback, d.phase, "the next key answers on its own")
	assert.True(t, d.result.Correct)
}

func TestMenuOffersProsignsOnSend(t *testing.T) {
	h := newHarness(t, nil)
	for range 3 {
		h.press("down")
	}
	h.press("right")
	h.press("right")

	assert.Equal(t, drill.Prosigns, h.cfg.Settings.Materials.Send)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Send    ‹ Prosigns ›       see a prosign, key it as one character")
	assert.Contains(t, view, "level 2 of 11  AR SK  (no answers at this level)")
}

func TestWrongProsignShowsItsName(t *testing.T) {
	h, _ := startProsigns(t, prosigns(drill.Listen, 2), "l")
	d := h.promptFor(ar)
	h.typeAnswer(code.Symbol{Text: sk, Pattern: "...-.-"})
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.view()), "you typed SK")

	h, d = startProsigns(t, prosigns(drill.Send, 2), "s")
	wrong, name := ".-.-.", "AR"
	if d.prompt.Symbol.Text == ar {
		wrong, name = "...-.-", "SK"
	}
	h.keyStraight(wrong)
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.view()), "you sent "+name)
}

func TestFeedbackNamesAnUnlockedProsign(t *testing.T) {
	progress := prosigns(drill.Listen, 2)
	progress.Modes["listen:prosigns"].Course.Recent = slices.Repeat([]bool{true}, koch.Window-1)
	h, d := startProsigns(t, progress, "l")

	h.typeAnswer(d.prompt.Symbol)

	require.Equal(t, code.KN, d.result.Unlocked)
	assert.Contains(t, ansi.Strip(h.view()), "Unlocked KN")
}

func TestProsignIntroShowsTheMeaning(t *testing.T) {
	for _, key := range []string{"l", "s"} {
		kind := map[string]drill.Kind{"l": drill.Listen, "s": drill.Send}[key]
		h, d := startProsigns(t, prosigns(kind, 2, code.AR), key)

		require.Equal(t, phaseIntro, d.phase, key)
		view := ansi.Strip(h.view())
		assert.Contains(t, view, "New prosign", key)
		assert.Contains(t, view, "AR  end of message", key)
		assert.Equal(t, key == "s", strings.Contains(view, "▄"), "Send shows the pattern: %s", key)
	}
}

func TestSendKeysAProsign(t *testing.T) {
	h, d := startProsigns(t, prosigns(drill.Send, 2), "s")
	require.Equal(t, phasePrompt, d.phase)
	meaning := d.prompt.Symbol.Label() + "  " + code.Meaning(d.prompt.Symbol.Text)
	view := ansi.Strip(h.view())
	assert.Contains(t, view, meaning)
	assert.Contains(t, view, "key it as one character")

	h.keyStraight(d.prompt.Symbol.Pattern)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Contains(t, ansi.Strip(h.view()), meaning)

	h.now = h.now.Add(enterGuard)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	first := map[string]string{ar: ".-", sk: "..."}[d.prompt.Symbol.Text]

	h.keyStraight(first)

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct, "a gap after the first letter ends the answer there")
	assert.Equal(t, map[string]string{".-": "A", "...": "S"}[first], d.result.Answer.Text)
}

func TestProsignFeedbackWaitsForEnter(t *testing.T) {
	for _, key := range []string{"l", "s"} {
		kind := map[string]drill.Kind{"l": drill.Listen, "s": drill.Send}[key]
		h, d := startProsigns(t, prosigns(kind, 2), key)
		require.Equal(t, phasePrompt, d.phase, key)
		h.ticks = nil

		if key == "s" {
			h.keyStraight(d.prompt.Symbol.Pattern)
		} else {
			h.typeAnswer(d.prompt.Symbol)
		}

		require.Equal(t, phaseFeedback, d.phase, key)
		_, _, scheduled := lastTick[nextMsg](h)
		assert.False(t, scheduled, "nothing moves the drill on: %s", key)
		assert.Contains(t, h.view(), "Enter next   Esc pause", key)
		h.press("enter")
		assert.Equal(t, phaseFeedback, d.phase, "Enter at once is a held key: %s", key)
		h.now = h.now.Add(enterGuard)
		h.press("enter")
		assert.NotEqual(t, phaseFeedback, d.phase, key)
	}
}

func TestEqualsIsBT(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, "K=", '='))
	d := h.start("l")
	require.Equal(t, phaseIntro, d.phase)
	view := ansi.Strip(h.view())
	assert.Contains(t, view, "New character")
	assert.Contains(t, view, "=  BT, new section")
	h.advance()

	d = h.promptFor("=")
	h.press("=")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.view()), "=  BT, new section")
	assert.True(t, d.waitsForEnter())
}

func TestEqualsWaitsInEverySkill(t *testing.T) {
	for _, key := range []string{"r", "f", "s"} {
		kind := map[string]drill.Kind{"r": drill.Read, "f": drill.Flash, "s": drill.Send}[key]
		h := newHarness(t, progressOver(drill.Course{Kind: kind, Material: drill.Characters}, "K="))
		h.cfg.Settings.Keyer = keyer.Straight
		h.start(key)
		d := h.promptFor("=")

		if key == "s" {
			h.keyStraight("-...-")
		} else {
			h.press("=")
		}

		require.Equal(t, phaseFeedback, d.phase, key)
		assert.True(t, d.result.Correct, key)
		assert.True(t, d.waitsForEnter(), key)
		assert.Contains(t, ansi.Strip(h.view()), "=  BT, new section", key)
	}
}

func TestWrongProsignWaitsForEnter(t *testing.T) {
	h, _ := startProsigns(t, prosigns(drill.Listen, 2), "l")
	d := h.promptFor(ar)
	h.ticks = nil

	h.press("x")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	_, _, scheduled := lastTick[nextMsg](h)
	assert.False(t, scheduled, "the meaning stays up after a miss too")
	assert.True(t, d.waitsForEnter())
}

func TestFeedbackHolds(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	d := h.start("r")
	h.typeAnswer(d.prompt.Symbol)
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due, "a right Read answer holds for the pause")

	h.advance()
	h.press(h.other(d.prompt.Symbol.Text))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(wrongHold), due, "a wrong one holds for the correction")

	h, d = sendDrill(t, keyer.Straight, true)
	h.keyStraight(d.prompt.Symbol.Pattern)
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(sendHold), due, "a right Send answer holds to show its timing")

	h.advance()
	h.ticks = nil
	h.keyStraight(h.wrongPattern(d.prompt.Symbol.Pattern))
	_, _, ok = lastTick[nextMsg](h)
	assert.False(t, ok, "a wrong Send answer waits for the code to play again")

	h, d = sendDrill(t, keyer.Straight, true)
	h.cfg.Sound = nil
	h.keyStraight(h.wrongPattern(d.prompt.Symbol.Pattern))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(wrongHold), due, "without sound a wrong Send answer holds for the correction")

	h = newHarness(t, seen(2, drill.Listen))
	d = h.start("l")
	h.ticks = nil
	h.typeAnswer(d.prompt.Symbol)
	_, _, ok = lastTick[nextMsg](h)
	assert.False(t, ok, "a right Listen answer waits for the character to finish playing")
}

// wrongPattern returns a pattern that keys a character other than the one
// with pattern.
func (h *harness) wrongPattern(pattern string) string {
	if pattern == "--" {
		return "-.-"
	}
	return "--"
}

func TestLetterFeedbackMovesOn(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, "KM"))
	h.start("l")
	d := h.promptFor("K")

	h.press("K")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.waitsForEnter())
}
