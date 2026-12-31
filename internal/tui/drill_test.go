package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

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

var errStreamClosed = errors.New("output: stream closed")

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
		d := current[*drillScreen](h)
		require.Equal(h.t, phasePrompt, d.phase)
		if d.prompt.Word()[0].Text == text {
			return d
		}
		h.typeAnswer(d.prompt.Word()[0])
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

// progressOver returns progress whose course c runs over order with every
// character unlocked, and answered unless listed in unseen.
func progressOver(c drill.Course, order string, unseen ...rune) *store.Progress {
	f := store.NewProgress()
	r := storetest.Record(f, c)
	r.Standing.Order = order
	r.Standing.Level = len([]rune(order))
	answer(r, unseen...)
	return f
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

func receive(t *testing.T, ch <-chan tea.Msg) tea.Msg {
	t.Helper()
	select {
	case m := <-ch:
		return m
	case <-time.After(time.Second):
		require.FailNow(t, "no message within a second")
		return nil
	}
}

func TestControlKeysAreNotAnswers(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	h.send(tea.KeyPressMsg{Code: 'k', Text: "k", Mod: tea.ModAlt})
	h.press("#")
	h.send(tea.KeyPressMsg{Code: tea.KeyF1})

	assert.Nil(t, current[*drillScreen](h).result, "alt+k, # and F1 are no answers")
	assert.Equal(t, phasePrompt, current[*drillScreen](h).phase)
}

func TestCharactersIgnoreLessThan(t *testing.T) {
	h := newHarness(t, seen(41, drill.Listen))
	d := h.start(listenCharacters)

	h.press("<")
	assert.Equal(t, phasePrompt, d.phase, "< has no Morse code")
	h.press(d.prompt.Word()[0].Text)

	require.Equal(t, phaseFeedback, d.phase, "the next key answers on its own")
	assert.True(t, d.result.Correct)
}

func TestTabReplaysAndIgnoresStaleEnd(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	stale := d.token

	h.press("tab")

	assert.Len(t, h.sound.plays, 2)
	assert.Positive(t, h.sound.stops)
	assert.NotEqual(t, stale, d.token)
	h.now = h.now.Add(10 * time.Second)
	h.send(endedMsg{stale})
	h.now = h.now.Add(-10*time.Second + 100*time.Millisecond)
	h.press(d.prompt.Word()[0].Text)
	assert.Negative(t, d.result.Response, "the stale end did not move the expected end")
}

func TestAReplayKeepsTheResponseClock(t *testing.T) {
	for _, tt := range []struct {
		course drill.Course
		skill  drill.Skill
	}{{listenCharacters, drill.Listen}, {flashCharacters, drill.Flash}} {
		h := newHarness(t, seen(2, tt.skill))
		d := h.start(tt.course)
		h.send(endedMsg{d.token})
		for range 2 {
			h.now = h.now.Add(3 * time.Second)
			h.press("tab")
			h.send(endedMsg{d.token})
		}
		h.now = h.now.Add(200 * time.Millisecond)

		h.press(d.prompt.Word()[0].Text)

		require.NotNil(t, d.result, tt.skill)
		assert.Equal(t, 6200*time.Millisecond, d.result.Response, "%s times from the first play", tt.skill)
	}
}

// startLimited starts Listen Characters with 3 s to answer.
func startLimited(t *testing.T) (*harness, *drillScreen) {
	t.Helper()
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Settings.AnswerMS = 3000
	return h, h.start(listenCharacters)
}

func TestTheTimeToAnswerRunsFromTheEndOfThePrompt(t *testing.T) {
	h, d := startLimited(t)
	_, _, ok := lastTick[lateMsg](h)
	require.False(t, ok, "not while the prompt plays")
	h.now = h.now.Add(500 * ms)
	h.ended()
	late, due, ok := lastTick[lateMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(3*time.Second), due)

	h.now = due.Add(-ms)
	h.press(d.prompt.Word()[0].Text)
	require.NotNil(t, d.result)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 2999*ms, d.result.Response)

	h.send(late)
	assert.True(t, d.result.Correct, "the time ran out after the answer")
	require.Len(t, h.store.answers, 1)
	h.advance()
	h.send(late)
	assert.Equal(t, phasePrompt, d.phase, "nor does it end the next prompt")
}

func TestALateAnswerCountsForNoPrompt(t *testing.T) {
	h, d := startLimited(t)
	h.ended()
	late, due, _ := lastTick[lateMsg](h)
	h.now = due
	missed := d.prompt.Word()[0]
	plays := len(h.sound.plays)

	h.send(late)

	assert.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "too late")
	assert.NotContains(t, h.view(), "you pressed")
	assert.Len(t, h.sound.plays, plays+1, "the prompt plays again, with no answer after it")
	h.press(missed.Text)
	require.Len(t, h.store.answers, 1)
	assert.Equal(t, []bool{false}, h.store.answers[0].Answers)
	assert.Empty(t, h.store.answers[0].Text)

	h.advance()
	assert.Equal(t, phasePrompt, d.phase)
	assert.NotContains(t, h.view(), "too late")
	h.press(h.other(d.prompt.Word()[0].Text))
	assert.Contains(t, h.view(), "you pressed", "a wrong answer after a miss reads as before")
}

func TestAnAnswerBeforeTheEndSetsNoLimit(t *testing.T) {
	h, d := startLimited(t)
	h.press(d.prompt.Word()[0].Text)
	h.ended()

	_, _, ok := lastTick[lateMsg](h)
	assert.False(t, ok)
	assert.True(t, d.result.Correct)
}

func TestTabGivesUpUnderATimeLimit(t *testing.T) {
	for name, after := range map[string]func(h *harness){
		"while it plays":  func(*harness) {},
		"after it played": func(h *harness) { h.ended() },
	} {
		t.Run(name, func(t *testing.T) {
			h, d := startLimited(t)
			after(h)
			late, _, timed := lastTick[lateMsg](h)

			h.press("tab")

			assert.Equal(t, phaseFeedback, d.phase)
			assert.Contains(t, h.view(), "gave up")
			require.Len(t, h.store.answers, 1)
			if timed {
				h.send(late)
				assert.Contains(t, h.view(), "gave up")
			}
			h.press("tab")
			assert.Len(t, h.store.answers, 1, "a prompt is given up once")
		})
	}
}

func TestAPauseUnderATimeLimitBringsAnotherPrompt(t *testing.T) {
	h, d := startLimited(t)
	h.ended()
	late, _, _ := lastTick[lateMsg](h)
	h.press("esc")
	h.send(late)
	assert.Equal(t, phasePaused, d.phase, "the time stops")
	prompts, plays := d.prompts, len(h.sound.plays)

	h.press("enter")

	assert.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, prompts+1, d.prompts)
	assert.Len(t, h.sound.plays, plays+1)
	assert.Empty(t, h.store.answers, "the first counts for nothing")
	h.ended()
	_, due, _ := lastTick[lateMsg](h)
	assert.Equal(t, h.now.Add(3*time.Second), due, "with its whole time")
}

func TestATimeLimitChangesNoOtherDrill(t *testing.T) {
	for skill, c := range map[drill.Skill]drill.Course{drill.Listen: listenProsigns, drill.Flash: flashCharacters, drill.Read: readCharacters} {
		h := newHarness(t, seenCourses(2, drill.Course{Skill: skill, Material: drill.Characters}))
		if c == listenProsigns {
			h = newHarness(t, prosigns(drill.Listen, 2))
		}
		h.cfg.Settings.AnswerMS = 1000
		h.start(c)
		h.ended()
		_, _, ok := lastTick[lateMsg](h)
		assert.False(t, ok, c)
		assert.NotContains(t, h.view(), "give up", c)
	}
}

func TestATimeLimitFitsTheSmallestWindow(t *testing.T) {
	h, _ := startLimited(t)
	h.cfg.width, h.cfg.height = minWidth, minHeight
	h.fits("the prompt")
	assert.Contains(t, h.view(), "Tab give up")
	h.ended()
	late, _, _ := lastTick[lateMsg](h)
	h.send(late)
	h.fits("too late")
	assert.Contains(t, h.view(), "too late")
}

func TestAReplayThatCutsTheFirstPlayShortStartsTheClock(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	h.now = h.now.Add(50 * time.Millisecond)
	h.press("tab")
	h.now = h.now.Add(timing.Total(d.spans))
	h.send(endedMsg{d.token})
	h.now = h.now.Add(300 * time.Millisecond)

	h.press(d.prompt.Word()[0].Text)

	require.NotNil(t, d.result)
	assert.Equal(t, 300*time.Millisecond, d.result.Response)
}

func TestAPauseStartsTheResponseClockAgain(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	h.send(endedMsg{d.token})
	h.press("esc")
	h.now = h.now.Add(time.Minute)
	h.press("enter")
	h.send(endedMsg{d.token})
	h.now = h.now.Add(400 * time.Millisecond)

	h.press(d.prompt.Word()[0].Text)

	require.NotNil(t, d.result)
	assert.Equal(t, 400*time.Millisecond, d.result.Response, "the time away does not count")
}

func TestReadTabKeepsTheResponseClock(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	d := h.start(readCharacters)
	h.now = h.now.Add(3 * time.Second)
	h.press("tab")
	h.now = h.now.Add(200 * time.Millisecond)

	h.press(d.prompt.Word()[0].Text)

	require.NotNil(t, d.result)
	assert.Equal(t, 3200*time.Millisecond, d.result.Response)
}

func TestListenTypesAProsign(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	h.start(listenProsigns)
	d := h.promptFor(ar)
	view := h.view()
	assert.Contains(t, view, "level  2 of 11", "the header counts prosigns, not bytes")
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
	assert.Contains(t, h.view(), "AR  end of message")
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
		h := newHarness(t, prosigns(drill.Listen, 2))
		h.start(listenProsigns)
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
			assert.Contains(t, h.view(), "you typed "+tt.answer, tt.keys)
		}
	}
}

func TestProsignEntryIgnoresKeysWithoutMorse(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
	for _, key := range []string{"#", "space", "enter", "s", "~"} {
		h.press(key)
	}
	assert.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, "S", d.entry)
}

func TestProsignEntryBackspace(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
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
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
	h.press("s")
	plays := len(h.sound.plays)

	h.press("tab")

	assert.Empty(t, d.entry, "the replay starts the answer again")
	assert.Len(t, h.sound.plays, plays+1)
	assert.Contains(t, h.view(), "type the prosign you hear")
}

func TestPauseDropsTheProsignEntry(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
	h.press("s")

	h.press("esc")
	h.press("enter")

	assert.Empty(t, d.entry)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestListenCorrectAnswer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	length := timing.Total(d.spans)
	h.now = h.now.Add(length + testLatency + 300*time.Millisecond)

	h.press(d.prompt.Word()[0].Text)

	require.NotNil(t, d.result)
	assert.True(t, d.result.Correct)
	assert.Equal(t, 300*time.Millisecond, d.result.Response)
	assert.Equal(t, phaseFeedback, d.phase)
	assert.Len(t, h.store.answers, 1)
	assert.Len(t, h.sound.plays, 1, "a correct answer replays nothing")
	assert.Contains(t, h.view(), "correct, 0.30 s")
}

func TestListenAnswerDuringPlaybackScores(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	h.now = h.now.Add(50 * time.Millisecond)

	h.press(d.prompt.Word()[0].Text)

	require.NotNil(t, d.result)
	assert.True(t, d.result.Correct)
	assert.Negative(t, d.result.Response)
	assert.Contains(t, h.view(), "before the end")
}

func TestListenIntroducesThenDrills(t *testing.T) {
	h := newHarness(t, nil)
	d := h.start(listenCharacters)
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word()[0].Text)
	assert.Len(t, h.sound.plays, 3)
	assert.Contains(t, h.view(), "New character")

	h.advance()
	assert.Equal(t, "M", current[*drillScreen](h).prompt.Word()[0].Text)

	h.advance()
	assert.Equal(t, phasePrompt, current[*drillScreen](h).phase)
	assert.Len(t, h.sound.plays, 7)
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

func TestSendIntroOutlastsItsSound(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.WPM = 4
	d := h.start(sendCharacters)
	require.Equal(t, "K", d.prompt.Word()[0].Text)
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(9*300*ms+testLatency), due, "nine dits at 4 WPM, then the output's latency")

	h = newHarness(t, nil)
	h.start(sendCharacters)
	_, due, _ = lastTick[nextMsg](h)
	assert.Equal(t, h.now.Add(2500*ms), due)
}

func TestFlashGroupsIntroduceUnseenCharacters(t *testing.T) {
	h := newHarness(t, nil)
	h.mute()

	d := h.start(flashGroups)
	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word()[0].Text)
	assert.Contains(t, h.view(), "New character")
}

func TestFlashGroupsKnowFlashCharacters(t *testing.T) {
	for name, tc := range map[string]struct {
		progress *store.Progress
		intro    bool
	}{
		"Read's answers": {seenCourses(2, readCharacters), true},
		"Flash's":        {seenCourses(2, flashCharacters), false},
	} {
		h := newHarness(t, tc.progress)
		h.mute()

		assert.Equal(t, tc.intro, h.start(flashGroups).phase == phaseIntro, name)
	}
}

func TestFlashKeepsItsOwnCourse(t *testing.T) {
	progress := seenCourses(5, readCharacters)
	h := newHarness(t, progress)
	d := h.start(flashCharacters)
	var intros string
	for d.phase == phaseIntro {
		intros += d.prompt.Word()[0].Text
		h.advance()
	}
	assert.Equal(t, "KM", intros, "Read's answers introduce nothing in Flash")
	require.Equal(t, phasePrompt, d.phase)

	h.press(d.prompt.Word()[0].Text)

	require.Contains(t, progress.Courses, flashCharacters)
	assert.Equal(t, []bool{true}, progress.Courses[flashCharacters].Standing.Recent)
	assert.Equal(t, 2, progress.Courses[flashCharacters].Standing.Level, "Flash starts at K and M")
	assert.Empty(t, progress.Courses[readCharacters].Standing.Recent, "the answer leaves Read's course alone")
}

func TestLatencyIsMeasuredForEachPrompt(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.sound.pending = 300 * time.Millisecond
	d := h.start(listenCharacters)
	ended := func() time.Time {
		_, due, ok := lastTick[endedMsg](h)
		require.True(t, ok)
		return due
	}
	assert.Equal(t, h.now.Add(300*time.Millisecond+testLatency+soundSlack), ended(),
		"a Listen prompt waits for its sound and the output latency, and at most soundSlack more")
	queries := h.output.queries

	h.output.latency = 80 * time.Millisecond
	h.typeAnswer(d.prompt.Word()[0])
	h.advance()
	assert.Equal(t, queries+1, h.output.queries)
	assert.Equal(t, h.now.Add(300*time.Millisecond+80*time.Millisecond+soundSlack), ended(),
		"the next prompt uses the latency the output reports then")

	h.output.latency = 0
	h.output.latencyErr = errors.New("pulseaudio: timeout")
	h.typeAnswer(d.prompt.Word()[0])
	h.advance()
	assert.Equal(t, h.now.Add(300*time.Millisecond+80*time.Millisecond+soundSlack), ended(),
		"a query that fails keeps the last latency")
	assert.Same(t, h.sound, h.cfg.Sound, "a query that fails leaves the sound on")
}

func TestSilentDrillsMeasureNoLatency(t *testing.T) {
	for _, course := range []drill.Course{readCharacters, flashCharacters} {
		h := newHarness(t, seen(2, course.Skill))
		d := h.start(course)
		h.typeAnswer(d.prompt.Word()[0])
		h.advance()
		assert.Zero(t, h.output.queries, course.Skill)
	}
}

func TestFlashLamp(t *testing.T) {
	h := newHarness(t, seen(2, drill.Flash))
	d := h.start(flashCharacters)

	h.send(lampMsg{d.token, true})
	assert.True(t, d.lit)
	lit := withoutColor(t, h.app.View().Content)
	assert.Contains(t, lit, strings.Repeat("█", fullPanel.lampWidth))
	assert.NotContains(t, lit, "░")
	h.send(lampMsg{d.token - 1, false})
	assert.True(t, d.lit, "stale lamp edge ignored")
	h.send(lampMsg{d.token, false})
	assert.False(t, d.lit)
	dark := withoutColor(t, h.app.View().Content)
	assert.NotEqual(t, lit, dark, "the lamps differ under NO_COLOR")
	assert.Contains(t, dark, strings.Repeat("░", fullPanel.lampWidth))
	assert.NotContains(t, dark, "█")
}

func TestFlashStaysWithinTheLimitsForFlashingLight(t *testing.T) {
	const safe = 0.25 * 341 * 256 / (1024 * 768) // the share of the screen WCAG 2.3.1 leaves free
	for _, window := range [][2]int{{fullWidth, fullHeight}, {minWidth, minHeight}} {
		d := &drillScreen{cfg: &Config{width: window[0], height: window[1]}}
		w, height := lipgloss.Size(d.size().lamp(true))
		assert.Less(t, float64(w*height)/float64(window[0]*window[1]), safe, "the lamp may flash at any speed in %v", window)
	}

	durations, err := store.DefaultSettings().SpeedFor(drill.Flash).Durations()
	require.NoError(t, err)
	for _, r := range koch.Order + koch.Prosigns {
		sym, ok := code.Character(r)
		require.True(t, ok)
		spans := timing.Timeline([]code.Word{{sym, sym}}, durations)
		for from := range spans {
			// A flash takes two changes of the light, and every span ends in one.
			changes, within := 1, time.Duration(0)
			for _, s := range spans[from:] {
				if within += s.Duration; within > time.Second {
					break
				}
				changes++
			}
			assert.LessOrEqual(t, changes/2, 3, "%s flashes more than three times in a second at the default speed", sym.Label())
		}
	}
}

func TestFlashIntroducesACharacterOnTheLamp(t *testing.T) {
	h := newHarness(t, nil)
	d := h.start(flashCharacters)
	require.Equal(t, phaseIntro, d.phase)

	assert.Len(t, lampEdges(h, 0), 2*len(d.spans)+2, "the lamp keys it twice, with a gap between, and goes dark")
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(2*(compareGap+timing.Total(d.spans))+h.cfg.Settings.Pause()), due)
	h.send(lampMsg{d.token, true})
	assert.Contains(t, h.view(), strings.Repeat("█", fullPanel.lampWidth))
	assert.Contains(t, h.view(), "▄", "its pattern stands beside the lamp")
}

func TestFlashShowsAMissAgain(t *testing.T) {
	h := newHarness(t, seen(2, drill.Flash))
	d := h.start(flashCharacters)
	before := len(h.ticks)
	h.press(h.other(d.prompt.Word()[0].Text))

	edges := lampEdges(h, before)
	require.Len(t, edges, len(d.spans)+1)
	assert.Equal(t, scheduled{h.now.Add(compareGap), lampMsg{d.token, true}}, edges[0])
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(max(wrongHold, compareGap+timing.Total(d.spans))+h.cfg.Settings.Pause()), due)
	assert.Contains(t, h.view(), "Enter next")
	h.send(lampMsg{d.token, true})
	assert.Contains(t, h.view(), strings.Repeat("█", fullPanel.lampWidth))

	n := d.prompts
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "an Enter this soon does nothing")
	h.now = h.now.Add(enterGuard)
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, n+1, d.prompts)
	assert.False(t, d.lit)
}

func TestFlashStartsEachSendingFromADarkLamp(t *testing.T) {
	h := newHarness(t, seen(2, drill.Flash))
	d := h.start(flashCharacters)
	startsDark := func(from int, what string) {
		t.Helper()
		edges := lampEdges(h, from)
		require.NotEmpty(t, edges, what)
		assert.Equal(t, scheduled{h.now.Add(compareGap), lampMsg{d.token, true}}, edges[0], what)
		assert.False(t, d.lit, what)
		assert.Contains(t, h.view(), strings.Repeat("░", fullPanel.lampWidth), what)
	}
	startsDark(0, "the first prompt")

	h.send(lampMsg{d.token, true})
	before := len(h.ticks)
	h.press("tab")
	startsDark(before, "a replay that cuts a lit lamp short")

	h.send(lampMsg{d.token, true})
	h.typeAnswer(d.prompt.Word()[0])
	before = len(h.ticks)
	h.advance()
	startsDark(before, "the prompt after a right answer")

	h.press(h.other(d.prompt.Word()[0].Text))
	h.send(lampMsg{d.token, true})
	h.now = h.now.Add(enterGuard)
	before = len(h.ticks)
	h.press("enter")
	require.Equal(t, phasePrompt, d.phase)
	startsDark(before, "the prompt after a replay cut short")
}

func TestFlashMovesOnFromARightAnswer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Flash))
	d := h.start(flashCharacters)
	before := len(h.ticks)
	h.typeAnswer(d.prompt.Word()[0])

	assert.Empty(t, lampEdges(h, before))
	assert.NotContains(t, h.view(), "Enter next")
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due)
}

func TestFlashProsigns(t *testing.T) {
	h := newHarness(t, prosigns(drill.Flash, 11))
	h.start(flashProsigns)
	d := h.promptFor(string(code.SOS))
	h.typeText("SO")
	assert.Contains(t, h.view(), "SO", "the letters show under the lamp")
	h.typeText("S")
	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.result.Correct)
	assert.Contains(t, h.view(), "distress call")

	h.nextItem()
	d = h.promptFor(string(code.SOS))
	before, plays := len(h.ticks), len(h.sound.plays)
	h.typeText("AR")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "you typed AR")
	assert.Len(t, lampEdges(h, before), len(d.spans)+1, "the lamp shows it again")
	_, due, _ := lastTick[nextMsg](h)
	assert.False(t, due.After(h.now), "the meaning stays up until Enter")
	assert.Len(t, h.sound.plays, plays)
	assert.Len(t, panelBox(t, h.view()), panelHeight)
}

func TestFlashGroupsReplay(t *testing.T) {
	h := newHarness(t, seenCourses(4, flashCharacters, flashGroups))
	h.mute()
	d := h.start(flashGroups)
	h.typeText("KM")
	h.ended()
	h.send(lampMsg{d.token, true})
	require.True(t, d.played)
	require.True(t, d.lit)
	before := len(h.ticks)
	token := d.token

	h.press("tab")

	assert.Equal(t, phasePrompt, d.phase)
	assert.False(t, d.lit, "the lamp starts the group dark")
	assert.Equal(t, []rune("KM"), d.typed, "the typed characters stay")
	spans := timing.Timeline([]code.Word{d.prompt.Word()}, d.durations)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "the lamp keys the group again")
	h.send(lampMsg{token, true})
	assert.False(t, d.lit, "an edge of the first flash is stale")
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "the group has flashed through once")
}

func TestFeedbackHolds(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	d := h.start(readCharacters)
	h.typeAnswer(d.prompt.Word()[0])
	_, due, ok := lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(h.cfg.Settings.Pause()), due, "a right Read answer holds for the pause")

	h.advance()
	h.press(h.other(d.prompt.Word()[0].Text))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(1500*time.Millisecond), due, "a wrong one holds for the correction")

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	h.keyStraight(d.prompt.Word()[0].Pattern)
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(time.Second), due, "a right Send answer holds to show its timing")

	h.advance()
	h.ticks = nil
	h.sound.pending = 300 * time.Millisecond
	h.keyStraight(wrongPattern(d.prompt.Word()[0].Pattern))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(300*time.Millisecond+testLatency+h.cfg.Settings.Pause()+soundSlack), due,
		"a wrong Send answer waits for the code to play again, and no longer than soundSlack past its end")

	h = newHarness(t, seen(2, drill.Send))
	d = h.start(sendCharacters)
	h.mute()
	h.keyStraight(wrongPattern(d.prompt.Word()[0].Pattern))
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(1500*time.Millisecond), due, "without sound a wrong Send answer holds for the correction")

	h = newHarness(t, seen(2, drill.Listen))
	d = h.start(listenCharacters)
	h.ticks = nil
	h.typeAnswer(d.prompt.Word()[0])
	_, due, ok = lastTick[nextMsg](h)
	require.True(t, ok)
	assert.Equal(t, h.now.Add(testLatency+h.cfg.Settings.Pause()+soundSlack), due,
		"a right Listen answer waits for the character to finish playing, and no longer than soundSlack past its end")
}

func TestSendCharactersMoveOnWithoutEnter(t *testing.T) {
	h := newHarness(t, seen(2, drill.Send))
	d := h.start(sendCharacters)
	h.keyStraight(d.prompt.Word()[0].Pattern)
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

func TestProsignFeedbackWaitsForEnter(t *testing.T) {
	for _, c := range []drill.Course{listenProsigns, sendProsigns} {
		h := newHarness(t, prosigns(c.Skill, 2))
		d := h.start(c)
		key := c.Skill
		require.Equal(t, phasePrompt, d.phase, key)
		h.ticks = nil

		if key == drill.Send {
			h.keyStraight(d.prompt.Word()[0].Pattern)
		} else {
			h.typeAnswer(d.prompt.Word()[0])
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

func TestWrongProsignWaitsForEnter(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	h.start(listenProsigns)
	d := h.promptFor(ar)
	h.ticks = nil

	h.press("x")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.result.Correct)
	_, _, scheduled := lastTick[nextMsg](h)
	assert.False(t, scheduled, "the meaning stays up after a miss too")
	assert.True(t, d.waitsForEnter())
}

func TestEqualsIsBT(t *testing.T) {
	h := newHarness(t, progressOver(listenCharacters, "K=", '='))
	d := h.start(listenCharacters)
	require.Equal(t, phaseIntro, d.phase)
	view := h.view()
	assert.Contains(t, view, "New character")
	assert.Contains(t, view, "=  BT, new section")
	h.advance()

	d = h.promptFor("=")
	h.press("=")

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "=  BT, new section")
	assert.True(t, d.waitsForEnter())
}

func TestEqualsWaitsInEverySkill(t *testing.T) {
	for _, c := range []drill.Course{readCharacters, flashCharacters, sendCharacters} {
		h := newHarness(t, progressOver(c, "K="))
		h.start(c)
		d := h.promptFor("=")
		key := c.Skill

		if key == drill.Send {
			h.keyStraight("-...-")
		} else {
			h.press("=")
		}

		require.Equal(t, phaseFeedback, d.phase, key)
		assert.True(t, d.result.Correct, key)
		assert.True(t, d.waitsForEnter(), key)
		assert.Contains(t, h.view(), "=  BT, new section", key)
	}
}

func TestLetterFeedbackMovesOn(t *testing.T) {
	h := newHarness(t, progressOver(listenCharacters, "KM"))
	h.start(listenCharacters)
	d := h.promptFor("K")

	h.press("K")

	require.Equal(t, phaseFeedback, d.phase)
	assert.False(t, d.waitsForEnter())
}

func TestSendWordsEnterEndsTheReplay(t *testing.T) {
	h, d := startSendWords(t)
	h.keyItem("EEEE", 60*ms)
	h.press("enter")
	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, h.sound.plays, 1)
	stops := h.sound.stops

	h.nextItem()

	require.Equal(t, phasePrompt, d.phase)
	assert.Equal(t, stops+1, h.sound.stops, "Enter stops the word playing")
}

func TestListenWrongAnswerReplaysBoth(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	wrong := h.other(d.prompt.Word()[0].Text)

	h.press(wrong)

	require.NotNil(t, d.result)
	assert.False(t, d.result.Correct)
	require.Len(t, h.sound.plays, 3)
	assert.Equal(t, play{d.spans, compareGap}, h.sound.plays[1])
	sym, _ := code.Character([]rune(wrong)[0])
	assert.Equal(t, play{timing.Timeline([]code.Word{{sym}}, d.durations), compareGap}, h.sound.plays[2])
	assert.Contains(t, h.view(), "you pressed "+wrong)
}

func TestPauseResumeAndEnd(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)

	h.press("esc")
	d := current[*drillScreen](h)
	assert.Equal(t, phasePaused, d.phase)
	assert.Contains(t, h.view(), "Paused")
	h.press("k")
	assert.Nil(t, d.result, "paused drills take no answers")

	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
	assert.Len(t, h.sound.plays, 2, "resuming replays the prompt")

	h.press("esc")
	h.press("esc")
	current[*results](h)
	assert.Contains(t, h.view(), "Listen session")

	h.press("enter")
	current[*menu](h)
}

func TestListenPlaysNoiseThroughTheSession(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Settings.Noise = 0.5
	h.press(rowKey(t, drill.Listen))
	d := current[*drillScreen](h)
	assert.Equal(t, phaseReady, d.phase)
	assert.Equal(t, []float64{0.5}, h.sound.noises, "the hiss starts before the first prompt")

	h.advance()
	h.press("tab")
	h.typeAnswer(d.prompt.Word()[0])
	assert.Equal(t, phaseFeedback, d.phase)
	h.advance()
	h.press(h.other(d.prompt.Word().Text()))
	assert.Equal(t, phaseFeedback, d.phase)
	h.advance()
	assert.Equal(t, []float64{0.5}, h.sound.noises, "prompts, replays, gaps and feedback leave it alone")

	h.press("esc")
	assert.Zero(t, h.sound.noise(), "a pause is quiet")
	h.press("enter")
	assert.InDelta(t, 0.5, h.sound.noise(), 0)

	h.press("esc")
	h.press("esc")
	current[*results](h)
	assert.Zero(t, h.sound.noise())
}

func TestListenNoiseEndsWithTheLastAnswer(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.cfg.Settings.Noise, h.cfg.Settings.Session = 0.5, 1
	d := h.start(listenCharacters)
	h.typeAnswer(d.prompt.Word()[0])
	assert.InDelta(t, 0.5, h.sound.noise(), 0)

	h.advance()

	current[*results](h)
	assert.Zero(t, h.sound.noise())
}

func TestListenPlaysNoNoiseByDefault(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.start(listenCharacters)
	assert.Zero(t, h.sound.noise())
}

func TestOnlyListenPlaysNoise(t *testing.T) {
	for _, c := range []drill.Course{readCharacters, flashCharacters, sendCharacters} {
		h := newHarness(t, seen(2, c.Skill))
		h.cfg.Settings.Noise = 0.5
		h.start(c)
		h.press("esc")
		h.press("enter")
		h.press("esc")
		h.press("esc")
		current[*results](h)
		assert.Empty(t, h.sound.noises, c.Name())
	}
}

func TestPausedIntroPlaysAgain(t *testing.T) {
	h := newHarness(t, nil)
	d := h.start(listenCharacters)
	require.Equal(t, phaseIntro, d.phase)
	h.press("esc")
	require.Equal(t, phasePaused, d.phase)

	h.press("enter")

	assert.Equal(t, phaseIntro, d.phase)
	assert.Equal(t, "K", d.prompt.Word()[0].Text, "the paused character comes in again")
	assert.Len(t, h.sound.plays, 6)
	h.advance()
	assert.Equal(t, "M", d.prompt.Word()[0].Text)
}

func TestFlashGroupsPauseClearsTheAnswerAndResumeFlashes(t *testing.T) {
	h := newHarness(t, seenCourses(4, flashCharacters, flashGroups))
	h.mute()
	d := h.start(flashGroups)
	h.typeText("KM")
	h.send(lampMsg{d.token, true})

	h.press("esc")
	assert.Equal(t, phasePaused, d.phase)
	assert.Empty(t, d.typed)
	assert.False(t, d.lit)
	before := len(h.ticks)
	h.press("enter")

	assert.Equal(t, phasePrompt, d.phase)
	spans := timing.Timeline([]code.Word{d.prompt.Word()}, d.durations)
	assert.Len(t, lampEdges(h, before), len(spans)+1, "resuming flashes the group again")
}

func TestStoppedOutputEndsWhatNeedsSound(t *testing.T) {
	for name, tc := range map[string]struct {
		course drill.Course
		keyer  keyer.Kind
		// before readies the drill, and then, with the output stopped,
		// after sends the message that finds the output stopped.
		before, after func(h *harness)
	}{
		"listen, when its prompt's sound runs out": {listenCharacters, keyer.Straight, nil, func(h *harness) {
			m, _, ok := lastTick[endedMsg](h)
			require.True(h.t, ok)
			h.send(m)
		}},
		"listen, on a key": {listenCharacters, keyer.Straight, nil, func(h *harness) {
			h.typeAnswer(current[*drillScreen](h).prompt.Word()[0])
		}},
		"listen, on resuming": {listenCharacters, keyer.Straight, func(h *harness) {
			h.press("esc")
		}, func(h *harness) {
			h.press("enter")
		}},
		"send on a paddle, on a paddle press": {sendCharacters, keyer.IambicB, nil, func(h *harness) {
			h.press("[")
		}},
		"send on the tap paddle, on a press": {sendCharacters, keyer.Tap, nil, func(h *harness) {
			h.press("[")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, seen(2, tc.course.Skill))
			h.useKeyer(tc.keyer)
			d := h.start(tc.course)
			if tc.before != nil {
				tc.before(h)
			}
			stops := h.sound.stops
			h.output.err = errStreamClosed

			tc.after(h)

			current[*results](h)
			assert.Contains(t, h.view(), "Audio stopped: output: stream closed")
			_, answered := d.session.Score()
			assert.Zero(t, answered, "the message that found the output stopped answers nothing")
			assert.Nil(t, h.cfg.Sound)
			require.ErrorIs(t, h.cfg.SoundError, errStreamClosed)
			assert.Nil(t, h.sound.keyer, "the synthesizer lets go of the paddle")
			assert.Equal(t, stops+1, h.sound.stops, "stopping the synthesizer frees every wait on it")

			h.press("enter")
			current[*menu](h)
			assert.Contains(t, h.view(), "No audio: output: stream closed")
		})
	}
}

func TestStoppedOutputKeepsASaveFailure(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	d := h.start(listenCharacters)
	h.store.err = errors.New("disk full")
	h.press(d.prompt.Word()[0].Text)
	h.output.err = errStreamClosed

	h.press("esc")

	current[*results](h)
	view := h.view()
	stopped, failed := strings.Index(view, "Audio stopped: output: stream closed"), strings.Index(view, "disk full")
	require.NotEqual(t, -1, stopped)
	require.NotEqual(t, -1, failed)
	assert.Less(t, stopped, failed, "the notice shows above the save failure")
}

func TestStoppedOutputLeavesSilentDrillsRunning(t *testing.T) {
	for name, tc := range map[string]struct {
		course drill.Course
		answer func(h *harness, d *drillScreen)
	}{
		"read": {readCharacters, func(h *harness, d *drillScreen) {
			h.typeAnswer(d.prompt.Word()[0])
		}},
		"flash": {flashCharacters, func(h *harness, d *drillScreen) {
			h.typeAnswer(d.prompt.Word()[0])
		}},
		"send, straight key": {sendCharacters, func(h *harness, d *drillScreen) {
			h.keyStraight(d.prompt.Word()[0].Pattern)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, seen(2, tc.course.Skill))
			d := h.start(tc.course)
			h.output.err = errStreamClosed

			h.press("esc")
			h.press("enter")
			require.Equal(t, phasePrompt, d.phase)
			tc.answer(h, d)
			h.advance()

			assert.Same(t, d, current[*drillScreen](h))
			assert.Equal(t, phasePrompt, d.phase, "the next prompt comes without sound")
			_, answered := d.session.Score()
			assert.Equal(t, 1, answered)
			assert.Nil(t, h.cfg.Sound)
			assert.Empty(t, d.status)
		})
	}
}

func TestDrillSavesEachAnswerUnderOneSitting(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen, drill.Send))
	started := h.now
	d := h.start(listenCharacters)
	h.press(d.prompt.Word()[0].Text)
	first := h.store.sitting
	h.advance()
	h.press(d.prompt.Word()[0].Text)

	assert.Len(t, h.store.answers, 2)
	assert.Equal(t, d.session.Answered(), h.store.answers[1])
	assert.Equal(t, h.now, h.store.at)
	assert.Same(t, first, h.store.sitting)
	assert.Equal(t, &store.Sitting{Course: listenCharacters, Started: started, Speed: h.cfg.Settings.Speed()}, first)
	h.press("esc")
	h.press("esc")
	assert.Len(t, h.store.answers, 2, "a session that ends saves nothing more")
}

func TestDrillReportsAFailedProgressSave(t *testing.T) {
	h := newHarness(t, seen(2, drill.Listen))
	h.store.err = errors.New("disk full")
	d := h.start(listenCharacters)

	h.press(d.prompt.Word()[0].Text)

	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "progress not saved: disk full")
}

func TestDrillHeaderPadsAShortName(t *testing.T) {
	h := newHarness(t, seen(2, drill.Read))
	h.press("r")
	h.advance()

	assert.Equal(t, "Read     level  2 of 41   answers   0/50   correct    -", strings.Split(h.view(), "\n")[0])
}

func TestProsignIntroShowsTheMeaning(t *testing.T) {
	for _, c := range []drill.Course{listenProsigns, sendProsigns} {
		h := newHarness(t, prosigns(c.Skill, 2, code.AR))
		d := h.start(c)

		require.Equal(t, phaseIntro, d.phase, c.Skill)
		view := h.view()
		assert.Contains(t, view, "New prosign", c.Skill)
		assert.Contains(t, view, "AR  end of message", c.Skill)
		assert.Equal(t, c.Skill == drill.Send, strings.Contains(view, "▄"), "Send shows the pattern: %s", c.Skill)
	}
}

func TestUnlockShowsAndIntroduces(t *testing.T) {
	progress := seen(2, drill.Listen)
	storetest.Learn(progress.Courses[listenCharacters], koch.Window-1)
	h := newHarness(t, progress)
	h.start(listenCharacters)

	h.press(current[*drillScreen](h).prompt.Word()[0].Text)

	assert.Equal(t, 'U', current[*drillScreen](h).result.Unlocked)
	assert.Contains(t, h.view(), "Unlocked U")
	h.advance()
	assert.Equal(t, phaseIntro, current[*drillScreen](h).phase)
	assert.Equal(t, "U", current[*drillScreen](h).prompt.Word()[0].Text)
}

func TestFeedbackNamesAnUnlockedProsign(t *testing.T) {
	progress := prosigns(drill.Listen, 2)
	storetest.Learn(progress.Courses[listenProsigns], koch.Window-1)
	h := newHarness(t, progress)
	d := h.start(listenProsigns)

	h.typeAnswer(d.prompt.Word()[0])

	require.Equal(t, code.KN, d.result.Unlocked)
	assert.Contains(t, h.view(), "Unlocked KN")
}

func TestWrongProsignShowsItsName(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	h.start(listenProsigns)
	d := h.promptFor(ar)
	h.typeAnswer(code.Symbol{Text: sk, Pattern: "...-.-"})
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "you typed SK")

	h = newHarness(t, prosigns(drill.Send, 2))
	d = h.start(sendProsigns)
	wrong, name := ".-.-.", "AR"
	if d.prompt.Word()[0].Text == ar {
		wrong, name = "...-.-", "SK"
	}
	h.keyStraight(wrong)
	require.Equal(t, phaseFeedback, d.phase)
	assert.Contains(t, h.view(), "you sent "+name)
}

func TestCorrectFeedbackDrawsThePatternOutsideListen(t *testing.T) {
	for k, bars := range map[drill.Skill]bool{drill.Listen: false, drill.Read: true, drill.Flash: true} {
		h := newHarness(t, seen(2, k))
		h.press(string(k[:1]))
		h.advance()
		d := current[*drillScreen](h)
		d.phase, d.result = phaseFeedback, &drill.Result{Prompt: d.prompt.Word()[0], Answer: d.prompt.Word()[0], Correct: true}

		assert.Equal(t, bars, strings.Contains(d.feedbackPanel(), "▄"), k)
	}
}

func TestReadWrongAnswerDrawsOneScale(t *testing.T) {
	h := newHarness(t, seen(41, drill.Read))
	d := h.start(readCharacters)
	zero, _ := code.Character('0')
	e, _ := code.Character('E')
	d.spans = timing.Timeline([]code.Word{{zero}}, d.durations)
	d.phase, d.result = phaseFeedback, &drill.Result{Prompt: zero, Answer: e}

	var drawn []string
	for line := range strings.SplitSeq(ansi.Strip(d.feedbackPanel()), "\n") {
		if strings.Contains(line, "▄") {
			drawn = append(drawn, line)
		}
	}
	require.Len(t, drawn, 2)
	assert.Equal(t, 38, utf8.RuneCountInString(drawn[0]), "0 takes 19 dits at two cells a dit")
	assert.Equal(t, 38, utf8.RuneCountInString(drawn[1]), "the answer pads to the prompt's width")
	assert.Equal(t, "▄▄", strings.TrimSpace(drawn[1]), "E draws on the same scale")
}

func TestDrillGridWraps(t *testing.T) {
	h := newHarness(t, seen(41, drill.Listen))
	h.start(listenCharacters)

	lines := strings.Split(h.view(), "\n")
	assert.LessOrEqual(t, len(lines), 24)
	var rows []string
	for _, line := range lines {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
		rows = append(rows, strings.TrimSpace(line))
	}

	assert.Contains(t, rows, "K  M  U  R  E  S  N  A  P  T  L  W  I  .  J  Z  =  F  O  Y  ,  V  G  5  /  Q")
	assert.Contains(t, rows, "9  2  H  3  8  B  ?  4  7  C  1  D  6  0  X")
}

func TestGridLightsTheAnswerByPattern(t *testing.T) {
	h := newHarness(t, prosigns(drill.Listen, 2))
	d := h.start(listenProsigns)
	plus, _ := code.Character('+')
	d.phase, d.result = phaseFeedback, &drill.Result{Answer: plus}

	assert.Contains(t, d.grid(d.session.Standing()), litCellStyle.Render("AR"), "+ sends AR's pattern")
}

func TestDrillHelpLines(t *testing.T) {
	listen := seen(2, drill.Listen)
	for name, tc := range map[string]struct {
		progress *store.Progress
		reach    func(h *harness)
		phase    phase
		want     string
	}{
		"ready":  {listen, func(h *harness) { h.press("l") }, phaseReady, "Esc pause"},
		"intro":  {nil, func(h *harness) { h.press("l"); h.advance() }, phaseIntro, "Esc pause"},
		"paused": {listen, func(h *harness) { h.start(listenCharacters); h.press("esc") }, phasePaused, "Enter resume   Esc end session"},
		"listen": {listen, func(h *harness) { h.start(listenCharacters) }, phasePrompt, "Tab replay   Esc pause"},
		"listen in time": {listen, func(h *harness) {
			h.cfg.Settings.AnswerMS = 3000
			h.start(listenCharacters)
		}, phasePrompt, "Tab give up   Esc pause"},
		"read":  {seen(2, drill.Read), func(h *harness) { h.start(readCharacters) }, phasePrompt, "Esc pause"},
		"flash": {seen(2, drill.Flash), func(h *harness) { h.start(flashCharacters) }, phasePrompt, "Tab replay   Esc pause"},
		"prosign typed": {prosigns(drill.Listen, 2), func(h *harness) {
			h.start(listenProsigns)
			d := h.promptFor(ar)
			h.send(endedMsg{d.token})
			h.press("a")
		}, phasePrompt, "Backspace delete   Tab replay   Esc pause"},
		"listen groups": {seenCourses(2, listenCharacters, listenGroups), func(h *harness) { h.start(listenGroups) },
			phasePrompt, "Enter submit   Backspace delete   Tab replay   Esc pause"},
		"flash groups": {seenCourses(2, flashCharacters, flashGroups), func(h *harness) { h.start(flashGroups) },
			phasePrompt, "Enter submit   Backspace delete   Tab replay   Esc pause"},
		"send straight": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.Straight)
			h.start(sendCharacters)
		}, phasePrompt, "Space key   Esc pause"},
		"send iambic": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.IambicB)
			h.start(sendCharacters)
		}, phasePrompt, "[ dit   ] dah   Esc pause"},
		"send paused": {seen(2, drill.Send), func(h *harness) {
			h.useKeyer(keyer.Straight)
			h.start(sendCharacters)
			h.press("esc")
		}, phasePaused, "Enter resume   Esc end session"},
		"send words straight": {seenCourses(8, sendCharacters, sendWords), func(h *harness) { h.start(sendWords) },
			phasePrompt, "Space key   Enter done   Esc pause"},
		"send words iambic": {seenCourses(8, sendCharacters, sendWords), func(h *harness) {
			h.useKeyer(keyer.IambicA)
			h.start(sendWords)
		}, phasePrompt, "[ dit   ] dah   Enter done   Esc pause"},
		"feedback": {listen, func(h *harness) {
			d := h.start(listenCharacters)
			h.press(d.prompt.Word()[0].Text)
		}, phaseFeedback, "Esc pause"},
		"feedback that waits": {seenCourses(24, listenCharacters, listenCallsigns), func(h *harness) {
			d := h.start(listenCallsigns)
			h.typeText(d.prompt.Word().Text())
			h.ended()
			h.press("enter")
		}, phaseFeedback, "Enter next   Esc pause"},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, tc.progress)
			tc.reach(h)
			assert.Equal(t, tc.phase, current[*drillScreen](h).phase)
			assert.Equal(t, tc.want, h.lastLine())
		})
	}
}

func TestSendGroupsEnterLeavesTheIntroAlone(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Settings.Materials.Send = drill.Groups
	h.press("s")
	h.now = h.now.Add(enterGuard)
	h.press("enter")
	assert.Equal(t, phaseReady, current[*drillScreen](h).phase, "Enter leaves Get ready alone")

	h.advance()
	d := current[*drillScreen](h)
	require.Equal(t, phaseIntro, d.phase)
	h.press("enter")
	assert.Equal(t, phaseIntro, d.phase, "Enter leaves the introduction alone")
}

func TestAfterDeliversItsMessageOnce(t *testing.T) {
	h := newHarness(t, nil)
	var waits []time.Duration
	testutil.Swap(t, &tick, func(after time.Duration, msg tea.Msg) tea.Cmd {
		waits = append(waits, after)
		return func() tea.Msg { return msg }
	})
	d := &drillScreen{cfg: h.cfg}
	h.sound.pending = 400 * time.Millisecond
	const extra = 5 * time.Millisecond
	msg := nextMsg{7}

	for name, soundEnds := range map[string]bool{"the sound ends": true, "the output stops": false} {
		t.Run(name, func(t *testing.T) {
			waits = nil
			done := make(chan struct{})
			batch, ok := d.after(done, extra, msg)().(tea.BatchMsg)
			require.True(t, ok)
			require.Len(t, batch, 2)
			assert.Equal(t, []time.Duration{400*time.Millisecond + extra + soundSlack}, waits)

			// Bubble Tea runs both commands at once.
			ended, timeout := batch[0], batch[1]
			got := make(chan tea.Msg, 1)
			go func() { got <- ended() }()
			if soundEnds {
				close(done)
				assert.Equal(t, msg, receive(t, got))
				assert.Nil(t, timeout())
				return
			}
			time.Sleep(10 * time.Millisecond)
			assert.Equal(t, msg, timeout(), "the timeout delivers while the wait on done still blocks")
			close(done)
			assert.Nil(t, receive(t, got))
		})
	}

	waits = nil
	assert.Equal(t, msg, d.after(nil, extra, msg)())
	assert.Equal(t, []time.Duration{extra}, waits, "with no sound, after waits for extra alone")
}

// panelFits checks that the drill fits its window with its whole panel and its
// key help in view.
func panelFits(h *harness, what string) {
	h.t.Helper()
	d := current[*drillScreen](h)
	h.fits(what)
	view := h.view()
	for line := range strings.SplitSeq(ansi.Strip(lipgloss.Wrap(d.panel(), d.size().inner, "")), "\n") {
		assert.Contains(h.t, view, strings.TrimSpace(line), what)
	}
	assert.Regexp(h.t, "Esc (pause|end session)", view, what)
}

func TestDrillsFitASmallWindow(t *testing.T) {
	for _, item := range menuItems {
		for _, m := range item.materials {
			course := drill.Course{Skill: item.skill, Material: m.material}
			t.Run(course.Name(), func(t *testing.T) {
				for i, size := range smallWindows {
					h := newHarness(t, seenCourses(42, drill.Course{Skill: item.skill, Material: drill.Characters}, course))
					h.cfg.Rand = testutil.Rand(uint64(i), 2)
					h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "VE3/N3DEF/P", []string{"K2ABC"}
					h.cfg.Settings.Session = store.MaxSession
					h.resize(size[0], size[1])
					*h.cfg.Settings.Materials.For(course.Skill) = course.Material
					h.press(item.key)
					panelFits(h, "ready")
					h.advance()
					for range 2 {
						for _, wrong := range []bool{true, false} {
							panelFits(h, "prompt")
							answerPrompt(h, wrong)
							require.Equal(t, phaseFeedback, current[*drillScreen](h).phase)
							panelFits(h, fmt.Sprintf("feedback, wrong %t", wrong))
							h.press("esc")
							panelFits(h, "paused")
							h.press("enter")
							h.advance()
						}
					}
				}
			})
		}
	}
}

// answerPrompt answers the drill's prompt, with a mistake when wrong.
func answerPrompt(h *harness, wrong bool) {
	h.t.Helper()
	d := current[*drillScreen](h)
	text := phraseRunes(d.prompt.Words)
	if wrong {
		runes := []rune(text)
		for i := 0; i < len(runes); i += 3 {
			runes[i] = '0'
		}
		text = string(runes)
	}
	switch {
	case d.keyingItem():
		h.keyItem(text, 60*ms)
		panelFits(h, "keying")
		h.press("enter")
	case d.keys != nil:
		sym, ok := code.Character([]rune(text)[0])
		require.True(h.t, ok)
		h.keyStraight(sym.Pattern)
	case d.course.Material.Sequence():
		h.ended()
		h.typeText(text)
		panelFits(h, "typing")
		h.press("enter")
	case d.course.Material == drill.Prosigns && !wrong:
		h.typeText(strings.Trim(d.prompt.Word()[0].Text, "<>"))
	default:
		h.press("0")
	}
	if d.phase == phasePrompt {
		h.press("k")
	}
}

func TestTheFullestPanelsFitTheSmallestWindow(t *testing.T) {
	for _, course := range []drill.Course{sendPhrases, sendQCodes, flashWords, flashGroups} {
		h := newHarness(t, seenCourses(42, drill.Course{Skill: course.Skill, Material: drill.Characters}, course))
		h.resize(minWidth, minHeight)
		d := h.start(course)
		if course.Skill == drill.Send {
			h.keyItem("OOOO", 60*ms)
			h.press("enter")
		} else {
			h.ended()
			h.typeText("OOOO")
			h.press("enter")
		}
		require.Equal(t, phaseFeedback, d.phase)
		d.item.Unlocked = 'Q'
		if course == sendPhrases {
			d.prompt.Meaning = "good morning, old man, thanks for the call"
		}
		panelFits(h, course.Name())

		d.status = "progress not saved: " + strings.Repeat("disk full ", 20)
		panelFits(h, course.Name()+" with an error")
	}
}

func TestLongKeyNamesLeaveTheDrillItsHelp(t *testing.T) {
	for _, course := range []drill.Course{sendWords, sendPhrases} {
		h := newHarness(t, seenCourses(42, sendCharacters, course))
		h.useKeyer(keyer.IambicB)
		h.cfg.Settings.DitKey, h.cfg.Settings.DahKey = "ctrl+shift+left", "ctrl+shift+right"
		h.resize(minWidth, minHeight)
		h.start(course)
		h.fits(course.Name())
		assert.Contains(t, h.view(), "Esc pause")
	}
}

func TestALongErrorFitsTheFullWindow(t *testing.T) {
	h := newHarness(t, seen(41, drill.Listen))
	h.resize(fullWidth, fullHeight)
	d := h.start(listenCharacters)
	h.store.err = errors.New(strings.Repeat("disk full ", 40))
	h.press(h.other(d.prompt.Word()[0].Text))
	h.fits("the drill")
	assert.Contains(t, h.view(), "Esc pause")
	h.press("esc")
	h.press("esc")
	current[*results](h)
	h.fits("the results")
	assert.Contains(t, h.view(), "Enter menu")
}

func TestAnIntroductionFitsASmallWindow(t *testing.T) {
	for _, course := range []drill.Course{listenCharacters, readCharacters, flashCharacters, sendCharacters} {
		h := newHarness(t, nil)
		h.resize(minWidth, minHeight)
		require.Equal(t, phaseIntro, h.start(course).phase)
		panelFits(h, course.Name())
	}
}

func TestAResizeKeepsThePrompt(t *testing.T) {
	h := newHarness(t, seen(5, drill.Read))
	d := h.start(readCharacters)
	prompt, token := d.prompt, d.token
	assert.Contains(t, h.view(), "╭")

	h.resize(minWidth, minHeight)

	assert.NotContains(t, h.view(), "╭", "the compact panel has no border")
	assert.Contains(t, h.view(), "Read 5/41   0/50     -")
	assert.Equal(t, prompt, d.prompt)
	assert.Equal(t, token, d.token)
	assert.Equal(t, phasePrompt, d.phase)
}

func TestATooSmallWindowPausesTheDrill(t *testing.T) {
	h := newHarness(t, seen(5, drill.Read))
	d := h.start(readCharacters)

	h.resize(minWidth, minHeight-1)
	assert.Equal(t, phasePaused, d.phase)
	h.press("enter")
	assert.Equal(t, phasePaused, d.phase, "it stays paused while the prompt cannot show")

	h.resize(minWidth, minHeight)
	h.press("enter")
	assert.Equal(t, phasePrompt, d.phase)
}
