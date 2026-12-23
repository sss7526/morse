package diag

import (
	"slices"
	"sync"
	"time"

	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// paddleEvents is the most presses, and the most elements, a Paddle holds,
// several times what a phrase takes. It allocates them at the start, so the
// audio goroutine never does.
const paddleEvents = 1024

// Paddle passes presses to an iambic paddle and records them with the elements
// the paddle sends. Its lock covers each call it passes on, so the record keeps
// the order the paddle saw.
type Paddle struct {
	keyer.Paddle
	kind      keyer.Kind
	durations timing.Durations
	now       func() time.Time

	mu      sync.Mutex
	presses []press
	sent    []element
	// idle is whether the paddle has stopped sending.
	idle bool
	// gaps holds the time from each press or release to the next, which a Reset
	// keeps, and last is when the latest came.
	gaps []time.Duration
	last time.Time
	// dropped is whether presses or sent ran out of room.
	dropped bool
}

type press struct {
	at      time.Time
	element keyer.Element
	down    bool
}

type element struct {
	sends keyer.Element
	at    time.Time
	// length is the element's mark and the space after it.
	length time.Duration
	// first is whether the paddle was idle before the element.
	first bool
}

// NewPaddle returns a recorder around p, an iambic paddle of kind that sends at
// the speed of d. now gives the times.
func NewPaddle(p keyer.Paddle, kind keyer.Kind, d timing.Durations, now func() time.Time) *Paddle {
	return &Paddle{Paddle: p, kind: kind, durations: d, now: now, idle: true,
		presses: make([]press, 0, paddleEvents), sent: make([]element, 0, paddleEvents),
		gaps: make([]time.Duration, 0, paddleEvents)}
}

// Press passes a press on.
func (p *Paddle) Press(e keyer.Element) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.note(press{p.now(), e, true})
	p.Paddle.Press(e)
}

// Release passes a release on.
func (p *Paddle) Release(e keyer.Element) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.note(press{p.now(), e, false})
	p.Paddle.Release(e)
}

// Next returns the paddle's next element.
func (p *Paddle) Next() (mark, space time.Duration, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	mark, space, ok = p.Paddle.Next()
	if ok {
		e := keyer.Dit
		if mark == p.durations.Mark(true) {
			e = keyer.Dah
		}
		if len(p.sent) < cap(p.sent) {
			p.sent = append(p.sent, element{e, p.now(), mark + space, p.idle})
		} else {
			p.dropped = true
		}
	}
	p.idle = !ok
	return mark, space, ok
}

// Reset resets the paddle and forgets the record.
func (p *Paddle) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.forget()
	p.Paddle.Reset()
}

// Step returns the step the paddle's circuit rounds its times to, as Step
// judges the gaps since the start, and how many gaps there are.
func (p *Paddle) Step() (step time.Duration, gaps int, ok bool) {
	p.mu.Lock()
	held := slices.Clone(p.gaps)
	p.mu.Unlock()
	step, ok = Step(held)
	return step, len(held), ok
}

// Take returns the record of the oldest character held, which sent pattern, and
// keeps what came after it. ok is false when the record holds something else,
// as after a Reset while an element was on its way to the screen. Take then
// forgets the record, so the next character starts a new one.
func (p *Paddle) Take(pattern string) (c Character, ok bool) {
	n := len(pattern)
	// The audio goroutine can wait on the lock, so the room comes first.
	c = Character{Kind: p.kind, durations: p.durations,
		Starts: make([]time.Duration, 0, n), Presses: make([]keyer.Press, 0, 4*n+4)}
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.holds(pattern) {
		p.forget()
		return Character{}, false
	}
	start := p.sent[0].at
	var due time.Duration
	for _, e := range p.sent[:n] {
		at := e.at.Sub(start)
		if e.first {
			due = at
		}
		if off := at - due; off.Abs() > c.Off.Abs() {
			c.Off = off
		}
		c.Starts = append(c.Starts, at)
		due += e.length
	}
	last := p.sent[n-1]
	end := last.at.Add(last.length)
	taken := 0
	for _, pr := range p.presses {
		if pr.down && !pr.at.Before(end) {
			break
		}
		c.Presses = append(c.Presses, keyer.Press{At: pr.at.Sub(start), Element: pr.element, Down: pr.down})
		taken++
	}
	p.presses = append(p.presses[:0], p.presses[taken:]...)
	p.sent = append(p.sent[:0], p.sent[n:]...)
	return c, true
}

// holds reports whether the oldest elements held spell pattern. The caller
// holds p.mu.
func (p *Paddle) holds(pattern string) bool {
	if pattern == "" || len(pattern) > len(p.sent) || p.dropped {
		return false
	}
	for i := range len(pattern) {
		if p.sent[i].sends != keyer.Element(pattern[i]) {
			return false
		}
	}
	return true
}

func (p *Paddle) forget() {
	p.presses, p.sent, p.dropped = p.presses[:0], p.sent[:0], false
}

func (p *Paddle) note(pr press) {
	if !p.last.IsZero() && len(p.gaps) < cap(p.gaps) {
		p.gaps = append(p.gaps, pr.at.Sub(p.last))
	}
	p.last = pr.at
	if len(p.presses) < cap(p.presses) {
		p.presses = append(p.presses, pr)
	} else {
		p.dropped = true
	}
}

// Cause is what made a character come out as another.
type Cause string

const (
	// Keyer is morse: the same presses key the character asked for when the
	// keyer chooses each element on time.
	Keyer Cause = "keyer"
	// Delay is the sound's delay: the presses fit what the learner heard, and
	// came too late for the keyer, which runs ahead of it.
	Delay Cause = "delay"
	// Hands is the timing of the presses.
	Hands Cause = "hands"
)

// Causes lists the causes in the order Judge tries them.
var Causes = []Cause{Keyer, Delay, Hands}

// Character is the record of one character keyed on an iambic paddle. Its times
// count from the start of the first element.
type Character struct {
	Kind keyer.Kind
	// Starts holds when the keyer chose each element.
	Starts  []time.Duration
	Presses []keyer.Press
	// Off is how far from its due time the keyer chose an element, at most.
	// It is negative for a choice that came early.
	Off time.Duration

	durations timing.Durations
}

// Judge returns why c came out as something other than want, a pattern, when
// the learner heard each element delay after the keyer chose it.
func (c Character) Judge(want string, delay time.Duration) Cause {
	switch want {
	case c.replay(c.Kind, 0):
		return Keyer
	case c.replay(c.Kind, delay):
		return Delay
	}
	return Hands
}

// Other returns the iambic mode c was not keyed in, and the pattern the same
// presses key there.
func (c Character) Other() (keyer.Kind, string) {
	other := keyer.IambicA
	if c.Kind == keyer.IambicA {
		other = keyer.IambicB
	}
	return other, c.replay(other, 0)
}

// Pressed returns when e's paddle first went down and was then let go. Each ok
// is false when that never happened.
func (c Character) Pressed(e keyer.Element) (down, up time.Duration, wentDown, letGo bool) {
	for _, p := range c.Presses {
		switch {
		case p.Element != e:
		case p.Down && !wentDown:
			down, wentDown = p.At, true
		case !p.Down && wentDown:
			return down, p.At, true, true
		}
	}
	return down, 0, wentDown, false
}

// replay returns what c's presses key on kind, each moved earlier by shift.
func (c Character) replay(kind keyer.Kind, shift time.Duration) string {
	presses := make([]keyer.Press, len(c.Presses))
	for i, p := range c.Presses {
		p.At -= shift
		presses[i] = p
	}
	return keyer.Replay(kind, c.durations, presses)
}
