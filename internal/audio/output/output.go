// Package output opens the platform's audio output and fills it from a render
// function: PulseAudio on Linux (PipeWire serves the same protocol), and oto
// on macOS and Windows.
package output

import (
	"errors"
	"fmt"
	"time"
)

// openLimit is how long Open waits for the platform. jfreymuth/pulse waits with
// no limit for the server to start a stream.
const openLimit = 3 * time.Second

// ErrClosed reports a stream that its sound server closed, as when the server
// restarts.
var ErrClosed = errors.New("output: stream closed")

var errSlow = fmt.Errorf("output: no answer in %v", openLimit)

// Options are what Open asks the platform's audio output for: the sample
// rate, the buffer length and the program's name.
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

// Render fills out with the next len(out) mono samples in the range -1 to 1.
type Render func(out []float32)

// Open starts a stream that render fills, and returns it once it has taken its
// first samples. It can run again after a stream it returned is closed.
func Open(render Render, opts Options) (Stream, error) {
	return within(openLimit, newGuard(render), func(g *guard) (Stream, error) { return open(g, opts) })
}

// within runs start and waits up to limit for the stream it returns to take
// samples. A stream that comes later is closed.
func within(limit time.Duration, g *guard, start func(*guard) (Stream, error)) (Stream, error) {
	type opened struct {
		stream Stream
		err    error
	}
	done := make(chan opened)
	quit := make(chan struct{})
	go func() {
		s, err := start(g)
		if err == nil {
			select {
			case <-g.first:
			case <-quit:
			}
		}
		select {
		case done <- opened{s, err}:
		case <-quit:
			if err == nil {
				_ = s.Close()
			}
		}
	}()
	select {
	case o := <-done:
		return o.stream, o.err
	case <-time.After(limit):
		close(quit)
		g.end()
		return nil, errSlow
	}
}
