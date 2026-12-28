package tui

import (
	"time"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/timing"
)

// Sounder plays timelines and sidetone. *audio.Synth implements it.
type Sounder interface {
	Play(spans []timing.Span, delay time.Duration) <-chan struct{}
	Stop()
	SetKey(down bool)
	SetKeyer(k audio.Keyer)
	SetTone(frequency, volume float64) error
	// SetNoise mixes a hiss under the tone at level, a share of the tone's
	// own, until it is set to 0. Stop leaves it playing.
	SetNoise(level float64) error
	// Pending returns how long the sound Play scheduled has left to render,
	// before the output latency.
	Pending() time.Duration
}

// Output is the audio stream the synthesizer fills. output.Stream implements
// it.
type Output interface {
	// Latency returns the delay between the synthesizer rendering a sample
	// and the listener hearing it. An error means the output stopped only
	// when Err reports it.
	Latency() (time.Duration, error)
	// Err returns the error that stopped the output, or nil while it plays.
	Err() error
}

// sound returns the output, or one that plays nothing when none opened.
// What a screen offers still depends on whether Sound is nil.
func (c *Config) sound() Sounder {
	if c.Sound == nil {
		return silent{}
	}
	return c.Sound
}

// checkSound drops the sound once the output has stopped, as when the sound
// server restarts. It detaches the paddle and stops the synthesizer, which
// closes every channel Play returned.
func (c *Config) checkSound() {
	if c.Sound == nil || c.Output == nil {
		return
	}
	if err := c.Output.Err(); err != nil {
		c.noteError("sound", err)
		c.Sound.SetKeyer(nil)
		c.Sound.Stop()
		c.Sound = nil
		c.SoundError = err
		c.delay = 0
	}
}

// measureLatency asks the output for its latency. A query that fails keeps
// the last answer: the sound server can be slow to reply and still play.
func (c *Config) measureLatency() {
	if c.Sound == nil || c.Output == nil {
		return
	}
	asked := c.Now()
	d, err := c.Output.Latency()
	if err != nil {
		c.noteError("delay query", err)
		return
	}
	c.delay = d
	c.noteSound(c.Now().Sub(asked))
}

// silent stands in for the output when none opened. Its Play returns nil,
// which after reads as a sound already over.
type silent struct{}

func (silent) Play([]timing.Span, time.Duration) <-chan struct{} { return nil }
func (silent) Stop()                                             {}
func (silent) SetKey(bool)                                       {}
func (silent) SetKeyer(audio.Keyer)                              {}
func (silent) SetTone(float64, float64) error                    { return nil }
func (silent) SetNoise(float64) error                            { return nil }
func (silent) Pending() time.Duration                            { return 0 }
