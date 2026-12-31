package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
	config := testutil.ConfigDir(t)

	cfg, settings, err := parseOver(nil)

	require.NoError(t, err)
	assert.Equal(t, store.DefaultSettings(), settings)
	assert.Equal(t, filepath.Join(config, "morse", "morse.db"), cfg.dataPath)
}

func TestParseTrainFlags(t *testing.T) {
	_, settings, err := parseOver([]string{
		"-wpm", "25", "-fwpm", "15", "-send-wpm", "18", "-flash-wpm", "6", "-tone", "700", "-volume", "0.2", "-noise", "0.5", "-session", "30", "-pause", "1s", "-answer-time", "2.5s",
		"-colors", "red-green", "-keyer", "iambic-b", "-dit-key", "z", "-dah-key", "x", "-straight-key", "ctrl+space",
	})
	require.NoError(t, err)
	want := store.DefaultSettings()
	want.WPM, want.FWPM, want.SendWPM, want.FlashWPM, want.Tone, want.Volume = 25, 15, 18, 6, 700, 0.2
	want.Noise, want.Session, want.PauseMS, want.Colors = 0.5, 30, 1000, store.RedGreenColors
	want.AnswerMS = 2500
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

func TestTrainHelpNamesTheChoices(t *testing.T) {
	var stderr bytes.Buffer

	code := run([]string{"train", "-h"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code)
	assert.Contains(t, stderr.String(), "send drill keyer: straight, iambic-a, iambic-b or tap;")
	assert.Contains(t, stderr.String(), "colors of the screens: standard, red-green, blue-yellow or terminal")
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
		{"-flash-wpm", "20"},
		{"-colors", "pink"},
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
	testutil.ConfigDir(t)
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
	require.EqualError(t, (*got).SoundError, "no server")
	fakeOutput(t)
	sound, stream, err := (*got).OpenSound()
	require.NoError(t, err)
	assert.NotNil(t, sound)
	require.NoError(t, stream.(output.Stream).Close())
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

// stdinCount counts the reads of an endless line of Enters.
type stdinCount int

func (c *stdinCount) Read(p []byte) (int, error) {
	*c++
	p[0] = '\n'
	return 1, nil
}

func TestHoldWaitsAfterAnError(t *testing.T) {
	unreadable := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.WriteFile(unreadable, []byte("notes"), 0o600))
	for _, tc := range []struct {
		name string
		args []string
		code int
	}{
		{"with the database", []string{"-hold", "-data", unreadable}, 1},
		{"with a flag", []string{"-hold", "-wpm", "fast"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeProgram(t)
			var reads stdinCount
			testutil.Swap(t, &stdin, io.Reader(&reads))
			var stderr bytes.Buffer

			assert.Equal(t, tc.code, run(tc.args, &bytes.Buffer{}, &stderr))

			assert.Equal(t, stdinCount(1), reads)
			assert.True(t, strings.HasSuffix(stderr.String(), "\nPress Enter to close."), stderr.String())
		})
	}
}

func TestHoldEndsAtOnceAfterAGoodRun(t *testing.T) {
	fakeOutput(t)
	got := fakeProgram(t)
	var reads stdinCount
	testutil.Swap(t, &stdin, io.Reader(&reads))
	var stderr bytes.Buffer

	code := run([]string{"-hold", "-data", filepath.Join(t.TempDir(), "p.db")}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code)
	assert.NotNil(t, *got)
	assert.Zero(t, reads)
	assert.Empty(t, stderr.String())
}

func TestNoHoldNeverWaits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))
	var reads stdinCount
	testutil.Swap(t, &stdin, io.Reader(&reads))
	var stderr bytes.Buffer

	code := run([]string{"-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Zero(t, reads)
	assert.NotContains(t, stderr.String(), "Press Enter")
}

func TestTrainHoldsItsDatabaseWhileItRuns(t *testing.T) {
	fakeOutput(t)
	path := filepath.Join(t.TempDir(), "p.db")
	link := filepath.Join(t.TempDir(), "link.db")
	testutil.Symlink(t, path, link)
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
	testutil.Symlink(t, filepath.Join(t.TempDir(), "missing", "lock"), path+".lock")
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

// logOf returns the text of the log at path.
func logOf(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- the test names the file.
	require.NoError(t, err)
	return string(b)
}

func TestTrainRefusesALogItCannotOpen(t *testing.T) {
	got := fakeProgram(t)
	data := filepath.Join(t.TempDir(), "p.db")
	var stderr bytes.Buffer

	code := run([]string{"-data", data, "-log", filepath.Join(t.TempDir(), "missing", "morse.log")}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "morse: diag: open ")
	assert.Nil(t, *got)
	assert.NoFileExists(t, data)
}

func TestTrainLogsAStartThatFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.db")
	require.NoError(t, os.WriteFile(path, []byte("not a database, and longer than its header would be"), 0o600))
	log := filepath.Join(t.TempDir(), "morse.log")

	require.Equal(t, 1, run([]string{"-data", path, "-log", log}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Contains(t, logOf(t, log), "msg=error in=start err=")
}

func TestStartHoldsNoCallsign(t *testing.T) {
	f := fakeOutput(t)
	s := store.DefaultSettings()
	s.Callsign, s.Contacts = "K7ABC", []string{"W1AW"}
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		tui.New(cfg)
		return nil
	})
	log := filepath.Join(t.TempDir(), "morse.log")

	require.Equal(t, 0, run([]string{"-data", saveSettings(t, s), "-wpm", "25", "-log", log}, &bytes.Buffer{}, &bytes.Buffer{}))

	got := logOf(t, log)
	assert.Contains(t, got, `flags="data log wpm"`)
	assert.Contains(t, got, "msg=settings wpm=25 ")
	assert.Contains(t, got, "msg=sound requested=20 rate=48000")
	assert.Contains(t, got, "msg=quit")
	assert.NotContains(t, got, "K7ABC")
	assert.NotContains(t, got, "W1AW")
	assert.Equal(t, sampleRate, f.opts.SampleRate)
}

func TestTheLogHidesARefusedBinding(t *testing.T) {
	log := filepath.Join(t.TempDir(), "morse.log")
	var stderr bytes.Buffer

	require.Equal(t, 2, run([]string{"-data", filepath.Join(t.TempDir(), "p.db"), "-dit-key", "z", "-dah-key", "z", "-log", log}, &bytes.Buffer{}, &stderr))

	assert.Contains(t, stderr.String(), `"z"`)
	assert.Contains(t, logOf(t, log), `err="a key binding was refused"`)
	assert.NotContains(t, logOf(t, log), `\"z\"`)
}

func TestTheScreenReaderMode(t *testing.T) {
	off, on := store.DefaultSettings(), store.DefaultSettings()
	on.ScreenReader = true
	for _, tc := range []struct {
		name, variable string
		saved          store.Settings
		flags          []string
		want           bool
	}{
		{"by default", "", off, nil, false},
		{"by the setting", "", on, nil, true},
		{"by the variable", "1", off, nil, true},
		{"by the flag", "", off, []string{"-screen-reader"}, true},
		{"off by the flag over both", "1", on, []string{"-screen-reader=false"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fakeOutput(t)
			t.Setenv("ACCESSIBLE", tc.variable)
			var stdout bytes.Buffer
			testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
				assert.Equal(t, tc.saved, cfg.Settings, "the flag and the variable leave the setting alone")
				if assert.Equal(t, tc.want, cfg.Say != nil) && tc.want {
					cfg.Say("Menu.")
				}
				return nil
			})

			require.Equal(t, 0, run(append([]string{"-data", saveSettings(t, tc.saved)}, tc.flags...), &stdout, &bytes.Buffer{}))

			want := ""
			if tc.want {
				want = "\r\nMenu.\r\n"
			}
			assert.Equal(t, want, stdout.String())
		})
	}
}

func TestAnErrorFollowsTheSpokenLinesOnALineOfItsOwn(t *testing.T) {
	fakeOutput(t)
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		cfg.Say("Menu.")
		return errors.New("the terminal went away")
	})
	var terminal bytes.Buffer

	code := run([]string{"-data", saveSettings(t, store.DefaultSettings()), "-screen-reader"}, &terminal, &terminal)

	assert.Equal(t, 1, code)
	assert.Equal(t, "\r\nMenu.\r\nmorse: the terminal went away\n", terminal.String())
}
