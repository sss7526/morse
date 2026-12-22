package store

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLockHoldsAFileForOneHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse", "morse.db")

	unlock, err := Lock(path)
	require.NoError(t, err)
	info, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm(), "the directory is the user's alone")
	info, err = os.Stat(path + ".lock")
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	_, err = Lock(path)
	require.ErrorIs(t, err, ErrLocked)
	require.EqualError(t, err, path+" is open in another morse")

	other, err := Lock(filepath.Join(filepath.Dir(path), "other.db"))
	require.NoError(t, err, "each file has a lock of its own")
	other()

	unlock()
	again, err := Lock(path)
	require.NoError(t, err, "unlock frees the file")
	again()
}

func TestLockReportsALockItCannotTake(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "morse.db.lock"), 0o700))

	for name, path := range map[string]string{
		"no directory":                 filepath.Join(file, "morse.db"),
		"a lock file that cannot open": filepath.Join(dir, "morse.db"),
	} {
		unlock, err := Lock(path)

		require.Error(t, err, name)
		require.NotErrorIs(t, err, ErrLocked, name)
		assert.Contains(t, err.Error(), "cannot lock "+path+": ", name)
		require.NotNil(t, unlock, name)
		unlock()
	}
}

func TestTarget(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	file := filepath.Join(dir, "data", "morse.db")
	near, far := filepath.Join(dir, "near.db"), filepath.Join(dir, "far.db")
	require.NoError(t, os.Symlink(filepath.Join("data", "morse.db"), near))
	require.NoError(t, os.Symlink(near, far))
	loop := filepath.Join(dir, "loop.db")
	require.NoError(t, os.Symlink(loop, loop))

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
	require.NoError(t, os.Symlink(folder, filepath.Join(dir, "config", "morse")))
	require.NoError(t, os.Symlink(filepath.Join("..", "shared", "morse.db"), filepath.Join(folder, "morse.db")))

	got := Target(filepath.Join(dir, "config", "morse", "morse.db"))

	assert.Equal(t, filepath.Join(dir, "dot", "shared", "morse.db"), got)
}

func TestLockError(t *testing.T) {
	for _, err := range []error{
		&fs.PathError{Op: "flock", Path: "morse.db.lock", Err: syscall.ENOTSUP},
		fmt.Errorf("lock: %w", syscall.ENOLCK),
		syscall.ENOSYS,
	} {
		require.NoError(t, lockError("morse.db", err), err.Error())
	}

	denied := &fs.PathError{Op: "open", Path: "morse.db.lock", Err: syscall.EACCES}
	err := lockError("morse.db", denied)
	require.ErrorIs(t, err, denied)
	require.EqualError(t, err, "cannot lock morse.db: open morse.db.lock: permission denied")

	require.ErrorIs(t, lockError("morse.db", nil), ErrLocked, "a lock not taken with no error is held elsewhere")
}
