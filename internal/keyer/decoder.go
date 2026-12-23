package keyer

import (
	"math"
	"strings"
	"time"
)

const (
	// adaptWeight is the share each mark takes in the dit estimate.
	adaptWeight = 0.25
	minDit      = 20 * time.Millisecond  // 60 WPM
	maxDit      = 400 * time.Millisecond // 3 WPM
)

// Mark is one key-down interval. A zero Element marks a straight key mark
// that read has yet to classify.
type Mark struct {
	Element Element
	Start   time.Time
	Length  time.Duration
}

// decoder turns key-down and key-up times into characters keyed one at a
// time. A mark is a dah when it reaches √dah times its dit estimate, for the
// rhythm's dah, as read classifies a lone mark. A character ends after the
// silence charEnd gives. Each mark it classifies moves the
// estimate, so it follows the learner's speed. A mark from a paddle brings its
// element, and leaves the estimate at the speed the paddle keys at.
type decoder struct {
	dit time.Duration
	// rhythm is the Keying's own, so what the Keying learns applies to the
	// next mark.
	rhythm Rhythm
	// charEnd returns the gap, in dits, that ends a character after a mark of
	// the given element.
	charEnd func(Element) float64
	down    bool
	downAt  time.Time
	lastUp  time.Time
	marks   []Mark
}

// newDecoder returns a decoder that starts from dit, reads by rhythm, and ends
// a character at the rhythm's loneCharEnd.
func newDecoder(dit time.Duration, rhythm Rhythm) *decoder {
	return &decoder{dit: dit, rhythm: rhythm, charEnd: rhythm.loneCharEnd}
}

// Dit returns the current dit estimate.
func (d *decoder) Dit() time.Duration { return d.dit }

// Down records a key-down at at. When the silence before it already ended a
// character, Down returns that character.
func (d *decoder) Down(at time.Time) (Char, bool) {
	c, ok := d.Flush(at)
	d.down = true
	d.downAt = at
	return c, ok
}

// Up records a key-up at at. An Up with no Down before it changes nothing.
func (d *decoder) Up(at time.Time) {
	if !d.down {
		return
	}
	d.down = false
	length := at.Sub(d.downAt)
	dah := d.rhythm.part(DahLength).Dits
	e := Dit
	if float64(length) >= math.Sqrt(dah)*float64(d.dit) {
		e = Dah
	}
	d.marks = append(d.marks, Mark{Element: e, Start: d.downAt, Length: length})
	d.lastUp = at
	sample := length
	if e == Dah {
		sample = time.Duration(float64(length) / dah)
	}
	sample = min(max(sample, d.dit/2), 2*d.dit)
	d.dit = toward(d.dit, sample, adaptWeight)
	d.dit = min(max(d.dit, minDit), maxDit)
}

// Add records a mark whose element is known, from a paddle. When the silence
// before it already ended a character, Add returns that character, and the
// mark starts the next.
func (d *decoder) Add(m Mark) (Char, bool) {
	c, ok := d.Flush(m.Start)
	d.marks = append(d.marks, m)
	d.lastUp = m.Start.Add(m.Length)
	return c, ok
}

// Deadline returns when the current character ends if the key stays up. It
// returns false while the key is down or before the first mark.
func (d *decoder) Deadline() (time.Time, bool) {
	if d.down || len(d.marks) == 0 {
		return time.Time{}, false
	}
	gap := d.charEnd(d.marks[len(d.marks)-1].Element)
	return d.lastUp.Add(time.Duration(gap * float64(d.dit))), true
}

// Flush returns the current character once now reaches its deadline.
func (d *decoder) Flush(now time.Time) (Char, bool) {
	end, ok := d.Deadline()
	if !ok || now.Before(end) {
		return Char{}, false
	}
	c := newChar(d.marks)
	d.marks = nil
	return c, true
}

// Reset forgets the key state and any partial character. It keeps the dit
// estimate.
func (d *decoder) Reset() {
	d.down = false
	d.marks = nil
}

// Char is one decoded character and the timing it was keyed with.
type Char struct {
	Pattern string
	Marks   []Mark
	// WordStart says that the silence before the character ended a word. Only
	// ReadText sets it.
	WordStart bool
}

func newChar(marks []Mark) Char {
	var p strings.Builder
	for _, m := range marks {
		p.WriteByte(byte(m.Element))
	}
	return Char{Pattern: p.String(), Marks: marks}
}

// Gaps returns the silences between consecutive marks.
func (c Char) Gaps() []time.Duration {
	if len(c.Marks) < 2 {
		return nil
	}
	gaps := make([]time.Duration, len(c.Marks)-1)
	for i := range gaps {
		gaps[i] = c.Marks[i+1].Start.Sub(c.Marks[i].Start) - c.Marks[i].Length
	}
	return gaps
}
