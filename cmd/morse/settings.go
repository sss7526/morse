package main

import (
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/enum"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// settingsUsage heads the flag list of commands that read the saved settings.
const settingsUsage = "Flags override the saved settings for this run. The defaults shown are\nthe settings a new learner starts with."

// settingFlags are command-line overrides of the saved settings.
type settingFlags struct {
	fs *flag.FlagSet
	// apply holds, under each override's flag name, the function that sets
	// the flag's value on the effective settings.
	apply map[string]func(*store.Settings)
}

// addSettingFlags registers the speed and tone flags on fs, and with training
// set, the noise, session, pause, answer time, color, keyer and binding flags too.
func addSettingFlags(fs *flag.FlagSet, training bool) *settingFlags {
	d := store.DefaultSettings()
	f := &settingFlags{fs: fs, apply: map[string]func(*store.Settings){}}
	override(f, fs.Float64Var, "wpm", d.WPM, "character speed in words per minute",
		func(s *store.Settings, v float64) { s.WPM = v })
	override(f, fs.Float64Var, "fwpm", d.FWPM, "Farnsworth effective speed in words per minute; 0 sends at -wpm",
		func(s *store.Settings, v float64) { s.FWPM = v })
	override(f, fs.Float64Var, "tone", d.Tone, fmt.Sprintf("tone frequency in hertz, %d to %d", store.MinTone, store.MaxTone),
		func(s *store.Settings, v float64) { s.Tone = v })
	override(f, fs.Float64Var, "volume", d.Volume, fmt.Sprintf("peak amplitude from 0 to %d", store.MaxVolume),
		func(s *store.Settings, v float64) { s.Volume = v })
	if !training {
		return f
	}
	override(f, fs.Float64Var, "send-wpm", d.SendWPM, "character speed in send; 0 sends at -wpm",
		func(s *store.Settings, v float64) { s.SendWPM = v })
	override(f, fs.Float64Var, "flash-wpm", d.FlashWPM,
		fmt.Sprintf("character speed in flash, %d to %d", store.MinFlashWPM, store.MaxFlashWPM),
		func(s *store.Settings, v float64) { s.FlashWPM = v })
	override(f, fs.Float64Var, "noise", d.Noise,
		fmt.Sprintf("level of the hiss in listen against the tone, 0 to %d; 0 is none", store.MaxNoise),
		func(s *store.Settings, v float64) { s.Noise = v })
	override(f, fs.IntVar, "session", d.Session, "answers per session",
		func(s *store.Settings, v int) { s.Session = v })
	override(f, fs.DurationVar, "pause", d.Pause(), "gap after a correct answer before the next prompt",
		func(s *store.Settings, v time.Duration) { s.PauseMS = int(v / time.Millisecond) })
	override(f, fs.DurationVar, "answer-time", d.AnswerTime(),
		fmt.Sprintf("time to answer a character in listen before it counts as a miss, at least %v; 0 is no limit", store.MinAnswerTime),
		func(s *store.Settings, v time.Duration) { s.AnswerMS = int(v / time.Millisecond) })
	override(f, fs.StringVar, "colors", string(d.Colors), "colors of the screens: "+enum.Series(store.ColorModes, "or"),
		func(s *store.Settings, v string) { s.Colors = store.Colors(v) })
	override(f, fs.StringVar, "keyer", string(d.Keyer),
		"send drill keyer: "+enum.Series(keyer.Kinds, "or")+"; a terminal without key release events gets tap",
		func(s *store.Settings, v string) { s.Keyer = keyer.Kind(v) })
	override(f, fs.StringVar, "straight-key", d.StraightKey, "straight key binding",
		func(s *store.Settings, v string) { s.StraightKey = v })
	override(f, fs.StringVar, "dit-key", d.DitKey, "dit paddle binding",
		func(s *store.Settings, v string) { s.DitKey = v })
	override(f, fs.StringVar, "dah-key", d.DahKey, "dah paddle binding",
		func(s *store.Settings, v string) { s.DahKey = v })
	return f
}

// over returns saved with the flags given on the command line applied.
func (f *settingFlags) over(saved store.Settings) (store.Settings, error) {
	effective := saved
	f.fs.Visit(func(fl *flag.Flag) {
		if apply, ok := f.apply[fl.Name]; ok {
			apply(&effective)
		}
	})
	return effective, effective.Validate()
}

// given returns the names of the flags on the command line, without their
// values, which can name the user.
func (f *settingFlags) given() string {
	var names []string
	f.fs.Visit(func(fl *flag.Flag) { names = append(names, fl.Name) })
	return strings.Join(names, " ")
}

// savedSettings reads the settings db holds. Settings this build refuses give
// a warning and the defaults, which the next saved change writes over them.
func savedSettings(db *store.DB) (saved store.Settings, warning string, err error) {
	saved, err = db.Settings()
	if errors.Is(err, store.ErrSettings) {
		return saved, err.Error() + "; using the defaults", nil
	}
	return saved, "", err
}

// override defines the flag name with define and keeps set, which over calls
// with the flag's value when the command line gives it.
func override[T any](f *settingFlags, define func(p *T, name string, value T, usage string),
	name string, value T, usage string, set func(*store.Settings, T)) {
	p := new(T)
	define(p, name, value, usage)
	f.apply[name] = func(s *store.Settings) { set(s, *p) }
}
