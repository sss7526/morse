package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// stopPoll is how often play checks, while it waits for the sound to end,
// that the output still plays.
const stopPoll = 100 * time.Millisecond

type playConfig struct {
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
		_, _ = fmt.Fprintf(stderr, "usage: morse play [flags] TEXT\n\nWhitespace separates words, and <AR> writes a prosign.\n%s\n\nflags:\n", settingsUsage)
		fs.PrintDefaults()
	}
	sf := addSettingFlags(fs, false)
	dataPath := addDataFlag(fs)
	fs.DurationVar(&cfg.tone.Ramp, "ramp", audio.DefaultRamp, "rise and fall time of each element, at most 1s")
	latency := addLatencyFlag(fs)
	fs.DurationVar(&cfg.leadIn, "lead-in", 100*time.Millisecond, "silence before the first element, which gives an output device waking from suspend time to start")
	fs.BoolVar(&cfg.verbose, "v", false, "print the timeline length and the measured output latency")
	if err := parseFlags(fs, args); err != nil {
		return cfg, err
	}
	cfg.latency = *latency

	text := strings.Join(fs.Args(), " ")
	if strings.TrimSpace(text) == "" {
		return cfg, usageError{errors.New("no text to play"), fs.Usage}
	}
	path, err := dataPath()
	if err != nil {
		return cfg, err
	}
	saved, warning, err := readSettings(path)
	if err != nil {
		return cfg, err
	}
	if warning != "" {
		_, _ = fmt.Fprintln(stderr, "morse play:", warning)
	}
	settings, err := sf.over(saved)
	if err != nil {
		return cfg, err
	}
	cfg.tone.Frequency, cfg.tone.Volume = settings.Tone, settings.Volume
	if cfg.spans, err = timing.TextTimeline(text, settings.Speed()); err != nil {
		return cfg, err
	}
	if cfg.leadIn < 0 {
		return cfg, fmt.Errorf("lead-in %v is negative", cfg.leadIn)
	}
	return cfg, nil
}

func play(args []string, stdout, stderr io.Writer) int {
	cfg, err := parsePlay(args, stderr)
	if err != nil {
		return argFailure(stderr, "morse play", err)
	}
	synth, err := audio.NewSynth(sampleRate, cfg.tone)
	if err != nil {
		return failure(stderr, "morse play", err, 2)
	}

	stream, err := openAudio(synth.Render, cfg.latency)
	if err != nil {
		return failure(stderr, "morse play", err, 1)
	}
	defer func() { _ = stream.Close() }()

	if err := played(synth.Play(cfg.spans, cfg.leadIn), stream); err != nil {
		return failure(stderr, "morse play", err, 1)
	}

	// Play's channel closes when the synthesizer renders the last sample,
	// which then waits in the output buffer for the output latency.
	latency, err := stream.Latency()
	if err != nil {
		return failure(stderr, "morse play", err, 1)
	}
	time.Sleep(latency)

	if cfg.verbose {
		_, _ = fmt.Fprintf(stdout, "timeline %.3f s, output latency %.1f ms\n",
			timing.Total(cfg.spans).Seconds(), float64(latency)/float64(time.Millisecond))
	}
	return 0
}

// readSettings reads the settings of the database at path, which a trainer may
// have open, or the defaults when there is none. The warning is
// savedSettings'.
func readSettings(path string) (saved store.Settings, warning string, err error) {
	db, err := store.OpenReadOnly(path)
	if errors.Is(err, fs.ErrNotExist) {
		return store.DefaultSettings(), "", nil
	}
	if err != nil {
		return saved, "", err
	}
	defer func() { _ = db.Close() }()
	return savedSettings(db)
}

// played waits for done to close, or returns the error that stopped stream,
// after which done never closes.
func played(done <-chan struct{}, stream output.Stream) error {
	poll := time.NewTicker(stopPoll)
	defer poll.Stop()
	for {
		select {
		case <-done:
			return nil
		case <-poll.C:
			if err := stream.Err(); err != nil {
				return err
			}
		}
	}
}
