package keyer

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

const ms = time.Millisecond

type paddleEvent struct {
	at   time.Duration
	e    Element
	down bool
}

func press(at time.Duration, e Element) paddleEvent   { return paddleEvent{at, e, true} }
func release(at time.Duration, e Element) paddleEvent { return paddleEvent{at, e, false} }

type sentMark struct {
	at time.Duration
	e  Element
}

// run drives k the way the synthesizer does: Next at each element boundary,
// and once a millisecond while idle. Events at a millisecond apply before
// that millisecond's call.
func run(k Paddle, d timing.Durations, events []paddleEvent, until time.Duration) []sentMark {
	var out []sentMark
	var free time.Duration
	for t := time.Duration(0); t <= until; t += ms {
		for _, ev := range events {
			if ev.at != t {
				continue
			}
			if ev.down {
				k.Press(ev.e)
			} else {
				k.Release(ev.e)
			}
		}
		if t < free {
			continue
		}
		mark, space, ok := k.Next()
		if !ok {
			continue
		}
		e := Dit
		if mark == d.Dah {
			e = Dah
		}
		out = append(out, sentMark{t, e})
		free = t + mark + space
	}
	return out
}

func pattern(marks []sentMark) string {
	var b strings.Builder
	for _, m := range marks {
		b.WriteByte(byte(m.e))
	}
	return b.String()
}

func newPaddle(t *testing.T, kind Kind) Paddle {
	t.Helper()
	k, err := NewPaddle(kind, testutil.Durations(t, timing.Speed{WPM: 20}))
	require.NoError(t, err)
	return k
}

func TestIambicSqueezeReleasedDuringElement(t *testing.T) {
	// Dah first, dit 10 ms later, both released during the second dah.
	events := []paddleEvent{press(0, Dah), press(10*ms, Dit), release(400*ms, Dah), release(400*ms, Dit)}
	d := testutil.Durations(t, timing.Speed{WPM: 20})

	a := run(newPaddle(t, IambicA), d, events, 2*time.Second)
	assert.Equal(t, "-.-", pattern(a), "mode A stops after the element in progress")
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dit}, {360 * ms, Dah}}, a)

	b := run(newPaddle(t, IambicB), d, events, 2*time.Second)
	assert.Equal(t, "-.-.", pattern(b), "mode B adds one element of the other kind")
	assert.Equal(t, 600*ms, b[3].at)
}

func TestIambicHoldRepeats(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	dits := run(newPaddle(t, IambicA), d, []paddleEvent{press(0, Dit), release(250*ms, Dit)}, time.Second)
	assert.Equal(t, []sentMark{{0, Dit}, {120 * ms, Dit}, {240 * ms, Dit}}, dits)

	dahs := run(newPaddle(t, IambicB), d, []paddleEvent{press(0, Dah), release(500*ms, Dah)}, time.Second)
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dah}, {480 * ms, Dah}}, dahs)
}

func TestIambicMemoryKeepsATapDuringAnElement(t *testing.T) {
	// Dits held; a 10 ms dah tap during the second dit still sends a dah.
	events := []paddleEvent{press(0, Dit), press(130*ms, Dah), release(140*ms, Dah), release(250*ms, Dit)}
	for _, kind := range []Kind{IambicA, IambicB} {
		got := run(newPaddle(t, kind), testutil.Durations(t, timing.Speed{WPM: 20}), events, time.Second)
		assert.Equal(t, "..-", pattern(got), kind)
	}
}

func TestIambicMemoryKeepsATapDuringTheSpace(t *testing.T) {
	// A dit tap in the space after a dah, released before the space ends.
	events := []paddleEvent{press(0, Dah), release(100*ms, Dah), press(200*ms, Dit), release(210*ms, Dit)}
	got := run(newPaddle(t, IambicA), testutil.Durations(t, timing.Speed{WPM: 20}), events, time.Second)
	assert.Equal(t, []sentMark{{0, Dah}, {240 * ms, Dit}}, got)
}

func TestIambicSendsBothTapsInPressOrder(t *testing.T) {
	// Both pressed within one poll and released before the keyer starts.
	events := []paddleEvent{press(0, Dah), press(0, Dit), release(0, Dah), release(0, Dit)}
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	for _, kind := range []Kind{IambicA, IambicB} {
		assert.Equal(t, "-.", pattern(run(newPaddle(t, kind), d, events, time.Second)), kind)
	}
	events[0], events[1] = press(0, Dit), press(0, Dah)
	assert.Equal(t, ".-", pattern(run(newPaddle(t, IambicA), d, events, time.Second)))
}

func TestIambicTapOrderDoesNotDependOnPollTiming(t *testing.T) {
	// The dit press lands 5 ms after the dah press, either side of a poll.
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	for _, first := range []time.Duration{0, 3 * ms} {
		events := []paddleEvent{press(first, Dah), press(first+5*ms, Dit), release(first+20*ms, Dah), release(first+20*ms, Dit)}
		assert.Equal(t, "-.", pattern(run(newPaddle(t, IambicA), d, events, time.Second)), first)
	}
}

func TestIambicIgnoresRepeatedPresses(t *testing.T) {
	// A second press with no release, as a key repeat delivers, starts nothing.
	events := []paddleEvent{press(0, Dit), release(30*ms, Dit), press(300*ms, Dah), press(320*ms, Dah), release(330*ms, Dah)}
	got := run(newPaddle(t, IambicA), testutil.Durations(t, timing.Speed{WPM: 20}), events, time.Second)
	assert.Equal(t, ".-", pattern(got))
}

func TestIambicResetStopsAfterTheCurrentElement(t *testing.T) {
	k := newPaddle(t, IambicB)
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
	got := run(newPaddle(t, Tap), testutil.Durations(t, timing.Speed{WPM: 20}), events, time.Second)
	assert.Equal(t, []sentMark{{0, Dit}, {120 * ms, Dah}, {360 * ms, Dit}}, got)
}

func TestTapQueueIsCapped(t *testing.T) {
	k := newPaddle(t, Tap)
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
	assert.Equal(t, tapQueue, sent)
}

func TestTapReset(t *testing.T) {
	k := newPaddle(t, Tap)
	k.Press(Dit)
	k.Press(Dah)
	k.Reset()
	_, _, ok := k.Next()
	assert.False(t, ok)
}

func TestNextReturnsElementTiming(t *testing.T) {
	d := testutil.Durations(t, timing.Speed{WPM: 20})
	k := newPaddle(t, Tap)
	k.Press(Dah)
	k.Press(Dit)
	mark, space, ok := k.Next()
	require.True(t, ok)
	assert.Equal(t, d.Dah, mark)
	assert.Equal(t, d.ElementGap, space)
	mark, _, ok = k.Next()
	require.True(t, ok)
	assert.Equal(t, d.Dit, mark)
}

func TestSentDeliversElementsUntilClose(t *testing.T) {
	k := newPaddle(t, IambicA)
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
	k := newPaddle(t, Tap)
	for range sentBuffer + 4 {
		k.Press(Dit)
		k.Next()
	}
	assert.Len(t, k.Sent(), sentBuffer)
}

func TestNewPaddleRejectsStraightKey(t *testing.T) {
	_, err := NewPaddle(Straight, testutil.Durations(t, timing.Speed{WPM: 20}))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "straight key is not a paddle keyer")
}

func TestKinds(t *testing.T) {
	for _, k := range Kinds {
		got, err := ParseKind(string(k))
		require.NoError(t, err)
		assert.Equal(t, k, got)
		assert.NotEqual(t, string(k), k.Label())
	}
	_, err := ParseKind("bug")
	require.EqualError(t, err, `keyer: unknown keyer "bug", want straight, iambic-a, iambic-b or tap`)

	assert.True(t, Straight.NeedsReleases())
	assert.True(t, IambicA.NeedsReleases())
	assert.True(t, IambicB.NeedsReleases())
	assert.False(t, Tap.NeedsReleases())
}
