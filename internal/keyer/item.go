package keyer

import (
	"math"
	"slices"
	"strings"
	"time"
)

// ItemReader collects the marks of one keyed item, such as a word.
type ItemReader struct {
	down   bool
	downAt time.Time
	marks  []Mark
}

// Down records a key-down at at.
func (r *ItemReader) Down(at time.Time) {
	r.down = true
	r.downAt = at
}

// Up ends the mark in progress at at. The mark has no element until Read
// classifies it. An Up with no Down changes nothing.
func (r *ItemReader) Up(at time.Time) {
	if !r.down {
		return
	}
	r.down = false
	r.marks = append(r.marks, Mark{Start: r.downAt, Length: at.Sub(r.downAt)})
}

// Add records a mark whose element is known, from a paddle.
func (r *ItemReader) Add(m Mark) { r.marks = append(r.marks, m) }

// Marks returns the finished marks, leaving out a mark still held.
func (r *ItemReader) Marks() []Mark { return r.marks }

// Held reports whether the key is down.
func (r *ItemReader) Held() bool { return r.down }

// Reset forgets the item.
func (r *ItemReader) Reset() {
	r.down = false
	r.marks = nil
}

// gap is one silence between the marks of an item: its natural logarithm in
// the item's dits, and the element before it.
type gap struct {
	log   float64
	after Element
}

// Keyed is an item read into characters.
type Keyed struct {
	Chars []Char
	// Dit is the item's own dit: the geometric mean of its dits, or of its
	// dahs over the rhythm's dah ratio when it has no dit.
	Dit  time.Duration
	gaps []gap
	// ends marks the gaps the reading took as the end of a character.
	ends []bool
}

// Read reads marks, in order, against the learner's dit and rhythm. A mark
// with no element is classified: the item's marks divide at the cut that
// best separates their lengths, when that cut looks more like the rhythm's
// dah ratio than like one class, and otherwise each mark is a dah when it
// reaches √Dah times dit. A mark with an element keeps it. A gap ends a
// character when it reaches the rhythm's CharEnd for the element before it,
// in the item's dits.
func Read(marks []Mark, dit time.Duration, r Rhythm) Keyed {
	if len(marks) == 0 {
		return Keyed{Dit: dit}
	}
	marks = slices.Clone(marks)
	lengths := make([]float64, len(marks))
	for i, m := range marks {
		lengths[i] = positive(m.Length.Seconds())
	}
	ratio := math.Sqrt(r.Dah)
	long := split(lengths, ratio, dit.Seconds()*ratio)
	for i := range marks {
		if marks[i].Element == 0 {
			marks[i].Element = Dit
			if long[i] {
				marks[i].Element = Dah
			}
		}
	}

	k := Keyed{Dit: itemDit(marks, lengths, r.Dah)}
	itemDit := k.Dit.Seconds()
	start := 0
	for i := 1; i < len(marks); i++ {
		prev := marks[i-1]
		silence := marks[i].Start.Sub(prev.Start) - prev.Length
		g := gap{log: math.Log(positive(silence.Seconds()) / itemDit), after: prev.Element}
		end := g.log >= math.Log(r.CharEnd(prev.Element))
		k.gaps = append(k.gaps, g)
		k.ends = append(k.ends, end)
		if end {
			k.Chars = append(k.Chars, newChar(marks[start:i], k.Dit))
			start = i
		}
	}
	k.Chars = append(k.Chars, newChar(marks[start:], k.Dit))
	return k
}

func newChar(marks []Mark, dit time.Duration) Char {
	var p strings.Builder
	for _, m := range marks {
		p.WriteByte(byte(m.Element))
	}
	return Char{Pattern: p.String(), Marks: marks, Dit: dit}
}

// itemDit returns the geometric mean of the dits, or of the dahs over dah
// when there is no dit.
func itemDit(marks []Mark, lengths []float64, dah float64) time.Duration {
	dits, ok := geoMean(lengths, func(i int) bool { return marks[i].Element == Dit })
	if !ok {
		dahs, _ := geoMean(lengths, func(i int) bool { return marks[i].Element == Dah })
		dits = dahs / dah
	}
	return time.Duration(dits * float64(time.Second))
}

// split reports which values are long. It divides the values at the cut that
// best separates their logarithms (Otsu's method), and keeps that cut when
// the long side's geometric mean is at least minRatio times the short side's.
// Otherwise a value is long when it reaches boundary.
func split(values []float64, minRatio, boundary float64) []bool {
	long := make([]bool, len(values))
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case values[a] < values[b]:
			return -1
		case values[a] > values[b]:
			return 1
		}
		return 0
	})
	logs := make([]float64, len(values))
	for i, j := range order {
		logs[i] = math.Log(values[j])
	}
	best, cut := 0.0, 0
	var short, longMean float64
	for c := 1; c < len(logs); c++ {
		a, b := mean(logs[:c]), mean(logs[c:])
		score := float64(c) * float64(len(logs)-c) * (b - a) * (b - a)
		if score > best {
			best, cut, short, longMean = score, c, a, b
		}
	}
	if cut > 0 && math.Exp(longMean-short) >= minRatio {
		for i, j := range order {
			long[j] = i >= cut
		}
		return long
	}
	for i, v := range values {
		long[i] = v >= boundary
	}
	return long
}

func mean(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// geoMean returns the geometric mean of the values whose index keep accepts,
// false when it accepts none.
func geoMean(values []float64, keep func(int) bool) (float64, bool) {
	sum, n := 0.0, 0
	for i, v := range values {
		if keep(i) {
			sum += math.Log(v)
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return math.Exp(sum / float64(n)), true
}

// positive keeps a length a logarithm can take: a mark or gap the clock saw
// as zero or negative counts as a microsecond.
func positive(seconds float64) float64 { return max(seconds, 1e-6) }

// Patterns returns each character's pattern.
func (k Keyed) Patterns() []string {
	out := make([]string, len(k.Chars))
	for i, c := range k.Chars {
		out[i] = c.Pattern
	}
	return out
}

// Dah returns the item's dah length in its dits, false when it lacks dits or
// dahs.
func (k Keyed) Dah() (float64, bool) {
	var lengths []float64
	var elements []Element
	for _, c := range k.Chars {
		for _, m := range c.Marks {
			lengths = append(lengths, positive(m.Length.Seconds()))
			elements = append(elements, m.Element)
		}
	}
	dits, ok := geoMean(lengths, func(i int) bool { return elements[i] == Dit })
	if !ok {
		return 0, false
	}
	dahs, ok := geoMean(lengths, func(i int) bool { return elements[i] == Dah })
	if !ok {
		return 0, false
	}
	return dahs / dits, true
}

// Inside and Between return the geometric mean of the item's gaps inside and
// between characters, as its reading took them, in its dits. They return
// false when the item has no such gap.
func (k Keyed) Inside() (float64, bool)  { return k.gapMean(false) }
func (k Keyed) Between() (float64, bool) { return k.gapMean(true) }

func (k Keyed) gapMean(ends bool) (float64, bool) {
	sum, n := 0.0, 0
	for i, g := range k.gaps {
		if k.ends[i] == ends {
			sum += g.log
			n++
		}
	}
	if n == 0 {
		return 0, false
	}
	return math.Exp(sum / float64(n)), true
}

// Done returns when the item's last character ends if no mark follows: the
// end of its last mark plus the rhythm's CharEnd for that mark's element, in
// the item's dits. It returns false for an item with no mark.
func (k Keyed) Done(r Rhythm) (time.Time, bool) {
	if len(k.Chars) == 0 {
		return time.Time{}, false
	}
	marks := k.Chars[len(k.Chars)-1].Marks
	last := marks[len(marks)-1]
	wait := time.Duration(r.CharEnd(last.Element) * float64(k.Dit))
	return last.Start.Add(last.Length + wait), true
}
