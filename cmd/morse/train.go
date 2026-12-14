package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/tui"
)

// runProgram runs the TUI. Tests replace it.
var runProgram = func(cfg *tui.Config) error {
	_, err := tea.NewProgram(tui.New(cfg)).Run()
	return err
}

type trainConfig struct {
	tui      tui.Config
	tone     audio.Tone
	latency  time.Duration
	progress string
}

func parseTrain(args []string, stderr io.Writer) (trainConfig, error) {
	cfg := trainConfig{tone: audio.DefaultTone}
	fs := flag.NewFlagSet("train", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: morse [train] [flags]\n\nflags:")
		fs.PrintDefaults()
	}
	fs.Float64Var(&cfg.tui.Speed.WPM, "wpm", 20, "character speed in words per minute")
	fs.Float64Var(&cfg.tui.Speed.FWPM, "fwpm", 0, "Farnsworth effective speed in words per minute; 0 sends at -wpm")
	fs.Float64Var(&cfg.tone.Frequency, "tone", audio.DefaultTone.Frequency, "tone frequency in hertz")
	fs.Float64Var(&cfg.tone.Volume, "volume", audio.DefaultTone.Volume, "peak amplitude from 0 to 1")
	fs.IntVar(&cfg.tui.Session, "session", 50, "answers per session")
	fs.DurationVar(&cfg.tui.Pause, "pause", 500*time.Millisecond, "gap after a correct answer before the next prompt")
	fs.DurationVar(&cfg.latency, "latency", 20*time.Millisecond, "output buffer length to request")
	fs.StringVar(&cfg.progress, "progress", "", "progress file (default: morse/progress.json in the user config directory)")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if fs.NArg() > 0 {
		fs.Usage()
		return cfg, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}
	if _, err := cfg.tui.Speed.Durations(); err != nil {
		return cfg, err
	}
	if cfg.tui.Session < 1 {
		return cfg, fmt.Errorf("session %d, want at least 1", cfg.tui.Session)
	}
	if cfg.tui.Pause < 0 {
		return cfg, fmt.Errorf("pause %v is negative", cfg.tui.Pause)
	}
	if cfg.latency <= 0 {
		return cfg, fmt.Errorf("latency %v, want a positive duration", cfg.latency)
	}
	if cfg.progress == "" {
		path, err := store.DefaultPath()
		if err != nil {
			return cfg, err
		}
		cfg.progress = path
	}
	return cfg, nil
}

func train(args []string, stderr io.Writer) int {
	cfg, err := parseTrain(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 2
	}
	synth, err := audio.NewSynth(sampleRate, cfg.tone)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 2
	}
	progress, err := store.Load(cfg.progress)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse:", err)
		return 1
	}

	c := cfg.tui
	c.Progress = progress
	c.Save = func(f *store.File) error { return store.Save(cfg.progress, f) }
	c.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) // #nosec G404 -- drill order needs no cryptographic randomness.
	c.Now = time.Now

	stream, err := openOutput(synth.Render, output.Options{SampleRate: sampleRate, Latency: cfg.latency, AppName: "morse"})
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
