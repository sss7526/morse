package keyer

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/timing/timingtest"
)

func pattern(marks []sentMark) string {
	var b strings.Builder
	for _, m := range marks {
		b.WriteByte(byte(m.e))
	}
	return b.String()
}

func TestNewPaddleRejectsStraightKey(t *testing.T) {
	_, err := newPaddle(Straight, timingtest.Durations(t, speed20))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "straight key is not a paddle keyer")
}

func TestIambicSqueezeReleasedDuringElement(t *testing.T) {
	// Dah first, dit 10 ms later, both released during the second dah.
	events := []paddleEvent{press(0, Dah), press(10*ms, Dit), release(400*ms, Dah), release(400*ms, Dit)}
	d := timingtest.Durations(t, speed20)

	a := run(paddleOf(t, IambicA), d, events, 2*time.Second)
	assert.Equal(t, "-.-", pattern(a), "mode A stops after the element in progress")
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dit}, {360 * ms, Dah}}, a)

	b := run(paddleOf(t, IambicB), d, events, 2*time.Second)
	assert.Equal(t, "-.-.", pattern(b), "mode B adds one element of the other kind")
	assert.Equal(t, 600*ms, b[3].at)
}

func TestIambicSqueezeStartedDuringAnElement(t *testing.T) {
	// The dah is held. A dit tap sends the dit at 240 ms, and a second dit
	// press squeezes both paddles for 30 ms of it.
	events := []paddleEvent{
		press(0, Dah), press(50*ms, Dit), release(60*ms, Dit),
		press(250*ms, Dit), release(280*ms, Dah), release(280*ms, Dit),
	}
	d := timingtest.Durations(t, speed20)

	assert.Equal(t, "-..", pattern(run(paddleOf(t, IambicA), d, events, 2*time.Second)), "mode A sends the second dit")
	assert.Equal(t, "-.-.", pattern(run(paddleOf(t, IambicB), d, events, 2*time.Second)), "mode B sends a dah before it")
}

func TestIambicHoldRepeats(t *testing.T) {
	d := timingtest.Durations(t, speed20)
	dits := run(paddleOf(t, IambicA), d, []paddleEvent{press(0, Dit), release(250*ms, Dit)}, time.Second)
	assert.Equal(t, []sentMark{{0, Dit}, {120 * ms, Dit}, {240 * ms, Dit}}, dits)

	dahs := run(paddleOf(t, IambicB), d, []paddleEvent{press(0, Dah), release(500*ms, Dah)}, time.Second)
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dah}, {480 * ms, Dah}}, dahs)
}

func TestIambicMemoryKeepsATapDuringAnElement(t *testing.T) {
	// Dits held; a 10 ms dah tap during the second dit still sends a dah.
	events := []paddleEvent{press(0, Dit), press(130*ms, Dah), release(140*ms, Dah), release(250*ms, Dit)}
	for _, kind := range []Kind{IambicA, IambicB} {
		got := run(paddleOf(t, kind), timingtest.Durations(t, speed20), events, time.Second)
		assert.Equal(t, "..-", pattern(got), kind)
	}
}

func TestIambicMemoryKeepsATapDuringTheSpace(t *testing.T) {
	// A dit tap in the space after a dah, released before the space ends.
	events := []paddleEvent{press(0, Dah), release(100*ms, Dah), press(200*ms, Dit), release(210*ms, Dit)}
	got := run(paddleOf(t, IambicA), timingtest.Durations(t, speed20), events, time.Second)
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dit}}, got)
}

func TestIambicSendsBothTapsInPressOrder(t *testing.T) {
	// Both pressed within one poll and released before the keyer starts.
	events := []paddleEvent{press(0, Dah), press(0, Dit), release(0, Dah), release(0, Dit)}
	d := timingtest.Durations(t, speed20)
	for _, kind := range []Kind{IambicA, IambicB} {
		assert.Equal(t, "-.", pattern(run(paddleOf(t, kind), d, events, time.Second)), kind)
	}
	events[0], events[1] = press(0, Dit), press(0, Dah)
	assert.Equal(t, ".-", pattern(run(paddleOf(t, IambicA), d, events, time.Second)))
}

func TestIambicTapOrderDoesNotDependOnPollTiming(t *testing.T) {
	// The dit press lands 5 ms after the dah press, either side of a poll.
	d := timingtest.Durations(t, speed20)
	for _, first := range []time.Duration{0, 3 * ms} {
		events := []paddleEvent{press(first, Dah), press(first+5*ms, Dit), release(first+20*ms, Dah), release(first+20*ms, Dit)}
		assert.Equal(t, "-.", pattern(run(paddleOf(t, IambicA), d, events, time.Second)), first)
	}
}

func TestIambicIgnoresRepeatedPresses(t *testing.T) {
	// A second press with no release, as a key repeat delivers, starts nothing.
	events := []paddleEvent{press(0, Dit), release(30*ms, Dit), press(300*ms, Dah), press(320*ms, Dah), release(330*ms, Dah)}
	got := run(paddleOf(t, IambicA), timingtest.Durations(t, speed20), events, time.Second)
	assert.Equal(t, ".-", pattern(got))
}

func TestIambicResetStopsAfterTheCurrentElement(t *testing.T) {
	k := paddleOf(t, IambicB)
	k.Press(Dah)
	k.Press(Dit)
	_, _, ok := k.Next()
	require.True(t, ok)
	k.Reset()
	_, _, ok = k.Next()
	assert.False(t, ok)
}

func TestTapSendsOneElementPerPress(t *testing.T) {
	events := []paddleEvent{press(0, Dit), press(10*ms, Dah), release(15*ms, Dah), press(20*ms, Dit)}
	got := run(paddleOf(t, Tap), timingtest.Durations(t, speed20), events, time.Second)
	assert.Equal(t, []sentMark{{0, Dit}, {120 * ms, Dah}, {360 * ms, Dit}}, got)
}

func TestTapQueueIsCapped(t *testing.T) {
	k := paddleOf(t, Tap)
	for range 20 {
		k.Press(Dit)
	}
	sent := 0
	for {
		if _, _, ok := k.Next(); !ok {
			break
		}
		sent++
	}
	assert.Equal(t, 8, sent)
}

func TestTapReset(t *testing.T) {
	k := paddleOf(t, Tap)
	k.Press(Dit)
	k.Press(Dah)
	k.Reset()
	_, _, ok := k.Next()
	assert.False(t, ok)
}

func TestNextReturnsElementTiming(t *testing.T) {
	d := timingtest.Durations(t, speed20)
	k := paddleOf(t, Tap)
	k.Press(Dah)
	k.Press(Dit)
	mark, space, ok := k.Next()
	require.True(t, ok)
	assert.Equal(t, d.Mark(true), mark)
	assert.Equal(t, d.ElementGap, space)
	mark, _, ok = k.Next()
	require.True(t, ok)
	assert.Equal(t, d.Dit, mark)
}

func TestSentDeliversElementsUntilClose(t *testing.T) {
	k := paddleOf(t, IambicA)
	k.Press(Dah)
	k.Next()
	k.Release(Dah)
	k.Press(Dit)
	k.Next()
	assert.Equal(t, Dah, <-k.Sent())
	assert.Equal(t, Dit, <-k.Sent())

	k.Close()
	k.Close()
	k.Press(Dah)
	_, _, ok := k.Next()
	assert.True(t, ok, "Next keeps working after Close")
	_, open := <-k.Sent()
	assert.False(t, open)
}

func TestSentDropsWhenFull(t *testing.T) {
	k := paddleOf(t, Tap)
	for range sentBuffer + 4 {
		k.Press(Dit)
		k.Next()
	}
	assert.Len(t, k.Sent(), sentBuffer)
}

func TestPaddleTakesInputWhileAnotherGoroutineCallsNext(t *testing.T) {
	for _, kind := range []Kind{IambicA, IambicB, Tap} {
		k := paddleOf(t, kind)
		stop := make(chan struct{})
		done := make(chan struct{})
		// The goroutine calls Next until stop closes and an element has
		// come, so an element reaches Sent however the goroutines
		// interleave.
		go func() {
			defer close(done)
			started := false
			for {
				_, _, ok := k.Next()
				started = started || ok
				select {
				case <-stop:
					if started {
						return
					}
				default:
				}
			}
		}()
		for range 200 {
			k.Press(Dit)
			k.Press(Dah)
			k.Release(Dit)
			k.Release(Dah)
		}
		close(stop)
		<-done
		k.Close()
		n := 0
		for range k.Sent() {
			n++
		}
		assert.Positive(t, n, kind.Label())
	}
}
