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

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/tui"
)

// fakeProgram replaces runProgram and records the config it was given.
func fakeProgram(t *testing.T) **tui.Config {
	t.Helper()
	var got *tui.Config
	previous := runProgram
	t.Cleanup(func() { runProgram = previous })
	runProgram = func(cfg *tui.Config) error {
		got = cfg
		return nil
	}
	return &got
}

func TestParseTrainDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := parseTrain(nil, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, timing.Speed{WPM: 20}, cfg.tui.Speed)
	assert.Equal(t, 50, cfg.tui.Session)
	assert.Equal(t, 500*time.Millisecond, cfg.tui.Pause)
	assert.Equal(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "morse", "progress.json"), cfg.progress)
}

func TestParseTrainErrors(t *testing.T) {
	for _, args := range [][]string{
		{"-wpm", "0"},
		{"-wpm", "15", "-fwpm", "20"},
		{"-session", "0"},
		{"-pause", "-1s"},
		{"-latency", "0s"},
		{"extra"},
		{"-nosuchflag"},
	} {
		_, err := parseTrain(args, &bytes.Buffer{})
		assert.Error(t, err, "args %q", args)
	}
}

func TestBareMorseRunsTrainer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fakeOutput(t)
	got := fakeProgram(t)

	code := run(nil, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	require.NotNil(t, *got)
	assert.NotNil(t, (*got).Sound)
	assert.Equal(t, time.Millisecond, (*got).Latency)
	assert.Empty(t, (*got).Progress.Modes)
}

func TestTrainFlagsWithoutSubcommand(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.json")

	code := run([]string{"-wpm", "25", "-progress", path}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.InDelta(t, 25.0, (*got).Speed.WPM, 0)
}

func TestTrainWithoutAudio(t *testing.T) {
	previous := openOutput
	t.Cleanup(func() { openOutput = previous })
	openOutput = func(output.Render, output.Options) (output.Stream, error) {
		return nil, errors.New("no server")
	}
	got := fakeProgram(t)

	code := run([]string{"train", "-progress", filepath.Join(t.TempDir(), "p.json")}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Nil(t, (*got).Sound)
	assert.EqualError(t, (*got).SoundError, "no server")
}

func TestTrainLoadsAndSavesProgress(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	f.Record(drill.Read, "KMU").Course.Level = 3
	require.NoError(t, store.Save(path, f))

	code := run([]string{"train", "-progress", path}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	assert.Equal(t, 3, (*got).Progress.Modes[drill.Read].Course.Level)
	(*got).Progress.Modes[drill.Read].Course.Level = 2
	require.NoError(t, (*got).Save((*got).Progress))
	reloaded, err := store.Load(path)
	require.NoError(t, err)
	assert.Equal(t, 2, reloaded.Modes[drill.Read].Course.Level)
}

func TestTrainRejectsBadProgress(t *testing.T) {
	fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
	var stderr bytes.Buffer

	code := run([]string{"train", "-progress", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "morse: store:")
}
