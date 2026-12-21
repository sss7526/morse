// Package output opens the platform's audio output and fills it from a render
// function: PulseAudio on Linux (PipeWire serves the same protocol), and oto
// on macOS and Windows.
package output

import (
	"errors"
	"time"
)

// ErrClosed reports a stream that its sound server closed, as when the server
// restarts.
var ErrClosed = errors.New("output: stream closed")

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
