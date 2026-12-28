package tui

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// toneSample is what the settings screen plays after a tone, volume or noise
// change.
var toneSample = []timing.Span{{Down: true, Duration: 300 * time.Millisecond}}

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

// Store keeps progress and settings between runs. *store.DB implements it.
type Store interface {
	// Save records one prompt answered at at and the keying learned from it.
	Save(s *store.Sitting, a drill.Answered, p keyer.Profile, at time.Time) error
	// Clear and ClearAll delete what the Progress methods of the same name
	// do.
	Clear(courses ...drill.Course) error
	ClearAll() error
	SaveSettings(s store.Settings) error
	// Sittings returns every sitting, oldest first.
	Sittings() ([]store.SittingTotal, error)
	// CharAnswers returns every answer to a character in course c, oldest
	// first.
	CharAnswers(c drill.Course) ([]store.CharAnswer, error)
}

// Config holds what the screens share.
type Config struct {
	// Sound is nil when no audio output opened; SoundError says why.
	Sound      Sounder
	SoundError error
	// Output is the stream Sound fills, or nil when nothing reports its
	// latency or whether it stopped.
	Output Output
	// delay is the output latency measureLatency last found.
	delay time.Duration
	// Settings are in effect for this run: the saved settings with any
	// command-line flags applied.
	Settings store.Settings
	// Saved holds the saved settings. Config.change makes each change to
	// Settings and to Saved, then saves Saved, so a flag given for one run is
	// not saved.
	Saved store.Settings
	// releases reports whether the terminal sends key release events. The
	// app sets it when the terminal confirms them or a release arrives.
	releases bool
	Progress *store.Progress
	// Store keeps the changes to Progress and Saved, or is nil when nothing
	// does.
	Store Store
	Rand  *rand.Rand
	Now   func() time.Time
	// NewerRelease returns the version of a release newer than this build,
	// or "". It may wait on the network, so the app calls it from a
	// command at start, and only while Settings.UpdateCheck is on. Nil
	// skips the check.
	NewerRelease func() string
	// ReleasePage is the web page the menu names beside a newer release.
	ReleasePage string
	// newerVersion is the version NewerRelease returned.
	newerVersion string
	// Log receives what the program does and what fails. Nil records nothing.
	Log *diag.Log
	// Meter times the output's calls for samples, for Log. Nil measures nothing.
	Meter *diag.Meter
	// Notice holds warnings from start, one per line, which the first menu
	// shows until another notice replaces them or the learner leaves it.
	Notice string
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

// keyer returns the keyer the send drill uses: the chosen one, or the tap
// paddle when the chosen one needs releases the terminal does not send.
func (c *Config) keyer() keyer.Kind {
	if k := c.Settings.Keyer; !k.NeedsReleases() || c.releases {
		return k
	}
	return keyer.Tap
}

// change applies edit to the settings in effect, carries the settings it
// changed into the saved ones, and saves them. It reports whether the change
// took effect, with a notice for the screen: why it did not, or what failed
// after it did, such as the save. A tone or volume change plays a sample of
// the new tone.
func (c *Config) change(edit func(*store.Settings)) (notice string, applied bool) {
	before := c.Settings
	after := before
	edit(&after)
	saved := c.Saved
	carry(&saved, before, after)
	if err := after.Validate(); err != nil {
		return err.Error(), false
	}
	if err := saved.Validate(); err != nil {
		return "the saved settings would be invalid: " + err.Error(), false
	}
	c.Settings, c.Saved = after, saved
	c.noteChange(before, after)
	notice = c.keep("settings not saved", func(st Store) error { return st.SaveSettings(saved) })
	if after.Tone != before.Tone || after.Volume != before.Volume {
		if err := c.sound().SetTone(after.Tone, after.Volume); err != nil {
			return err.Error(), true
		}
		c.sound().Stop()
		c.sound().Play(toneSample, 0)
	}
	return notice, true
}

// keep has the store make a change. It returns the notice that reports a
// failure, which starts with failed, or "" when the change succeeds or there
// is no store.
func (c *Config) keep(failed string, change func(Store) error) (notice string) {
	if c.Store == nil {
		return ""
	}
	if err := change(c.Store); err != nil {
		c.noteError("store", err)
		return failed + ": " + err.Error()
	}
	return ""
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

// carry copies into saved each setting that differs between before and
// after.
func carry(saved *store.Settings, before, after store.Settings) {
	if after.WPM != before.WPM {
		saved.WPM = after.WPM
	}
	if after.FWPM != before.FWPM {
		saved.FWPM = after.FWPM
	}
	if after.SendWPM != before.SendWPM {
		saved.SendWPM = after.SendWPM
	}
	if after.Tone != before.Tone {
		saved.Tone = after.Tone
	}
	if after.Volume != before.Volume {
		saved.Volume = after.Volume
	}
	if after.Noise != before.Noise {
		saved.Noise = after.Noise
	}
	if after.Session != before.Session {
		saved.Session = after.Session
	}
	if after.PauseMS != before.PauseMS {
		saved.PauseMS = after.PauseMS
	}
	if after.Keyer != before.Keyer {
		saved.Keyer = after.Keyer
	}
	if after.StraightKey != before.StraightKey {
		saved.StraightKey = after.StraightKey
	}
	if after.DitKey != before.DitKey {
		saved.DitKey = after.DitKey
	}
	if after.DahKey != before.DahKey {
		saved.DahKey = after.DahKey
	}
	if after.FreeKeying != before.FreeKeying {
		saved.FreeKeying = after.FreeKeying
	}
	if after.Callsign != before.Callsign {
		saved.Callsign = after.Callsign
	}
	if !slices.Equal(after.Contacts, before.Contacts) {
		saved.Contacts = slices.Clone(after.Contacts)
	}
	if after.UpdateCheck != before.UpdateCheck {
		saved.UpdateCheck = after.UpdateCheck
	}
	for _, skill := range drill.Skills {
		if m := *after.Materials.For(skill); m != *before.Materials.For(skill) {
			*saved.Materials.For(skill) = m
		}
	}
}
