package tui

import (
	"math/rand/v2"
	"slices"
	"time"

	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// toneSample is what the settings screen plays after a tone, volume or noise
// change.
var toneSample = []timing.Span{{Down: true, Duration: 300 * time.Millisecond}}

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
	// OpenSound opens the output again once it has stopped, or when none opened
	// at start. It may wait on the sound server, so the app calls it from a
	// command. Nil leaves the sound off.
	OpenSound func() (Sounder, Output, error)
	// openError is the last error of OpenSound the log took since the sound
	// went.
	openError string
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
	// background is the terminal's kind of background, "dark" or "light", or
	// "unknown" until it answers.
	background string
	// width and height are the window's size, or 0 until the terminal reports
	// it.
	width, height int
	Progress      *store.Progress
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
	// Say writes a line for a screen reader. With it set, the app writes lines
	// and draws no screens.
	Say func(line string)
	// SayAlways reports that the learner's environment asks for lines at every
	// start, whatever the setting.
	SayAlways bool
	// spoken holds the sentences for the next line, and line the last one
	// written.
	spoken []string
	line   string
	// named is when the last key was pressed, if a screen reader says its name, or
	// zero.
	named time.Time
	// Notice holds warnings from start, one per line, which the first menu
	// shows until another notice replaces them or the learner leaves it.
	Notice string
}

// keyer returns the keyer the send drill uses: the chosen one, or the tap
// paddle when the chosen one needs releases the terminal does not send.
func (c *Config) keyer() keyer.Kind {
	if k := c.Settings.Keyer; !k.NeedsReleases() || c.releases {
		return k
	}
	return keyer.Tap
}

// answerTime returns how long a prompt of course waits for an answer after it
// ends, or 0 for no limit, which every drill but Listen Characters has.
func (c *Config) answerTime(course drill.Course) time.Duration {
	if course != (drill.Course{Skill: drill.Listen, Material: drill.Characters}) {
		return 0
	}
	return c.Settings.AnswerTime()
}

// change applies edit to the settings in effect, carries the settings it
// changed into the saved ones, and saves them. It reports whether the change
// took effect, with a notice for the screen: why it did not, or what failed
// after it did, such as the save. A tone or volume change plays a sample of
// the new tone, except while the app speaks the new value.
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
	if after.Colors != before.Colors {
		c.useColors()
	}
	notice = c.keep("settings not saved", func(st Store) error { return st.SaveSettings(saved) })
	if after.Tone != before.Tone || after.Volume != before.Volume {
		if err := c.sound().SetTone(after.Tone, after.Volume); err != nil {
			return err.Error(), true
		}
		if !c.speaks() {
			c.sound().Stop()
			c.sound().Play(toneSample, 0)
		}
	}
	return notice, true
}

// useColors draws the screens in the colors the settings choose. Until the
// terminal reports its background, it counts as dark.
func (c *Config) useColors() { choosePalette(c.Settings.Colors, c.background != "light") }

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
	if after.FlashWPM != before.FlashWPM {
		saved.FlashWPM = after.FlashWPM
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
	if after.AnswerMS != before.AnswerMS {
		saved.AnswerMS = after.AnswerMS
	}
	if after.Colors != before.Colors {
		saved.Colors = after.Colors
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
	if after.ScreenReader != before.ScreenReader {
		saved.ScreenReader = after.ScreenReader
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
