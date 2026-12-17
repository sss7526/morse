package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/tui"
)

// savedProgress writes a progress file with every course and returns its
// path.
func savedProgress(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	for _, k := range []drill.Kind{drill.Listen, drill.Read, drill.Send} {
		f.Record(drill.Course{Kind: k, Material: drill.Characters}, koch.LCWO).Course.Level = 5
	}
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.Groups}, koch.LCWO).Course.Level = 3
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.Words}, koch.LCWO).Course.Level = 9
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.Callsigns}, koch.LCWO)
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.MyCalls}, koch.LCWO).Course = koch.Progress{Order: "KMW1", Level: 4}
	require.NoError(t, store.Save(path, f))
	return path
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	previous := stdin
	t.Cleanup(func() { stdin = previous })
	stdin = strings.NewReader(input)
}

func modes(t *testing.T, path string) []string {
	t.Helper()
	f, err := store.Load(path)
	require.NoError(t, err)
	var out []string
	for k := range f.Modes {
		out = append(out, k)
	}
	return out
}

func TestResetOneModeAfterConfirmation(t *testing.T) {
	path := savedProgress(t)
	withStdin(t, "y\n")
	var stdout bytes.Buffer

	code := run([]string{"reset", "-progress", path, "send"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send progress in "+path+"? [y/N] Reset send progress.\n", stdout.String())
	assert.ElementsMatch(t, []string{"listen", "listen:groups", "listen:words", "listen:callsigns", "listen:mycalls", "read"}, modes(t, path))
}

func TestResetDeclined(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", ""} {
		path := savedProgress(t)
		withStdin(t, answer)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 1, code, "answer %q", answer)
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? [y/N] Nothing reset.")
		assert.Len(t, modes(t, path), 7)
	}
}

func TestResetAllWithoutAsking(t *testing.T) {
	for _, args := range [][]string{{}, {"all"}, {"listen", "all"}} {
		path := savedProgress(t)
		withStdin(t, "")
		var stdout bytes.Buffer
		code := run(append([]string{"reset", "-y", "-progress", path}, args...), &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, "args %q", args)
		assert.Equal(t, "Reset all progress.\n", stdout.String())
		assert.Empty(t, modes(t, path))
	}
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
		"listen:groups":     {"listen groups", []string{"listen", "listen:words", "listen:callsigns", "listen:mycalls", "read", "send"}},
		"listen:words":      {"listen words", []string{"listen", "listen:groups", "listen:callsigns", "listen:mycalls", "read", "send"}},
		"listen:callsigns":  {"listen callsigns", []string{"listen", "listen:groups", "listen:words", "listen:mycalls", "read", "send"}},
		"listen:mycalls":    {"listen my calls", []string{"listen", "listen:groups", "listen:words", "listen:callsigns", "read", "send"}},
		"listen:characters": {"listen characters", []string{"listen:groups", "listen:words", "listen:callsigns", "listen:mycalls", "read", "send"}},
		"flash:characters":  {"read and flash characters", []string{"listen", "listen:groups", "listen:words", "listen:callsigns", "listen:mycalls", "send"}},
	} {
		path := savedProgress(t)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-y", "-progress", path, arg}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 0, code, arg)
		assert.Equal(t, "Reset "+want.what+" progress.\n", stdout.String(), arg)
		assert.ElementsMatch(t, want.left, modes(t, path), arg)
	}
}

func TestResetVocabulary(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.QCodes}, koch.LCWO)
	f.Record(drill.Course{Kind: drill.Send, Material: drill.Abbreviations}, koch.LCWO)
	require.NoError(t, store.Save(path, f))

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "listen:qcodes"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen Q-codes progress.\n", stdout.String())
	assert.Equal(t, []string{"send:abbreviations"}, modes(t, path))
}

func TestResetProsigns(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	f.Record(drill.Course{Kind: drill.Send, Material: drill.Characters}, koch.LCWO)
	f.Record(drill.Course{Kind: drill.Send, Material: drill.Prosigns}, koch.LCWO)
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.Prosigns}, koch.LCWO)
	require.NoError(t, store.Save(path, f))

	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "send:prosigns"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset send prosigns progress.\n", stdout.String())
	assert.ElementsMatch(t, []string{"send", "listen:prosigns"}, modes(t, path))
}

func TestResetFlashGroups(t *testing.T) {
	for _, arg := range []string{"flash:groups", "read:groups"} {
		path := filepath.Join(t.TempDir(), "p.json")
		f, err := store.Load(path)
		require.NoError(t, err)
		f.Record(drill.Course{Kind: drill.Read, Material: drill.Characters}, koch.LCWO)
		f.Record(drill.Course{Kind: drill.Read, Material: drill.Groups}, koch.LCWO)
		require.NoError(t, store.Save(path, f))

		var stdout bytes.Buffer
		code := run([]string{"reset", "-y", "-progress", path, arg}, &stdout, &bytes.Buffer{})

		assert.Equal(t, 0, code, arg)
		assert.Equal(t, "Reset read and flash groups progress.\n", stdout.String(), arg)
		assert.Equal(t, []string{"read"}, modes(t, path), arg)
	}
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
	assert.Contains(t, stderr.String(), "MODE is listen, read,\nflash, send, or all")
	assert.Contains(t, stderr.String(), "Read and\nflash hold only characters and groups.")
}

func TestResetRefusesACourseTheModeNeverPlays(t *testing.T) {
	for arg, want := range map[string]string{
		"read:words":     "read has no words course; want read:characters or read:groups",
		"flash:prosigns": "flash has no prosigns course; want flash:characters or flash:groups",
		"read:mycalls":   "read has no mycalls course; want read:characters or read:groups",
	} {
		path := savedProgress(t)
		var stdout, stderr bytes.Buffer

		code := run([]string{"reset", "-y", "-progress", path, "listen", arg}, &stdout, &stderr)

		assert.Equal(t, 2, code, arg)
		assert.Contains(t, stderr.String(), "morse reset: "+want+"\n", arg)
		assert.Contains(t, stderr.String(), "usage: morse reset", arg)
		assert.Empty(t, stdout.String(), arg)
		assert.Len(t, modes(t, path), 7, "%s: nothing reset, not even listen", arg)
	}
}

func TestResetTakesEveryCourseTheMenuPlays(t *testing.T) {
	for _, mode := range []string{"listen", "read", "flash", "send"} {
		for _, m := range tui.Materials(resetModes[mode]) {
			_, _, err := resetTargets([]string{mode + ":" + string(m)})
			assert.NoError(t, err, "%s:%s", mode, m)
		}
	}
}

func TestCourseList(t *testing.T) {
	assert.Equal(t, "read:characters", courseList("read", []drill.Material{drill.Characters}))
	assert.Equal(t, "flash:characters or flash:groups", courseList("flash", []drill.Material{drill.Characters, drill.Groups}))
	assert.Equal(t, "send:characters, send:groups or send:words",
		courseList("send", []drill.Material{drill.Characters, drill.Groups, drill.Words}))
}
