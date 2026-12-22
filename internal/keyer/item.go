package keyer

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/sss7526/morse/internal/code"
)

// gap is one silence between the marks of an item: its natural logarithm in
// the item's dits, the element before it, and whether the reading took it as
// the end of a character and of a word.
type gap struct {
	log     float64
	after   Element
	end     bool
	wordEnd bool
}

// Keyed is an item read into characters.
type Keyed struct {
	chars []Char
	// Dit is the item's own dit: the geometric mean of its dits, or of its
	// dahs over the rhythm's dah ratio when it has no dit.
	Dit  time.Duration
	gaps []gap
}

// read reads marks, in order, against the learner's dit and rhythm. A mark
// with no element is classified: the item's marks divide at the cut that
// best separates their lengths, when that cut looks more like the rhythm's
// dah ratio than like one class, and otherwise each mark is a dah when it
// reaches √dah times dit, for the rhythm's dah. A mark with an element keeps
// it. A gap ends a character when it reaches the rhythm's charEnd for the
// element before it, in the item's dits, and a word too when it reaches wordEnd.
func read(marks []Mark, dit time.Duration, r Rhythm) Keyed {
	if len(marks) == 0 {
		return Keyed{Dit: dit}
	}
	marks = slices.Clone(marks)
	lengths := make([]float64, len(marks))
	for i, m := range marks {
		lengths[i] = positive(m.Length.Seconds())
	}
	dah := r.part(DahLength).Dits
	ratio := math.Sqrt(dah)
	long := split(lengths, ratio, dit.Seconds()*ratio)
	for i := range marks {
		if marks[i].Element == 0 {
			marks[i].Element = Dit
			if long[i] {
				marks[i].Element = Dah
			}
		}
	}

	k := Keyed{Dit: itemDit(marks, lengths, dah)}
	itemDit := k.Dit.Seconds()
	start := 0
	for i := 1; i < len(marks); i++ {
		prev := marks[i-1]
		silence := marks[i].Start.Sub(prev.Start) - prev.Length
		g := gap{log: math.Log(positive(silence.Seconds()) / itemDit), after: prev.Element}
		g.end = g.log >= math.Log(r.charEnd(prev.Element))
		g.wordEnd = g.end && g.log >= math.Log(r.wordEnd(prev.Element))
		k.gaps = append(k.gaps, g)
		if g.end {
			k.chars = append(k.chars, newChar(marks[start:i]))
			start = i
		}
	}
	k.chars = append(k.chars, newChar(marks[start:]))
	return k
}

// Patterns returns the pattern of each character the reading found, in
// order.
func (k Keyed) Patterns() []string {
	out := make([]string, len(k.chars))
	for i, c := range k.chars {
		out[i] = c.Pattern
	}
	return out
}

// Words returns Patterns split into words where the gaps end one.
func (k Keyed) Words() [][]string {
	var words [][]string
	var word []string
	patterns := k.Patterns()
	for _, g := range k.gaps {
		if !g.end {
			continue
		}
		word, patterns = append(word, patterns[0]), patterns[1:]
		if g.wordEnd {
			words, word = append(words, word), nil
		}
	}
	if len(patterns) == 0 {
		return nil
	}
	return append(words, append(word, patterns...))
}

// Dah returns the item's dah length in its dits, false when it lacks dits or
// dahs.
func (k Keyed) Dah() (float64, bool) {
	var lengths []float64
	var elements []Element
	for _, c := range k.chars {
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

// Inside returns the geometric mean of the item's gaps inside characters, as
// its reading took them, in its dits. It returns false when the item has no
// such gap.
func (k Keyed) Inside() (float64, bool) {
	return k.gapMean(func(i int) bool { return !k.gaps[i].end })
}

// Between returns the geometric mean of the item's gaps between characters,
// as its reading took them, in its dits. It returns false when the item has
// no such gap.
func (k Keyed) Between() (float64, bool) {
	return k.gapMean(func(i int) bool { return k.gaps[i].end })
}

// WordGaps returns the geometric means of the item's gaps between characters
// and between words, in its dits. It returns false when k does not read as
// words, character for character, or when words lacks either gap.
func (k Keyed) WordGaps(words []code.Word) (between, word float64, ok bool) {
	target := wordPatterns(words)
	if !slices.Equal(k.Patterns(), slices.Concat(target...)) {
		return 0, 0, false
	}
	places := gapPlaces(target)
	between, ok = k.gapMean(func(i int) bool { return places[i] == betweenChars })
	if !ok {
		return 0, 0, false
	}
	word, ok = k.gapMean(func(i int) bool { return places[i] == betweenWords })
	if !ok {
		return 0, 0, false
	}
	return between, word, true
}

// done returns when the item's last character ends if no mark follows: the
// end of its last mark plus the rhythm's charEnd for that mark's element, in
// the item's dits. It returns false for an item with no mark.
func (k Keyed) done(r Rhythm) (time.Time, bool) {
	if len(k.chars) == 0 {
		return time.Time{}, false
	}
	marks := k.chars[len(k.chars)-1].Marks
	last := marks[len(marks)-1]
	wait := time.Duration(r.charEnd(last.Element) * float64(k.Dit))
	return last.Start.Add(last.Length + wait), true
}

// gapMean returns the geometric mean of the gaps whose index keep accepts, in
// the item's dits, false when it accepts none.
func (k Keyed) gapMean(keep func(int) bool) (float64, bool) {
	var logs []float64
	for i, g := range k.gaps {
		if keep(i) {
			logs = append(logs, g.log)
		}
	}
	return expMean(logs)
}

// itemReader collects the marks of one keyed item, such as a word.
type itemReader struct {
	down   bool
	downAt time.Time
	marks  []Mark
}

// Down starts a mark at at. A mark still held starts again from at.
func (r *itemReader) Down(at time.Time) {
	r.down = true
	r.downAt = at
}

// Up ends the mark in progress at at. The mark has no element until read
// classifies it. An Up with no Down changes nothing.
func (r *itemReader) Up(at time.Time) {
	if !r.down {
		return
	}
	r.down = false
	r.marks = append(r.marks, Mark{Start: r.downAt, Length: at.Sub(r.downAt)})
}

// Add records a mark whose element is known, from a paddle.
func (r *itemReader) Add(m Mark) { r.marks = append(r.marks, m) }

// Marks returns the finished marks, leaving out a mark still held.
func (r *itemReader) Marks() []Mark { return r.marks }

// Reset forgets the item, a mark still held included.
func (r *itemReader) Reset() {
	r.down = false
	r.marks = nil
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
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(values[a], values[b]) })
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

// geoMean returns the geometric mean of the values whose index keep accepts,
// false when it accepts none.
func geoMean(values []float64, keep func(int) bool) (float64, bool) {
	var logs []float64
	for i, v := range values {
		if keep(i) {
			logs = append(logs, math.Log(v))
		}
	}
	return expMean(logs)
}

// expMean returns the geometric mean of the values whose natural logarithms
// are logs, false when there are none.
func expMean(logs []float64) (float64, bool) {
	if len(logs) == 0 {
		return 0, false
	}
	return math.Exp(mean(logs)), true
}

func mean(xs []float64) float64 {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

// positive keeps a length a logarithm can take: a mark or gap the clock saw
// as zero or negative counts as a microsecond.
func positive(seconds float64) float64 { return max(seconds, 1e-6) }
