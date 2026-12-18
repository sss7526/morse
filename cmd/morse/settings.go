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
	fs    *flag.FlagSet
	v     store.Settings
	pause time.Duration
	keyer string
	file  string
}

// addSettingFlags registers the speed and tone flags on fs, and with keying
// set, the session, pause, keyer and binding flags too.
func addSettingFlags(fs *flag.FlagSet, keying bool) *settingFlags {
	d := store.DefaultSettings()
	f := &settingFlags{fs: fs, v: d, pause: d.Pause(), keyer: string(d.Keyer)}
	fs.Float64Var(&f.v.WPM, "wpm", d.WPM, "character speed in words per minute")
	fs.Float64Var(&f.v.FWPM, "fwpm", d.FWPM, "Farnsworth effective speed in words per minute; 0 sends at -wpm")
	fs.Float64Var(&f.v.Tone, "tone", d.Tone, fmt.Sprintf("tone frequency in hertz, %d to %d", store.MinTone, store.MaxTone))
	fs.Float64Var(&f.v.Volume, "volume", d.Volume, "peak amplitude from 0 to 1")
	fs.StringVar(&f.file, "settings", "", "settings file (default: morse/settings.json in the user config directory)")
	if !keying {
		return f
	}
	fs.IntVar(&f.v.Session, "session", d.Session, "answers per session")
	fs.DurationVar(&f.pause, "pause", d.Pause(), "gap after a correct answer before the next prompt")
	fs.StringVar(&f.keyer, "keyer", f.keyer, "send drill keyer: "+enum.Series(keyer.Kinds, "or")+"; a terminal without key release events gets tap")
	fs.StringVar(&f.v.StraightKey, "straight-key", d.StraightKey, "straight key binding")
	fs.StringVar(&f.v.DitKey, "dit-key", d.DitKey, "dit paddle binding")
	fs.StringVar(&f.v.DahKey, "dah-key", d.DahKey, "dah paddle binding")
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
		switch fl.Name {
		case "wpm":
			effective.WPM = f.v.WPM
		case "fwpm":
			effective.FWPM = f.v.FWPM
		case "tone":
			effective.Tone = f.v.Tone
		case "volume":
			effective.Volume = f.v.Volume
		case "session":
			effective.Session = f.v.Session
		case "pause":
			effective.PauseMS = int(f.pause / time.Millisecond)
		case "keyer":
			effective.Keyer = keyer.Kind(f.keyer)
		case "straight-key":
			effective.StraightKey = f.v.StraightKey
		case "dit-key":
			effective.DitKey = f.v.DitKey
		case "dah-key":
			effective.DahKey = f.v.DahKey
		}
	})
	return effective, saved, warnings, effective.Validate()
}
