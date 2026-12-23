package diag

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

const ms = time.Millisecond

// clock is a time that tests move.
type clock struct{ now time.Time }

func newClock() *clock { return &clock{testutil.T0} }

func (c *clock) Now() time.Time { return c.now }

func (c *clock) pass(d time.Duration) { c.now = c.now.Add(d) }

// openLog opens a log in a temporary folder.
func openLog(t *testing.T, c *clock) (l *Log, path string) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "morse.log")
	l, err := Open(path, c.Now)
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	return l, path
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path) // #nosec G304 -- the test names the file.
	require.NoError(t, err)
	return string(b)
}
