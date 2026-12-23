package main

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
)

// unreadable holds what a database this build refuses may be.
var unreadable = map[string]string{
	"a text file": "notes",
	"no database": strings.Repeat("notes", 1000),
}

// damage blanks the page of the database at path where the course table
// starts, so that the database opens and then fails.
func damage(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	var page, size int64
	err = db.QueryRowContext(t.Context(), "SELECT rootpage, (SELECT page_size FROM pragma_page_size) FROM sqlite_schema WHERE name = 'course'").
		Scan(&page, &size)
	require.NoError(t, errors.Join(err, db.Close()))
	f, err := os.OpenFile(path, os.O_WRONLY, 0o600) // #nosec G304 -- the test's own database.
	require.NoError(t, err)
	_, err = f.WriteAt(make([]byte, size), (page-1)*size)
	require.NoError(t, errors.Join(err, f.Close()))
}

func TestAFileThatFailsToOpenNamesTheWayOut(t *testing.T) {
	fakeProgram(t)
	for name, content := range unreadable {
		fakeOutput(t)
		path := filepath.Join(t.TempDir(), "my morse.db")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
		hint := "morse reset -data " + commandArg(runtime.GOOS, path) + " all starts over, settings included, and keeps the file as " + path + ".bak.\n"
		_, openErr := store.Open(path)
		require.Error(t, openErr)

		for prefix, args := range map[string][]string{
			"morse":       {"-data", path},
			"morse reset": {"reset", "-y", "-data", path, "send"},
		} {
			var stderr bytes.Buffer
			code := run(args, &bytes.Buffer{}, &stderr)
			assert.Equal(t, 1, code, name, prefix)
			assert.Equal(t, prefix+": "+openErr.Error()+"\n"+hint, stderr.String(), name, prefix)
		}

		var stdout bytes.Buffer
		require.Equal(t, 0, run([]string{"reset", "-y", "-data", path, "all"}, &stdout, &bytes.Buffer{}), name)
		assert.Equal(t, "Reset all progress. The settings start over too. The file stays as "+path+".bak.\n", stdout.String(), name)
		kept, err := os.ReadFile(path + ".bak") // #nosec G304 -- the path is the test's own temporary file.
		require.NoError(t, err)
		assert.Equal(t, content, string(kept), name)
		assert.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}), "%s: the trainer starts over", name)
	}
}

func TestResetAllMendsACourseThisBuildLacks(t *testing.T) {
	fakeOutput(t)
	fakeProgram(t)
	path := saveCourses(t, map[drill.Course]int{{Skill: drill.Read, Material: drill.Groups}: 2})
	var stderr bytes.Buffer
	require.Equal(t, 1, run([]string{"-data", path}, &bytes.Buffer{}, &stderr))
	assert.Contains(t, stderr.String(), "read has no groups course")
	assert.Contains(t, stderr.String(), " all clears it and keeps the settings.\n")

	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path, "all"}, &bytes.Buffer{}, &bytes.Buffer{}))

	assert.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))
}

func TestADamagedDatabaseNamesTheWayOut(t *testing.T) {
	fakeOutput(t)
	fakeProgram(t)
	path := saveCourses(t, map[drill.Course]int{{Skill: drill.Read, Material: drill.Characters}: 2})
	damage(t, path)
	for _, args := range [][]string{{"-data", path}, {"reset", "-y", "-data", path, "read"}} {
		var stderr bytes.Buffer
		require.Equal(t, 1, run(args, &bytes.Buffer{}, &stderr), args)
		assert.Contains(t, stderr.String(), " all starts over, settings included, and keeps the file as "+path+".bak.\n", args)
	}

	var stdout bytes.Buffer
	require.Equal(t, 0, run([]string{"reset", "-y", "-data", path, "all"}, &stdout, &bytes.Buffer{}))

	assert.Contains(t, stdout.String(), "The settings start over too.")
	assert.Equal(t, 0, run([]string{"-data", path}, &bytes.Buffer{}, &bytes.Buffer{}))
}

func TestALockedDatabaseOffersNoReset(t *testing.T) {
	fakeProgram(t)
	path := saveCourses(t, map[drill.Course]int{{Skill: drill.Read, Material: drill.Characters}: 2})
	other, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer func() { require.NoError(t, other.Close()) }()
	other.SetMaxOpenConns(1)
	_, err = other.ExecContext(t.Context(), "PRAGMA locking_mode = EXCLUSIVE; UPDATE course SET level = 3")
	require.NoError(t, err)
	var stderr bytes.Buffer

	code := run([]string{"-data", path}, &bytes.Buffer{}, &stderr)

	assert.Equal(t, 1, code)
	assert.Contains(t, stderr.String(), "database is locked")
	assert.NotContains(t, stderr.String(), "morse reset", "a reset fails on the same lock")

	code = run([]string{"reset", "-y", "-data", path, "all"}, &bytes.Buffer{}, &bytes.Buffer{})

	assert.Equal(t, 1, code)
	assert.NoFileExists(t, path+".bak", "a busy database stays in place")
}

func TestTheDefaultFileMayBeALink(t *testing.T) {
	dir := testutil.ConfigDir(t)
	path, err := store.DefaultPath()
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	file := filepath.Join(dir, "elsewhere.db")
	testutil.Symlink(t, file, path)

	got, err := defaultPath()

	require.NoError(t, err)
	assert.Equal(t, file, got)
}

func TestTrainOffersNoResetForAFileItCannotOpen(t *testing.T) {
	fakeProgram(t)
	dir := t.TempDir()
	var stderr bytes.Buffer

	code := run([]string{"-data", dir}, &bytes.Buffer{}, &stderr)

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
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))
	t.Cleanup(func() { _ = os.Remove(path) })
	var stderr bytes.Buffer

	assert.Equal(t, 1, run(nil, &bytes.Buffer{}, &stderr))

	assert.Contains(t, stderr.String(), "\nmorse reset all starts over, settings included, and keeps the file as "+path+".bak.\n")
}

func TestCommandArg(t *testing.T) {
	for in, want := range map[string]string{
		"/home/a/.config/morse/morse.db": "/home/a/.config/morse/morse.db",
		"/tmp/my morse.db":               "'/tmp/my morse.db'",
		"/tmp/it's.db":                   `'/tmp/it'\''s.db'`,
		"/tmp/$HOME.db":                  "'/tmp/$HOME.db'",
		"":                               "''",
	} {
		assert.Equal(t, want, commandArg("linux", in), in)
	}
	for in, want := range map[string]string{
		`C:\Users\a\morse.db`:     `C:\Users\a\morse.db`,
		`C:\Users\a b\morse.db`:   `"C:\Users\a b\morse.db"`,
		`D:\morse (old)\morse.db`: `"D:\morse (old)\morse.db"`,
	} {
		assert.Equal(t, want, commandArg("windows", in), in)
	}
}
