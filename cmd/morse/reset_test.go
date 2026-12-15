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
)

// savedProgress writes a progress file with every mode and returns its path.
func savedProgress(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	for _, k := range []drill.Kind{drill.Listen, drill.Read, drill.Send} {
		f.Record(k, koch.LCWO).Course.Level = 5
	}
	require.NoError(t, store.Save(path, f))
	return path
}

func withStdin(t *testing.T, input string) {
	t.Helper()
	previous := stdin
	t.Cleanup(func() { stdin = previous })
	stdin = strings.NewReader(input)
}

func modes(t *testing.T, path string) []drill.Kind {
	t.Helper()
	f, err := store.Load(path)
	require.NoError(t, err)
	var out []drill.Kind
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
	assert.ElementsMatch(t, []drill.Kind{drill.Listen, drill.Read}, modes(t, path))
}

func TestResetDeclined(t *testing.T) {
	for _, answer := range []string{"\n", "n\n", "no\n", ""} {
		path := savedProgress(t)
		withStdin(t, answer)
		var stdout bytes.Buffer
		code := run([]string{"reset", "-progress", path}, &stdout, &bytes.Buffer{})
		assert.Equal(t, 1, code, "answer %q", answer)
		assert.Contains(t, stdout.String(), "Reset all progress in "+path+"? [y/N] Nothing reset.")
		assert.Len(t, modes(t, path), 3)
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
	assert.Equal(t, "Reset listen and groups, read and flash progress.\n", stdout.String())
	assert.Equal(t, []drill.Kind{drill.Send}, modes(t, path))
}

func TestResetGroupsClearsTheListenCourse(t *testing.T) {
	path := savedProgress(t)
	var stdout bytes.Buffer
	code := run([]string{"reset", "-y", "-progress", path, "groups", "listen"}, &stdout, &bytes.Buffer{})
	assert.Equal(t, 0, code)
	assert.Equal(t, "Reset listen and groups progress.\n", stdout.String())
	assert.NotContains(t, modes(t, path), drill.Listen)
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
	assert.Equal(t, 0, run([]string{"reset", "-h"}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), "MODE is listen,\ngroups, read, flash, send, or all")
}
