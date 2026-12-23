package store

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

func TestOpenRefuses(t *testing.T) {
	foreign := func(statement string) func(*testing.T, string) {
		return func(t *testing.T, path string) {
			db, err := sql.Open("sqlite", path)
			require.NoError(t, err)
			_, err = db.ExecContext(context.Background(), statement)
			require.NoError(t, errors.Join(err, db.Close()))
		}
	}
	text := func(content string) func(*testing.T, string) {
		return func(t *testing.T, path string) { require.NoError(t, os.WriteFile(path, []byte(content), 0o600)) }
	}
	for name, write := range map[string]func(*testing.T, string){
		"a word":                     text("notes"),
		"a text file":                text(string(make([]byte, 5000)) + "notes"),
		"another program's database": foreign("CREATE TABLE note (body TEXT)"),
		"another application's id":   foreign("PRAGMA application_id = 5; CREATE TABLE note (body TEXT)"),
		"an older format":            foreign("PRAGMA application_id = 1836020339; PRAGMA user_version = 2"),
		"a newer format":             foreign("PRAGMA application_id = 1836020339; PRAGMA user_version = 9"),
	} {
		path := filepath.Join(t.TempDir(), "morse.db")
		write(t, path)
		before, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)

		_, err = Open(path)

		require.ErrorIs(t, err, ErrFormat, name)
		require.ErrorContains(t, err, path, name)
		after, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)
		assert.Equal(t, before, after, "%s stays as it was", name)
	}
}

func TestOpenReportsAFileItCannotOpen(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	for name, path := range map[string]string{
		"a directory":        dir,
		"under a plain file": filepath.Join(file, "morse.db"),
	} {
		_, err := Open(path)

		_, isPath := errors.AsType[*os.PathError](err)
		assert.True(t, isPath, name)
		assert.NotErrorIs(t, err, ErrFormat, name)
	}
}

func TestOpenTakesAnyPath(t *testing.T) {
	folder := "a b?c#d%20é"
	if runtime.GOOS == "windows" {
		folder = "a b#d%20é" // Windows allows no ? in a name.
	}
	path := filepath.Join(t.TempDir(), folder, "my morse.db")
	play(t, openDB(t, path), NewProgress(), listen, 3)
	assert.FileExists(t, path)
}

func TestOpenKeepsTheFilePrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse", "morse.db")
	play(t, openDB(t, path), NewProgress(), listen, 3)

	requirePrivate(t, path)
	requirePrivate(t, path+"-wal")
	requirePrivate(t, filepath.Dir(path))
}

func TestOpenAfterACrashKeepsTheAnswers(t *testing.T) {
	// A copy of the file and its log, taken while the database is open, is
	// what a killed trainer leaves.
	db := newDB(t)
	p := NewProgress()
	play(t, db, p, listen, 20)
	path := filepath.Join(t.TempDir(), "morse.db")
	for _, suffix := range []string{"", "-wal"} {
		data, err := os.ReadFile(db.path + suffix) // #nosec G304 -- the test's own database.
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path+suffix, data, 0o600)) // #nosec G703 -- the test's own directory.
	}

	got, err := openDB(t, path).Load()

	require.NoError(t, err)
	assert.Equal(t, p.Courses[listen].Stats, got.Courses[listen].Stats)
}

func TestSaveWaitsForAnotherProgram(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	db, other := openDB(t, path), openDB(t, path)
	tx, err := other.db.Begin()
	require.NoError(t, err)
	_, err = tx.Exec("DELETE FROM contact")
	require.NoError(t, err)
	released := make(chan error, 1)
	time.AfterFunc(100*time.Millisecond, func() { released <- tx.Commit() })

	require.NoError(t, db.SaveSettings(DefaultSettings()))

	require.NoError(t, <-released)
}

func TestOpenReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	_, err := OpenReadOnly(path)
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoFileExists(t, path)
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	_, err = OpenReadOnly(path)
	require.ErrorIs(t, err, fs.ErrNotExist, "a file a trainer has yet to fill")

	db := openDB(t, path)
	s := DefaultSettings()
	s.WPM = 25
	require.NoError(t, db.SaveSettings(s))
	reader, err := OpenReadOnly(path)
	require.NoError(t, err, "beside the open database")
	got, err := reader.Settings()
	require.NoError(t, err)
	assert.Equal(t, s, got)
	require.Error(t, reader.SaveSettings(s))
	require.NoError(t, reader.Close())
	require.NoError(t, db.Close())

	reader, err = OpenReadOnly(path)
	require.NoError(t, err, "with the database closed")
	_, err = reader.Settings()
	require.NoError(t, err)
	require.NoError(t, reader.Close())
}

func TestOpenReadOnlyRefusesAnotherFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	require.NoError(t, os.WriteFile(path, []byte("notes"), 0o600))

	_, err := OpenReadOnly(path)

	require.ErrorIs(t, err, ErrFormat)
}

func TestCheckFindsDamage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse.db")
	db := openDB(t, path)
	play(t, db, NewProgress(), listen, 200)
	require.NoError(t, db.Check())
	require.NoError(t, db.Close())
	data, err := os.ReadFile(path) // #nosec G304 -- the test's own database.
	require.NoError(t, err)
	copy(data[len(data)/2:], make([]byte, 8192))
	require.NoError(t, os.WriteFile(path, data, 0o600)) // #nosec G703 -- the test's own directory.

	require.ErrorIs(t, openDB(t, path).Check(), ErrFormat)
}

func TestDefaultPath(t *testing.T) {
	config := testutil.ConfigDir(t)

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config, "morse", "morse.db"), path)
}

func TestTarget(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	file := filepath.Join(dir, "data", "morse.db")
	near, far := filepath.Join(dir, "near.db"), filepath.Join(dir, "far.db")
	testutil.Symlink(t, filepath.Join("data", "morse.db"), near)
	testutil.Symlink(t, near, far)
	loop := filepath.Join(dir, "loop.db")
	testutil.Symlink(t, loop, loop)

	assert.Equal(t, file, Target(file))
	assert.Equal(t, file, Target(near), "a relative link, to a file not there yet")
	assert.Equal(t, file, Target(far), "a link to a link")
	assert.Equal(t, loop, Target(loop))
}

func TestTargetReadsALinkFromTheFolderItLiesIn(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	folder := filepath.Join(dir, "dot", "morse")
	require.NoError(t, os.MkdirAll(folder, 0o700))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "config"), 0o700))
	testutil.Symlink(t, folder, filepath.Join(dir, "config", "morse"))
	testutil.Symlink(t, filepath.Join("..", "shared", "morse.db"), filepath.Join(folder, "morse.db"))

	got := Target(filepath.Join(dir, "config", "morse", "morse.db"))

	assert.Equal(t, filepath.Join(dir, "dot", "shared", "morse.db"), got)
}
