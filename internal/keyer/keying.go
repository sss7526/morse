package keyer

import (
	"fmt"
	"maps"
	"time"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/timing"
)

// Reading says what a Keying reads its marks into.
type Reading int

const (
	// ReadChars decodes one character at a time, for a prompt of one.
	ReadChars Reading = iota
	// ReadItems collects a whole item, such as a word, which Item reads.
	ReadItems
	// ReadText decodes running text with no prompt, by the standard
	// proportions in place of the learned rhythm, and learns nothing.
	ReadText
)

// Keying reads the keying of one Send session and learns the learner's
// timing from it into a Profile. Its Reading says what it reads.
type Keying struct {
	kind      Kind
	durations timing.Durations
	profile   Profile
	paddle    Paddle // nil for a straight key
	// Each Keying has a decoder for ReadChars, a reader for ReadItems, or for
	// ReadText a text and its decoder.
	decoder *decoder
	reader  *itemReader
	text    *textReader
	// dit is the dit Item reads against: the straight key's learned dit or
	// the set speed's.
	dit    time.Duration
	rhythm Rhythm
}

// NewKeying starts the keying of a Send session on keyer kind at the speed
// d, learning into p. A straight key starts from p's dit, or from d's when
// p has none; a paddle keys at d's. Characters end where p's rhythm for
// kind ends them, or the textbook rhythm when p has none. ReadText ends them,
// and words, by d's gaps.
func NewKeying(kind Kind, d timing.Durations, p Profile, reading Reading) (*Keying, error) {
	k := &Keying{kind: kind, durations: d, profile: p, dit: d.Dit, rhythm: Rhythm{}}
	if h := p[kind]; h != nil {
		maps.Copy(k.rhythm, h.Rhythm)
		if h.Dit > 0 {
			k.dit = h.Dit
		}
	}
	if kind != Straight {
		paddle, err := newPaddle(kind, d)
		if err != nil {
			return nil, err
		}
		k.paddle = paddle
	}
	switch reading {
	case ReadChars:
		k.decoder = newDecoder(k.dit, k.rhythm)
	case ReadItems:
		k.reader = &itemReader{}
	case ReadText:
		k.text = newTextReader(k.dit, d)
		k.decoder = k.text.decoder
	}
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
	switch {
	case k.reader != nil:
		k.reader.Down(at)
		return Char{}, false
	case k.text != nil:
		return k.text.Down(at)
	}
	return k.decoder.Down(at)
}

// Up records a straight key release at at.
func (k *Keying) Up(at time.Time) {
	switch {
	case k.reader != nil:
		k.reader.Up(at)
	case k.text != nil:
		k.text.Up(at)
	default:
		k.decoder.Up(at)
	}
}

// Element records an element the paddle started at at, a mark as long as
// the set speed makes it. When the silence before it already ended a
// character, Element returns that character, and the element starts the next.
func (k *Keying) Element(e Element, at time.Time) (Char, bool) {
	m := Mark{Element: e, Start: at, Length: k.durations.Mark(e == Dah)}
	switch {
	case k.reader != nil:
		k.reader.Add(m)
		return Char{}, false
	case k.text != nil:
		return k.text.Add(m)
	}
	return k.decoder.Add(m)
}

// Deadline returns when the character, or the item's last character, ends
// if no key goes down. It returns false while the key is down or before the
// first mark.
func (k *Keying) Deadline() (time.Time, bool) {
	if k.reader == nil {
		return k.decoder.Deadline()
	}
	if k.reader.down {
		return time.Time{}, false
	}
	return k.Item().done(k.rhythm)
}

// Flush returns the character keyed so far once now reaches its deadline.
// ReadItems ends its item by Deadline and Item instead.
func (k *Keying) Flush(now time.Time) (Char, bool) {
	switch {
	case k.reader != nil:
		return Char{}, false
	case k.text != nil:
		return k.text.Flush(now)
	}
	return k.decoder.Flush(now)
}

// Partial returns the pattern of the character being keyed, or "" before its
// first mark ends and for ReadItems.
func (k *Keying) Partial() string {
	if k.decoder == nil {
		return ""
	}
	return newChar(k.decoder.marks).Pattern
}

// Timing returns the timing of the latest text of a ReadText Keying.
func (k *Keying) Timing() TextTiming {
	if k.text == nil {
		return TextTiming{}
	}
	return k.text.Timing()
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
// pattern, the character asked for. The learned rhythm then reads the
// characters that follow. A straight key keeps the decoder's dit estimate,
// which follows every mark keyed. It returns c as read, for its timing.
func (k *Keying) LearnChar(c Char, pattern string) Keyed {
	keyed := read(c.Marks, k.decoder.Dit(), k.rhythm)
	k.learn(keyed, [][]string{{pattern}})
	if k.kind == Straight {
		k.hand().Dit = k.decoder.Dit()
	}
	return keyed
}

// LearnItem learns the rhythm from keyed, an item Item returned, when it
// keys words, the item asked for. A straight key's dit then moves part
// of the way toward the item's own, so one item read wrong moves it little.
func (k *Keying) LearnItem(keyed Keyed, words []code.Word) {
	if k.learn(keyed, wordPatterns(words)) && k.kind == Straight {
		k.dit = follow(k.dit, keyed.Dit)
		k.hand().Dit = k.dit
	}
}

// Reset forgets the keying of the current prompt: a partial character or
// item, the text, a key held, and the paddle's queued elements. It keeps what the
// session learned.
func (k *Keying) Reset() {
	if k.decoder != nil {
		k.decoder.Reset()
	}
	if k.reader != nil {
		k.reader.Reset()
	}
	if k.text != nil {
		k.text.Reset()
	}
	if k.paddle != nil {
		k.paddle.Reset()
	}
}

// learn teaches the rhythm from keyed and keeps it in the profile when it
// learned. A paddle's keyer sends every dah at timing.DahDits, so a paddle
// learns no dah length.
func (k *Keying) learn(keyed Keyed, target [][]string) bool {
	if !k.rhythm.learn(keyed, target) {
		return false
	}
	if k.kind != Straight {
		delete(k.rhythm, DahLength)
	}
	k.hand().Rhythm = maps.Clone(k.rhythm)
	return true
}

// hand returns the profile's entry for the session's keyer, adding it when
// the profile has none.
func (k *Keying) hand() *Hand {
	h := k.profile[k.kind]
	if h == nil {
		h = &Hand{}
		k.profile[k.kind] = h
	}
	return h
}

// Profile holds what keying learns about a learner between sessions, for
// each keyer they have used.
type Profile map[Kind]*Hand

// Hand is a learner's keying on one keyer.
type Hand struct {
	// Dit is the learner's dit length on a straight key, as the Send drills
	// last estimated it. It is zero before the first estimate, and for a
	// paddle, whose keyer times the dits.
	Dit time.Duration
	// Rhythm holds the parts the Send drills learned.
	Rhythm Rhythm
}

// Validate checks that every entry belongs to a keyer, that no dit is
// negative, and that every rhythm is one the drills can learn.
func (p Profile) Validate() error {
	for kind, h := range p {
		if _, err := ParseKind(string(kind)); err != nil {
			return err
		}
		if h == nil {
			return fmt.Errorf("keyer: %s has no keying", kind)
		}
		if h.Dit < 0 {
			return fmt.Errorf("keyer: %s dit %v is negative", kind, h.Dit)
		}
		if err := h.Rhythm.validate(); err != nil {
			return fmt.Errorf("%s: %w", kind, err)
		}
	}
	return nil
}

// wordPatterns returns the patterns of each word's characters.
func wordPatterns(words []code.Word) [][]string {
	out := make([][]string, len(words))
	for i, w := range words {
		out[i] = w.Patterns()
	}
	return out
}
