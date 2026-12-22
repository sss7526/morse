package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

// unloadable holds progress files this build refuses.
var unloadable = map[string]string{
	"cut off":                  `{"version": 3, "courses": {"read": {"stan`,
	"a course no longer there": `{"version": 3, "courses": {"read:groups": {"standing": {"order": "KMU", "level": 2}}}}`,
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

func TestTrainOffersNoResetForAFileItCannotOpen(t *testing.T) {
	fakeProgram(t)
	dir := t.TempDir()
	var stderr bytes.Buffer

	code := run([]string{"-progress", dir}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "morse: store: ")
	assert.NotContains(t, stderr.String(), "morse reset", "a reset does not mend a directory")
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
