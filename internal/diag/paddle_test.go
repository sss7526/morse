package diag

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

var speed20 = timing.Speed{WPM: 20}

// rig drives a recorded iambic B paddle as the synthesizer does, asking for an element
// at the start of each buffer that holds the end of the last.
type rig struct {
	*Paddle
	clock  *clock
	buffer time.Duration
}

func newRig(t *testing.T, buffer time.Duration) *rig {
	t.Helper()
	d := timingtest.Durations(t, speed20)
	k, err := keyer.NewKeying(keyer.IambicB, d, keyer.Profile{}, keyer.ReadText)
	require.NoError(t, err)
	c := newClock()
	return &rig{NewPaddle(k.Paddle(), keyer.IambicB, d, c.Now), c, buffer}
}

// run gives the paddle presses, timed from now, and returns the pattern sent by
// the time d has passed.
func (r *rig) run(d time.Duration, presses ...keyer.Press) string {
	slices.SortStableFunc(presses, func(a, b keyer.Press) int { return cmp.Compare(a.At, b.At) })
	var sent []byte
	free := time.Duration(0)
	for at := time.Duration(0); at < d; at += ms {
		for len(presses) > 0 && presses[0].At <= at {
			if presses[0].Down {
				r.Press(presses[0].Element)
			} else {
				r.Release(presses[0].Element)
			}
			presses = presses[1:]
		}
		if at%r.buffer == 0 && free < at+r.buffer {
			if mark, space, ok := r.Next(); ok {
				sent = append(sent, byte(<-r.Sent()))
				free = max(free, at) + mark + space
			}
		}
		r.clock.pass(ms)
	}
	return string(sent)
}

// u keys U with the dah pressed and the dit let go at these times.
func u(dahDown, ditUp time.Duration) []keyer.Press {
	return []keyer.Press{{At: 0, Element: keyer.Dit, Down: true}, {At: dahDown, Element: keyer.Dah, Down: true},
		{At: ditUp, Element: keyer.Dit}, {At: max(dahDown, ditUp) + 60*ms, Element: keyer.Dah}}
}

func TestJudge(t *testing.T) {
	const delay = 20 * ms
	for name, tc := range map[string]struct {
		dahDown, ditUp time.Duration
		sent           string
		want           Cause
	}{
		"dah too soon":                {60 * ms, 150 * ms, ".-.", Hands},
		"dah too late":                {300 * ms, 310 * ms, "...-", Hands},
		"dit let go far too late":     {180 * ms, 300 * ms, "..-.", Hands},
		"dit let go in time as heard": {180 * ms, 250 * ms, "..-.", Delay},
		"dah in time as heard":        {250 * ms, 255 * ms, "...-", Delay},
	} {
		r := newRig(t, ms)
		require.Equal(t, tc.sent, r.run(time.Second, u(tc.dahDown, tc.ditUp)...), name)
		c, ok := r.Take(tc.sent)
		require.True(t, ok, name)
		assert.Equal(t, tc.want, c.Judge("..-", delay), name)
		assert.Zero(t, c.Off, name)
	}
}

func TestJudgeBlamesAKeyerThatChoosesEarly(t *testing.T) {
	r := newRig(t, 50*ms)

	// The dah comes in time for the third choice, due at 240 ms, which a buffer
	// of 50 ms makes at 200.
	require.Equal(t, "...-", r.run(time.Second, u(220*ms, 230*ms)...))
	c, ok := r.Take("...-")

	require.True(t, ok)
	assert.Equal(t, Keyer, c.Judge("..-", 20*ms))
	assert.Equal(t, -40*ms, c.Off)
}

func TestCharacterOther(t *testing.T) {
	r := newRig(t, ms)
	require.Equal(t, "..-.", r.run(time.Second, u(180*ms, 300*ms)...))
	c, ok := r.Take("..-.")
	require.True(t, ok)

	kind, pattern := c.Other()

	assert.Equal(t, keyer.IambicA, kind)
	assert.Equal(t, "..-", pattern)
}

func TestCharacterPressed(t *testing.T) {
	r := newRig(t, ms)
	r.run(time.Second, u(180*ms, 200*ms)...)
	c, ok := r.Take("..-")
	require.True(t, ok)
	assert.Equal(t, []time.Duration{0, 120 * ms, 240 * ms}, c.Starts)

	down, up, wentDown, letGo := c.Pressed(keyer.Dah)
	assert.True(t, wentDown && letGo)
	assert.Equal(t, 180*ms, down)
	assert.Equal(t, 260*ms, up)

	c.Presses = c.Presses[:1]
	_, _, wentDown, letGo = c.Pressed(keyer.Dit)
	assert.True(t, wentDown)
	assert.False(t, letGo)
	_, _, wentDown, _ = c.Pressed(keyer.Dah)
	assert.False(t, wentDown)
}

func TestTakeSplitsCharacters(t *testing.T) {
	r := newRig(t, ms)
	r.run(800*ms, u(180*ms, 200*ms)...)
	r.run(800*ms, u(60*ms, 150*ms)...)

	first, ok := r.Take("..-")
	require.True(t, ok)
	second, ok := r.Take(".-.")
	require.True(t, ok)

	assert.Len(t, first.Presses, 4)
	assert.Len(t, second.Presses, 4)
	assert.Equal(t, time.Duration(0), second.Presses[0].At)
	assert.Equal(t, Hands, second.Judge("..-", 0))
	_, ok = r.Take(".")
	assert.False(t, ok, "nothing is left")
}

func TestResetForgetsTheRecord(t *testing.T) {
	r := newRig(t, ms)
	r.run(100*ms, keyer.Press{Element: keyer.Dit, Down: true})
	r.Reset()
	_, ok := r.Take(".")
	assert.False(t, ok)
	assert.Empty(t, r.run(200*ms), "the paddle is let go")
}

func TestAFullRecordGivesNoCharacter(t *testing.T) {
	r := newRig(t, ms)
	for range paddleEvents {
		r.Press(keyer.Dit)
		r.Release(keyer.Dit)
	}
	_, _, sent := r.Next()
	require.True(t, sent)
	_, ok := r.Take(".")
	assert.False(t, ok)
	r.Reset()
	assert.Equal(t, ".", r.run(200*ms, keyer.Press{Element: keyer.Dit, Down: true}, keyer.Press{At: 10 * ms, Element: keyer.Dit}))
	_, ok = r.Take(".")
	assert.True(t, ok, "a reset makes room")
}

func TestTakeStartsAgainAfterAMismatch(t *testing.T) {
	r := newRig(t, ms)
	r.run(800*ms, u(180*ms, 200*ms)...)
	_, ok := r.Take("...-")
	require.False(t, ok, "the screen saw an element the record lacks")

	r.run(800*ms, u(60*ms, 150*ms)...)
	c, ok := r.Take(".-.")

	require.True(t, ok)
	assert.Equal(t, []time.Duration{0, 120 * ms, 360 * ms}, c.Starts)
}
