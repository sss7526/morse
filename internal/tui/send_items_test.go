package tui

import (
	"slices"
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
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

var (
	sendCharacters = drill.Course{Kind: drill.Send, Material: drill.Characters}
	sendGroups     = drill.Course{Kind: drill.Send, Material: drill.Groups}
	sendWords      = drill.Course{Kind: drill.Send, Material: drill.Words}
)

// startSend chooses material on the Send row with keyer kind, starts it on
// progress, and shows the first item.
func startSend(t *testing.T, progress *store.File, material drill.Material, kind keyer.Kind) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, progress)
	h.cfg.Settings.Keyer = kind
	h.cfg.Settings.Materials.Send = material
	h.cfg.Releases = kind != keyer.Tap
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, material, d.material)
	require.Equal(t, phasePrompt, d.phase)
	h.sound.keys = nil
	return h, d
}

func startSendWords(t *testing.T) (*harness, *drillScreen) {
	t.Helper()
	return startSend(t, seenCourses(8, sendCharacters, sendWords), drill.Words, keyer.Straight)
}

// keyItem keys text on the straight key with exact timing at dit, between
// dits apart from one character to the next, and leaves the clock at the
// end of the last mark.
func (h *harness) keyItem(text string, dit time.Duration, between float64) {
	h.t.Helper()
	for i, r := range text {
		sym, ok := code.Character(r)
		require.True(h.t, ok, "no pattern for %q", r)
		if i > 0 {
			h.now = h.now.Add(time.Duration(between * float64(dit)))
		}
		h.keyPattern(sym.Pattern, dit)
	}
}

func (h *harness) keyPattern(pattern string, dit time.Duration) {
	h.t.Helper()
	for j, e := range pattern {
		if j > 0 {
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
}

// endItem delivers the last item check the drill scheduled, at the time it
// falls due or now if that has passed, after checking that it falls at the
// end of the item's last character. It returns the drill's command.
func (h *harness) endItem() tea.Cmd {
	h.t.Helper()
	d := h.drill()
	msg, due, ok := lastTick[itemCheckMsg](h)
	require.True(h.t, ok, "the drill scheduled no item check")
	end, ok := d.keys.read().Done(d.keys.rhythm)
	require.True(h.t, ok)
	require.Equal(h.t, end, due, "the check falls at the end of the last character")
	require.Equal(h.t, itemCheckMsg{d.token, len(d.keys.reader.Marks())}, msg)
	if due.After(h.now) {
		h.now = due
	}
	return h.send(msg)
}

// nextItem waits out enterGuard and presses Enter to leave a Send item's
// feedback.
func (h *harness) nextItem() {
	h.t.Helper()
	h.now = h.now.Add(enterGuard)
	h.press("enter")
}

func TestSendWordsRightEndsOnItsOwn(t *testing.T) {
	h, d := startSendWords(t)
	word := sentText(d)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Send · Words")
	assert.Contains(t, view, "key the word shown")
	assert.Contains(t, view, "Space key   Enter done   Esc pause")

	h.keyItem(word, 60*ms, 3)
	assert.Equal(t, phasePrompt, d.phase, "the item waits for its last character to end")
	assert.Contains(t, ansi.Strip(d.keyingPanel()), sentPatterns(d.sent)[0])

	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, h.cfg.Progress.Modes["send:words"].Course.Recent)
	assert.Empty(t, h.cfg.Progress.Modes["send"].Course.Recent, "the word counts toward its own course")
	view = ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "keyed right")
	assert.Contains(t, view, "keyed ")
	assert.Contains(t, view, "20 WPM")
	assert.Empty(t, h.sound.plays, "a right word plays nothing")
	assert.Equal(t, 1, h.saves)
}

func TestSendWordsMissWaitsForEnter(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem("EEEE", 60*ms, 3)
	h.endItem()
	assert.Equal(t, phasePrompt, d.phase, "a missed word does not end on silence")

	cmd := h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback waits for Enter")
	assert.False(t, d.item.Full())
	assert.Contains(t, ansi.Strip(h.app.View().Content), "missed")
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, d.spans, h.sound.plays[0].spans, "the drill plays the word")
	assert.Equal(t, compareGap, h.sound.plays[0].delay)
	assert.Equal(t, []bool{false}, h.cfg.Progress.Modes["send:words"].Course.Recent)
}

func TestItemPanelKeepsItsSize(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords)
	progress.Modes["send:words"].Course.Recent = slices.Repeat([]bool{true}, koch.Window-1)
	h, d := startSend(t, progress, drill.Words, keyer.Straight)
	h.keyItem("EEEE", 60*ms, 3)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, d.item.Unlocked, 1)
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	assert.Contains(t, strings.Join(box, "\n"), "keyed", "the missed word spells out a wrong character")
	assert.Contains(t, strings.Join(box, "\n"), "Unlocked ")
}

func TestSendWordsEnterWithNothingKeyedWaits(t *testing.T) {
	h, d := startSendWords(t)
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendWordsEnterLeavesOutAHeldMark(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 60*ms, 3)
	h.now = h.now.Add(300 * ms)
	h.press("space")
	h.now = h.now.Add(60 * ms)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full(), "the mark still held is left out")
	require.NotEmpty(t, h.sound.keys)
	assert.False(t, h.sound.keys[len(h.sound.keys)-1], "the sidetone stops")
}

func TestSendWordsUnreadableShowsHash(t *testing.T) {
	h, d := startSendWords(t)
	h.keyPattern("........", 60*ms)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(d.itemPanel()), "#")
}

func TestSendWordsLearnTheRhythm(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 60*ms, 6)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	require.True(t, d.item.Full(), "six dits between letters read right from the textbook rhythm")

	record := h.cfg.Progress.Modes["send"]
	rhythm, ok := record.Rhythms[keyer.Straight]
	require.True(t, ok)
	assert.Positive(t, rhythm.Between[0].N+rhythm.Between[1].N)
	for i, between := range rhythm.Between {
		if between.N > 0 {
			assert.Greater(t, between.Mean, keyer.Textbook().Between[i].Mean, "the gap between letters moves toward the six dits keyed")
		}
	}
	assert.InDelta(t, float64(60*ms), float64(record.StraightDit), float64(time.Microsecond))
	assert.Empty(t, h.cfg.Progress.Modes["send:words"].Rhythms, "the rhythm stays on the Send character record")
}

func TestSendWordsReadTheLearnedRhythm(t *testing.T) {
	progress := seenCourses(8, sendCharacters, sendWords)
	rhythm := keyer.Textbook()
	for i := range 2 {
		rhythm.Inside[i] = keyer.Spread{Mean: 0.6, Var: 0.04, N: 20}
		rhythm.Between[i] = keyer.Spread{Mean: 2, Var: 0.04, N: 20}
	}
	progress.Modes["send"].Rhythms = map[keyer.Kind]keyer.Rhythm{keyer.Straight: rhythm}
	h, d := startSend(t, progress, drill.Words, keyer.Straight)

	// Gaps of 2.5 dits inside letters would end characters on the textbook
	// rhythm; this learner's rhythm keeps them inside.
	word := sentText(d)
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
	h, d := startSend(t, seenCourses(2, sendCharacters, sendGroups), drill.Groups, keyer.Straight)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "key the group shown")
	h.keyItem(sentText(d), 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Len(t, h.cfg.Progress.Modes["send:groups"].Course.Recent, drill.GroupLength)
	assert.Contains(t, ansi.Strip(d.itemPanel()), "5 of 5 right")
}

func TestSendWordsWithAPaddle(t *testing.T) {
	h, d := startSend(t, seenCourses(8, sendCharacters, sendWords), drill.Words, keyer.IambicB)
	require.NotNil(t, d.keys.paddle)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "[ dit   ] dah   Enter done")
	for i, sym := range d.sent {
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
			assert.Equal(t, string(e), h.runPaddle(d.keys.paddle))
		}
	}
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Contains(t, h.cfg.Progress.Modes["send"].Rhythms, keyer.IambicB)
	assert.NotContains(t, h.cfg.Progress.Modes["send"].Rhythms, keyer.Straight, "each keyer learns its own rhythm")
	assert.Zero(t, h.cfg.Progress.Modes["send"].StraightDit, "a paddle saves no straight key dit")
	assert.NotContains(t, ansi.Strip(d.itemPanel()), "WPM", "paddle timing is exact, so no timing line")
}

func TestSendWordsWithATapPaddleAndNoReleases(t *testing.T) {
	h, d := startSend(t, seenCourses(8, sendCharacters, sendWords), drill.Words, keyer.Tap)
	require.False(t, h.cfg.Releases)
	for i, sym := range d.sent {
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
		assert.Equal(t, sym.Pattern, h.runPaddle(d.keys.paddle))
	}
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a word ends on its own with no key releases")
	assert.True(t, d.item.Full())
}

func TestSendWordsLockBelowLevel8(t *testing.T) {
	h := newHarness(t, seen(7, drill.Send))
	h.cfg.Settings.Materials.Send = drill.Words
	h.press("s")

	_, ok := h.app.current.(*menu)
	assert.True(t, ok, "the menu stays open")
	assert.Contains(t, h.app.View().Content, "Words open when Send characters reach level 8.")
	assert.Nil(t, h.cfg.Progress.Find(sendWords))
}

func TestSendWordsPauseClearsTheItem(t *testing.T) {
	h, d := startSendWords(t)
	h.keyPattern("--", 60*ms)
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)
	assert.Empty(t, d.keys.reader.Marks())
}

func TestSendWordsSessionRunsToResults(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.cfg.Settings.Keyer = keyer.Straight
	h.cfg.Settings.Session = 2
	h.cfg.Settings.Materials.Send = drill.Words
	h.press("s")
	h.advance()
	d := h.drill()
	h.keyItem(sentText(d), 60*ms, 3)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	h.nextItem()
	h.keyItem("EEEE", 60*ms, 3)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)

	h.nextItem()

	_, ok := h.app.current.(*results)
	require.True(t, ok)
	view := h.app.View().Content
	assert.Contains(t, view, "Send · Words session")
	assert.Contains(t, view, "2 words, 1 keyed right (50%)")

	held := keyMsg("enter")
	held.IsRepeat = true
	h.send(held)
	_, ok = h.app.current.(*results)
	assert.True(t, ok, "the Enter that opened the results, held, leaves them up")
}

func TestSendWordsKeyingOnCancelsTheCheck(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 60*ms, 3)
	stale := itemCheckMsg{d.token, len(d.keys.reader.Marks())}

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
	h.keyItem(sentText(d), 60*ms, 3)
	early := itemCheckMsg{d.token, len(d.keys.reader.Marks()) - 1}

	h.send(early)

	assert.Equal(t, phasePrompt, d.phase, "the check that follows the last mark submits the word")
}

func TestSendWordsEachItemStartsEmpty(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 60*ms, 3)
	h.endItem()
	require.True(t, d.item.Full())

	h.nextItem()
	require.Equal(t, phasePrompt, d.phase)
	assert.Empty(t, d.keys.reader.Marks())
	h.keyItem(sentText(d), 60*ms, 3)
	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestItemTimingLeavesOutWhatTheItemLacks(t *testing.T) {
	mark := func(start, length int) keyer.Mark {
		return keyer.Mark{Start: t0.Add(time.Duration(start) * ms), Length: time.Duration(length) * ms}
	}
	read := func(marks ...keyer.Mark) []string {
		return itemTiming(keyer.Read(marks, 60*ms, keyer.Textbook()))
	}

	assert.Equal(t, []string{"20 WPM"}, read(mark(0, 60)), "E has no dah and no gap")
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "inside 1.0 dits"},
		read(mark(0, 180), mark(240, 60)), "N has no gap between characters")
	assert.Equal(t, []string{"20 WPM   dah/dit 3.0", "inside 1.0   between 3.0 dits"},
		read(mark(0, 180), mark(240, 60), mark(480, 60)), "NE")
}

func TestSendWordsTapPaddleHeldPastTheCheck(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.cfg.Settings.Keyer = keyer.Tap
	h.cfg.Settings.Materials.Send = drill.Words
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, keyer.Tap, d.keys.kind)
	require.True(t, h.cfg.Releases)
	var last string
	for i, sym := range d.sent {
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
			assert.Equal(t, string(e), h.runPaddle(d.keys.paddle))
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

func TestSendWordsCheckFromBeforeAPauseWaits(t *testing.T) {
	h, d := startSendWords(t)
	word := sentText(d)
	h.keyItem(word, 60*ms, 3)
	stale, due, ok := lastTick[itemCheckMsg](h)
	require.True(t, ok)
	h.press("esc")
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	h.now = due.Add(-time.Second)
	h.keyItem(word, 60*ms, 3)
	require.Len(t, d.keys.reader.Marks(), stale.marks)

	h.send(stale)
	assert.Equal(t, phasePrompt, d.phase, "a check from before the pause submits nothing")

	h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
}

func TestSendWordsMoveTheSavedDit(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 100*ms, 3)
	h.endItem()
	require.True(t, d.item.Full())
	assert.InDelta(t, float64(keyer.Follow(60*ms, 100*ms)), float64(h.cfg.Progress.Modes["send"].StraightDit), float64(time.Microsecond),
		"the saved dit moves toward the word's own")
}

func TestSendWordsEndTheSessionMidItem(t *testing.T) {
	h, d := startSendWords(t)
	h.keyPattern("-.-", 60*ms)
	h.press("esc")
	h.press("esc")
	_, ok := h.app.current.(*results)
	require.True(t, ok)
	assert.Contains(t, h.app.View().Content, "Send · Words session")
	assert.Empty(t, h.cfg.Progress.Modes["send:words"].Course.Recent, "the unfinished word counts for nothing")
	assert.Nil(t, h.sound.keyer, "the paddle keyer is detached")
	_ = d
}

func TestSendWordsFeedbackWaitsForEnter(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem(sentText(d), 60*ms, 3)
	cmd := h.endItem()
	require.Equal(t, phaseFeedback, d.phase)
	assert.Nil(t, cmd, "the feedback schedules no next word")
	assert.Contains(t, ansi.Strip(h.app.View().Content), "Enter next   Esc pause")

	h.now = h.now.Add(enterGuard - ms)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "an Enter as the word ends leaves the feedback up")

	h.now = h.now.Add(ms)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	assert.Nil(t, d.item)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "key the word shown")
}

func TestSendWordsEnterEndsTheReplay(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem("EEEE", 60*ms, 3)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, h.sound.plays, 1)
	stops := h.sound.stops

	h.nextItem()

	require.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, stops+1, h.sound.stops, "Enter stops the word playing")
}

func TestSendWordsMissShowsThePatterns(t *testing.T) {
	h, d := startSendWords(t)
	first := d.sent[0]
	wrong, ok := code.Character([]rune(h.other(first.Text))[0])
	require.True(t, ok)
	h.keyItem(wrong.Text+sentText(d)[1:], 60*ms, 3)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, ansi.Strip(h.app.View().Content),
		first.Text+" "+first.Pattern+"   keyed "+wrong.Pattern)
}

func TestWrongPatterns(t *testing.T) {
	assert.Empty(t, wrongPatterns([]drill.Pair{{Sent: 'M', Typed: 'M'}, {Sent: 'E', Typed: 'E'}}, []string{"--", "."}),
		"a right item")
	assert.Equal(t, []string{"K -.-   keyed .-."},
		wrongPatterns([]drill.Pair{{Sent: 'M', Typed: 'M'}, {Sent: 'K', Typed: 'R'}}, []string{"--", ".-."}),
		"a wrong character")
	assert.Equal(t, []string{"K -.-   keyed nothing"},
		wrongPatterns([]drill.Pair{{Sent: 'K'}, {Sent: 'E', Typed: 'E'}}, []string{"."}),
		"a character left out")
	assert.Equal(t, []string{"extra   keyed .-."},
		wrongPatterns([]drill.Pair{{Sent: 'E', Typed: 'E'}, {Typed: 'R'}}, []string{".", ".-."}),
		"a character in excess")
	assert.Equal(t, []string{"K -.-   keyed ........"},
		wrongPatterns([]drill.Pair{{Sent: 'K', Typed: drill.Unreadable}}, []string{"........"}),
		"an unreadable pattern")

	var five []drill.Pair
	for _, r := range "KMRSA" {
		five = append(five, drill.Pair{Sent: r, Typed: 'E'})
	}
	assert.Equal(t, []string{"K -.-   keyed .", "M --    keyed ."},
		wrongPatterns(five, []string{".", ".", ".", ".", "."}),
		"five wrong columns show the first two, padded to one width")
	assert.Equal(t, []string{"K -.-   keyed nothing", "extra   keyed .-.    "},
		wrongPatterns([]drill.Pair{{Sent: 'K'}, {Typed: 'R'}}, []string{".-."}),
		"lines of one width")
}

func TestSendGroupsEnterLeavesTheIntroAlone(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Keyer = keyer.Straight
	h.cfg.Settings.Materials.Send = drill.Groups
	h.press("s")
	h.now = h.now.Add(enterGuard)
	h.press("enter")
	assert.Equal(t, phaseReady, h.drill().phase, "Enter leaves Get ready alone")

	h.advance()
	d := h.drill()
	require.Equal(t, phaseIntro, d.phase)
	h.press("enter")
	assert.Equal(t, phaseIntro, d.phase, "Enter leaves the introduction alone")
}

func TestSendWordsWithoutSound(t *testing.T) {
	h := newHarness(t, seenCourses(8, sendCharacters, sendWords))
	h.cfg.Sound = nil
	h.cfg.Settings.Keyer = keyer.Straight
	h.cfg.Settings.Materials.Send = drill.Words
	h.press("s")
	h.advance()
	d := h.drill()
	require.Equal(t, phasePrompt, d.phase)
	h.keyItem("EEEE", 60*ms, 3)

	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	h.nextItem()

	assert.Equal(t, phasePrompt, d.phase)
}

func TestSendWordsMissKeepsThePanelHeight(t *testing.T) {
	h, d := startSendWords(t)
	rows := strings.Count(h.app.View().Content, "\n")
	h.keyItem("EEEEEEEE", 60*ms, 3)

	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, wrongPatterns(d.item.Pairs, d.keys.keyedItem.Patterns()), maxWrongLines)
	assert.Equal(t, rows, strings.Count(h.app.View().Content, "\n"))
}
