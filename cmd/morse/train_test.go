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
	"github.com/sss7526/morse/internal/update"
)

// parseOver parses args as train does and applies the flags to the settings
// a new learner starts with.
func parseOver(args []string) (trainConfig, store.Settings, error) {
	cfg, err := parseTrain(args, &bytes.Buffer{})
	if err != nil {
		return cfg, store.Settings{}, err
	}
	s, err := cfg.flags.over(store.DefaultSettings())
	return cfg, s, err
}

func TestParseTrainDefaults(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg, settings, err := parseOver(nil)

	require.NoError(t, err)
	assert.Equal(t, store.DefaultSettings(), settings)
	assert.Equal(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "morse", "morse.db"), cfg.dataPath)
}

func TestParseTrainFlags(t *testing.T) {
	_, settings, err := parseOver([]string{
		"-wpm", "25", "-fwpm", "15", "-tone", "700", "-volume", "0.2", "-noise", "0.5", "-session", "30", "-pause", "1s",
		"-keyer", "iambic-b", "-dit-key", "z", "-dah-key", "x", "-straight-key", "ctrl+space",
	})
	require.NoError(t, err)
	want := store.DefaultSettings()
	want.WPM, want.FWPM, want.Tone, want.Volume = 25, 15, 700, 0.2
	want.Noise, want.Session, want.PauseMS = 0.5, 30, 1000
	want.Keyer, want.StraightKey, want.DitKey, want.DahKey = keyer.IambicB, "ctrl+space", "z", "x"
	assert.Equal(t, want, settings)
}

func TestParseTrainFlagsGoPastTheSettingsScreen(t *testing.T) {
	_, settings, err := parseOver([]string{"-wpm", "80", "-fwpm", "2", "-session", "1000", "-pause", "5s"})
	require.NoError(t, err)
	assert.InDelta(t, 80, settings.WPM, 0)
	assert.InDelta(t, 2, settings.FWPM, 0)
	assert.Equal(t, 1000, settings.Session)
	assert.Equal(t, 5000, settings.PauseMS)

	_, settings, err = parseOver([]string{"-wpm", "4", "-session", "1"})
	require.NoError(t, err)
	assert.InDelta(t, 4, settings.WPM, 0)
	assert.Equal(t, 1, settings.Session)
}

func TestTrainReadsSavedSettings(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	saved := store.DefaultSettings()
	saved.WPM, saved.Tone, saved.Keyer = 18, 650, keyer.Tap

	require.Equal(t, 0, run([]string{"-data", saveSettings(t, saved), "-tone", "800"}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, saved, (*got).Saved, "flags leave the saved settings alone")
	want := saved
	want.Tone = 800
	assert.Equal(t, want, (*got).Settings, "an unset flag keeps the saved value")
}

func TestTrainStartsOnTheDefaultsWhenItCannotUseTheSettings(t *testing.T) {
	fakeOutput(t)
	path := saveSettings(t, store.DefaultSettings())
	spoilSettings(t, path)
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		assert.Equal(t, store.DefaultSettings(), cfg.Settings)
		assert.Contains(t, cfg.Notice, "invalid settings: wpm cannot be fast")
		assert.Contains(t, cfg.Notice, "; using the defaults")
		return cfg.Store.SaveSettings(cfg.Saved)
	})

	require.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, store.DefaultSettings(), loadSettings(t, path), "the next save mends them")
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
		{"-noise", "3"},
		{"-keyer", "bug"},
		{"-dit-key", ""},
		{"-straight-key", "esc"},
		{"-dah-key", "tab"},
		{"-dit-key", "x", "-dah-key", "x"},
	} {
		_, _, err := parseOver(append([]string{"-data", "p.db"}, args...))
		assert.Error(t, err, "args %q", args)
	}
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
	assert.Empty(t, (*got).Progress.Courses)
}

func TestTrainChecksForUpdates(t *testing.T) {
	fakeOutput(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "morse/v0.1.0", r.Header.Get("User-Agent"))
		_, _ = w.Write([]byte(`{"tag_name":"v0.3.0"}`))
	}))
	defer srv.Close()
	testutil.Swap(t, &latestURL, srv.URL)
	testutil.Swap(t, &version, "v0.1.0")

	path := filepath.Join(t.TempDir(), "p.db")
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		assert.Equal(t, "v0.3.0", cfg.NewerRelease())
		assert.Equal(t, update.PageURL, cfg.ReleasePage)
		return nil
	})

	require.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	db, err := store.Open(path)
	require.NoError(t, err)
	_, latest, err := db.UpdateCheck()
	require.NoError(t, errors.Join(err, db.Close()))
	assert.Equal(t, "v0.3.0", latest)
}

func TestTrainFlagsWithoutSubcommand(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.db")

	code := run([]string{"-wpm", "25", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.InDelta(t, 25.0, (*got).Settings.WPM, 0)
}

func TestTrainSavesSettings(t *testing.T) {
	fakeOutput(t)
	path := filepath.Join(t.TempDir(), "p.db")
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		saved := cfg.Saved
		saved.Volume = 0.25
		return cfg.Store.SaveSettings(saved)
	})

	require.Equal(t, 0, run([]string{"-data", path, "-wpm", "30"}, &bytes.Buffer{}, &bytes.Buffer{}))

	want := store.DefaultSettings()
	want.Volume = 0.25
	assert.Equal(t, want, loadSettings(t, path))
}

func TestTrainWithoutAudio(t *testing.T) {
	testutil.Swap(t, &openOutput, func(output.Render, output.Options) (output.Stream, error) {
		return nil, errors.New("no server")
	})
	got := fakeProgram(t)

	code := run([]string{"train", "-data", filepath.Join(t.TempDir(), "p.db")}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Nil(t, (*got).Sound)
	assert.EqualError(t, (*got).SoundError, "no server")
}

func TestTrainLoadsAndSavesProgress(t *testing.T) {
	fakeOutput(t)
	read := drill.Course{Skill: drill.Read, Material: drill.Characters}
	path := saveCourses(t, map[drill.Course]int{read: 3})
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		assert.Equal(t, 3, cfg.Progress.Standing(read).Level)
		return cfg.Store.Save(&store.Sitting{Course: read}, drill.Answered{Level: 3, Next: 4}, nil, time.Time{})
	})

	code := run([]string{"train", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{})

	require.Equal(t, 0, code)
	assert.Equal(t, 4, load(t, path).Standing(read).Level)
	assert.NoFileExists(t, path+"-wal", "the trainer closes the database")
}

func TestTrainRejectsBadProgress(t *testing.T) {
	fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))
	var stderr bytes.Buffer

	code := run([]string{"train", "-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "morse: store:")
}

func TestTrainHoldsItsDatabaseWhileItRuns(t *testing.T) {
	fakeOutput(t)
	path := filepath.Join(t.TempDir(), "p.db")
	link := filepath.Join(t.TempDir(), "link.db")
	require.NoError(t, os.Symlink(path, link))
	ran := false
	testutil.Swap(t, &runProgram, func(*tui.Config) error {
		ran = true
		for _, name := range []string{path, link} {
			var stderr bytes.Buffer
			assert.Equal(t, 1, run([]string{"-data", name}, &bytes.Buffer{}, &stderr))
			assert.Equal(t, "morse: "+path+" is open in another morse\n", stderr.String())
		}
		return nil
	})

	require.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	require.True(t, ran)
	unlock, err := store.Lock(path)
	require.NoError(t, err, "the trainer frees the database when it quits")
	unlock()
}

func TestTrainLocksTheDatabaseBeforeReadingIt(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))
	unlock, err := store.Lock(path)
	require.NoError(t, err)
	defer unlock()
	var stderr bytes.Buffer

	code := run([]string{"-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse: "+path+" is open in another morse\n", stderr.String(), "the file another morse holds goes unread")
	assert.Nil(t, *got)
}

func TestTrainWarnsOfALockItCannotTake(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	path := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.Mkdir(path+".lock", 0o700))
	_, lockErr := store.Lock(path)
	require.Error(t, lockErr)
	warning := lockErr.Error() + "; another morse could change the file too"
	var stderr bytes.Buffer

	code := run([]string{"-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code, "the trainer runs without the lock")
	require.NotNil(t, *got)
	assert.Equal(t, warning, (*got).Notice)
	assert.Empty(t, stderr.String(), "the menu would cover a line on stderr")

	*got = nil
	code = run([]string{"-data", path, "-fwpm", "50"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 2, code)
	assert.Nil(t, *got)
	assert.Contains(t, stderr.String(), "\nmorse: "+warning+"\n", "a trainer that stops before the menu prints it")
}
