package diag

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
)

func TestStepFindsARoundingPaddle(t *testing.T) {
	rng := testutil.Rand(19, 2)
	for _, want := range []time.Duration{25 * ms, 32 * ms, 50 * ms} {
		var gaps []time.Duration
		var at, last time.Duration
		for range 100 {
			at += 60*ms + time.Duration(rng.Float64()*float64(180*ms))
			reported := at.Truncate(want) + want + time.Duration(rng.Float64()*float64(3*ms))
			gaps = append(gaps, reported-last)
			last = reported
		}

		step, ok := Step(gaps)

		assert.True(t, ok)
		assert.InDelta(t, want, step, float64(2*ms), "%s", want)
	}
}

func TestStepLeavesHandsAlone(t *testing.T) {
	rng := testutil.Rand(19, 4)
	for range 50 {
		var gaps []time.Duration
		for range 100 {
			// In time with a 60 ms dit, within 12 ms or so.
			beats := time.Duration(1+rng.IntN(4)) * 60 * ms
			gaps = append(gaps, beats+time.Duration(rng.NormFloat64()*float64(12*ms)))
		}

		step, ok := Step(gaps)

		assert.True(t, ok)
		assert.Zero(t, step)
	}
}

func TestStepNeedsEnoughGaps(t *testing.T) {
	var gaps []time.Duration
	for range stepGaps - 1 {
		gaps = append(gaps, 50*ms, ms, time.Second)
	}
	_, ok := Step(gaps)
	assert.False(t, ok, "a gap under a step or between characters does not count")
}
