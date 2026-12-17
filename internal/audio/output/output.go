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

// bytesPerSample is the size of one mono float32 sample, the format both
// outputs play.
const bytesPerSample = 4

// queued returns how long bytes of that audio play for at rate samples per
// second.
func queued(bytes int64, rate int) time.Duration {
	return time.Duration(bytes) * time.Second / time.Duration(bytesPerSample*rate)
}
