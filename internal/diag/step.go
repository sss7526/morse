package diag

import (
	"math"
	"time"
)

const (
	// minStep and maxStep bound the steps Step looks for. USB devices that
	// report each 10 ms or faster blur little, and a hand in time with the
	// keyer moves on multiples of the dit, 60 ms at 20 WPM, which only its
	// scatter tells from a step.
	minStep = 20 * time.Millisecond
	maxStep = 70 * time.Millisecond
	// stepGaps is the fewest gaps Step judges.
	stepGaps = 40
	// stepFit is how closely the gaps must keep to multiples of a step: 1 for
	// exact multiples, near 0 for gaps that ignore it.
	stepFit = 0.8
	// maxGap leaves out the pauses between characters.
	maxGap = 500 * time.Millisecond
)

// Step returns the step a paddle's circuit rounds its times to, judged by the
// gaps from each press or release to the next, or 0 when it finds none. ok is
// false for too few gaps to judge. Hands scatter, so gaps that bunch at
// multiples of one length come from the paddle.
func Step(gaps []time.Duration) (step time.Duration, ok bool) {
	var used []float64
	for _, g := range gaps {
		// Two paddles let go together leave a short gap that fits any step.
		if g >= minStep && g < maxGap {
			used = append(used, float64(g))
		}
	}
	if len(used) < stepGaps {
		return 0, false
	}
	best := 0.0
	for s := minStep; s <= maxStep; s += time.Millisecond / 4 {
		f := fit(used, float64(s))
		// Half a true step fits about as well as the step.
		double := step > 0 && s > step*3/2 && f > best-0.05
		if f >= stepFit && (f > best || double) {
			best, step = f, s
		}
	}
	return step, true
}

// fit returns how closely gaps keep to multiples of step plus one offset: the
// length of the mean of their phases as unit vectors.
func fit(gaps []float64, step float64) float64 {
	var x, y float64
	for _, g := range gaps {
		sin, cos := math.Sincos(2 * math.Pi * g / step)
		x += cos
		y += sin
	}
	return math.Hypot(x, y) / float64(len(gaps))
}
