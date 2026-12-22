package audio

import (
	"math"
	"math/rand/v2"
)

const (
	// noiseBand is the width of the hiss, in hertz between the points 3 dB
	// down, as a receiver's CW filter has it.
	noiseBand = 500
	// noisePeak is where the hiss is cut off, as a multiple of its RMS level.
	// It touches 0.3% of the samples, and the error is 35 dB below the hiss.
	noisePeak = 3
)

// coefficients weigh a bandpass's inputs (b) and earlier outputs (a1, a2).
type coefficients struct{ b, a1, a2 float64 }

// noise makes a hiss of RMS level 1 in a band around a frequency.
type noise struct {
	rng    *rand.Rand
	stages [2]bandpass
	// scale brings the stages' output to RMS level 1.
	scale float64
}

// newNoise returns the hiss around frequency at rate samples a second. The
// seed is fixed, so every Synth makes the same hiss.
func newNoise(rate, frequency float64) *noise {
	stage, scale := tune(rate, frequency)
	return &noise{
		rng:    rand.New(rand.NewPCG(1, 2)), // #nosec G404 -- a hiss needs no cryptographic randomness.
		stages: [2]bandpass{{coefficients: stage}, {coefficients: stage}},
		scale:  scale,
	}
}

// retune moves the band to what tune returned. The stages keep their state,
// so the hiss stays continuous.
func (n *noise) retune(stage coefficients, scale float64) {
	for i := range n.stages {
		n.stages[i].coefficients = stage
	}
	n.scale = scale
}

// next returns the next sample, at most noisePeak either way.
func (n *noise) next() float64 {
	y := n.filter(n.scale * (2*n.rng.Float64() - 1))
	return max(-noisePeak, min(noisePeak, y))
}

func (n *noise) filter(x float64) float64 {
	for i := range n.stages {
		x = n.stages[i].next(x)
	}
	return x
}

// bandpass is a second-order band-pass filter that keeps the level of its
// center frequency.
type bandpass struct {
	coefficients
	x1, x2, y1, y2 float64 // the last two inputs and outputs
}

func (p *bandpass) next(x float64) float64 {
	y := p.b*(x-p.x2) - p.a1*p.y1 - p.a2*p.y2
	p.x1, p.x2 = x, p.x1
	p.y1, p.y2 = y, p.y1
	return y
}

// tune returns the coefficients of each stage for a hiss around frequency,
// and the scale that brings their output to RMS level 1.
func tune(rate, frequency float64) (coefficients, float64) {
	// Each stage loses 1.5 dB where the pair loses 3, so it is wider.
	width := noiseBand / math.Sqrt(math.Sqrt2-1)
	w := 2 * math.Pi * frequency / rate
	alpha := math.Sin(w) * width / (2 * frequency)
	stage := coefficients{b: alpha / (1 + alpha), a1: -2 * math.Cos(w) / (1 + alpha), a2: (1 - alpha) / (1 + alpha)}

	// White noise gains the energy of the stages' response to a single 1,
	// which has died away after a second. A uniform sample from -1 to 1 has a
	// variance of 1/3.
	n := noise{stages: [2]bandpass{{coefficients: stage}, {coefficients: stage}}}
	energy, x := 0.0, 1.0
	for range int(rate) {
		y := n.filter(x)
		energy += y * y
		x = 0
	}
	return stage, math.Sqrt(3 / energy)
}
