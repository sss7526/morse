package main

import (
	"flag"
	"fmt"
	"time"

	"github.com/sss7526/morse/internal/enum"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// settingsUsage heads the flag list of commands that read the settings file.
const settingsUsage = "Flags override the saved settings for this run. The defaults shown are\nthe settings a new learner starts with."

// settingFlags are command-line overrides of the saved settings.
type settingFlags struct {
	fs   *flag.FlagSet
	file string
	// apply holds, under each override's flag name, the function that sets
	// the flag's value on the effective settings.
	apply map[string]func(*store.Settings)
}

// addSettingFlags registers the speed and tone flags on fs, and with keying
// set, the session, pause, keyer and binding flags too.
func addSettingFlags(fs *flag.FlagSet, keying bool) *settingFlags {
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
	fs.StringVar(&f.file, "settings", "", "settings file (default: morse/settings.json in the user config directory)")
	if !keying {
		return f
	}
	override(f, fs.IntVar, "session", d.Session, "answers per session",
		func(s *store.Settings, v int) { s.Session = v })
	override(f, fs.DurationVar, "pause", d.Pause(), "gap after a correct answer before the next prompt",
		func(s *store.Settings, v time.Duration) { s.PauseMS = int(v / time.Millisecond) })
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

// path returns the settings file -settings names, or the default one.
func (f *settingFlags) path() (string, error) {
	if f.file != "" {
		return f.file, nil
	}
	return store.DefaultSettingsPath()
}

// load reads the settings file at path and applies the flags given on the
// command line. It returns the settings in effect, the file's own, and
// LoadSettings' warnings, which come with an error too.
func (f *settingFlags) load(path string) (effective, saved store.Settings, warnings []string, err error) {
	if saved, warnings, err = store.LoadSettings(path); err != nil {
		return effective, saved, warnings, err
	}
	effective = saved
	f.fs.Visit(func(fl *flag.Flag) {
		if apply, ok := f.apply[fl.Name]; ok {
			apply(&effective)
		}
	})
	return effective, saved, warnings, effective.Validate()
}

// override defines the flag name with define and keeps set, which load calls
// with the flag's value when the command line gives it.
func override[T any](f *settingFlags, define func(p *T, name string, value T, usage string),
	name string, value T, usage string, set func(*store.Settings, T)) {
	p := new(T)
	define(p, name, value, usage)
	f.apply[name] = func(s *store.Settings) { set(s, *p) }
}
