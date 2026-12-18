package configfile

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
	path := filepath.Join(t.TempDir(), "morse", "progress.json")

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

	other, err := Lock(filepath.Join(filepath.Dir(path), "settings.json"))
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
	require.NoError(t, os.Mkdir(filepath.Join(dir, "progress.json.lock"), 0o700))

	for name, path := range map[string]string{
		"no directory":                 filepath.Join(file, "progress.json"),
		"a lock file that cannot open": filepath.Join(dir, "progress.json"),
	} {
		unlock, err := Lock(path)

		require.Error(t, err, name)
		require.NotErrorIs(t, err, ErrLocked, name)
		assert.Contains(t, err.Error(), "cannot lock "+path+": ", name)
		require.NotNil(t, unlock, name)
		unlock()
	}
}

func TestLockErrorPassesOverMissingLocks(t *testing.T) {
	for _, err := range []error{
		&fs.PathError{Op: "flock", Path: "p.json.lock", Err: syscall.ENOTSUP},
		fmt.Errorf("lock: %w", syscall.ENOLCK),
		syscall.ENOSYS,
	} {
		require.NoError(t, lockError("p.json", err), err.Error())
	}

	denied := &fs.PathError{Op: "open", Path: "p.json.lock", Err: syscall.EACCES}
	err := lockError("p.json", denied)
	require.ErrorIs(t, err, denied)
	require.EqualError(t, err, "cannot lock p.json: open p.json.lock: permission denied")

	require.ErrorIs(t, lockError("p.json", nil), ErrLocked, "a lock not taken with no error is held elsewhere")
}
