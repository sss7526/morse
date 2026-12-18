package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/configfile"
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

// parseAndLoad parses args as train does and reads the settings file.
func parseAndLoad(args []string) (trainConfig, error) {
	cfg, err := parseTrain(args, &bytes.Buffer{})
	if err != nil {
		return cfg, err
	}
	return cfg, cfg.loadSettings()
}

func TestParseTrainDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, err := parseAndLoad(nil)

	require.NoError(t, err)
	assert.Equal(t, store.DefaultSettings(), cfg.settings)
	assert.Equal(t, store.DefaultSettings(), cfg.saved)
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "morse")
	assert.Equal(t, filepath.Join(dir, "progress.json"), cfg.progress)
	assert.Equal(t, filepath.Join(dir, "settings.json"), cfg.settingsPath)
}

func TestParseTrainFlags(t *testing.T) {
	cfg, err := parseAndLoad([]string{
		"-wpm", "25", "-fwpm", "15", "-tone", "700", "-volume", "0.2", "-session", "30", "-pause", "1s",
		"-keyer", "iambic-b", "-dit-key", "z", "-dah-key", "x", "-straight-key", "ctrl+space",
	})
	require.NoError(t, err)
	want := store.Settings{
		Version: store.SettingsVersion, WPM: 25, FWPM: 15, Tone: 700, Volume: 0.2, Session: 30, PauseMS: 1000,
		Keyer: keyer.IambicB, StraightKey: "ctrl+space", DitKey: "z", DahKey: "x", UpdateCheck: true,
	}
	assert.Equal(t, want, cfg.settings)
	assert.Equal(t, store.DefaultSettings(), cfg.saved, "flags leave the saved settings alone")
}

func TestParseTrainFlagsGoPastTheSettingsScreen(t *testing.T) {
	cfg, err := parseAndLoad([]string{"-wpm", "80", "-fwpm", "2", "-session", "1000", "-pause", "5s"})
	require.NoError(t, err)
	assert.InDelta(t, 80, cfg.settings.WPM, 0)
	assert.InDelta(t, 2, cfg.settings.FWPM, 0)
	assert.Equal(t, 1000, cfg.settings.Session)
	assert.Equal(t, 5000, cfg.settings.PauseMS)

	cfg, err = parseAndLoad([]string{"-wpm", "4", "-session", "1"})
	require.NoError(t, err)
	assert.InDelta(t, 4, cfg.settings.WPM, 0)
	assert.Equal(t, 1, cfg.settings.Session)
}

func TestParseTrainReadsSavedSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	saved := store.DefaultSettings()
	saved.WPM, saved.Tone, saved.Keyer = 18, 650, keyer.Tap
	require.NoError(t, store.SaveSettings(path, saved))

	cfg, err := parseAndLoad([]string{"-settings", path, "-tone", "800"})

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
		_, err := parseAndLoad(append([]string{"-progress", "p.json"}, args...))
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
	assert.Same(t, f, (*got).Output)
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
	assert.Equal(t, "https://github.com/sss7526/morse/releases/latest", (*got).ReleasePage)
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
	reloaded, _, err := store.LoadSettings(path)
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
		f.Record(drill.Course{Kind: drill.Read, Material: drill.Characters}).Course.Level = 3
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

func TestTrainHoldsItsFilesWhileItRuns(t *testing.T) {
	fakeOutput(t)
	dir := t.TempDir()
	files := []string{filepath.Join(dir, "p.json"), filepath.Join(dir, "s.json")}
	ran := false
	testutil.Swap(t, &runProgram, func(*tui.Config) error {
		ran = true
		for _, path := range files {
			_, err := configfile.Lock(path)
			require.ErrorIs(t, err, configfile.ErrLocked, path)
		}
		return nil
	})

	require.Equal(t, 0, run([]string{"-progress", files[0], "-settings", files[1]}, &bytes.Buffer{}, &bytes.Buffer{}))

	require.True(t, ran)
	for _, path := range files {
		unlock, err := configfile.Lock(path)
		require.NoError(t, err, "the trainer frees %s when it quits", path)
		unlock()
	}
}

func TestTrainRefusesFilesAnotherMorseHolds(t *testing.T) {
	fakeOutput(t)
	dir := t.TempDir()
	progress, settings := filepath.Join(dir, "p.json"), filepath.Join(dir, "s.json")
	for _, held := range []string{progress, settings} {
		got := fakeProgram(t)
		unlock, err := configfile.Lock(held)
		require.NoError(t, err)
		var stderr bytes.Buffer

		code := run([]string{"-progress", progress, "-settings", settings}, &bytes.Buffer{}, &stderr)
		unlock()

		assert.Equal(t, 1, code, held)
		assert.Equal(t, "morse: "+held+" is open in another morse\n", stderr.String())
		assert.Nil(t, *got, "the trainer does not start")
	}
	unlock, err := configfile.Lock(progress)
	require.NoError(t, err, "a refusal frees the files locked before it")
	unlock()
}

func TestTrainLocksTheSettingsBeforeReadingThem(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	dir := t.TempDir()
	settings := filepath.Join(dir, "s.json")
	require.NoError(t, os.WriteFile(settings, []byte("{"), 0o600))
	unlock, err := configfile.Lock(settings)
	require.NoError(t, err)
	defer unlock()
	var stderr bytes.Buffer

	code := run([]string{"-progress", filepath.Join(dir, "p.json"), "-settings", settings}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse: "+settings+" is open in another morse\n", stderr.String(),
		"the file another morse holds goes unread")
	assert.Nil(t, *got)
}

func TestTrainRefusesOneFileForBoth(t *testing.T) {
	fakeProgram(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "both.json")
	link := filepath.Join(dir, "link.json")
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0o600))
	require.NoError(t, os.Symlink(path, link))

	missing := filepath.Join(dir, "none.json")

	for _, pair := range [][2]string{
		{path, path}, {path, link}, {path, filepath.Join(dir, ".", "both.json")}, {missing, missing},
	} {
		var stderr bytes.Buffer
		code := run([]string{"-progress", pair[0], "-settings", pair[1]}, &bytes.Buffer{}, &stderr)
		assert.Equal(t, 2, code, pair)
		assert.Contains(t, stderr.String(), "morse: -progress and -settings both name "+pair[0]+"\n", pair)
	}
}

func TestTrainWarnsOfALockItCannotTake(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	dir := t.TempDir()
	progress := filepath.Join(dir, "p.json")
	require.NoError(t, os.Mkdir(progress+".lock", 0o700))
	_, lockErr := configfile.Lock(progress)
	require.Error(t, lockErr)
	var stderr bytes.Buffer

	code := run([]string{"-progress", progress, "-settings", filepath.Join(dir, "s.json")}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code, "the trainer runs without the lock")
	require.NotNil(t, *got)
	assert.Equal(t, lockErr.Error()+"; another morse could change the file too", (*got).Notice)
	assert.Empty(t, stderr.String(), "the menu would cover a line on stderr")
}

func TestTrainPrintsItsWarningsWhenItStopsBeforeTheMenu(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	dir := t.TempDir()
	progress, settings := filepath.Join(dir, "p.json"), filepath.Join(dir, "s.json")
	require.NoError(t, os.Mkdir(progress+".lock", 0o700))
	_, lockErr := configfile.Lock(progress)
	require.Error(t, lockErr)
	require.NoError(t, os.WriteFile(settings, []byte(`{"version": 1, "wmp": 30, "fwpm": 25}`), 0o600))
	_, _, settingsErr := store.LoadSettings(settings)
	require.Error(t, settingsErr)
	var stderr bytes.Buffer

	code := run([]string{"-progress", progress, "-settings", settings}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 2, code)
	assert.Nil(t, *got)
	assert.Equal(t, "morse: "+settingsErr.Error()+"\n"+
		"morse: "+lockErr.Error()+"; another morse could change the file too\n"+
		"morse: "+settings+`: unknown setting "wmp", ignored`+"\n", stderr.String())
}

func TestTrainShowsItsWarningsOnTheMenu(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	dir := t.TempDir()
	progress, settings := filepath.Join(dir, "p.json"), filepath.Join(dir, "s.json")
	require.NoError(t, os.Mkdir(progress+".lock", 0o700))
	_, lockErr := configfile.Lock(progress)
	require.Error(t, lockErr)
	require.NoError(t, os.WriteFile(settings, []byte(`{"version": 1, "updatecheck": false}`), 0o600))

	code := run([]string{"-progress", progress, "-settings", settings}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	require.NotNil(t, *got)
	assert.Equal(t, lockErr.Error()+"; another morse could change the file too\n"+
		settings+`: unknown setting "updatecheck", ignored`, (*got).Notice)
	assert.True(t, (*got).Settings.UpdateCheck)
}
