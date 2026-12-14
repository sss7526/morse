package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/timing"
)

const sampleRate = 48000

// openOutput opens the audio device. Tests replace it.
var openOutput = output.Open

type playConfig struct {
	speed   timing.Speed
	tone    audio.Tone
	latency time.Duration
	leadIn  time.Duration
	verbose bool
	spans   []timing.Span
}

func parsePlay(args []string, stderr io.Writer) (playConfig, error) {
	var cfg playConfig
	fs := flag.NewFlagSet("play", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "usage: morse play [flags] TEXT\n\nWhitespace separates words, and <AR> writes a prosign.\n\nflags:")
		fs.PrintDefaults()
	}
	fs.Float64Var(&cfg.speed.WPM, "wpm", 20, "character speed in words per minute")
	fs.Float64Var(&cfg.speed.FWPM, "fwpm", 0, "Farnsworth effective speed in words per minute; 0 sends at -wpm")
	fs.Float64Var(&cfg.tone.Frequency, "tone", audio.DefaultTone.Frequency, "tone frequency in hertz")
	fs.Float64Var(&cfg.tone.Volume, "volume", audio.DefaultTone.Volume, "peak amplitude from 0 to 1")
	fs.DurationVar(&cfg.tone.Ramp, "ramp", audio.DefaultTone.Ramp, "rise and fall time of each element")
	fs.DurationVar(&cfg.latency, "latency", 20*time.Millisecond, "output buffer length to request")
	fs.DurationVar(&cfg.leadIn, "lead-in", 100*time.Millisecond, "silence before the first element, which gives an output device waking from suspend time to start")
	fs.BoolVar(&cfg.verbose, "v", false, "print the timeline length and the measured output latency")
	if err := fs.Parse(args); err != nil {
		return cfg, err
	}

	text := strings.Join(fs.Args(), " ")
	if strings.TrimSpace(text) == "" {
		fs.Usage()
		return cfg, errors.New("no text to play")
	}
	words, err := code.Encode(text)
	if err != nil {
		return cfg, err
	}
	durations, err := cfg.speed.Durations()
	if err != nil {
		return cfg, err
	}
	if cfg.leadIn < 0 {
		return cfg, fmt.Errorf("lead-in %v is negative", cfg.leadIn)
	}
	if cfg.latency <= 0 {
		return cfg, fmt.Errorf("latency %v, want a positive duration", cfg.latency)
	}
	cfg.spans = timing.Timeline(words, durations)
	return cfg, nil
}

func play(args []string, stdout, stderr io.Writer) int {
	cfg, err := parsePlay(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse play:", err)
		return 2
	}
	synth, err := audio.NewSynth(sampleRate, cfg.tone)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse play:", err)
		return 2
	}

	stream, err := openOutput(synth.Render, output.Options{SampleRate: sampleRate, Latency: cfg.latency, AppName: "morse"})
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse play:", err)
		return 1
	}
	defer func() { _ = stream.Close() }()

	<-synth.Play(cfg.spans, cfg.leadIn)

	// Play's channel closes when the synthesizer renders the last sample,
	// which then waits in the output buffer for the output latency.
	latency, err := stream.Latency()
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "morse play:", err)
		return 1
	}
	time.Sleep(latency)

	if cfg.verbose {
		_, _ = fmt.Fprintf(stdout, "timeline %.3f s, output latency %.1f ms\n",
			timing.Total(cfg.spans).Seconds(), float64(latency)/float64(time.Millisecond))
	}
	return 0
}
