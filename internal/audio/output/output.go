// Package output opens the platform's audio output and fills it from a render
// function: PulseAudio on Linux (PipeWire serves the same protocol), and oto on
// macOS and Windows.
package output

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type Options struct {
	SampleRate int
	// Latency is the buffer length to request from the platform. Shorter
	// buffers lower the delay before a sample sounds and raise the risk of
	// underruns.
	Latency time.Duration
	AppName string
}

// Stream is an open, running audio output.
type Stream interface {
	// Latency reports how long a sample written by the render function now
	// waits before it reaches the output device. On Linux it asks the sound
	// server, whose reply can time out while the stream still plays: an
	// error means the stream stopped only when Err reports it.
	Latency() (time.Duration, error)
	// Err returns the error that stopped the stream, or nil while it plays.
	// It reads what the stream already knows and returns at once.
	Err() error
	Close() error
}

// ErrClosed reports a stream that its sound server closed, as when the server
// restarts.
var ErrClosed = errors.New("output: stream closed")

// stallLimit is how long a playing stream goes without asking for samples
// before Err reports it stopped. Each backend asks for samples every few
// milliseconds while it plays, silence included. A stream can stop with no
// other sign: PulseAudio kills a stream whose sink goes away with no other
// sink to move it to, and jfreymuth/pulse drops that message.
const stallLimit = 3 * time.Second

var errStalled = fmt.Errorf("output: no samples taken for %v", stallLimit)

// Render fills out with the next len(out) mono samples in the range -1 to 1.
type Render func(out []float32)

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
}

func newGuard(render Render) *guard {
	return &guard{render: render, now: time.Now, last: time.Now()}
}

func (g *guard) fill(out []float32) {
	g.mu.Lock()
	g.last = g.now()
	panicked := g.err != nil
	g.mu.Unlock()
	if panicked {
		clear(out)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			clear(out)
			g.mu.Lock()
			defer g.mu.Unlock()
			g.err = fmt.Errorf("output: render: %v", r)
		}
	}()
	g.render(out)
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
