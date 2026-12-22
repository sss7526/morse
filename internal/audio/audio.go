// Package audio renders Morse tone: a sine keyed by scheduled timelines, by
// live key state and by a keyer, with a raised-cosine ramp on every key edge.
// It can mix a receiver's hiss under the tone.
package audio

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sss7526/morse/internal/timing"
)

// DefaultRamp is the ramp morse train always uses and morse play's -ramp
// flag starts at. The learner's settings hold the frequency and volume.
const DefaultRamp = 5 * time.Millisecond

// maxRamp bounds the ramp, whose gain a Synth holds for every sample.
const maxRamp = time.Second

const (
	// maxNoise bounds the noise level.
	maxNoise = 2
	// noiseGlide is how long the noise takes from off to maxNoise.
	noiseGlide = 250 * time.Millisecond
)

// errTone reports a sample rate or Tone that NewSynth rejects, a frequency or
// volume that SetTone rejects, or a level that SetNoise rejects.
var errTone = errors.New("audio: invalid tone")

// Tone sets how the synthesizer sounds.
type Tone struct {
	Frequency float64 // hertz
	Volume    float64 // peak amplitude, 0 to 1
	// Ramp is the rise time of each key-down and the fall time of each
	// key-up. Each ramp straddles its edge's half-amplitude point, so a mark
	// keeps its timeline length.
	Ramp time.Duration
}

// mark is a key-down interval in samples, from start up to but not including
// end.
type mark struct{ start, end int64 }

type waiter struct {
	at   int64
	done chan struct{}
}

// Keyer supplies elements for the synthesizer to send. Render calls Next on
// the sample where the previous element's space ends, and once per Render
// call while Next keeps returning false.
type Keyer interface {
	// Next returns the next element's mark and the space after it, or false
	// when no element is due.
	Next() (mark, space time.Duration, ok bool)
}

// Synth renders mono float32 samples. The audio backend calls Render from its
// own goroutine; its other methods may run on any goroutine.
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

	noise       *noise
	noiseLevel  float64 // the hiss's RMS level over the held tone's, now
	noiseTarget float64 // the level it glides to

	keyer   Keyer
	keyMark int64 // sample where the keyer's current mark ends
	keyFree int64 // sample where the space after it ends
	keyPoll bool  // whether to ask the keyer again in this Render call
}

// NewSynth returns a Synth that renders sampleRate samples a second in
// tone, silent until something keys it. It refuses a sample rate below 1,
// a frequency that is not above 0 and below half the sample rate, a volume
// outside 0 to 1, and a ramp that is negative or longer than a second.
func NewSynth(sampleRate int, tone Tone) (*Synth, error) {
	if sampleRate <= 0 {
		return nil, fmt.Errorf("%w: sample rate %d", errTone, sampleRate)
	}
	rate := float64(sampleRate)
	if err := checkTone(rate, tone.Frequency, tone.Volume); err != nil {
		return nil, err
	}
	if tone.Ramp < 0 || tone.Ramp > maxRamp {
		return nil, fmt.Errorf("%w: ramp %v, want 0 to %v", errTone, tone.Ramp, maxRamp)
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
		noise:  newNoise(rate, tone.Frequency),
	}, nil
}

// SetTone changes the frequency and volume from the next sample on. The
// phase carries over, so the waveform stays continuous, and the hiss moves
// with the tone.
func (s *Synth) SetTone(frequency, volume float64) error {
	if err := checkTone(s.rate, frequency, volume); err != nil {
		return err
	}
	stage, scale := tune(s.rate, frequency)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.step = 2 * math.Pi * frequency / s.rate
	s.volume = volume
	s.noise.retune(stage, scale)
	return nil
}

// SetNoise mixes a hiss under the tone at level, the hiss's RMS level over
// that of the held tone, from 0 for none to 2. The change glides, and Stop
// leaves the hiss playing. The volume bounds the mix, so the tone gets
// quieter as the level rises.
func (s *Synth) SetNoise(level float64) error {
	if !(level >= 0 && level <= maxNoise) {
		return fmt.Errorf("%w: noise %v, want 0 to %d", errTone, level, maxNoise)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.noiseTarget = level
	return nil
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

// Pending returns how long Render has left to write before it closes every
// channel Play returned that Stop has not closed.
func (s *Synth) Pending() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.waiters) == 0 {
		return 0
	}
	// Play schedules each timeline after the one before, so the last waiter
	// closes last, and Render has dropped every waiter it passed.
	end := s.waiters[len(s.waiters)-1].at
	return s.duration(end - s.pos)
}

// SetKey sets the live key state, which sounds on top of scheduled timelines.
func (s *Synth) SetKey(down bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = down
}

// SetKeyer attaches k, or detaches the keyer when k is nil. A mark the
// previous keyer was sending falls at once.
func (s *Synth) SetKeyer(k Keyer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keyer = k
	s.keyMark = s.pos
	s.keyFree = s.pos
}

// Render fills out with the next len(out) samples, then closes each channel
// Play returned whose final fall it has written.
func (s *Synth) Render(out []float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.keyPoll = true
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

func (s *Synth) samples(d time.Duration) int64 {
	return int64(math.Round(d.Seconds() * s.rate))
}

func (s *Synth) duration(n int64) time.Duration {
	return time.Duration(float64(n) / s.rate * float64(time.Second))
}

// next advances one sample and returns it. The caller holds s.mu.
func (s *Synth) next() float32 {
	for len(s.marks) > 0 && s.marks[0].end <= s.pos {
		s.marks = s.marks[1:]
	}
	if s.keyer != nil && s.keyPoll && s.pos >= s.keyFree {
		if mark, space, ok := s.keyer.Next(); ok {
			s.keyMark = s.pos + s.samples(mark)
			s.keyFree = s.keyMark + s.samples(space)
		} else {
			s.keyPoll = false
		}
	}
	down := s.live || s.pos < s.keyMark || (len(s.marks) > 0 && s.marks[0].start <= s.pos)
	switch {
	case down && s.level < len(s.gain)-1:
		s.level++
	case !down && s.level > 0:
		s.level--
	}
	v := s.addNoise(s.volume * s.gain[s.level] * math.Sin(s.phase))
	s.phase += s.step
	if s.phase >= 2*math.Pi {
		s.phase -= 2 * math.Pi
	}
	s.pos++
	return float32(v)
}

// addNoise glides the noise level one sample and returns tone with the hiss
// mixed in, scaled so that the two together never pass the volume.
func (s *Synth) addNoise(tone float64) float64 {
	step := maxNoise / (noiseGlide.Seconds() * s.rate)
	s.noiseLevel += max(-step, min(step, s.noiseTarget-s.noiseLevel))
	if s.noiseLevel == 0 {
		return tone
	}
	rms := s.noiseLevel / math.Sqrt2 // a sine of peak 1 has an RMS level of 1/√2
	return (tone + s.volume*rms*s.noise.next()) / (1 + noisePeak*rms)
}

func checkTone(rate, frequency, volume float64) error {
	if !(frequency > 0) || frequency >= rate/2 {
		return fmt.Errorf("%w: frequency %v Hz, want above 0 and below %v", errTone, frequency, rate/2)
	}
	if !(volume >= 0 && volume <= 1) {
		return fmt.Errorf("%w: volume %v, want 0 to 1", errTone, volume)
	}
	return nil
}
