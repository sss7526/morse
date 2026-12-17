package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// fakeStream renders continuously, as fast as the CPU allows, until Close.
type fakeStream struct {
	opts     output.Options
	stop     chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	rendered int
}

func (f *fakeStream) Latency() (time.Duration, error) { return time.Millisecond, nil }

func (f *fakeStream) Close() error {
	close(f.stop)
	f.wg.Wait()
	return nil
}

func fakeOutput(t *testing.T) *fakeStream {
	t.Helper()
	f := &fakeStream{stop: make(chan struct{})}
	swap(t, &openOutput, func(render output.Render, opts output.Options) (output.Stream, error) {
		f.opts = opts
		f.wg.Go(func() {
			buf := make([]float32, 480)
			for {
				select {
				case <-f.stop:
					return
				default:
					render(buf)
					f.mu.Lock()
					f.rendered += len(buf)
					f.mu.Unlock()
				}
			}
		})
		return f, nil
	})
	return f
}

// timeline returns the spans that play text at speed.
func timeline(t *testing.T, text string, speed timing.Speed) []timing.Span {
	t.Helper()
	spans, err := timing.TextTimeline(text, speed)
	require.NoError(t, err)
	return spans
}

func TestParsePlay(t *testing.T) {
	var stderr bytes.Buffer

	cfg, err := parsePlay([]string{"-wpm", "25", "-fwpm", "15", "-tone", "700", "-v", "cq", "de", "<ar>"}, &stderr)

	require.NoError(t, err)
	assert.Equal(t, timeline(t, "cq de <ar>", timing.Speed{WPM: 25, FWPM: 15}), cfg.spans)
	assert.InDelta(t, 700.0, cfg.tone.Frequency, 0)
	assert.True(t, cfg.verbose)
	d, err := timing.Speed{WPM: 25, FWPM: 15}.Durations()
	require.NoError(t, err)
	// CQ has 8 elements, DE 4 and <AR> 5.
	downs := 0
	for _, s := range cfg.spans {
		if s.Down {
			downs++
		}
	}
	assert.Equal(t, 17, downs)
	assert.Equal(t, d.Dah, cfg.spans[0].Duration)
	assert.Empty(t, stderr.String())
}

func TestParsePlayUsesSavedSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	saved := store.DefaultSettings()
	saved.WPM, saved.Tone, saved.Volume = 15, 700, 0.3
	require.NoError(t, store.SaveSettings(path, saved))

	cfg, err := parsePlay([]string{"-settings", path, "-volume", "0.1", "e"}, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, timeline(t, "e", timing.Speed{WPM: 15}), cfg.spans)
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
	} {
		_, err := parsePlay(args, &bytes.Buffer{})
		assert.Error(t, err, "args %q", args)
	}
}

func TestParsePlayChecksTheSettingsBeforeTheText(t *testing.T) {
	_, err := parsePlay([]string{"-wpm", "0", "CQ#"}, &bytes.Buffer{})
	require.ErrorIs(t, err, timing.ErrSpeed)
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

func TestPlayOutputError(t *testing.T) {
	swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		return nil, errors.New("no device")
	})
	var stderr bytes.Buffer

	code := play([]string{"E"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse play: no device\n", stderr.String())
}

func TestPlayHelp(t *testing.T) {
	var stderr bytes.Buffer

	code := play([]string{"-h"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code)
	assert.Contains(t, stderr.String(), "usage: morse play")
	assert.Contains(t, stderr.String(), "-fwpm")
}
