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

	"github.com/sss7526/morse/internal/testutil"
)

func TestLockHoldsAFileForOneHolder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "morse", "morse.db")

	unlock, err := Lock(path)
	require.NoError(t, err)
	requirePrivate(t, filepath.Dir(path))
	requirePrivate(t, path+".lock")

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
	testutil.Symlink(t, filepath.Join(dir, "missing", "lock"), filepath.Join(dir, "morse.db.lock"))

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
