package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
)

// savedProgress writes a database with every mode's characters and some other
// courses, and returns its path.
func savedProgress(t *testing.T) string {
	t.Helper()
	levels := map[drill.Course]int{
		{Kind: drill.Listen, Material: drill.Groups}:    3,
		{Kind: drill.Flash, Material: drill.Groups}:     4,
		{Kind: drill.Listen, Material: drill.Words}:     9,
		{Kind: drill.Listen, Material: drill.Callsigns}: 21,
		{Kind: drill.Listen, Material: drill.MyCalls}:   0,
	}
	for _, k := range drill.Kinds {
		levels[drill.Course{Kind: k, Material: drill.Characters}] = 5
	}
	return saveCourses(t, levels)
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	testutil.Swap(t, &stdin, io.Reader(strings.NewReader(input)))
}

// courses names each course the database at path holds as reset's arguments
// do.
func courses(t *testing.T, path string) []string {
	t.Helper()
	var names []string
	for c := range load(t, path).Courses {
		names = append(names, string(c.Kind)+":"+string(c.Material))
	}
	return names
}

// without returns the courses of savedProgress but those named.
func without(names ...string) []string {
	all := []string{
		"listen:characters", "listen:groups", "listen:words", "listen:callsigns", "listen:mycalls",
		"read:characters", "flash:characters", "flash:groups", "send:characters",
	}
	return slices.DeleteFunc(all, func(k string) bool { return slices.Contains(names, k) })
}

func TestResetOneModeAfterConfirmation(t *testing.T) {
	path := savedProgress(t)
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	code := run([]string{"reset", "-data", path, "send"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send progress in "+path+"? [y/N] Reset send progress.\n", stdout.String())
	assert.ElementsMatch(t, without("send:characters"), courses(t, path))
}

func TestResetDeclined(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", ""} {
		path := savedProgress(t)
		withStdin(t, answer)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-data", path}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 1, code, "answer %q", answer)
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? A copy stays as "+path+".bak. [y/N] Nothing reset.")
		assert.ElementsMatch(t, without(), courses(t, path), "answer %q", answer)
	}
}

func TestResetAllWithoutAsking(t *testing.T) {
	for _, args := range [][]string{{}, {"all"}, {"listen", "all"}} {
		path := savedProgress(t)
		before := load(t, path)
		withStdin(t, "")
		var stdout bytes.Buffer
		code := run(append([]string{"reset", "-y", "-data", path}, args...), &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, "args %q", args)
		assert.Equal(t, "Reset all progress. A copy stays as "+path+".bak.\n", stdout.String())
		assert.Equal(t, store.NewProgress(), load(t, path))
		assert.Equal(t, before, load(t, path+".bak"))
	}
}

func TestResetAllReplacesAnOlderBackup(t *testing.T) {
	path := savedProgress(t)
	before := load(t, path)
	require.NoError(t, os.WriteFile(path+".bak", []byte("older"), 0o600))
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	require.Equal(t, 0, run([]string{"reset", "-data", path}, &stdout, &bytes.Buffer{}))

	kept := " A copy stays as " + path + ".bak, in place of the backup there."
	assert.Equal(t, "Reset all progress in "+path+"?"+kept+" [y/N] Reset all progress."+kept+"\n", stdout.String())
	assert.Equal(t, before, load(t, path+".bak"))
}

func TestResetAllBacksUpTheAnswersACrashLeftInTheLog(t *testing.T) {
	open := savedProgress(t)
	db, err := store.Open(open)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	listen := drill.Course{Kind: drill.Listen, Material: drill.Characters}
	a := drill.Answered{Level: 5, Next: 6, Answers: []bool{true}}
	require.NoError(t, db.Save(&store.Sitting{Course: listen}, a, nil))
	// What a killed trainer leaves: the database and its log.
	path := filepath.Join(t.TempDir(), "morse.db")
	for _, suffix := range []string{"", "-wal"} {
		data, err := os.ReadFile(open + suffix) // #nosec G304 -- the test's own database.
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path+suffix, data, 0o600)) // #nosec G703 -- the test's own directory.
	}

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, 6, load(t, path+".bak").Standing(listen).Level)
	assert.Empty(t, load(t, path).Courses)
}

func TestResetFollowsALink(t *testing.T) {
	path := savedProgress(t)
	link := filepath.Join(t.TempDir(), "link.db")
	require.NoError(t, os.Symlink(path, link))
	unlock, err := store.Lock(path)
	require.NoError(t, err)
	assert.Equal(t, 1, run([]string{"reset", "-y", "-data", link}, &bytes.Buffer{}, &bytes.Buffer{}), "the link and its file share a lock")
	unlock()

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", link}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Empty(t, load(t, path).Courses)
	assert.FileExists(t, path+".bak")
	assert.NoFileExists(t, link+".bak")
}

func TestResetAllKeepsTheSettings(t *testing.T) {
	saved := store.DefaultSettings()
	saved.WPM, saved.Contacts = 25, []string{"K2ABC"}
	path := saveSettings(t, saved)

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, saved, loadSettings(t, path))
}

func TestResetSeveralModes(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-data", path, "listen", "read", "flash"}, &stdout, &bytes.Buffer{})
	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen, read and flash progress.\n", stdout.String())
	assert.Equal(t, []string{"send:characters"}, courses(t, path))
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
		"listen:characters": {"listen characters", without("listen:characters")},
		"read:characters":   {"read characters", without("read:characters")},
		"flash:characters":  {"flash characters", without("flash:characters")},
		"flash:groups":      {"flash groups", without("flash:groups")},
		"read":              {"read", without("read:characters")},
		"flash":             {"flash", without("flash:characters", "flash:groups")},
	} {
		path := savedProgress(t)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-y", "-data", path, arg}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, arg)
		assert.Equal(t, "Reset "+want.what+" progress.\n", stdout.String(), arg)
		assert.ElementsMatch(t, want.left, courses(t, path), arg)
	}
}

func TestResetKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for arg, kept := range map[string]bool{
		"send":            false,
		"send:characters": true,
		"listen":          true,
	} {
		path := saveCourses(t, map[drill.Course]int{
			{Kind: drill.Send, Material: drill.Characters}: 2, {Kind: drill.Listen, Material: drill.Characters}: 2,
		})

		require.Equal(t, 0, run([]string{"reset", "-y", "-data", path, arg}, &bytes.Buffer{}, &bytes.Buffer{}), arg)

		keying := load(t, path).Keying
		if kept {
			require.Contains(t, keying, keyer.Straight, arg)
			assert.Equal(t, 100*time.Millisecond, keying[keyer.Straight].Dit, arg)
		} else {
			assert.Nil(t, keying, arg)
		}
	}
}

func TestResetVocabulary(t *testing.T) {
	path := saveCourses(t, map[drill.Course]int{{Kind: drill.Listen, Material: drill.QCodes}: 2, {Kind: drill.Send, Material: drill.Abbreviations}: 2})

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-data", path, "listen:qcodes"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen Q-codes progress.\n", stdout.String())
	assert.Equal(t, []string{"send:abbreviations"}, courses(t, path))
}

func TestResetProsigns(t *testing.T) {
	path := saveCourses(t, map[drill.Course]int{{Kind: drill.Send, Material: drill.Characters}: 2, {Kind: drill.Send, Material: drill.Prosigns}: 2, {Kind: drill.Listen, Material: drill.Prosigns}: 2})

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-data", path, "send:prosigns"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send prosigns progress.\n", stdout.String())
	assert.ElementsMatch(t, []string{"send:characters", "listen:prosigns"}, courses(t, path))
}

func TestResetNamesEachCourseOfAMixedList(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer

	code := run([]string{"reset", "-y", "-data", path, "read", "flash:groups"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset read progress and flash groups progress.\n", stdout.String())
	assert.ElementsMatch(t, without("read:characters", "flash:groups"), courses(t, path))
}

func TestResetRefusesADirectory(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes"), []byte("notes"), 0o600))
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-data", dir, "all"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse reset: "+dir+" is not a database\n", stderr.String())
	assert.DirExists(t, dir)
	assert.NoDirExists(t, dir+".bak")
}

func TestResetWarnsOfALockItCannotTake(t *testing.T) {
	path := savedProgress(t)
	require.NoError(t, os.Mkdir(path+".lock", 0o700))
	_, lockErr := store.Lock(path)
	require.Error(t, lockErr)
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-data", path, "send"}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 0, code, "the reset runs without the lock")
	assert.Equal(t, "morse reset: "+lockErr.Error()+"; another morse could change the file too\n", stderr.String())
	assert.ElementsMatch(t, without("send:characters"), courses(t, path))
}

// lockReader answers yes to reset, and records the error of a Lock on path
// while reset waits for the answer.
type lockReader struct {
	path string
	err  error
}

func (r *lockReader) Read(p []byte) (int, error) {
	var unlock func()
	unlock, r.err = store.Lock(r.path)
	unlock()
	return copy(p, "y\n"), nil
}

func TestResetHoldsTheLockWhileItAsks(t *testing.T) {
	path := savedProgress(t)
	in := &lockReader{path: path}
	testutil.Swap(t, &stdin, io.Reader(in))

	require.Equal(t, 0, run([]string{"reset", "-data", path, "listen"}, &bytes.Buffer{}, &bytes.Buffer{}))

	require.ErrorIs(t, in.err, store.ErrLocked)
	unlock, err := store.Lock(path)
	require.NoError(t, err, "free once reset ends")
	unlock()
}

func TestResetRefusesAFileAnotherMorseHolds(t *testing.T) {
	path := savedProgress(t)
	unlock, err := store.Lock(path)
	require.NoError(t, err)
	var stderr bytes.Buffer

	code := run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Equal(t, "morse reset: "+path+" is open in another morse; quit it first\n", stderr.String())
	assert.ElementsMatch(t, without(), courses(t, path), "nothing reset")

	unlock()
	assert.Equal(t, 0, run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))
	assert.Empty(t, courses(t, path), "the reset runs once the other morse quits")
}

func TestResetWithNoFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "none.db")
	var stdout bytes.Buffer
	assert.Equal(t, 0, run([]string{"reset", "-data", path}, &stdout, &bytes.Buffer{}))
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
keying. With no MODE, or with all, reset starts over and keeps a copy of
the old database with .bak added to its name. Settings stay as they are.`)
}

func TestResetRefusesACourseTheModeNeverPlays(t *testing.T) {
	for arg, want := range map[string]string{
		"read:words":     "drill: read has no words course; want characters",
		"read:groups":    "drill: read has no groups course; want characters",
		"flash:prosigns": "drill: flash has no prosigns course; want characters or groups",
		"flash:mycalls":  "drill: flash has no mycalls course; want characters or groups",
	} {
		path := savedProgress(t)
		var stdout, stderr bytes.Buffer

		code := run([]string{"reset", "-y", "-data", path, "listen", arg}, &stdout, &stderr)

		assert.Equal(t, 2, code, arg)
		assert.Contains(t, stderr.String(), "morse reset: "+want+"\n", arg)
		assert.Contains(t, stderr.String(), "usage: morse reset", arg)
		assert.Empty(t, stdout.String(), arg)
		assert.ElementsMatch(t, without(), courses(t, path), "%s: nothing reset, not even listen", arg)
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
