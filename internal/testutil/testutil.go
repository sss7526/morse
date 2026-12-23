// Package testutil holds test setup that several packages' tests share.
// Only tests import it.
package testutil

import (
	"errors"
	"math/rand/v2"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// privilegeNotHeld is the error Windows gives a user without the right to make
// links, which Developer Mode grants.
const privilegeNotHeld = syscall.Errno(1314)

// T0 is the fixed time tests start their clocks at.
var T0 = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

// Rand returns a source that repeats its sequence for a seed and stream. A
// test that records counts drawn from the sequence keeps its seed and
// stream, or the counts change.
func Rand(seed, stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, stream)) // #nosec G404 -- tests need a repeatable sequence.
}

// Swap sets *v to value for the rest of the test.
func Swap[T any](t *testing.T, v *T, value T) {
	t.Helper()
	previous := *v
	t.Cleanup(func() { *v = previous })
	*v = value
}

// ConfigDir points the user config directory at a new temporary one for the
// rest of the test, and returns it.
func ConfigDir(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(name, home)
	}
	dir, err := os.UserConfigDir()
	require.NoError(t, err)
	return dir
}

// Symlink makes link lead to target. It skips the test where Windows refuses
// the user the right to make links.
func Symlink(t *testing.T, target, link string) {
	t.Helper()
	err := os.Symlink(target, link)
	if runtime.GOOS == "windows" && errors.Is(err, privilegeNotHeld) {
		t.Skip("Windows makes links only in Developer Mode or for an administrator")
	}
	require.NoError(t, err)
}
