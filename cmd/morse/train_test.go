package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/tui"
)

// fakeProgram replaces runProgram and records the config it was given.
func fakeProgram(t *testing.T) **tui.Config {
	t.Helper()
	var got *tui.Config
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		got = cfg
		return nil
	})
	return &got
}

func TestParseTrainDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := parseTrain(nil, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, store.DefaultSettings(), cfg.settings)
	assert.Equal(t, store.DefaultSettings(), cfg.saved)
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "morse")
	assert.Equal(t, filepath.Join(dir, "progress.json"), cfg.progress)
	assert.Equal(t, filepath.Join(dir, "settings.json"), cfg.settingsPath)
}

func TestParseTrainFlags(t *testing.T) {
	cfg, err := parseTrain([]string{
		"-wpm", "25", "-fwpm", "15", "-tone", "700", "-volume", "0.2", "-session", "30", "-pause", "1s",
		"-keyer", "iambic-b", "-dit-key", "z", "-dah-key", "x", "-straight-key", "ctrl+space",
	}, &bytes.Buffer{})
	require.NoError(t, err)
	want := store.Settings{
		Version: store.SettingsVersion, WPM: 25, FWPM: 15, Tone: 700, Volume: 0.2, Session: 30, PauseMS: 1000,
		Keyer: keyer.IambicB, StraightKey: "ctrl+space", DitKey: "z", DahKey: "x", UpdateCheck: true,
	}
	assert.Equal(t, want, cfg.settings)
	assert.Equal(t, store.DefaultSettings(), cfg.saved, "flags leave the saved settings alone")
}

func TestParseTrainReadsSavedSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	saved := store.DefaultSettings()
	saved.WPM, saved.Tone, saved.Keyer = 18, 650, keyer.Tap
	require.NoError(t, store.SaveSettings(path, saved))

	cfg, err := parseTrain([]string{"-settings", path, "-tone", "800"}, &bytes.Buffer{})

	require.NoError(t, err)
	assert.Equal(t, saved, cfg.saved)
	assert.InDelta(t, 18, cfg.settings.WPM, 0, "an unset flag keeps the saved value")
	assert.InDelta(t, 800, cfg.settings.Tone, 0, "a set flag overrides it")
	assert.Equal(t, keyer.Tap, cfg.settings.Keyer)
	assert.Equal(t, path, cfg.settingsPath)
}

func TestParseTrainRejectsBadSettingsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 1, "volume": 3}`), 0o600))
	var stderr bytes.Buffer
	assert.Equal(t, 2, run([]string{"-settings", path}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), path)
}

func TestTrainHelpNamesTheKeyers(t *testing.T) {
	var stderr bytes.Buffer

	code := run([]string{"train", "-h"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code)
	assert.Contains(t, stderr.String(), "send drill keyer: straight, iambic-a, iambic-b or tap;")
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
		{"-tone", "50"},
		{"-volume", "2"},
		{"-keyer", "bug"},
		{"-dit-key", ""},
		{"-straight-key", "esc"},
		{"-dah-key", "tab"},
		{"-dit-key", "x", "-dah-key", "x"},
	} {
		_, err := parseTrain(append([]string{"-progress", "p.json"}, args...), &bytes.Buffer{})
		assert.Error(t, err, "args %q", args)
	}
}

func TestKeytestCommand(t *testing.T) {
	calls := 0
	testutil.Swap(t, &runKeytest, func() error { calls++; return nil })
	assert.Equal(t, 0, run([]string{"keytest"}, &bytes.Buffer{}, &bytes.Buffer{}))
	assert.Equal(t, 1, calls)

	var stderr bytes.Buffer
	runKeytest = func() error { return errors.New("no terminal") }
	assert.Equal(t, 1, run([]string{"keytest"}, &bytes.Buffer{}, &stderr))
	assert.Equal(t, "morse keytest: no terminal\n", stderr.String())

	assert.Equal(t, 2, run([]string{"keytest", "extra"}, &bytes.Buffer{}, &bytes.Buffer{}))
}

func TestBareMorseRunsTrainer(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	f := fakeOutput(t)
	got := fakeProgram(t)

	code := run(nil, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	require.NotNil(t, *got)
	assert.NotNil(t, (*got).Sound)
	assert.Equal(t, output.Options{SampleRate: sampleRate, Latency: defaultLatency, AppName: "morse"}, f.opts)
	assert.Equal(t, time.Millisecond, (*got).Latency)
	assert.Empty(t, (*got).Progress.Modes)
}

func TestTrainChecksForUpdates(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	state := filepath.Join(t.TempDir(), "morse", "update.json")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "morse/v0.1.0", r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.0"}`))
	}))
	defer srv.Close()
	testutil.Swap(t, &latestURL, srv.URL)
	testutil.Swap(t, &version, "v0.1.0")
	testutil.Swap(t, &updateState, func() (string, error) { return state, nil })

	code := run([]string{"-progress", filepath.Join(t.TempDir(), "p.json")}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	require.NotNil(t, (*got).NewerRelease)
	assert.Equal(t, "v0.3.0", (*got).NewerRelease())
	assert.FileExists(t, state)
}

func TestTrainFlagsWithoutSubcommand(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.json")

	code := run([]string{"-wpm", "25", "-progress", path}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.InDelta(t, 25.0, (*got).Settings.WPM, 0)
}

func TestTrainSavesSettingsToTheSettingsFile(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "s.json")

	code := run([]string{"-progress", filepath.Join(dir, "p.json"), "-settings", path, "-wpm", "30"}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	saved := (*got).Saved
	saved.Volume = 0.25
	require.NoError(t, (*got).SaveSettings(saved))
	reloaded, err := store.LoadSettings(path)
	require.NoError(t, err)
	assert.Equal(t, saved, reloaded)
	assert.InDelta(t, 20, reloaded.WPM, 0)
}

func TestTrainWithoutAudio(t *testing.T) {
	testutil.Swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		return nil, errors.New("no server")
	})
	got := fakeProgram(t)

	code := run([]string{"train", "-progress", filepath.Join(t.TempDir(), "p.json")}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Nil(t, (*got).Sound)
	assert.EqualError(t, (*got).SoundError, "no server")
}

func TestTrainLoadsAndSavesProgress(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := saveProgress(t, func(f *store.File) {
		f.Record(drill.Course{Kind: drill.Read, Material: drill.Characters}, "KMU").Course.Level = 3
	})

	code := run([]string{"train", "-progress", path}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	assert.Equal(t, 3, (*got).Progress.Modes["read"].Course.Level)
	(*got).Progress.Modes["read"].Course.Level = 2
	require.NoError(t, (*got).Save((*got).Progress))
	reloaded, err := store.Load(path)
	require.NoError(t, err)
	assert.Equal(t, 2, reloaded.Modes["read"].Course.Level)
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
