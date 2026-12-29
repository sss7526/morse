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

// savedProgress writes a database with every skill's characters and some other
// courses, and returns its path.
func savedProgress(t *testing.T) string {
	t.Helper()
	levels := map[drill.Course]int{
		{Skill: drill.Listen, Material: drill.Groups}:    3,
		{Skill: drill.Flash, Material: drill.Groups}:     4,
		{Skill: drill.Listen, Material: drill.Words}:     9,
		{Skill: drill.Listen, Material: drill.Callsigns}: 21,
		{Skill: drill.Listen, Material: drill.MyCalls}:   0,
	}
	for _, skill := range drill.Skills {
		levels[drill.Course{Skill: skill, Material: drill.Characters}] = 5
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
		names = append(names, string(c.Skill)+":"+string(c.Material))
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

func TestResetOneSkillAfterConfirmation(t *testing.T) {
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
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? [y/N] Nothing reset.")
		assert.ElementsMatch(t, without(), courses(t, path), "answer %q", answer)
	}
}

func TestResetAllWithoutAsking(t *testing.T) {
	for _, args := range [][]string{{}, {"all"}, {"listen", "all"}} {
		path := savedProgress(t)
		withStdin(t, "")
		var stdout bytes.Buffer
		code := run(append([]string{"reset", "-y", "-data", path}, args...), &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, "args %q", args)
		assert.Equal(t, "Reset all progress.\n", stdout.String())
		assert.Equal(t, store.NewProgress(), load(t, path))
		assert.NoFileExists(t, path+".bak")
	}
}

func TestResetAllSetsAsideAFileItCannotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))
	require.NoError(t, os.WriteFile(path+".bak", []byte("older"), 0o600))
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	require.Equal(t, 0, run([]string{"reset", "-data", path}, &stdout, &bytes.Buffer{}))

	note := " The settings start over too. The file stays as " + path + ".bak, in place of the one there."
	assert.Equal(t, "Reset all progress in "+path+"?"+note+" [y/N] Reset all progress."+note+"\n", stdout.String())
	data, err := os.ReadFile(path + ".bak") // #nosec G304 -- a file this test wrote.
	require.NoError(t, err)
	assert.Equal(t, "notes", string(data))
}

func TestResetAllClearsTheAnswersACrashLeftInTheLog(t *testing.T) {
	open := savedProgress(t)
	db, err := store.Open(open)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	listen := drill.Course{Skill: drill.Listen, Material: drill.Characters}
	a := drill.Answered{Level: 5, Next: 6, Answers: []bool{true}}
	require.NoError(t, db.Save(&store.Sitting{Course: listen}, a, nil, time.Time{}))
	// What a killed trainer leaves: the database and its log.
	path := filepath.Join(t.TempDir(), "morse.db")
	for _, suffix := range []string{"", "-wal"} {
		data, err := os.ReadFile(open + suffix) // #nosec G304 -- the test's own database.
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path+suffix, data, 0o600)) // #nosec G703 -- the test's own directory.
	}

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Empty(t, load(t, path).Courses)
}

func TestResetFollowsALink(t *testing.T) {
	path := savedProgress(t)
	link := filepath.Join(t.TempDir(), "link.db")
	testutil.Symlink(t, path, link)
	unlock, err := store.Lock(path)
	require.NoError(t, err)
	assert.Equal(t, 1, run([]string{"reset", "-y", "-data", link}, &bytes.Buffer{}, &bytes.Buffer{}), "the link and its file share a lock")
	unlock()

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", link}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Empty(t, load(t, path).Courses)
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.Equal(t, os.ModeSymlink, info.Mode().Type(), "the link stays")
}

func TestResetAllKeepsTheSettings(t *testing.T) {
	saved := store.DefaultSettings()
	saved.WPM, saved.Contacts = 25, []string{"K2ABC"}
	path := saveSettings(t, saved)

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, saved, loadSettings(t, path))
}

func TestResetSeveralSkills(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-data", path, "listen", "read", "flash"}, &stdout, &bytes.Buffer{})
	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen, read and flash progress.\n", stdout.String())
	assert.Equal(t, []string{"send:characters"}, courses(t, path))
}

func TestResetOneMaterial(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer

	code := run([]string{"reset", "-y", "-data", path, "listen:mycalls"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen my calls progress.\n", stdout.String())
	assert.ElementsMatch(t, without("listen:mycalls"), courses(t, path))
}

func TestResetKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for arg, kept := range map[string]bool{
		"send":            false,
		"send:characters": true,
		"listen":          true,
	} {
		path := saveCourses(t, map[drill.Course]int{
			{Skill: drill.Send, Material: drill.Characters}: 2, {Skill: drill.Listen, Material: drill.Characters}: 2,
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
	testutil.Symlink(t, filepath.Join(t.TempDir(), "missing", "lock"), path+".lock")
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
	assert.Contains(t, stderr.String(), `unknown skill "lisen"`)
	assert.Contains(t, stderr.String(), "usage: morse reset")

	stderr.Reset()
	assert.Equal(t, 2, run([]string{"reset", "listen:poetry"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), `unknown material "poetry"`)

	stderr.Reset()
	assert.Equal(t, 0, run([]string{"reset", "-h"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), `Clears saved progress after asking for confirmation. SKILL is listen, read,
flash, send or all. A skill alone clears every material's course in it, and
a skill and material such as listen:groups or listen:characters clears one.
Read holds only characters, and flash only characters, groups, prosigns,
words and callsigns. Send alone also forgets the speed and rhythm the Send
drills learned from your keying. With no SKILL, or with all, it clears
every course. Settings stay as they are.`)
}

func TestResetRefusesACourseTheSkillNeverPlays(t *testing.T) {
	for arg, want := range map[string]string{
		"read:words":    "drill: read has no words course; want characters",
		"read:groups":   "drill: read has no groups course; want characters",
		"flash:phrases": "drill: flash has no phrases course; want characters, groups, prosigns, words or callsigns",
		"flash:mycalls": "drill: flash has no mycalls course; want characters, groups, prosigns, words or callsigns",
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
	for _, skill := range drill.Skills {
		for _, m := range drill.Offers(skill) {
			targets, _, err := resetTargets([]string{string(skill) + ":" + string(m)})
			require.NoError(t, err, "%s:%s", skill, m)
			assert.Equal(t, []drill.Course{{Skill: skill, Material: m}}, targets)
		}
	}
}
