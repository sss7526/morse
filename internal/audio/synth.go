// Package audio renders Morse tone: a sine keyed by scheduled timelines and
// by live key state, with a raised-cosine ramp on every key edge.
package audio

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// Tone sets how the synthesizer sounds.
type Tone struct {
	Frequency float64 // hertz
	Volume    float64 // peak amplitude, 0 to 1
	// Ramp is the rise time of each key-down and the fall time of each
	// key-up. Each ramp straddles its edge's half-amplitude point, so a mark
	// keeps its timeline length.
	Ramp time.Duration
}

var DefaultTone = Tone{Frequency: 600, Volume: 0.4, Ramp: 5 * time.Millisecond}

// ErrTone reports a sample rate or Tone that NewSynth rejects.
var ErrTone = errors.New("audio: invalid tone")

// mark is a key-down interval in samples, from start up to but not including
// end.
type mark struct{ start, end int64 }

type waiter struct {
	at   int64
	done chan struct{}
}

// Synth renders mono float32 samples. The audio backend calls Render from its
// own goroutine; Play, Stop and SetKey may run on any goroutine.
type Synth struct {
	rate float64

	mu      sync.Mutex
	step    float64   // phase advance per sample, in radians
	volume  float64   // peak amplitude
	gain    []float64 // ramp table: gain[0] = 0, gain[len-1] = 1
	phase   float64
	level   int   // current index into gain
	pos     int64 // index of the next sample Render writes
	queued  int64 // sample where the last scheduled timeline ends
	marks   []mark
	live    bool
	waiters []waiter
}

func NewSynth(sampleRate int, tone Tone) (*Synth, error) {
	if sampleRate <= 0 {
		return nil, fmt.Errorf("%w: sample rate %d", ErrTone, sampleRate)
	}
	rate := float64(sampleRate)
	if !(tone.Frequency > 0) || tone.Frequency >= rate/2 {
		return nil, fmt.Errorf("%w: frequency %v Hz, want above 0 and below %v", ErrTone, tone.Frequency, rate/2)
	}
	if !(tone.Volume >= 0 && tone.Volume <= 1) {
		return nil, fmt.Errorf("%w: volume %v, want 0 to 1", ErrTone, tone.Volume)
	}
	if tone.Ramp < 0 {
		return nil, fmt.Errorf("%w: ramp %v", ErrTone, tone.Ramp)
	}
	steps := max(1, int(math.Round(tone.Ramp.Seconds()*rate)))
	gain := make([]float64, steps+1)
	for k := range gain {
		gain[k] = 0.5 - 0.5*math.Cos(math.Pi*float64(k)/float64(steps))
	}
	return &Synth{
		rate:   rate,
		step:   2 * math.Pi * tone.Frequency / rate,
		volume: tone.Volume,
		gain:   gain,
	}, nil
}

func (s *Synth) samples(d time.Duration) int64 {
	return int64(math.Round(d.Seconds() * s.rate))
}

// Play schedules spans to start delay after the later of the next sample
// Render writes and the end of any timeline already scheduled. Span edges
// land on the nearest sample to their cumulative time, so long timelines do
// not drift. The returned channel closes once Render has written the last
// sample of the final fall, or when Stop runs.
func (s *Synth) Play(spans []timing.Span, delay time.Duration) <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	start := max(s.pos, s.queued) + s.samples(delay)
	var elapsed time.Duration
	for _, span := range spans {
		from := start + s.samples(elapsed)
		elapsed += span.Duration
		to := start + s.samples(elapsed)
		if span.Down && to > from {
			s.marks = append(s.marks, mark{from, to})
		}
	}
	s.queued = start + s.samples(elapsed)

	done := make(chan struct{})
	s.waiters = append(s.waiters, waiter{at: s.queued + int64(len(s.gain)-1), done: done})
	return done
}

// Stop cancels every scheduled timeline and closes the channels Play
// returned. A sounding mark falls over one ramp instead of cutting off.
func (s *Synth) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.marks = nil
	s.queued = s.pos
	for _, w := range s.waiters {
		close(w.done)
	}
	s.waiters = nil
}

// SetKey sets the live key state, which sounds on top of scheduled timelines.
func (s *Synth) SetKey(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = down
}

func (s *Synth) Render(out []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range out {
		out[i] = s.next()
	}

	pending := s.waiters[:0]
	for _, w := range s.waiters {
		if w.at <= s.pos {
			close(w.done)
		} else {
			pending = append(pending, w)
		}
	}
	s.waiters = pending
}

// next advances one sample and returns it. The caller holds s.mu.
func (s *Synth) next() float32 {
	for len(s.marks) > 0 && s.marks[0].end <= s.pos {
		s.marks = s.marks[1:]
	}
	down := s.live || (len(s.marks) > 0 && s.marks[0].start <= s.pos)
	switch {
	case down && s.level < len(s.gain)-1:
		s.level++
	case !down && s.level > 0:
		s.level--
	}
	v := float32(s.volume * s.gain[s.level] * math.Sin(s.phase))
	s.phase += s.step
	if s.phase >= 2*math.Pi {
		s.phase -= 2 * math.Pi
	}
	s.pos++
	return v
}
