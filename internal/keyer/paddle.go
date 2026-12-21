package keyer

import (
	"fmt"
	"sync"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// sentBuffer holds more elements than any character has, so a reader that
// falls a character behind loses nothing.
const sentBuffer = 16

// tapQueue caps the elements a tapPaddle holds. A terminal without release
// events repeats a held key, and the cap stops the repeats from queuing
// seconds of elements.
const tapQueue = 8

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

// newPaddle returns the paddle keyer for kind, sending at the speed of d.
func newPaddle(kind Kind, d timing.Durations) (Paddle, error) {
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

// iambic is an iambic keyer with element memory. Holding one paddle repeats
// its element; holding both alternates dits and dahs. Every press queues its
// element until the keyer sends it, so a tap released before the keyer gets
// to it still sounds, whether it lands during an element, during the space
// after one, or while the keyer is idle.
//
// The modes differ when both paddles are squeezed and then released during
// an element: mode A stops after that element, and mode B sends one more
// element of the other kind.
type iambic struct {
	sender
	modeB bool

	down    [2]bool
	memory  [2]bool
	order   [2]uint64 // press sequence numbers, to start from the first-pressed paddle
	presses uint64
	sending bool
	current Element
	squeeze bool // both paddles were down at some point during the current element
}

func (k *iambic) Press(e Element) {
	k.mu.Lock()
	defer k.mu.Unlock()
	i := e.index()
	if k.down[i] {
		return
	}
	k.down[i] = true
	k.memory[i] = true
	k.presses++
	k.order[i] = k.presses
	if k.sending && k.down[e.other().index()] {
		k.squeeze = true
	}
}

func (k *iambic) Release(e Element) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.down[e.index()] = false
}

func (k *iambic) Next() (time.Duration, time.Duration, bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	e, ok := k.choose()
	k.sending = ok
	if !ok {
		k.squeeze = false
		return 0, 0, false
	}
	k.current = e
	k.memory[e.index()] = false
	k.squeeze = k.down[0] && k.down[1]
	return k.emit(e)
}

func (k *iambic) Reset() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.down = [2]bool{}
	k.memory = [2]bool{}
	k.squeeze = false
}

func (k *iambic) choose() (Element, bool) {
	if !k.sending {
		switch {
		case k.wants(Dit) && k.wants(Dah):
			if k.order[Dah.index()] < k.order[Dit.index()] {
				return Dah, true
			}
			return Dit, true
		case k.wants(Dit):
			return Dit, true
		case k.wants(Dah):
			return Dah, true
		}
		return 0, false
	}
	other := k.current.other()
	switch {
	case k.wants(other), k.modeB && k.squeeze:
		return other, true
	case k.wants(k.current):
		return k.current, true
	}
	return 0, false
}

func (k *iambic) wants(e Element) bool {
	return k.down[e.index()] || k.memory[e.index()]
}

// tapPaddle sends one element per press, in press order, at the set speed.
// It ignores releases, so it works on terminals that report presses only.
type tapPaddle struct {
	sender
	queue []Element
}

func (t *tapPaddle) Press(e Element) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.queue) < tapQueue {
		t.queue = append(t.queue, e)
	}
}

func (t *tapPaddle) Release(Element) {}

func (t *tapPaddle) Next() (time.Duration, time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.queue) == 0 {
		return 0, 0, false
	}
	e := t.queue[0]
	t.queue = t.queue[1:]
	return t.emit(e)
}

func (t *tapPaddle) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.queue = nil
}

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
