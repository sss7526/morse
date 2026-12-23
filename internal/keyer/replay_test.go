package keyer

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

func TestReplaySendsWhatThePaddleSent(t *testing.T) {
	d := timingtest.Durations(t, speed20)
	rng := testutil.Rand(19, 1)
	for _, kind := range []Kind{IambicA, IambicB} {
		for range 500 {
			events := []paddleEvent{press(0, Dit)}
			for _, e := range []Element{Dit, Dah} {
				at := time.Duration(1+rng.IntN(300)) * ms
				if e == Dah {
					events = append(events, press(at, e))
				}
				events = append(events, release(at+time.Duration(1+rng.IntN(300))*ms, e))
			}
			slices.SortStableFunc(events, func(a, b paddleEvent) int { return cmp.Compare(a.at, b.at) })
			var presses []Press
			for _, ev := range events {
				presses = append(presses, Press{ev.at, ev.e, ev.down})
			}

			want := pattern(run(paddleOf(t, kind), d, events, 2*time.Second))
			assert.Equal(t, want, Replay(kind, d, presses), "%s: %v", kind, events)
		}
	}
}

func TestReplayOfU(t *testing.T) {
	d := timingtest.Durations(t, speed20)
	for name, tc := range map[string]struct {
		kind           Kind
		dahDown, ditUp time.Duration
		want           string
	}{
		"dah in the first dit":        {IambicB, 120 * ms, 180 * ms, ".-."},
		"dah just after it":           {IambicB, 121 * ms, 180 * ms, "..-"},
		"dah at the last moment":      {IambicB, 240 * ms, 240 * ms, "..-"},
		"dah too late":                {IambicB, 241 * ms, 300 * ms, "...-"},
		"dit let go in the dah":       {IambicB, 180 * ms, 241 * ms, "..-."},
		"mode A allows that":          {IambicA, 180 * ms, 241 * ms, "..-"},
		"mode A at the last moment":   {IambicA, 180 * ms, 480 * ms, "..-"},
		"mode A, dit let go too late": {IambicA, 180 * ms, 481 * ms, "..-."},
		"mode A, dah too soon":        {IambicA, 100 * ms, 110 * ms, ".-"},
	} {
		presses := []Press{{0, Dit, true}, {tc.dahDown, Dah, true}, {tc.ditUp, Dit, false}, {350 * ms, Dah, false}}
		slices.SortStableFunc(presses, func(a, b Press) int { return cmp.Compare(a.At, b.At) })
		assert.Equal(t, tc.want, Replay(tc.kind, d, presses), name)
	}
}

func TestReplayStops(t *testing.T) {
	d := timingtest.Durations(t, speed20)
	held := []Press{{0, Dit, true}}
	assert.Len(t, Replay(IambicB, d, held), replayLimit, "a paddle never let go")
	assert.Empty(t, Replay(IambicB, d, nil))
	assert.Empty(t, Replay(Tap, d, held))
}
