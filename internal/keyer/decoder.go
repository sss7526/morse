package keyer

import (
	"strings"
	"time"
)

const (
	// A mark at least dahUnits dits long is a dah: the midpoint between a
	// dit (1) and a dah (3).
	dahUnits = 2
	// CharGap is the silence, in dits, that ends a character in a stream of
	// characters: the midpoint between the element gap (1) and the character
	// gap (3).
	CharGap = 2
	// adaptWeight is the share each mark takes in the dit estimate.
	adaptWeight = 0.25
	minDit      = 20 * time.Millisecond  // 60 WPM
	maxDit      = 400 * time.Millisecond // 3 WPM
)

// Mark is one key-down interval. A zero Element marks a straight key mark
// that Read has yet to classify.
type Mark struct {
	Element Element
	Start   time.Time
	Length  time.Duration
}

// Char is one decoded character and the timing it was keyed with.
type Char struct {
	Pattern string
	Marks   []Mark
	// Dit is the decoder's dit estimate when the character ended.
	Dit time.Duration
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

// MeanDit and MeanDah return the average dit and dah length, or zero for an
// element the character lacks.
func (c Char) MeanDit() time.Duration { return c.mean(Dit) }
func (c Char) MeanDah() time.Duration { return c.mean(Dah) }

func (c Char) mean(e Element) time.Duration {
	var sum time.Duration
	n := 0
	for _, m := range c.Marks {
		if m.Element == e {
			sum += m.Length
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return sum / time.Duration(n)
}

// Decoder turns key-down and key-up times into characters. It classifies a
// mark by comparing its length with a dit estimate, and ends a character
// after a silence of a set number of dits. An adaptive decoder moves the
// estimate toward each mark it reads, so it follows the keyer's speed.
type Decoder struct {
	dit time.Duration
	// charGaps holds the silence, in dits, that ends a character after a
	// dit and after a dah.
	charGaps [2]float64
	adapt    bool
	down     bool
	downAt   time.Time
	lastUp   time.Time
	marks    []Mark
}

// NewDecoder returns a decoder that starts from dit and ends a character
// after a silence of charGap dits.
func NewDecoder(dit time.Duration, charGap float64, adapt bool) *Decoder {
	return &Decoder{dit: min(max(dit, minDit), maxDit), charGaps: [2]float64{charGap, charGap}, adapt: adapt}
}

// SetCharGaps sets the silence, in dits, that ends a character after a dit
// and after a dah.
func (d *Decoder) SetCharGaps(afterDit, afterDah float64) {
	d.charGaps = [2]float64{afterDit, afterDah}
}

// Dit returns the current dit estimate.
func (d *Decoder) Dit() time.Duration { return d.dit }

// Down records a key-down at at. When the silence before it already ended a
// character, Down returns that character.
func (d *Decoder) Down(at time.Time) (Char, bool) {
	c, ok := d.Flush(at)
	d.down = true
	d.downAt = at
	return c, ok
}

// Up records a key-up at at. An Up with no Down before it changes nothing.
func (d *Decoder) Up(at time.Time) {
	if !d.down {
		return
	}
	d.down = false
	length := at.Sub(d.downAt)
	e := Dit
	if length >= dahUnits*d.dit {
		e = Dah
	}
	d.marks = append(d.marks, Mark{Element: e, Start: d.downAt, Length: length})
	d.lastUp = at
	if !d.adapt {
		return
	}
	sample := length
	if e == Dah {
		sample /= 3
	}
	sample = min(max(sample, d.dit/2), 2*d.dit)
	d.dit += time.Duration(adaptWeight * float64(sample-d.dit))
	d.dit = min(max(d.dit, minDit), maxDit)
}

// Deadline returns when the current character ends if the key stays up. It
// returns false while the key is down or before the first mark.
func (d *Decoder) Deadline() (time.Time, bool) {
	if d.down || len(d.marks) == 0 {
		return time.Time{}, false
	}
	gap := d.charGaps[d.marks[len(d.marks)-1].Element.index()]
	return d.lastUp.Add(time.Duration(gap * float64(d.dit))), true
}

// Flush returns the current character once now reaches its deadline.
func (d *Decoder) Flush(now time.Time) (Char, bool) {
	end, ok := d.Deadline()
	if !ok || now.Before(end) {
		return Char{}, false
	}
	var p strings.Builder
	for _, m := range d.marks {
		p.WriteByte(byte(m.Element))
	}
	c := Char{Pattern: p.String(), Marks: d.marks, Dit: d.dit}
	d.marks = nil
	return c, true
}

// Reset forgets the key state and any partial character. It keeps the dit
// estimate.
func (d *Decoder) Reset() {
	d.down = false
	d.marks = nil
}
