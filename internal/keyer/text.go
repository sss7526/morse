package keyer

import (
	"math"
	"slices"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

const (
	// textCharEnd is the gap, in dits, that ends a character of running text:
	// halfway from the standard gap inside a character, 1 dit, to the one
	// between characters.
	textCharEnd = (1 + timing.CharGapDits) / 2.0
	// speedMarks is how many of the latest marks give the learner's speed.
	speedMarks = 12
	// maxDahRatio is the most a learner's dahs last over their dits. Marks
	// further apart hold a slip, such as a key that bounced or a hand that
	// rested on it.
	maxDahRatio = 5.0
	// timedChars is how many of the latest characters TextTiming times, and
	// timedGaps how many of the latest gaps after a character.
	timedChars = 12
	timedGaps  = 20
	// pauseRatio is the length, over the learner's gap between characters, from
	// which a gap is a pause to think: three times a standard word gap.
	pauseRatio = 3.0 * timing.WordGapDits / timing.CharGapDits
	// minTimedGaps is the fewest gaps that show a learner's spacing.
	minTimedGaps = 5
)

// wordRatio is the length, over the learner's gap between characters, from
// which a gap counts as one between words: the geometric mean of 1 and the
// standard ratio of the two gaps.
var wordRatio = math.Sqrt(float64(timing.WordGapDits) / timing.CharGapDits)

// TextTiming is the timing of the latest text keyed. The dah and the gaps are
// in dits, and 0 where the text shows none yet.
type TextTiming struct {
	Dit time.Duration
	Dah float64
	// Inside, Letter and Word are the gaps inside characters, between
	// characters and between words.
	Inside, Letter, Word float64
}

// textReader reads text keyed with no prompt by the standard proportions, as
// another operator would hear it, at the learner's own speed.
type textReader struct {
	decoder *decoder
	// wordEnd is the gap, in dits, that ends a word.
	wordEnd float64
	// marks holds the lengths of the latest straight key marks.
	marks []time.Duration
	// ended says that a character came before the next mark, and wordStart
	// that the character being keyed starts a word.
	ended     bool
	wordStart bool
	// chars holds the latest characters, and gaps the latest gaps after a
	// character, in the dits of the time.
	chars []Char
	gaps  []float64
}

// newTextReader returns a reader that starts from dit and ends words halfway
// between d's gaps between characters and between words.
func newTextReader(dit time.Duration, d timing.Durations) *textReader {
	dec := newDecoder(dit, Rhythm{})
	dec.charEnd = func(Element) float64 { return textCharEnd }
	return &textReader{decoder: dec, wordEnd: float64(d.CharGap+d.WordGap) / 2 / float64(d.Dit)}
}

// Down records a straight key press at at. When the silence before it already
// ended a character, Down returns that character.
func (t *textReader) Down(at time.Time) (Char, bool) {
	c, ok := t.Flush(at)
	t.startChar(at)
	t.decoder.Down(at)
	return c, ok
}

// Up records a straight key release at at. The latest marks, divided into dits
// and dahs together, then give the speed, and the elements of the character
// being keyed. The decoder's estimate moves a mark at a time and cuts each
// mark by the last one, so a learner who doubles their speed would key every
// dah under its cut.
func (t *textReader) Up(at time.Time) {
	d := t.decoder
	n := len(d.marks)
	d.Up(at)
	if len(d.marks) == n {
		return
	}
	t.marks = latest(append(t.marks, d.marks[n].Length), speedMarks)
	dit, dah, ok := divide(t.marks, d.dit)
	if !ok {
		return
	}
	d.dit = min(max(dit, minDit), maxDit)
	cut := math.Sqrt(float64(dit) * float64(dah))
	for i := range d.marks {
		d.marks[i].Element = Dit
		if float64(d.marks[i].Length) >= cut {
			d.marks[i].Element = Dah
		}
	}
}

// Add records a paddle's mark. When the silence before it already ended a
// character, Add returns that character, and the mark starts the next.
func (t *textReader) Add(m Mark) (Char, bool) {
	c, ok := t.Flush(m.Start)
	t.startChar(m.Start)
	t.decoder.Add(m)
	return c, ok
}

// Flush returns the character keyed so far once now reaches its deadline.
func (t *textReader) Flush(now time.Time) (Char, bool) {
	c, ok := t.decoder.Flush(now)
	if !ok {
		return Char{}, false
	}
	c.WordStart = t.wordStart
	t.ended = true
	t.chars = latest(append(t.chars, c), timedChars)
	return c, true
}

// Timing returns the timing of the latest characters and gaps. The cuts that
// read the text would take a learner's long gaps between characters for word
// gaps, so Letter and Word divide the gaps by the learner's own spacing. Most
// gaps after a character fall inside a word, so the one 40% of the way up the
// sorted gaps is one between characters. A pause to think counts as neither.
func (t *textReader) Timing() TextTiming {
	out := TextTiming{Dit: t.decoder.Dit()}
	var marks []Mark
	var lengths, inside []float64
	for _, c := range t.chars {
		for _, m := range c.Marks {
			marks = append(marks, m)
			lengths = append(lengths, positive(m.Length.Seconds()))
		}
		for _, g := range c.Gaps() {
			inside = append(inside, positive(g.Seconds()))
		}
	}
	if len(marks) > 0 {
		out.Dit = itemDit(marks, lengths, timing.DahDits)
	}
	out.Dah, _ = Keyed{chars: t.chars}.Dah()
	if mean, ok := geoMean(inside, func(int) bool { return true }); ok {
		out.Inside = mean / out.Dit.Seconds()
	}
	if len(t.gaps) < minTimedGaps {
		return out
	}
	typical := slices.Sorted(slices.Values(t.gaps))[(len(t.gaps)-1)*2/5]
	wordAt, pauseAt := typical*wordRatio, typical*pauseRatio
	out.Letter, _ = geoMean(t.gaps, func(i int) bool { return t.gaps[i] < wordAt })
	out.Word, _ = geoMean(t.gaps, func(i int) bool { return t.gaps[i] >= wordAt && t.gaps[i] < pauseAt })
	return out
}

// Reset forgets the text keyed so far and its timing. It keeps the learner's
// speed, and Keying.Reset resets the decoder.
func (t *textReader) Reset() {
	t.ended, t.wordStart = false, false
	t.chars, t.gaps = nil, nil
}

// startChar measures the gap before a mark at at that starts a character.
func (t *textReader) startChar(at time.Time) {
	if !t.ended {
		return
	}
	t.ended = false
	gap := positive(at.Sub(t.decoder.lastUp).Seconds()) / t.decoder.Dit().Seconds()
	t.wordStart = gap >= t.wordEnd
	t.gaps = latest(append(t.gaps, gap), timedGaps)
}

// divide returns the lengths of the dits and the dahs among marks, given the
// dit so far, or false when they show only one of the two. When the two
// lengths stand more than maxDahRatio apart, it leaves out the marks of the one
// further from dit's own dits and dahs, and divides the rest.
func divide(marks []time.Duration, dit time.Duration) (dits, dahs time.Duration, ok bool) {
	middle := dit.Seconds() * math.Sqrt(timing.DahDits)
	lengths := make([]float64, len(marks))
	for i, m := range marks {
		lengths[i] = positive(m.Seconds())
	}
	for {
		long := split(lengths, math.Sqrt(timing.DahDits), middle)
		short, anyShort := geoMean(lengths, func(i int) bool { return !long[i] })
		longer, anyLong := geoMean(lengths, func(i int) bool { return long[i] })
		if !anyShort || !anyLong {
			return 0, 0, false
		}
		if longer <= maxDahRatio*short {
			return time.Duration(short * float64(time.Second)), time.Duration(longer * float64(time.Second)), true
		}
		keepLong := middle/short > longer/middle
		var kept []float64
		for i, x := range lengths {
			if long[i] == keepLong {
				kept = append(kept, x)
			}
		}
		lengths = kept
	}
}

// latest returns the last n of xs, or all of them when there are fewer.
func latest[T any](xs []T, n int) []T { return xs[max(0, len(xs)-n):] }
