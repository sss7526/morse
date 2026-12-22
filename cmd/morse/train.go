package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/tui"
	"github.com/sss7526/morse/internal/update"
)

// latestURL is where the update check asks for the newest release, and
// updateState names the file that keeps its answer. Tests replace both.
var (
	latestURL   = update.LatestURL
	updateState = update.DefaultStatePath
)

// runProgram runs the TUI. Tests replace it.
var runProgram = func(cfg *tui.Config) error {
	_, err := tea.NewProgram(tui.New(cfg)).Run()
	return err
}

type trainConfig struct {
	flags        *settingFlags
	settings     store.Settings
	saved        store.Settings
	settingsPath string
	latency      time.Duration
	progressPath string
	// notices holds the warnings the menu shows at start.
	notices []string
}

func parseTrain(args []string, stderr io.Writer) (trainConfig, error) {
	var cfg trainConfig
	fs := flag.NewFlagSet("train", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintf(stderr, "usage: morse [train] [flags]\n\n%s\n\nflags:\n", settingsUsage)
		fs.PrintDefaults()
	}
	sf := addSettingFlags(fs, true)
	latency := addLatencyFlag(fs)
	progressPath := addProgressFlag(fs)
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	cfg.latency = *latency
	if fs.NArg() > 0 {
		return cfg, usageError{fmt.Errorf("unexpected argument %q", fs.Arg(0)), fs.Usage}
	}
	cfg.flags = sf
	var err error
	if cfg.settingsPath, err = sf.path(); err != nil {
		return cfg, err
	}
	if cfg.progressPath, err = progressPath(); err != nil {
		return cfg, err
	}
	if sameFile(cfg.progressPath, cfg.settingsPath) {
		return cfg, usageError{fmt.Errorf("-progress and -settings both name %s", cfg.progressPath), fs.Usage}
	}
	return cfg, nil
}

// loadSettings reads the settings file and applies the flags. train calls
// it once it holds the file, so another morse cannot change the file
// between the read and the lock.
func (cfg *trainConfig) loadSettings() error {
	settings, saved, warnings, err := cfg.flags.load(cfg.settingsPath)
	cfg.settings, cfg.saved = settings, saved
	cfg.notices = append(cfg.notices, warnings...)
	return err
}

func train(args []string, stderr io.Writer) int {
	cfg, err := parseTrain(args, stderr)
	if err != nil {
		return argFailure(stderr, "morse", err)
	}
	menu := false
	defer func() {
		if !menu {
			for _, n := range cfg.notices {
				_, _ = fmt.Fprintln(stderr, "morse:", n)
			}
		}
	}()
	for _, path := range []string{cfg.progressPath, cfg.settingsPath} {
		unlock, warning, err := lock(path)
		if err != nil {
			return failure(stderr, "morse", err, 1)
		}
		defer unlock()
		if warning != "" {
			cfg.notices = append(cfg.notices, warning)
		}
	}
	if err := cfg.loadSettings(); err != nil {
		return argFailure(stderr, "morse", err)
	}
	tone := audio.Tone{Frequency: cfg.settings.Tone, Volume: cfg.settings.Volume, Ramp: audio.DefaultRamp}
	synth, err := audio.NewSynth(sampleRate, tone)
	if err != nil {
		return failure(stderr, "morse", err, 2)
	}
	db, err := store.Open(cfg.progressPath)
	if err != nil {
		openFailure(stderr, "morse", cfg.progressPath, err)
		return 1
	}
	defer func() { _ = db.Close() }()
	progress, err := db.Load()
	if err != nil {
		openFailure(stderr, "morse", cfg.progressPath, err)
		return 1
	}

	c := tui.Config{
		Settings:     cfg.settings,
		Saved:        cfg.saved,
		SaveSettings: func(s store.Settings) error { return store.SaveSettings(cfg.settingsPath, s) },
		Progress:     progress,
		Store:        db,
		Notice:       strings.Join(cfg.notices, "\n"),
	}
	c.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) // #nosec G404 -- drill order needs no cryptographic randomness.
	c.Now = time.Now
	checker := update.Checker{Version: resolveVersion(version, debug.ReadBuildInfo), URL: latestURL, Now: time.Now}
	if path, err := updateState(); err == nil {
		checker.StatePath = path
	}
	c.NewerRelease, c.ReleasePage = checker.Newer, update.PageURL

	stream, err := openAudio(synth.Render, cfg.latency)
	if err != nil {
		c.SoundError = err
	} else {
		defer func() { _ = stream.Close() }()
		c.Sound = synth
		c.Output = stream
	}

	menu = true
	if err := runProgram(&c); err != nil {
		return failure(stderr, "morse", err, 1)
	}
	return 0
}

// sameFile reports whether a and b name one file, by path or, when both
// exist, by identity.
func sameFile(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA == nil && errB == nil && absA == absB {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}
