package main

import (
	"errors"
	"flag"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/diag"
)

const (
	sampleRate     = 48000
	defaultLatency = 20 * time.Millisecond
)

// openOutput opens the audio device. Tests replace it.
var openOutput = output.Open

// latencyFlag is the -latency flag. Set refuses a duration of zero or less, so
// a bad value fails while the flags parse.
type latencyFlag time.Duration

func (l *latencyFlag) String() string { return time.Duration(*l).String() }

func (l *latencyFlag) Set(s string) error {
	d, err := time.ParseDuration(s)
	if err != nil {
		// The flag package's own duration flags give this text.
		return errors.New("parse error")
	}
	if d <= 0 {
		return fmt.Errorf("%v, want a positive duration", d)
	}
	*l = latencyFlag(d)
	return nil
}

// addLatencyFlag registers -latency on fs and returns where the parsed
// value lands.
func addLatencyFlag(fs *flag.FlagSet) *time.Duration {
	d := defaultLatency
	fs.Var((*latencyFlag)(&d), "latency", "output buffer `duration` to request")
	return &d
}

// openAudio opens the output device for render with the given buffer
// length.
func openAudio(render output.Render, latency time.Duration) (output.Stream, error) {
	return openOutput(render, output.Options{SampleRate: sampleRate, Latency: latency, AppName: "morse"})
}

// reopener opens the trainer's output, and opens it again after it stops.
type reopener struct {
	render  output.Render
	latency time.Duration
	meter   *diag.Meter // nil without a log
	// stream is the open stream, or nil. The program may end while a command
	// opens another.
	stream atomic.Pointer[output.Stream]
}

// open closes the stream before, so that only one fills from render at a time,
// and opens another.
func (r *reopener) open() (output.Stream, error) {
	r.close()
	if r.meter != nil {
		r.meter.Restart()
	}
	s, err := openAudio(r.render, r.latency)
	if err != nil {
		return nil, err
	}
	r.stream.Store(&s)
	return s, nil
}

func (r *reopener) close() {
	if s := r.stream.Swap(nil); s != nil {
		_ = (*s).Close()
	}
}
