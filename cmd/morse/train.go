package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"runtime/debug"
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
	settings     store.Settings
	saved        store.Settings
	settingsPath string
	latency      time.Duration
	progress     string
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
	progress := addProgressFlag(fs)
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	cfg.latency = *latency
	if fs.NArg() > 0 {
		return cfg, usageError{fmt.Errorf("unexpected argument %q", fs.Arg(0)), fs.Usage}
	}
	var err error
	if cfg.settings, cfg.saved, cfg.settingsPath, err = sf.load(); err != nil {
		return cfg, err
	}
	if cfg.progress, err = progress(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func train(args []string, stderr io.Writer) int {
	cfg, err := parseTrain(args, stderr)
	if err != nil {
		return argFailure(stderr, "morse", err)
	}
	tone := audio.Tone{Frequency: cfg.settings.Tone, Volume: cfg.settings.Volume, Ramp: audio.DefaultRamp}
	synth, err := audio.NewSynth(sampleRate, tone)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 2
	}
	progress, err := store.Load(cfg.progress)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 1
	}

	c := tui.Config{
		Settings:     cfg.settings,
		Saved:        cfg.saved,
		SaveSettings: func(s store.Settings) error { return store.SaveSettings(cfg.settingsPath, s) },
		Progress:     progress,
		Save:         func(f *store.File) error { return store.Save(cfg.progress, f) },
	}
	c.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) // #nosec G404 -- drill order needs no cryptographic randomness.
	c.Now = time.Now
	checker := update.Checker{Version: resolveVersion(version, debug.ReadBuildInfo), URL: latestURL, Now: time.Now}
	if path, err := updateState(); err == nil {
		checker.StatePath = path
	}
	c.NewerRelease = checker.Newer

	stream, err := openAudio(synth.Render, cfg.latency)
	if err != nil {
		c.SoundError = err
	} else {
		defer func() { _ = stream.Close() }()
		c.Sound = synth
		if latency, err := stream.Latency(); err == nil {
			c.Latency = latency
		}
	}

	if err := runProgram(&c); err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 1
	}
	return 0
}
