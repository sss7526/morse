package keyer

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// learnRate is the share of the way each learned gap moves its class, so a
// class follows roughly the last nine gaps of its kind.
const learnRate = 0.2

const (
	// startSpread is the standard deviation, in log terms, of a class a
	// learner starts with: about ±35%.
	startSpread = 0.3
	// minSpread keeps a class from narrowing past a standard deviation of 0.1
	// in log terms. Key events reach the drill a few milliseconds apart from
	// when they happened, about a tenth of a dit at 30 WPM, so a class of
	// machine-timed gaps from a paddle would otherwise narrow until jitter
	// alone crossed its edge.
	minSpread = 0.1
	// tail is how many standard deviations above its inside mean a gap ends
	// a character while the between class has learned nothing. Fewer than
	// 0.2% of a normal class lie beyond it.
	tail = 3
)

// Part names one length of a Rhythm.
type Part string

const (
	// DahLength is the length of a dah.
	DahLength Part = "dah"
	// InsideDit and InsideDah are the gaps inside a character, after a dit
	// and after a dah.
	InsideDit Part = "inside_dit"
	InsideDah Part = "inside_dah"
	// BetweenDit and BetweenDah are the gaps between characters, after a dit
	// and after a dah.
	BetweenDit Part = "between_dit"
	BetweenDah Part = "between_dah"
)

// gapPlace says where in its target a gap falls.
type gapPlace int

const (
	insideChar gapPlace = iota
	betweenChars
	betweenWords
)

// textbook holds the length each part starts from, in dits.
var textbook = map[Part]float64{
	DahLength:  timing.DahDits,
	InsideDit:  1,
	InsideDah:  1,
	BetweenDit: timing.CharGapDits,
	BetweenDah: timing.CharGapDits,
}

// Rhythm is a learner's keying on one keyer: the parts learned from it. A
// part it lacks reads as the textbook's. Learners differ in each part, and
// each learner's values change as they improve, so a rhythm is learned from
// the learner's keying.
type Rhythm map[Part]Spread

// part returns p as learned, or the textbook's.
func (r Rhythm) part(p Part) Spread {
	if s, ok := r[p]; ok {
		return s
	}
	return Spread{Dits: textbook[p], Spread: startSpread}
}

// learnPart moves part p toward a length whose natural logarithm in dits is
// log.
func (r Rhythm) learnPart(p Part, log float64) {
	s := r.part(p)
	s.add(log)
	r[p] = s
}

// validate rejects a rhythm that learn cannot produce, so damaged progress
// fails to load.
func (r Rhythm) validate() error {
	for p, s := range r {
		if _, ok := textbook[p]; !ok {
			return fmt.Errorf("keyer: unknown rhythm part %q", p)
		}
		if !positiveFinite(s.Dits) || !positiveFinite(s.Spread) {
			return fmt.Errorf("keyer: %s of %v dits with spread %v, want finite positive numbers", p, s.Dits, s.Spread)
		}
	}
	if dah, ok := r[DahLength]; ok && dah.Dits <= 1 {
		return fmt.Errorf("keyer: dah of %v dits, want more than 1", dah.Dits)
	}
	return nil
}

// loneCharEnd returns the gap, in dits, at which a character keyed on its
// own ends after a mark of element e: charEnd, but never under the standard
// gap between characters. With no character after it, a later end only
// delays the answer, and correct keying never leaves that much silence
// inside a character. A lone character teaches no gap between characters, so
// without the floor charEnd would stay at its inside mean plus tail standard
// deviations, which for a steady keyer falls near 1.5 dits.
func (r Rhythm) loneCharEnd(e Element) float64 {
	return max(timing.CharGapDits, r.charEnd(e))
}

// charEnd returns the gap, in dits, at which a character ends after a mark
// of element e: where the densities of the inside and between classes for
// e are equal. Until the between class has learned a gap, it returns the
// inside mean plus tail standard deviations.
func (r Rhythm) charEnd(e Element) float64 {
	in := r.part(inside(e))
	if _, learned := r[between(e)]; !learned {
		return math.Exp(in.mean() + tail*in.Spread)
	}
	bt := r.part(between(e))
	lo, hi := in.mean(), bt.mean()
	f := func(x float64) float64 { return bt.logDensity(x) - in.logDensity(x) }
	if hi <= lo || f(lo) >= 0 || f(hi) <= 0 {
		return math.Exp((lo + hi) / 2)
	}
	for range 60 {
		mid := (lo + hi) / 2
		if f(mid) > 0 {
			hi = mid
		} else {
			lo = mid
		}
	}
	return math.Exp((lo + hi) / 2)
}

// wordEnd returns the gap, in dits, at which a word ends after a mark of
// element e: the geometric mean of the learner's gap between characters and a
// word gap in the standard proportion to it.
func (r Rhythm) wordEnd(e Element) float64 {
	return r.part(between(e)).Dits * math.Sqrt(float64(timing.WordGapDits)/timing.CharGapDits)
}

// learn moves r toward k when k's elements match the patterns of target's
// words element for element, labeling each gap from target, whatever k's
// reading made of it. A gap between words teaches nothing: learned as one
// between characters, it would stretch that class past the learner's own
// spacing. When k has dits and dahs, it moves the dah length
// toward k's as it moves a gap. It reports whether it learned.
func (r Rhythm) learn(k Keyed, target [][]string) bool {
	if strings.Join(k.Patterns(), "") != strings.Join(slices.Concat(target...), "") {
		return false
	}
	places := gapPlaces(target)
	for i, g := range k.gaps {
		switch places[i] {
		case insideChar:
			r.learnPart(inside(g.after), g.log)
		case betweenChars:
			r.learnPart(between(g.after), g.log)
		}
	}
	// A dah of a dit or less comes from an item whose marks the decoder
	// classified against a dit that changed within it; learning it could
	// carry the length to 1, which validate rejects.
	if dah, ok := k.Dah(); ok && dah > 1 {
		r.learnPart(DahLength, math.Log(dah))
	}
	return true
}

// gapPlaces returns the place of each gap in target, words of patterns, in
// order.
func gapPlaces(target [][]string) []gapPlace {
	var places []gapPlace
	for i, word := range target {
		for j, p := range word {
			for e := range len(p) {
				switch {
				case e > 0:
					places = append(places, insideChar)
				case j > 0:
					places = append(places, betweenChars)
				case i > 0:
					places = append(places, betweenWords)
				}
			}
		}
	}
	return places
}

// inside returns the part for a gap inside a character after e.
func inside(e Element) Part {
	if e == Dah {
		return InsideDah
	}
	return InsideDit
}

// between returns the part for a gap between characters after e.
func between(e Element) Part {
	if e == Dah {
		return BetweenDah
	}
	return BetweenDit
}

// Spread is a running estimate of one part of a rhythm.
type Spread struct {
	// Dits is the geometric mean of the lengths, in dits.
	Dits float64
	// Spread is the standard deviation of their natural logarithm.
	Spread float64
}

// add moves s toward the length whose natural logarithm is x, first clipping
// x to within tail standard deviations of the mean. A gap measured far off,
// such as two key events that reached the drill together, then moves the part
// no further than a gap at its edge, while a learner whose gaps keep landing
// past the edge still moves it there a step at a time.
func (s *Spread) add(x float64) {
	mean, edge := s.mean(), tail*s.Spread
	d := min(max(x-mean, -edge), edge)
	variance := toward(s.Spread*s.Spread, d*d, learnRate)
	s.Dits = math.Exp(toward(mean, mean+d, learnRate))
	s.Spread = max(math.Sqrt(variance), minSpread)
}

func (s Spread) mean() float64 { return math.Log(s.Dits) }

func (s Spread) logDensity(x float64) float64 {
	d := (x - s.mean()) / s.Spread
	return -math.Log(s.Spread) - d*d/2
}

// follow moves a learned dit learnRate of the way to the dit of an answer
// the rhythm learned from.
func follow(old, measured time.Duration) time.Duration {
	return toward(old, measured, learnRate)
}

// toward moves current the weight's share of the way to sample. Called once
// per sample, it keeps an exponential moving average whose newest sample
// counts for weight.
//
// The conversion to T rounds the step before the add. That stops the
// compiler fusing the multiply and the add into one instruction, as it does
// on arm64 and not on amd64, so toward returns the same value on every
// architecture.
func toward[T ~int64 | ~float64](current, sample T, weight float64) T {
	return current + T(weight*float64(sample-current))
}

func positiveFinite(x float64) bool { return x > 0 && !math.IsInf(x, 0) }
