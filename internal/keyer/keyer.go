// Package keyer turns key and paddle presses into Morse elements and decodes
// keyed timing into characters.
//
// A paddle keyer (iambic or tapPaddle) sends elements at a set speed. The
// audio synthesizer calls its Next method on the synthesizer's sample clock,
// so element lengths stay exact whatever the timing of the key events. A
// straight key has no keyer: the key itself sounds the sidetone, and a
// Decoder reads its timing. A Keying runs a Send session's keying on either,
// and learns the learner's dit and rhythm into a Profile.
package keyer

import (
	"fmt"
	"sync"
	"time"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/enum"
	"github.com/sss7526/morse/internal/timing"
)

// Element is one Morse element, written as in code patterns.
type Element byte

const (
	Dit Element = code.Dit
	Dah Element = code.Dah
)

func (e Element) other() Element {
	if e == Dit {
		return Dah
	}
	return Dit
}

func (e Element) index() int {
	if e == Dah {
		return 1
	}
	return 0
}

// Kind is a way of keying.
type Kind string

const (
	Straight Kind = "straight"
	IambicA  Kind = "iambic-a"
	IambicB  Kind = "iambic-b"
	Tap      Kind = "tap"
)

// Kinds lists every kind in menu order.
var Kinds = []Kind{Straight, IambicA, IambicB, Tap}

// ParseKind returns the kind named s.
func ParseKind(s string) (Kind, error) {
	k, err := enum.Parse("keyer", s, Kinds)
	if err != nil {
		return "", fmt.Errorf("keyer: %w", err)
	}
	return k, nil
}

// NeedsReleases reports whether the kind needs key release events: a straight
// key times each press, and an iambic keyer keeps sending while a paddle is
// held.
func (k Kind) NeedsReleases() bool {
	return k != Tap
}

// Label returns the kind's display name.
func (k Kind) Label() string {
	switch k {
	case Straight:
		return "straight key"
	case IambicA:
		return "iambic A"
	case IambicB:
		return "iambic B"
	case Tap:
		return "tap paddle"
	}
	return string(k)
}

// Paddle is a keyer driven by a dit paddle and a dah paddle. Press and
// Release run on the input goroutine, Next on the audio goroutine.
type Paddle interface {
	Press(Element)
	Release(Element)
	// Next returns the next element's mark and the space after it, or false
	// when no element is due. Each element it returns is also delivered on
	// Sent.
	Next() (mark, space time.Duration, ok bool)
	// Sent delivers each element as Next starts it. A full channel drops
	// elements, and Close closes it.
	Sent() <-chan Element
	// Reset releases both paddles and forgets pending elements. An element
	// already started finishes.
	Reset()
	Close()
}

// NewPaddle returns the paddle keyer for kind, sending at the speed of d.
func NewPaddle(kind Kind, d timing.Durations) (Paddle, error) {
	switch kind {
	case IambicA:
		return &iambic{sender: newSender(d)}, nil
	case IambicB:
		return &iambic{sender: newSender(d), modeB: true}, nil
	case Tap:
		return &tapPaddle{sender: newSender(d)}, nil
	}
	return nil, fmt.Errorf("keyer: %s is not a paddle keyer", kind.Label())
}

// sentBuffer holds more elements than any character has, so a reader that
// falls a character behind loses nothing.
const sentBuffer = 16

// sender holds what both paddle keyers share. Its methods expect the
// embedding keyer's lock to be held.
type sender struct {
	mu     sync.Mutex
	d      timing.Durations
	sent   chan Element
	closed bool
}

func newSender(d timing.Durations) sender {
	return sender{d: d, sent: make(chan Element, sentBuffer)}
}

func (s *sender) Sent() <-chan Element { return s.sent }

func (s *sender) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.sent)
	}
}

func (s *sender) emit(e Element) (time.Duration, time.Duration, bool) {
	if !s.closed {
		select {
		case s.sent <- e:
		default:
		}
	}
	return s.d.Mark(e == Dah), s.d.ElementGap, true
}
