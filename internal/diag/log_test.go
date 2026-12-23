package diag

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogWritesTheTimeSinceTheStart(t *testing.T) {
	c := newClock()
	l, path := openLog(t, c)

	l.Record("start", "version", "v1.2.3")
	c.pass(1234567 * time.Microsecond)
	l.Record("answer", "char", "U", "right", false, "took", 250*ms)

	assert.Equal(t, "t=0 msg=start version=v1.2.3\nt=1234.6 msg=answer char=U right=false took=250\n", read(t, path))
}

func TestLogKeepsALevelOfItsOwn(t *testing.T) {
	l, path := openLog(t, newClock())
	l.Record("session", "level", 2)
	assert.Equal(t, "t=0 msg=session level=2\n", read(t, path))
}

func TestLogAppends(t *testing.T) {
	c := newClock()
	l, path := openLog(t, c)
	l.Record("start")
	require.NoError(t, l.Close())

	again, err := Open(path, c.Now)
	require.NoError(t, err)
	again.Record("start")
	require.NoError(t, again.Close())

	assert.Equal(t, "t=0 msg=start\nt=0 msg=start\n", read(t, path))
}

func TestOpenRefusesAnotherFile(t *testing.T) {
	for _, held := range []string{"SQLite format 3\x00", "x"} {
		path := filepath.Join(t.TempDir(), "morse.db")
		require.NoError(t, os.WriteFile(path, []byte(held), 0o600))

		_, err := Open(path, time.Now)

		require.ErrorIs(t, err, errOtherFile)
		assert.Equal(t, held, read(t, path))
	}
}

func TestLogIsForTheUserAlone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows files have no permission bits")
	}
	_, path := openLog(t, newClock())
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestLogHidesTheHomeFolder(t *testing.T) {
	home := filepath.Join(t.TempDir(), "bob")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	l, path := openLog(t, newClock())
	file := filepath.Join(home, "morse.db")

	l.Record("error", "err", &os.PathError{Op: "open", Path: file, Err: os.ErrNotExist}, "file", file, "quoted", errors.New(`"`+file+`"`))

	assert.NotContains(t, read(t, path), "bob")
	assert.Contains(t, read(t, path), `err="open ~`)
}

func TestLogHidesWindowsPaths(t *testing.T) {
	t.Setenv("HOME", `C:\Users\bob`)
	t.Setenv("USERPROFILE", `C:\Users\bob`)

	assert.Equal(t, `cannot open "~\\morse.db" or ~\morse.db`, hideHome().Replace(`cannot open "C:\\Users\\bob\\morse.db" or C:\Users\bob\morse.db`))
	assert.Equal(t, "~/go/pkg/mod/x.go:12", hideHome().Replace("C:/Users/bob/go/pkg/mod/x.go:12"))
}

func TestNilLog(t *testing.T) {
	var l *Log
	l.Record("start")
	require.NoError(t, l.Err())
	assert.NoError(t, l.Close())
}

// fullFile fails every write, as a file on a full disk does.
type fullFile struct{ writes int }

var errFull = errors.New("no space left on device")

func (f *fullFile) Write([]byte) (int, error) { f.writes++; return 0, errFull }

func (f *fullFile) Close() error { return nil }

func TestLogStopsAtAFailedWrite(t *testing.T) {
	f := &fullFile{}
	l := newLog(f, newClock().Now)

	l.Record("start")
	l.Record("quit")

	require.ErrorIs(t, l.Err(), errFull)
	assert.Equal(t, 1, f.writes)
}
