package keyer

import (
	"fmt"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// Keying reads the keying of one Send session and learns the learner's
// timing from it into a Profile. It decodes one character at a time, or
// for a sequence collects a whole item, which Item reads.
type Keying struct {
	kind      Kind
	durations timing.Durations
	profile   *Profile
	paddle    Paddle // nil for a straight key
	// Each Keying has a decoder or a reader, as its session keys characters
	// or sequences.
	decoder *decoder
	reader  *itemReader
	// dit is the dit Item reads against: the straight key's learned dit or
	// the set speed's.
	dit    time.Duration
	rhythm Rhythm
}

// NewKeying starts the keying of a Send session on keyer kind at the speed
// d, learning into p. A straight key starts from p's dit, or from d's when
// p has none; a paddle keys at d's. Characters end where p's rhythm for
// kind ends them, or the textbook rhythm when p has none.
func NewKeying(kind Kind, d timing.Durations, p *Profile, sequence bool) (*Keying, error) {
	k := &Keying{kind: kind, durations: d, profile: p, dit: d.Dit, rhythm: Textbook()}
	if r, ok := p.Rhythms[kind]; ok {
		k.rhythm = r
	}
	if kind == Straight && p.StraightDit > 0 {
		k.dit = p.StraightDit
	}
	if kind != Straight {
		paddle, err := newPaddle(kind, d)
		if err != nil {
			return nil, err
		}
		k.paddle = paddle
	}
	if sequence {
		k.reader = &itemReader{}
		return k, nil
	}
	k.decoder = newDecoder(k.dit, timing.CharGapDits, kind == Straight)
	k.setCharGaps()
	return k, nil
}

// Kind returns the keyer the session keys on.
func (k *Keying) Kind() Kind { return k.kind }

// Paddle returns the paddle that sends the session's elements, or nil for a
// straight key.
func (k *Keying) Paddle() Paddle { return k.paddle }

// Down records a straight key press at at. When the silence before it
// already ended a character, Down returns that character.
func (k *Keying) Down(at time.Time) (Char, bool) {
	if k.reader != nil {
		k.reader.Down(at)
		return Char{}, false
	}
	return k.decoder.Down(at)
}

// Up records a straight key release at at.
func (k *Keying) Up(at time.Time) {
	if k.reader != nil {
		k.reader.Up(at)
		return
	}
	k.decoder.Up(at)
}

// Element records an element the paddle started at at, a mark as long as
// the set speed makes it. When the silence before it already ended a
// character, Element returns that character and leaves the element out.
func (k *Keying) Element(e Element, at time.Time) (Char, bool) {
	length := k.durations.Mark(e == Dah)
	if k.reader != nil {
		k.reader.Add(Mark{Element: e, Start: at, Length: length})
		return Char{}, false
	}
	if c, ok := k.decoder.Down(at); ok {
		return c, true
	}
	k.decoder.Up(at.Add(length))
	return Char{}, false
}

// Deadline returns when the character, or the item's last character, ends
// if no key goes down. It returns false while the key is down or before the
// first mark.
func (k *Keying) Deadline() (time.Time, bool) {
	if k.reader != nil {
		return k.Item().done(k.rhythm)
	}
	return k.decoder.Deadline()
}

// Flush returns the character keyed so far once now reaches its deadline.
// A sequence ends its item by Deadline and Item instead.
func (k *Keying) Flush(now time.Time) (Char, bool) {
	if k.decoder == nil {
		return Char{}, false
	}
	return k.decoder.Flush(now)
}

// Item reads the item keyed so far, leaving out a mark still held.
func (k *Keying) Item() Keyed {
	if k.reader == nil {
		return Keyed{}
	}
	return read(k.reader.Marks(), k.dit, k.rhythm)
}

// MarkCount returns how many marks the item keyed so far holds.
func (k *Keying) MarkCount() int {
	if k.reader == nil {
		return 0
	}
	return len(k.reader.Marks())
}

// LearnChar reads c, a character Down, Element or Flush returned in a
// session of characters, and learns the rhythm from it when it keys
// pattern, the character asked for.
// The learned rhythm then ends the characters that follow. A straight key
// keeps the decoder's dit estimate, which follows every mark keyed. It
// returns c as read, for its timing.
func (k *Keying) LearnChar(c Char, pattern string) Keyed {
	keyed := read(c.Marks, c.dit, k.rhythm)
	if k.learn(keyed, []string{pattern}) {
		k.setCharGaps()
	}
	if k.kind == Straight {
		k.profile.StraightDit = k.decoder.Dit()
	}
	return keyed
}

// LearnItem learns the rhythm from keyed, an item Item returned, when it
// keys patterns, the item asked for. A straight key's dit then moves part
// of the way toward the item's own, so one item read wrong moves it little.
func (k *Keying) LearnItem(keyed Keyed, patterns []string) {
	if k.learn(keyed, patterns) && k.kind == Straight {
		k.dit = follow(k.dit, keyed.Dit)
		k.profile.StraightDit = k.dit
	}
}

// Reset forgets the keying of the current prompt: a partial character or
// item, a key held, and the paddle's queued elements. It keeps what the
// session learned.
func (k *Keying) Reset() {
	if k.decoder != nil {
		k.decoder.Reset()
	}
	if k.reader != nil {
		k.reader.Reset()
	}
	if k.paddle != nil {
		k.paddle.Reset()
	}
}

func (k *Keying) setCharGaps() {
	k.decoder.SetCharGaps(k.rhythm.loneCharEnd(Dit), k.rhythm.loneCharEnd(Dah))
}

// learn teaches the rhythm from keyed and keeps it in the profile when it
// learned.
func (k *Keying) learn(keyed Keyed, target []string) bool {
	if !k.rhythm.learn(keyed, target) {
		return false
	}
	if k.profile.Rhythms == nil {
		k.profile.Rhythms = map[Kind]Rhythm{}
	}
	k.profile.Rhythms[k.kind] = k.rhythm
	return true
}

// Profile holds what keying learns about a learner between sessions.
type Profile struct {
	// StraightDit is the learner's dit length on a straight key, as the
	// Send drills last estimated it. Zero means no estimate yet.
	StraightDit time.Duration `json:"straight_dit,omitempty"`
	// Rhythms holds the rhythm the Send drills learned for each keyer.
	Rhythms map[Kind]Rhythm `json:"rhythms,omitempty"`
}

// Validate checks that the straight key dit is not negative and that every
// rhythm belongs to a keyer and is valid.
func (p *Profile) Validate() error {
	if p.StraightDit < 0 {
		return fmt.Errorf("straight key dit %v is negative", p.StraightDit)
	}
	for kind, rhythm := range p.Rhythms {
		if _, err := ParseKind(string(kind)); err != nil {
			return fmt.Errorf("rhythm: %w", err)
		}
		if err := rhythm.validate(); err != nil {
			return fmt.Errorf("%s rhythm: %w", kind, err)
		}
	}
	return nil
}
