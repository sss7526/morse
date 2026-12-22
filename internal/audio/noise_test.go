package audio

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

// sine returns n samples of a sine of peak 1 at frequency.
func sine(frequency float64, n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.Sin(2 * math.Pi * frequency * float64(i) / rate)
	}
	return out
}

func rms[T float32 | float64](samples []T) float64 {
	sum := 0.0
	for _, v := range samples {
		sum += float64(v) * float64(v)
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func TestNoiseBand(t *testing.T) {
	// loss returns how many dB the stages take from a sine at frequency once
	// they have settled.
	loss := func(frequency float64) float64 {
		n := newNoise(rate, 600)
		in := sine(frequency, 2*rate)
		out := make([]float64, len(in))
		for i, x := range in {
			out[i] = n.filter(x)
		}
		return 20 * math.Log10(rms(in[rate:])/rms(out[rate:]))
	}
	assert.InDelta(t, 0, loss(600), 0.01, "the tone's frequency")
	assert.InDelta(t, 3, loss(400), 0.05, "the lower edge")
	assert.InDelta(t, 3, loss(900), 0.05, "the upper edge, 500 Hz above")
	assert.Greater(t, loss(3000), 20.0)
}

func TestNoiseHasUnitLevel(t *testing.T) {
	for _, frequency := range []float64{100, 600, 3000} {
		n := newNoise(rate, frequency)
		out := make([]float64, 20*rate)
		peak := 0.0
		for i := range out {
			out[i] = n.next()
			peak = max(peak, math.Abs(out[i]))
		}
		assert.InDelta(t, 1, rms(out), 0.03, "%v Hz", frequency)
		assert.InDelta(t, 3, peak, 0, "%v Hz: the hiss is cut off at 3", frequency)
	}
}
