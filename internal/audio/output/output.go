// Package output opens the platform's audio output and fills it from a render
// function: PulseAudio on Linux (PipeWire serves the same protocol), and oto on
// macOS and Windows.
package output

import "time"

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
	// waits before it reaches the output device.
	Latency() (time.Duration, error)
	Close() error
}

// Render fills out with the next len(out) mono samples in the range -1 to 1.
type Render func(out []float32)
