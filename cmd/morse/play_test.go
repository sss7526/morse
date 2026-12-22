package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
	"github.com/sss7526/morse/internal/tui"
)

// stoppedStream is an output its sound server has closed: it renders
// nothing.
type stoppedStream struct{}

func (stoppedStream) Latency() (time.Duration, error) { return 0, output.ErrClosed }
func (stoppedStream) Err() error                      { return output.ErrClosed }
func (stoppedStream) Close() error                    { return nil }

func TestParsePlay(t *testing.T) {
	var stderr bytes.Buffer

	cfg, err := parsePlay([]string{"-wpm", "25", "-fwpm", "15", "-tone", "700", "-v", "cq", "de", "<ar>"}, &stderr)

	require.NoError(t, err)
	assert.Equal(t, timingtest.Timeline(t, "cq de <ar>", timing.Speed{WPM: 25, FWPM: 15}), cfg.spans)
	assert.InDelta(t, 700.0, cfg.tone.Frequency, 0)
	assert.True(t, cfg.verbose)
	d := timingtest.Durations(t, timing.Speed{WPM: 25, FWPM: 15})
	// CQ has 8 elements, DE 4 and <AR> 5.
	downs := 0
	for _, s := range cfg.spans {
		if s.Down {
			downs++
		}
	}
	assert.Equal(t, 17, downs)
	assert.Equal(t, d.Mark(true), cfg.spans[0].Duration)
	assert.Empty(t, stderr.String())
}

func TestParsePlayUsesSavedSettings(t *testing.T) {
	saved := store.DefaultSettings()
	saved.WPM, saved.Tone, saved.Volume = 15, 700, 0.3
	path := saveSettings(t, saved)

	cfg, err := parsePlay([]string{"-data", path, "-volume", "0.1", "e"}, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, timingtest.Timeline(t, "e", timing.Speed{WPM: 15}), cfg.spans)
	assert.InDelta(t, 700, cfg.tone.Frequency, 0)
	assert.InDelta(t, 0.1, cfg.tone.Volume, 0)
	assert.Equal(t, audio.DefaultRamp, cfg.tone.Ramp)
}

func TestParsePlayErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"   "},
		{"CQ#"},
		{"-wpm", "0", "CQ"},
		{"-wpm", "20", "-fwpm", "30", "CQ"},
		{"-lead-in", "-1s", "CQ"},
		{"-latency", "0s", "CQ"},
		{"-nosuchflag", "CQ"},
		{"-noise", "0.5", "CQ"},
	} {
		_, err := parsePlay(args, &bytes.Buffer{})
		assert.Error(t, err, "args %q", args)
	}
}

func TestParsePlayChecksTheSettingsBeforeTheText(t *testing.T) {
	_, err := parsePlay([]string{"-wpm", "0", "CQ#"}, &bytes.Buffer{})
	require.ErrorIs(t, err, timing.ErrSpeed)
}

func TestPlayReadsSettingsBesideATrainer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	fakeOutput(t)
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		saved := cfg.Saved
		saved.WPM = 15
		require.NoError(t, cfg.Store.SaveSettings(saved))

		play, err := parsePlay([]string{"-data", path, "e"}, &bytes.Buffer{})

		require.NoError(t, err)
		assert.Equal(t, timingtest.Timeline(t, "e", timing.Speed{WPM: 15}), play.spans)
		return nil
	})

	require.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))
}

func TestPlayWithoutAFileCreatesNone(t *testing.T) {
	dir := t.TempDir()

	cfg, err := parsePlay([]string{"-data", filepath.Join(dir, "morse", "morse.db"), "e"}, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, timingtest.Timeline(t, "e", store.DefaultSettings().Speed()), cfg.spans)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func TestPlayWarnsOfSettingsItCannotUse(t *testing.T) {
	path := saveSettings(t, store.DefaultSettings())
	spoilSettings(t, path)
	var stderr bytes.Buffer

	cfg, err := parsePlay([]string{"-data", path, "e"}, &stderr)

	require.NoError(t, err)
	assert.Contains(t, stderr.String(), "morse play: store: "+path+": invalid settings: wpm cannot be fast")
	assert.Contains(t, stderr.String(), "; using the defaults\n")
	assert.Equal(t, timingtest.Timeline(t, "e", store.DefaultSettings().Speed()), cfg.spans)
}

func TestPlayRefusesAFileThatIsNoDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))

	_, err := parsePlay([]string{"-data", path, "e"}, &bytes.Buffer{})

	require.ErrorIs(t, err, store.ErrFormat)
}

func TestPlayRendersWholeTimeline(t *testing.T) {
	f := fakeOutput(t)
	var stdout, stderr bytes.Buffer

	code := play([]string{"-v", "-lead-in", "0s", "-latency", "35ms", "PARIS"}, &stdout, &stderr)

	assert.Equal(t, 0, code)
	assert.Empty(t, stderr.String())
	assert.Equal(t, "timeline 2.580 s, output latency 1.0 ms\n", stdout.String())
	assert.Equal(t, output.Options{SampleRate: sampleRate, Latency: 35 * time.Millisecond, AppName: "morse"}, f.opts)
	f.mu.Lock()
	defer f.mu.Unlock()
	// 2.580 s at 48 kHz, plus the final 5 ms fall.
	assert.GreaterOrEqual(t, f.rendered, 2580*48+240)
}

func TestPlayWaitsOutTheLatency(t *testing.T) {
	f := fakeOutput(t)
	f.latency = 300 * time.Millisecond
	start := time.Now()

	code := play([]string{"-lead-in", "0s", "E"}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.GreaterOrEqual(t, time.Since(start), f.latency, "the last sound is still in the output's buffer")
}

func TestPlayOutputError(t *testing.T) {
	testutil.Swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		return nil, errors.New("no device")
	})
	var stderr bytes.Buffer

	code := play([]string{"E"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse play: no device\n", stderr.String())
}

func TestPlayEndsWhenTheOutputStops(t *testing.T) {
	testutil.Swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		return stoppedStream{}, nil
	})
	var stderr bytes.Buffer
	code := make(chan int, 1)

	go func() { code <- play([]string{"PARIS"}, &bytes.Buffer{}, &stderr) }()

	select {
	case got := <-code:
		assert.Equal(t, 1, got)
		assert.Equal(t, "morse play: output: stream closed\n", stderr.String())
	case <-time.After(2 * time.Second):
		require.FailNow(t, "play still waits on a stopped output")
	}
}

func TestPlayHelp(t *testing.T) {
	var stderr bytes.Buffer

	code := play([]string{"-h"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code)
	assert.Contains(t, stderr.String(), "usage: morse play")
	assert.Contains(t, stderr.String(), "-fwpm")
}
