package keyer

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/running"
)

// learnRate is the share of the way each learned gap moves its class, so a
// class follows roughly the last nine gaps of its kind.
const learnRate = 0.2

// StandardCharGap is the gap between characters in correct Morse, in dits.
const StandardCharGap = 3

const (
	// startSpread is the standard deviation, in log terms, of a class a
	// learner starts with: about ±35%.
	startSpread = 0.3
	// minVar keeps a class from narrowing past a standard deviation of 0.1
	// in log terms. Key events reach the drill a few milliseconds apart from
	// when they happened, about a tenth of a dit at 30 WPM, so a class of
	// machine-timed gaps from a paddle would otherwise narrow until jitter
	// alone crossed its edge.
	minVar = 0.01
	// tail is how many standard deviations above its inside mean a gap ends
	// a character while the between class has learned nothing. Fewer than
	// 0.2% of a normal class lie beyond it.
	tail = 3
)

// Spread is a running estimate of one class of gaps: the mean and variance
// of their natural logarithm in dits, and how many gaps it has learned.
type Spread struct {
	Mean float64 `json:"mean"`
	Var  float64 `json:"var"`
	N    int     `json:"n"`
}

// add moves s toward x, first clipping x to within tail standard deviations
// of the mean. A gap measured far off, such as two key events that reached
// the drill together, then moves the class no further than a gap at its
// edge, while a learner whose gaps keep landing past the edge still moves
// it there a step at a time. Learn moves the dah ratio the same way.
func (s *Spread) add(x float64) {
	edge := tail * math.Sqrt(s.Var)
	x = min(max(x, s.Mean-edge), s.Mean+edge)
	d := x - s.Mean
	s.Mean = running.Toward(s.Mean, x, learnRate)
	s.Var = max(running.Toward(s.Var, d*d, learnRate), minVar)
	s.N++
}

func (s Spread) logDensity(x float64) float64 {
	return -0.5*math.Log(s.Var) - (x-s.Mean)*(x-s.Mean)/(2*s.Var)
}

func (s Spread) validate(name string) error {
	if !finite(s.Mean) || !finite(s.Var) || s.Var <= 0 {
		return fmt.Errorf("keyer: %s mean %v and variance %v, want finite with a positive variance", name, s.Mean, s.Var)
	}
	if s.N < 0 {
		return fmt.Errorf("keyer: %s count %d is negative", name, s.N)
	}
	return nil
}

// Rhythm is a learner's keying on one keyer: the dah length in dits, and the
// gaps inside and between characters after a dit (index 0) and after a dah
// (index 1). Learners differ in each of these, and each learner's values
// change as they improve, so a rhythm is learned from the learner's keying.
type Rhythm struct {
	Dah float64 `json:"dah"`
	// DahVar is the variance of the natural logarithm of the dah ratios
	// learned, which sets how far one ratio can move Dah.
	DahVar  float64   `json:"dah_var"`
	Inside  [2]Spread `json:"inside"`
	Between [2]Spread `json:"between"`
}

// UnmarshalJSON gives a rhythm saved without dah_var the variance a learner
// starts with.
func (r *Rhythm) UnmarshalJSON(data []byte) error {
	type rhythm Rhythm
	p := rhythm{DahVar: startSpread * startSpread}
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*r = Rhythm(p)
	return nil
}

// Textbook returns the rhythm a learner starts from: a dah of 3 dits, gaps
// of 1 dit inside a character and 3 between characters.
func Textbook() Rhythm {
	v := startSpread * startSpread
	inside := Spread{Mean: 0, Var: v}
	between := Spread{Mean: math.Log(3), Var: v}
	return Rhythm{Dah: 3, DahVar: v, Inside: [2]Spread{inside, inside}, Between: [2]Spread{between, between}}
}

// Validate rejects a rhythm that Learn cannot produce, so a damaged progress
// file fails to load.
func (r Rhythm) Validate() error {
	if !finite(r.Dah) || r.Dah <= 1 {
		return fmt.Errorf("keyer: rhythm dah %v, want a finite number above 1", r.Dah)
	}
	if !finite(r.DahVar) || r.DahVar <= 0 {
		return fmt.Errorf("keyer: rhythm dah variance %v, want a finite positive number", r.DahVar)
	}
	for i, after := range []string{"dit", "dah"} {
		if err := r.Inside[i].validate("gap inside a character after a " + after); err != nil {
			return err
		}
		if err := r.Between[i].validate("gap between characters after a " + after); err != nil {
			return err
		}
	}
	return nil
}

// LoneCharEnd returns the gap, in dits, at which a character keyed on its
// own ends after a mark of element e: CharEnd, but never under
// StandardCharGap. With no character after it, a later end only delays the
// answer, and correct keying never leaves that much silence inside a
// character. A lone character teaches no gap between characters, so
// without the floor CharEnd would stay at its inside mean plus tail
// standard deviations, which for a steady keyer falls near 1.5 dits.
func (r Rhythm) LoneCharEnd(e Element) float64 {
	return max(StandardCharGap, r.CharEnd(e))
}

// CharEnd returns the gap, in dits, at which a character ends after a mark
// of element e: where the densities of the inside and between classes for
// e are equal. Until the between class has learned a gap, it returns the
// inside mean plus tail standard deviations.
func (r Rhythm) CharEnd(e Element) float64 {
	in, bt := r.Inside[e.index()], r.Between[e.index()]
	if bt.N == 0 {
		return math.Exp(in.Mean + tail*math.Sqrt(in.Var))
	}
	lo, hi := in.Mean, bt.Mean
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

// Learn moves r toward k when k's elements match target's patterns element
// for element, labeling each gap inside or between from target, whatever k's
// reading made of it. When k has dits and dahs, it moves Dah toward k's dah
// ratio as Spread.add moves a class, in log terms with DahVar. It reports
// whether it learned.
func (r *Rhythm) Learn(k Keyed, target []string) bool {
	var want strings.Builder
	var between []bool
	for i, p := range target {
		for j := range len(p) {
			if i > 0 || j > 0 {
				between = append(between, j == 0)
			}
		}
		want.WriteString(p)
	}
	if strings.Join(k.Patterns(), "") != want.String() {
		return false
	}
	for i, g := range k.gaps {
		if between[i] {
			r.Between[g.after.index()].add(g.log)
		} else {
			r.Inside[g.after.index()].add(g.log)
		}
	}
	// A dah ratio of 1 or less comes from an item whose marks the decoder
	// classified against a dit that changed within it; learning it could
	// carry Dah to 1, which Validate rejects.
	if dah, ok := k.Dah(); ok && dah > 1 {
		s := Spread{Mean: math.Log(r.Dah), Var: r.DahVar}
		s.add(math.Log(dah))
		r.Dah, r.DahVar = math.Exp(s.Mean), s.Var
	}
	return true
}

// Follow moves a learned dit learnRate of the way to the dit of an answer
// the rhythm learned from.
func Follow(old, measured time.Duration) time.Duration {
	return running.Toward(old, measured, learnRate)
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
