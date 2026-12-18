package main

import (
	"bytes"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/configfile"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
)

// savedProgress writes a progress file with every course and returns its
// path.
func savedProgress(t *testing.T) string {
	t.Helper()
	return saveProgress(t, func(f *store.File) {
		for _, k := range drill.Kinds {
			f.Record(drill.Course{Kind: k, Material: drill.Characters}, koch.LCWO).Course.Level = 5
		}
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.Groups}, koch.LCWO).Course.Level = 3
		f.Record(drill.Course{Kind: drill.Flash, Material: drill.Groups}, koch.LCWO).Course.Level = 4
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.Words}, koch.LCWO).Course.Level = 9
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.Callsigns}, koch.LCWO)
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.MyCalls}, koch.LCWO).Course = koch.Progress{Order: "KMW1", Level: 4}
	})
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	testutil.Swap(t, &stdin, io.Reader(strings.NewReader(input)))
}

// saveProgress writes the progress file that edit makes of an empty one and
// returns its path.
func saveProgress(t *testing.T, edit func(*store.File)) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	edit(f)
	require.NoError(t, store.Save(path, f))
	return path
}

func modes(t *testing.T, path string) []string {
	t.Helper()
	f, err := store.Load(path)
	require.NoError(t, err)
	return slices.Collect(maps.Keys(f.Modes))
}

func TestResetOneModeAfterConfirmation(t *testing.T) {
	path := savedProgress(t)
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	code := run([]string{"reset", "-progress", path, "send"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send progress in "+path+"? [y/N] Reset send progress.\n", stdout.String())
	assert.ElementsMatch(t, without("send"), modes(t, path))
}

func TestResetDeclined(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", ""} {
		path := savedProgress(t)
		withStdin(t, answer)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 1, code, "answer %q", answer)
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? The file stays as "+path+".bak. [y/N] Nothing reset.")
		assert.ElementsMatch(t, without(), modes(t, path), "answer %q", answer)
	}
}

func TestResetAllWithoutAsking(t *testing.T) {
	for _, args := range [][]string{{}, {"all"}, {"listen", "all"}} {
		path := savedProgress(t)
		old, err := os.ReadFile(path) // #nosec G304 -- the path is the test's own temporary file.
		require.NoError(t, err)
		withStdin(t, "")
		var stdout bytes.Buffer
		code := run(append([]string{"reset", "-y", "-progress", path}, args...), &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, "args %q", args)
		assert.Equal(t, "Reset all progress. The file stays as "+path+".bak.\n", stdout.String())
		assert.NoFileExists(t, path, "a missing file is empty progress")
		kept, err := os.ReadFile(path + ".bak") // #nosec G304 -- the path is the test's own temporary file.
		require.NoError(t, err)
		assert.Equal(t, old, kept)
	}
}

func TestResetAllReplacesAnOlderBackup(t *testing.T) {
	path := savedProgress(t)
	require.NoError(t, os.WriteFile(path+".bak", []byte("older"), 0o600))
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	require.Equal(t, 0, run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{}))

	kept := " The file stays as " + path + ".bak, in place of the backup there."
	assert.Equal(t, "Reset all progress in "+path+"?"+kept+" [y/N] Reset all progress."+kept+"\n", stdout.String())

	_, err := store.Load(path + ".bak")
	require.NoError(t, err, "the backup holds the file reset all replaced")
}

func TestResetSeveralModes(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "listen", "read", "flash"}, &stdout, &bytes.Buffer{})
	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen, read and flash progress.\n", stdout.String())
	assert.Equal(t, []string{"send"}, modes(t, path))
}

func TestResetOneMaterial(t *testing.T) {
	for arg, want := range map[string]struct {
		what string
		left []string
	}{
		"listen:groups":     {"listen groups", without("listen:groups")},
		"listen:words":      {"listen words", without("listen:words")},
		"listen:callsigns":  {"listen callsigns", without("listen:callsigns")},
		"listen:mycalls":    {"listen my calls", without("listen:mycalls")},
		"listen:characters": {"listen characters", without("listen")},
		"read:characters":   {"read characters", without("read")},
		"flash:characters":  {"flash characters", without("flash")},
		"flash:groups":      {"flash groups", without("flash:groups")},
		"read":              {"read", without("read")},
		"flash":             {"flash", without("flash", "flash:groups")},
	} {
		path := savedProgress(t)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-y", "-progress", path, arg}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, arg)
		assert.Equal(t, "Reset "+want.what+" progress.\n", stdout.String(), arg)
		assert.ElementsMatch(t, want.left, modes(t, path), arg)
	}
}

func TestResetKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for arg, kept := range map[string]bool{
		"send":            false,
		"send:characters": true,
		"listen":          true,
	} {
		path := saveProgress(t, func(f *store.File) {
			f.Record(drill.Course{Kind: drill.Send, Material: drill.Characters}, koch.LCWO)
			f.Record(drill.Course{Kind: drill.Listen, Material: drill.Characters}, koch.LCWO)
			f.Profile().StraightDit = 100 * time.Millisecond
		})

		require.Equal(t, 0, run([]string{"reset", "-y", "-progress", path, arg}, &bytes.Buffer{}, &bytes.Buffer{}), arg)

		f, err := store.Load(path)
		require.NoError(t, err, arg)
		if kept {
			require.NotNil(t, f.Keying, arg)
			assert.Equal(t, 100*time.Millisecond, f.Keying.StraightDit, arg)
		} else {
			assert.Nil(t, f.Keying, arg)
		}
	}
}

func TestResetVocabulary(t *testing.T) {
	path := saveProgress(t, func(f *store.File) {
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.QCodes}, koch.LCWO)
		f.Record(drill.Course{Kind: drill.Send, Material: drill.Abbreviations}, koch.LCWO)
	})

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "listen:qcodes"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen Q-codes progress.\n", stdout.String())
	assert.Equal(t, []string{"send:abbreviations"}, modes(t, path))
}

func TestResetProsigns(t *testing.T) {
	path := saveProgress(t, func(f *store.File) {
		f.Record(drill.Course{Kind: drill.Send, Material: drill.Characters}, koch.LCWO)
		f.Record(drill.Course{Kind: drill.Send, Material: drill.Prosigns}, koch.LCWO)
		f.Record(drill.Course{Kind: drill.Listen, Material: drill.Prosigns}, koch.LCWO)
	})

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "send:prosigns"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send prosigns progress.\n", stdout.String())
	assert.ElementsMatch(t, []string{"send", "listen:prosigns"}, modes(t, path))
}

func TestResetNamesEachCourseOfAMixedList(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer

	code := run([]string{"reset", "-y", "-progress", path, "read", "flash:groups"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset read progress and flash groups progress.\n", stdout.String())
	assert.ElementsMatch(t, without("read", "flash:groups"), modes(t, path))
}

// unloadable holds progress files this build refuses.
var unloadable = map[string]string{
	"cut off":                  `{"version": 1, "modes": {"read": {"cour`,
	"a course no longer there": `{"version": 1, "modes": {"read:groups": {"course": {"order": "KMU", "level": 2}}}}`,
}

func TestAFileThatFailsToLoadNamesTheWayOut(t *testing.T) {
	fakeProgram(t)
	for name, content := range unloadable {
		fakeOutput(t)
		path := filepath.Join(t.TempDir(), "my progress.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		hint := "morse reset -progress '" + path + "' all starts over and keeps the file as " + path + ".bak.\n"
		_, loadErr := store.Load(path)
		require.Error(t, loadErr)

		for prefix, args := range map[string][]string{
			"morse":       {"-progress", path},
			"morse reset": {"reset", "-y", "-progress", path, "send"},
		} {
			var stderr bytes.Buffer
			code := run(args, &bytes.Buffer{}, &stderr)
			assert.Equal(t, 1, code, name, prefix)
			assert.Equal(t, prefix+": "+loadErr.Error()+"\n"+hint, stderr.String(), name, prefix)
		}

		var stdout bytes.Buffer
		require.Equal(t, 0, run([]string{"reset", "-y", "-progress", path, "all"}, &stdout, &bytes.Buffer{}), name)
		assert.Equal(t, "Reset all progress. The file stays as "+path+".bak.\n", stdout.String(), name)
		kept, err := os.ReadFile(path + ".bak") // #nosec G304 -- the path is the test's own temporary file.
		require.NoError(t, err)
		assert.Equal(t, content, string(kept), name)
		assert.Equal(t, 0, run([]string{"-progress", path}, &bytes.Buffer{}, &bytes.Buffer{}), "%s: the trainer starts over", name)
	}
}

func TestTheWayOutOfTheDefaultFileNeedsNoPath(t *testing.T) {
	fakeOutput(t)
	fakeProgram(t)
	path, err := store.DefaultPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))
	t.Cleanup(func() { _ = os.Remove(path) })
	var stderr bytes.Buffer

	assert.Equal(t, 1, run(nil, &bytes.Buffer{}, &stderr))

	assert.Contains(t, stderr.String(), "\nmorse reset all starts over and keeps the file as "+path+".bak.\n")
}

func TestCommandArg(t *testing.T) {
	for in, want := range map[string]string{
		"/home/a/.config/morse/progress.json": "/home/a/.config/morse/progress.json",
		"/tmp/my progress.json":               "'/tmp/my progress.json'",
		"/tmp/it's.json":                      `'/tmp/it'\''s.json'`,
		"/tmp/$HOME.json":                     "'/tmp/$HOME.json'",
		"":                                    "''",
	} {
		assert.Equal(t, want, commandArg("linux", in), in)
	}
	for in, want := range map[string]string{
		`C:\Users\a\progress.json`:     `C:\Users\a\progress.json`,
		`C:\Users\a b\progress.json`:   `"C:\Users\a b\progress.json"`,
		`D:\morse (old)\progress.json`: `"D:\morse (old)\progress.json"`,
	} {
		assert.Equal(t, want, commandArg("windows", in), in)
	}
}

func TestResetRefusesADirectory(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{}"), 0o600))
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-progress", dir, "all"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse reset: "+dir+" is not a progress file\n", stderr.String())
	assert.DirExists(t, dir)
	assert.NoDirExists(t, dir+".bak")
}

func TestTrainOffersNoResetForAFileItCannotOpen(t *testing.T) {
	fakeProgram(t)
	dir := t.TempDir()
	var stderr bytes.Buffer

	code := run([]string{"-progress", dir}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "morse: store: ")
	assert.NotContains(t, stderr.String(), "morse reset", "a reset does not mend a directory")
}

func TestResetWarnsOfALockItCannotTake(t *testing.T) {
	path := savedProgress(t)
	require.NoError(t, os.Mkdir(path+".lock", 0o700))
	_, lockErr := configfile.Lock(path)
	require.Error(t, lockErr)
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-progress", path, "send"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code, "the reset runs without the lock")
	assert.Equal(t, "morse reset: "+lockErr.Error()+"; another morse could change the file too\n", stderr.String())
	assert.ElementsMatch(t, without("send"), modes(t, path))
}

// without returns the courses of savedProgress but those named.
func without(keys ...string) []string {
	all := []string{"listen", "listen:groups", "listen:words", "listen:callsigns", "listen:mycalls", "read", "flash", "flash:groups", "send"}
	return slices.DeleteFunc(all, func(k string) bool { return slices.Contains(keys, k) })
}

func TestResetRefusesAFileAnotherMorseHolds(t *testing.T) {
	path := savedProgress(t)
	unlock, err := configfile.Lock(path)
	require.NoError(t, err)
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-progress", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse reset: "+path+" is open in another morse; quit it first\n", stderr.String())
	assert.ElementsMatch(t, without(), modes(t, path), "nothing reset")

	unlock()
	assert.Equal(t, 0, run([]string{"reset", "-y", "-progress", path}, &bytes.Buffer{}, &bytes.Buffer{}))
	assert.Empty(t, modes(t, path), "the reset runs once the other morse quits")
}

func TestResetWithNoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.json")
	var stdout bytes.Buffer
	assert.Equal(t, 0, run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{}))
	assert.Equal(t, "No progress saved at "+path+".\n", stdout.String())
	assert.NoFileExists(t, path)
}

func TestResetUsage(t *testing.T) {
	var stderr bytes.Buffer
	assert.Equal(t, 2, run([]string{"reset", "lisen"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), `unknown mode "lisen"`)
	assert.Contains(t, stderr.String(), "usage: morse reset")

	stderr.Reset()
	assert.Equal(t, 2, run([]string{"reset", "listen:poetry"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), `unknown material "poetry"`)

	stderr.Reset()
	assert.Equal(t, 0, run([]string{"reset", "-h"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), `Clears saved progress after asking for confirmation. MODE is listen, read,
flash, send or all. A mode alone clears every material's course in it, and
a mode and material such as listen:groups or listen:characters clears one.
Read holds only characters, and flash only characters and groups. Send
alone also forgets the speed and rhythm the Send drills learned from your
keying. With no MODE, or with all, reset starts over and keeps the old
progress file with .bak added to its name. Settings stay as they are.`)
}

func TestResetRefusesACourseTheModeNeverPlays(t *testing.T) {
	for arg, want := range map[string]string{
		"read:words":     "read has no words course; want read:characters",
		"read:groups":    "read has no groups course; want read:characters",
		"flash:prosigns": "flash has no prosigns course; want flash:characters or flash:groups",
		"flash:mycalls":  "flash has no mycalls course; want flash:characters or flash:groups",
	} {
		path := savedProgress(t)
		var stdout, stderr bytes.Buffer

		code := run([]string{"reset", "-y", "-progress", path, "listen", arg}, &stdout, &stderr)

		assert.Equal(t, 2, code, arg)
		assert.Contains(t, stderr.String(), "morse reset: "+want+"\n", arg)
		assert.Contains(t, stderr.String(), "usage: morse reset", arg)
		assert.Empty(t, stdout.String(), arg)
		assert.ElementsMatch(t, without(), modes(t, path), "%s: nothing reset, not even listen", arg)
	}
}

func TestResetTakesEveryCourseTheMenuPlays(t *testing.T) {
	for _, k := range drill.Kinds {
		for _, m := range drill.Offers(k) {
			_, _, err := resetTargets([]string{string(k) + ":" + string(m)})
			assert.NoError(t, err, "%s:%s", k, m)
		}
	}
}
