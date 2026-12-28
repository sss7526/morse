package output

import (
	"fmt"
	"runtime/debug"
	"sync"
	"time"
)

// stallLimit is how long a playing stream goes without asking for samples
// before Err reports it stopped. Each backend asks for samples every few
// milliseconds while it plays, silence included. A stream can stop with no
// other sign: PulseAudio kills a stream whose sink goes away with no other
// sink to move it to, and jfreymuth/pulse drops that message.
const stallLimit = 3 * time.Second

var errStalled = fmt.Errorf("output: no samples taken for %v", stallLimit)

// guard calls a backend's render function and notes when. A panic there
// would end the program from the backend's goroutine, where Bubble Tea cannot
// restore the terminal, so guard recovers it, fills silence from then on, and
// keeps the panic as the error the stream's Err returns.
type guard struct {
	render Render
	now    func() time.Time
	mu     sync.Mutex
	err    error
	last   time.Time // when fill last ran
	ended  bool      // whether end has run
	// first closes when fill first runs.
	first chan struct{}
	begin sync.Once
}

func newGuard(render Render) *guard {
	return &guard{render: render, now: time.Now, last: time.Now(), first: make(chan struct{})}
}

func (g *guard) fill(out []float32) {
	g.begin.Do(func() { close(g.first) })
	g.mu.Lock()
	g.last = g.now()
	silent := g.err != nil || g.ended
	g.mu.Unlock()
	if silent {
		clear(out)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			clear(out)
			g.mu.Lock()
			defer g.mu.Unlock()
			g.err = &renderPanic{r, string(debug.Stack())}
		}
	}()
	g.render(out)
}

// end has fill write silence from then on, so that a stream given up on takes
// no samples from the one opened after it.
func (g *guard) end() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.ended = true
}

// failed returns the panic fill recovered, or errStalled once fill has not
// run for stallLimit. time.Time.Sub reads the monotonic clock, which on Linux
// stops while the machine sleeps, so a stream that resumes with the machine
// does not read as stalled.
func (g *guard) failed() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.err != nil {
		return g.err
	}
	if g.now().Sub(g.last) > stallLimit {
		return errStalled
	}
	return nil
}

// renderPanic is a panic of the render function, with the stack it left.
type renderPanic struct {
	value any
	stack string
}

func (p *renderPanic) Error() string { return fmt.Sprintf("output: render: %v", p.value) }

// Stack returns the stack of the goroutine that panicked.
func (p *renderPanic) Stack() string { return p.stack }
