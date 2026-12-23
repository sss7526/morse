package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetAsideTakesTheLogAlong(t *testing.T) {
	dir := t.TempDir()
	path, aside := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal", aside, aside + "-shm"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}

	require.NoError(t, SetAside(path, aside))

	assert.NoFileExists(t, path)
	assert.NoFileExists(t, path+"-wal")
	assert.NoFileExists(t, aside+"-shm")
	for name, want := range map[string]string{aside: path, aside + "-wal": path + "-wal"} {
		data, err := os.ReadFile(name) // #nosec G304 -- a file this test wrote.
		require.NoError(t, err)
		assert.Equal(t, want, string(data))
	}
	require.Error(t, SetAside(path, aside), "no file")
}

func TestSetAsideThatFailsKeepsTheLog(t *testing.T) {
	dir := t.TempDir()
	path, aside := filepath.Join(dir, "morse.db"), filepath.Join(dir, "morse.db.bak")
	for _, name := range []string{path, path + "-wal"} {
		require.NoError(t, os.WriteFile(name, []byte(name), 0o600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(aside, "folder"), 0o700))

	require.Error(t, SetAside(path, aside))

	assert.FileExists(t, path)
	assert.FileExists(t, path+"-wal")
}
