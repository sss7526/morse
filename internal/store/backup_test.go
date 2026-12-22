package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBackup(t *testing.T) {
	db := newDB(t)
	p := NewProgress()
	play(t, db, p, send, 10)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path, []byte("older"), 0o600))

	require.NoError(t, db.Backup(path))

	requirePrivate(t, path)
	entries, err := filepath.Glob(filepath.Join(filepath.Dir(path), ".*"))
	require.NoError(t, err)
	assert.Empty(t, entries, "no temporary file stays")
	got, err := openDB(t, path).Load()
	require.NoError(t, err)
	assert.Equal(t, p.Courses[send].Stats, got.Courses[send].Stats)
	assert.Equal(t, p.Keying, got.Keying)
}

func TestBackupDropsTheLogOfTheOlderOne(t *testing.T) {
	db := newDB(t)
	play(t, db, NewProgress(), listen, 10)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path+"-wal", []byte("older"), 0o600))

	require.NoError(t, db.Backup(path))

	assert.NoFileExists(t, path+"-wal", "SQLite would apply it to the new copy")
}

func TestBackupThatFailsKeepsTheOlderOne(t *testing.T) {
	db := newDB(t)
	path := db.path + ".bak"
	require.NoError(t, os.WriteFile(path, []byte("older"), 0o600))
	require.NoError(t, db.Close())

	require.Error(t, db.Backup(path))

	data, err := os.ReadFile(path) // #nosec G304 -- a file this test wrote.
	require.NoError(t, err)
	assert.Equal(t, "older", string(data))
}

func TestSetAsideTakesTheLogAlong(t *testing.T) {
	dir := t.TempDir()
	path, backup := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal", backup, backup + "-shm"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}

	require.NoError(t, SetAside(path, backup))

	assert.NoFileExists(t, path)
	assert.NoFileExists(t, path+"-wal")
	assert.NoFileExists(t, backup+"-shm")
	for name, want := range map[string]string{backup: path, backup + "-wal": path + "-wal"} {
		data, err := os.ReadFile(name) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)
		assert.Equal(t, want, string(data))
	}
	require.Error(t, SetAside(path, backup), "no file")
}

func TestSetAsideThatFailsKeepsTheLog(t *testing.T) {
	dir := t.TempDir()
	path, backup := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(backup, "folder"), 0o700))

	require.Error(t, SetAside(path, backup))

	assert.FileExists(t, path)
	assert.FileExists(t, path+"-wal")
}
