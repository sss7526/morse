package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
)

var errStreamClosed = errors.New("output: stream closed")

func pause(h *harness)  { h.press("esc") }
func resume(h *harness) { h.press("enter") }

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
			h.typeAnswer(current[*drillScreen](h).prompt.Word[0])
		}},
		"listen, on resuming": {listenCharacters, keyer.Straight, pause, resume},
		"send on a paddle, on a paddle press": {sendCharacters, keyer.IambicB, nil, func(h *harness) {
			h.press("[")
		}},
		"send on the tap paddle, on a press": {sendCharacters, keyer.Tap, nil, func(h *harness) {
			h.press("[")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, seen(2, tc.course.Kind))
			h.useKeyer(tc.keyer)
			d := h.start(tc.course)
			if tc.before != nil {
				tc.before(h)
			}
			saves, stops := h.saves, h.sound.stops
			h.output.err = errStreamClosed

			tc.after(h)

			current[*results](h)
			assert.Contains(t, h.view(), "Audio stopped: output: stream closed")
			_, answered := d.session.Score()
			assert.Zero(t, answered, "the message that found the output stopped answers nothing")
			assert.Greater(t, h.saves, saves, "the session saves before it ends")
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
	h.start(listenCharacters)
	h.cfg.Save = func(*store.File) error { return errors.New("disk full") }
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
			h.typeAnswer(d.prompt.Word[0])
		}},
		"flash": {flashCharacters, func(h *harness, d *drillScreen) {
			h.typeAnswer(d.prompt.Word[0])
		}},
		"send, straight key": {sendCharacters, func(h *harness, d *drillScreen) {
			h.keyStraight(d.prompt.Word[0].Pattern)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, seen(2, tc.course.Kind))
			d := h.start(tc.course)
			h.output.err = errStreamClosed

			pause(h)
			resume(h)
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
	h.typeAnswer(d.prompt.Word[0])
	h.advance()
	assert.Equal(t, queries+1, h.output.queries)
	assert.Equal(t, h.now.Add(300*time.Millisecond+80*time.Millisecond+soundSlack), ended(),
		"the next prompt uses the latency the output reports then")

	h.output.latency = 0
	h.output.latencyErr = errors.New("pulseaudio: timeout")
	h.typeAnswer(d.prompt.Word[0])
	h.advance()
	assert.Equal(t, h.now.Add(300*time.Millisecond+80*time.Millisecond+soundSlack), ended(),
		"a query that fails keeps the last latency")
	assert.Same(t, h.sound, h.cfg.Sound, "a query that fails leaves the sound on")
}

func TestSilentDrillsMeasureNoLatency(t *testing.T) {
	for _, course := range []drill.Course{readCharacters, flashCharacters} {
		h := newHarness(t, seen(2, course.Kind))
		d := h.start(course)
		h.typeAnswer(d.prompt.Word[0])
		h.advance()
		assert.Zero(t, h.output.queries, course.Kind)
	}
}

func TestSoundWithNoOutputKeepsPlaying(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.Output = nil
	h.cfg.checkSound()
	h.cfg.measureLatency()
	assert.Same(t, h.sound, h.cfg.Sound)
	assert.Zero(t, h.cfg.delay)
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
