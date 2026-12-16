package tui

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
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
	r.Course.Level = utf8.RuneCountInString(order)
	for _, ch := range order {
		if !slices.Contains(unseen, ch) {
			r.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
	}
	return &store.File{Version: store.Version, Modes: map[string]*drill.Record{c.Key(): r}}
}

// start begins the drill on row key and shows its first prompt or
// introduction.
func (h *harness) start(key string) *drillScreen {
	h.t.Helper()
	h.press(key)
	h.advance()
	return h.drill()
}

// typeAnswer types the right answer to sym: a prosign as < and its letters.
func (h *harness) typeAnswer(sym code.Symbol) {
	h.t.Helper()
	if !prosign(sym) {
		h.press(sym.Text)
		return
	}
	h.press("<")
	for _, r := range strings.Trim(sym.Label(), "<>") {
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

func TestListenTypesAProsign(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	h.start("l")
	d := h.promptFor(ar)
	assert.Contains(t, h.view(), "< prosign   Tab replay   Esc pause")
	h.send(endedMsg{d.token})

	h.now = h.now.Add(400 * time.Millisecond)
	h.press("<")
	assert.Contains(t, h.view(), "Backspace delete   Esc pause")
	h.now = h.now.Add(time.Second)
	h.press("a")
	assert.Equal(t, phasePrompt, d.phase)
	var inner []string
	for _, line := range panelBox(t, h.view()) {
		inner = append(inner, strings.TrimSpace(strings.Trim(line, "│")))
	}
	assert.Contains(t, inner, "<A", "the panel shows the letters so far")
	h.press("r")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 400*time.Millisecond, d.result.Response, "the time runs to the < press")
}

func TestListenTypesBTForEquals(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, "=K"))
	h.start("l")
	d := h.promptFor("=")
	assert.NotContains(t, h.view(), "< prosign", "no prosign shows by name in this course")

	h.press("<")
	h.press("B")
	h.press("T")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
}

func TestProsignEntryIgnoresStrayLetters(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	d := h.start("l")
	h.press("<")
	h.press("X")
	h.press("5")
	h.press("N")
	assert.Equal(t, "<", d.entry, "KN and SN hold N, but no name begins with it")
	h.press("S")
	h.press("Q")
	assert.Equal(t, "<S", d.entry, "SK, SN and SOS begin with S, and none with SQ")
	assert.Equal(t, phasePrompt, d.phase)
}

func TestProsignEntryBackspace(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	d := h.start("l")
	h.press("<")
	h.press("S")
	h.press("backspace")
	assert.Equal(t, "<", d.entry)

	h.press("backspace")

	assert.Empty(t, d.entry, "Backspace after < closes the entry")
	assert.Contains(t, h.view(), "press the character you hear")
	assert.Equal(t, phasePrompt, d.phase)
}

func TestTabClosesTheProsignEntry(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	d := h.start("l")
	h.press("<")
	h.press("S")

	h.press("tab")

	assert.Empty(t, d.entry, "the replay starts the answer again")
	assert.Contains(t, h.view(), "press the character you hear")
}

func TestLessThanBeforeAnyProsign(t *testing.T) {
	h := newHarness(t, seen(16, drill.Listen))
	d := h.start("l")

	h.press("<")

	assert.Empty(t, d.entry, "no prosign or = is unlocked below level 17")
	assert.Equal(t, phasePrompt, d.phase)
	h.press(d.prompt.Symbol.Text)
	assert.Equal(t, phaseFeedback, d.phase)
}

func TestWrongProsignShowsItsName(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	h.start("l")
	d := h.promptFor(ar)
	h.typeAnswer(code.Symbol{Text: sk})
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.view()), "you pressed <SK>")

	h = newHarness(t, progressOver(drill.Course{Kind: drill.Send, Material: drill.Characters}, ar+sk))
	h.cfg.Settings.Keyer = keyer.Straight
	d = h.start("s")
	wrong := ".-.-."
	if d.prompt.Symbol.Text == ar {
		wrong = "...-.-"
	}
	h.keyStraight(wrong)
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.view()), "you sent "+code.Label(map[string]string{".-.-.": ar, "...-.-": sk}[wrong]))
}

func TestFeedbackNamesAnUnlockedProsign(t *testing.T) {
	progress := seen(41, drill.Listen)
	progress.Modes["listen"].Course.Recent = slices.Repeat([]bool{true}, 49)
	h := newHarness(t, progress)
	d := h.start("l")

	h.typeAnswer(d.prompt.Symbol)

	require.Equal(t, code.AR, d.result.Unlocked)
	assert.Contains(t, ansi.Strip(h.view()), "Unlocked <AR>")
}

func TestPauseDropsTheProsignEntry(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	d := h.start("l")
	h.press("<")
	h.press("S")

	h.press("esc")
	h.press("enter")

	assert.Empty(t, d.entry)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestPunctuationTwinScoresRight(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, ar+sk))
	h.start("l")
	d := h.promptFor(ar)

	h.press("+")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Contains(t, ansi.Strip(h.view()), "<AR>  end of message")
}

func TestProsignIntroShowsTheMeaning(t *testing.T) {
	for _, row := range []string{"l", "r"} {
		kind := drill.Listen
		if row == "r" {
			kind = drill.Read
		}
		h := newHarness(t, progressOver(drill.Course{Kind: kind, Material: drill.Characters}, sk+ar, code.AR))
		d := h.start(row)

		require.Equal(t, phaseIntro, d.phase, row)
		view := ansi.Strip(h.view())
		assert.Contains(t, view, "New prosign", row)
		assert.Contains(t, view, "<AR>  end of message", row)
		assert.Equal(t, row == "r", strings.Contains(view, "▄"), "Read shows the pattern: %s", row)
	}
}

func TestReadProsignPromptHidesTheMeaning(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Read, Material: drill.Characters}, ar+sk))
	d := h.start("r")
	require.Equal(t, phasePrompt, d.phase)

	view := ansi.Strip(h.view())
	assert.NotContains(t, view, "end of message")
	assert.NotContains(t, view, "end of contact")
	assert.Contains(t, view, "< prosign   Esc pause")
}

func TestSendKeysAProsign(t *testing.T) {
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Send, Material: drill.Characters}, sk+ar))
	h.cfg.Settings.Keyer = keyer.Straight
	d := h.start("s")
	require.Equal(t, phasePrompt, d.phase)
	view := ansi.Strip(h.view())
	assert.Contains(t, view, d.prompt.Symbol.Label()+"  "+code.Meaning(d.prompt.Symbol.Text))
	assert.Contains(t, view, "key the prosign shown")

	h.keyStraight(d.prompt.Symbol.Pattern)

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Contains(t, ansi.Strip(h.view()), d.prompt.Symbol.Label()+"  "+code.Meaning(d.prompt.Symbol.Text))
}

func TestProsignFeedbackWaitsForEnter(t *testing.T) {
	for _, row := range []string{"l", "r", "f", "s"} {
		kind := map[string]drill.Kind{"l": drill.Listen, "r": drill.Read, "f": drill.Read, "s": drill.Send}[row]
		h := newHarness(t, progressOver(drill.Course{Kind: kind, Material: drill.Characters}, ar+sk))
		h.cfg.Settings.Keyer = keyer.Straight
		d := h.start(row)
		require.Equal(t, phasePrompt, d.phase, row)
		h.ticks = nil

		if row == "s" {
			h.keyStraight(d.prompt.Symbol.Pattern)
		} else {
			h.typeAnswer(d.prompt.Symbol)
		}

		require.Equal(t, phaseFeedback, d.phase, row)
		_, _, scheduled := lastTick[nextMsg](h)
		assert.False(t, scheduled, "nothing moves the drill on: %s", row)
		assert.Contains(t, h.view(), "Enter next   Esc pause", row)
		h.press("enter")
		assert.Equal(t, phaseFeedback, d.phase, "Enter at once is a held key: %s", row)
		h.now = h.now.Add(enterGuard)
		h.press("enter")
		assert.NotEqual(t, phaseFeedback, d.phase, row)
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
	h := newHarness(t, progressOver(drill.Course{Kind: drill.Listen, Material: drill.Characters}, "K"+ar))
	h.start("l")
	d := h.promptFor("K")

	h.press("K")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.waitsForEnter())
}
