package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gofrs/flock"
)

// ErrLocked reports a file another morse holds open.
var ErrLocked = errors.New("open in another morse")

// maxLinks is how many links Target follows before it takes them for a loop.
const maxLinks = 40

// Lock takes an advisory lock on path for as long as the process runs or
// until unlock, making path's directory, readable by the user alone, when it
// is missing. The lock sits on path.lock, apart from the locks SQLite takes on
// path itself. A link and the file it leads to have different locks, so callers
// pass Target's path. The system drops the lock when the process exits, so a
// crash leaves none behind; the empty lock file stays.
//
// A lock already held, by another process or another Lock, fails with
// ErrLocked. A system or filesystem without locks returns an unlock that
// does nothing and no error. Any other failure, as a lock file another user
// owns, returns an unlock that does nothing and the error, for the caller to
// warn of and go on.
func Lock(path string) (unlock func(), err error) {
	none := func() {}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return none, cannotLock(path, err)
	}
	f := flock.New(path + ".lock")
	locked, err := f.TryLock()
	if !locked {
		return none, lockError(path, err)
	}
	return func() { _ = f.Unlock() }, nil
}

// Target follows the links at path to the file they lead to, which may be
// missing. It returns path when it is no link.
func Target(path string) string {
	for range maxLinks {
		target, err := os.Readlink(path)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			// The system reads .. in target from the folder that holds the
			// link, which path may reach through a link of its own.
			dir := filepath.Dir(path)
			if real, err := filepath.EvalSymlinks(dir); err == nil {
				dir = real
			}
			target = filepath.Join(dir, target)
		}
		path = target
	}
	return path
}

// lockError returns Lock's error for a lock on path that TryLock did not
// take, given TryLock's error.
func lockError(path string, err error) error {
	switch {
	case errors.Is(err, errors.ErrUnsupported), errors.Is(err, syscall.ENOLCK):
		return nil
	case err != nil:
		return cannotLock(path, err)
	}
	return fmt.Errorf("%s is %w", path, ErrLocked)
}

// cannotLock reports a lock on path that failed with err, for a reason
// other than another holder.
func cannotLock(path string, err error) error {
	return fmt.Errorf("cannot lock %s: %w", path, err)
}
