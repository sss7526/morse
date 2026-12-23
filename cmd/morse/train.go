package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/tui"
	"github.com/sss7526/morse/internal/update"
)

// latestURL is where the update check asks for the newest release. Tests
// replace it.
var latestURL = update.LatestURL

// runProgram runs the TUI. Tests replace it.
var runProgram = func(cfg *tui.Config) error {
	return withoutTabs(os.Stdin, func() error {
		_, err := tea.NewProgram(tui.New(cfg)).Run()
		return err
	})
}

type trainConfig struct {
	flags    *settingFlags
	latency  time.Duration
	dataPath string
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
	dataPath := addDataFlag(fs)
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	cfg.latency = *latency
	if fs.NArg() > 0 {
		return cfg, usageError{fmt.Errorf("unexpected argument %q", fs.Arg(0)), fs.Usage}
	}
	cfg.flags = sf
	var err error
	cfg.dataPath, err = dataPath()
	return cfg, err
}

func train(args []string, stderr io.Writer) int {
	cfg, err := parseTrain(args, stderr)
	if err != nil {
		return argFailure(stderr, "morse", err)
	}
	// notices holds the warnings the menu shows at start, or stderr when the
	// trainer stops before it.
	var notices []string
	menu := false
	defer func() {
		if !menu {
			for _, n := range notices {
				_, _ = fmt.Fprintln(stderr, "morse:", n)
			}
		}
	}()
	unlock, warning, err := lock(cfg.dataPath)
	if err != nil {
		return failure(stderr, "morse", err, 1)
	}
	defer unlock()
	if warning != "" {
		notices = append(notices, warning)
	}
	db, err := store.Open(cfg.dataPath)
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, err)
	}
	defer func() { _ = db.Close() }()
	saved, warning, err := savedSettings(db)
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, err)
	}
	if warning != "" {
		notices = append(notices, warning)
	}
	settings, err := cfg.flags.over(saved)
	if err != nil {
		return argFailure(stderr, "morse", err)
	}
	progress, err := db.Load()
	if err != nil {
		return openFailure(stderr, "morse", cfg.dataPath, err)
	}
	tone := audio.Tone{Frequency: settings.Tone, Volume: settings.Volume, Ramp: audio.DefaultRamp}
	synth, err := audio.NewSynth(sampleRate, tone)
	if err != nil {
		return failure(stderr, "morse", err, 2)
	}

	c := tui.Config{
		Settings: settings,
		Saved:    saved,
		Progress: progress,
		Store:    db,
		Notice:   strings.Join(notices, "\n"),
	}
	c.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) // #nosec G404 -- drill order needs no cryptographic randomness.
	c.Now = time.Now
	checker := update.Checker{
		Version: resolveVersion(version, debug.ReadBuildInfo), URL: latestURL, Now: time.Now,
		Load: db.UpdateCheck, Save: db.SaveUpdateCheck,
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
