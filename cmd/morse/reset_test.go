package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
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
	for _, k := range []drill.Kind{drill.Listen, drill.Read, drill.Flash, drill.Send} {
		f.Record(drill.Course{Kind: k, Material: drill.Characters}, koch.LCWO).Course.Level = 5
	}
	f.Record(drill.Course{Kind: drill.Listen, Material: drill.Groups}, koch.LCWO).Course.Level = 3
	f.Record(drill.Course{Kind: drill.Flash, Material: drill.Groups}, koch.LCWO).Course.Level = 4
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
	assert.ElementsMatch(t, without("send"), modes(t, path))
}

func TestResetDeclined(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", ""} {
		path := savedProgress(t)
		withStdin(t, answer)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 1, code, "answer %q", answer)
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? [y/N] Nothing reset.")
		assert.ElementsMatch(t, without(), modes(t, path), "answer %q", answer)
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

func TestResetNamesEachCourseOfAMixedList(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer

	code := run([]string{"reset", "-y", "-progress", path, "read", "flash:groups"}, &stdout, &bytes.Buffer{})

	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset read progress and flash groups progress.\n", stdout.String())
	assert.ElementsMatch(t, without("read", "flash:groups"), modes(t, path))
}

func TestResetAFileWhereFlashGroupsWereRead(t *testing.T) {
	for arg, left := range map[string][]string{
		"flash:groups": {"read"},
		"flash":        {"read"},
		"read":         {"flash:groups"},
	} {
		path := filepath.Join(t.TempDir(), "p.json")
		content := `{"version": 1, "modes": {"read": {"course": {"order": "KMU", "level": 3}}, "read:groups": {"course": {"order": "KMU", "level": 2}}}}`
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		var stdout bytes.Buffer

		code := run([]string{"reset", "-y", "-progress", path, arg}, &stdout, &bytes.Buffer{})

		assert.Equal(t, 0, code, arg)
		assert.ElementsMatch(t, left, modes(t, path), arg)
	}
}

// without returns the courses of savedProgress but those named.
func without(keys ...string) []string {
	all := []string{"listen", "listen:groups", "listen:words", "listen:callsigns", "listen:mycalls", "read", "flash", "flash:groups", "send"}
	return slices.DeleteFunc(all, func(k string) bool { return slices.Contains(keys, k) })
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
	assert.Contains(t, stderr.String(), "Read holds only characters, and flash only characters and groups.")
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
	for _, mode := range []string{"listen", "read", "flash", "send"} {
		for _, m := range tui.Materials(resetModes[mode]) {
			_, _, err := resetTargets([]string{mode + ":" + string(m)})
			assert.NoError(t, err, "%s:%s", mode, m)
		}
	}
}

func TestJoin(t *testing.T) {
	assert.Empty(t, join(nil, "and"))
	assert.Equal(t, "read", join([]string{"read"}, "and"))
	assert.Equal(t, "read and flash", join([]string{"read", "flash"}, "and"))
	assert.Equal(t, "listen, read or flash", join([]string{"listen", "read", "flash"}, "or"))
}

func TestCourseList(t *testing.T) {
	assert.Equal(t, "read:characters", courseList("read", []drill.Material{drill.Characters}))
	assert.Equal(t, "flash:characters or flash:groups", courseList("flash", []drill.Material{drill.Characters, drill.Groups}))
	assert.Equal(t, "send:characters, send:groups or send:words",
		courseList("send", []drill.Material{drill.Characters, drill.Groups, drill.Words}))
}
