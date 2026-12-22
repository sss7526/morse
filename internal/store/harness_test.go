package store

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

var (
	listen         = drill.Course{Kind: drill.Listen, Material: drill.Characters}
	listenGroups   = drill.Course{Kind: drill.Listen, Material: drill.Groups}
	listenWords    = drill.Course{Kind: drill.Listen, Material: drill.Words}
	listenProsigns = drill.Course{Kind: drill.Listen, Material: drill.Prosigns}
	read           = drill.Course{Kind: drill.Read, Material: drill.Characters}
	send           = drill.Course{Kind: drill.Send, Material: drill.Characters}
)

// recordOf returns c's record in p, adding a new one when p has none.
func recordOf(p *Progress, c drill.Course) *drill.Record {
	r := p.record(c)
	p.Courses[c] = r
	return r
}

// openDB opens a database at path until the test ends.
func openDB(t *testing.T, path string) *DB {
	t.Helper()
	db, err := Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// newDB opens a new database until the test ends.
func newDB(t *testing.T) *DB {
	t.Helper()
	return openDB(t, filepath.Join(t.TempDir(), "morse.db"))
}

// play answers a session of n prompts of course c, four in five of them
// right, saving each.
func play(t *testing.T, db *DB, p *Progress, c drill.Course, n int) {
	t.Helper()
	settings := DefaultSettings()
	settings.Session, settings.Callsign = n, "W1XYZ"
	s, err := p.Start(c, settings, testutil.Rand(1, 2))
	require.NoError(t, err)
	sitting := &Sitting{Course: c, Started: testutil.T0, Speed: timing.Speed{WPM: 20}}
	profile := keyer.Profile{}
	if c.Kind == drill.Send {
		sitting.Keyer, profile = keyer.Straight, p.Profile()
	}
	for i := 0; ; i++ {
		prompt, ok := s.Next()
		if !ok {
			return
		}
		if prompt.Intro {
			continue
		}
		patterns := prompt.Word.Patterns()
		if i%5 == 0 {
			patterns[0] = "......-"
		}
		if c.Material.Sequence() {
			_, ok = s.AnswerKeyed(patterns)
		} else {
			s.Expect(testutil.T0)
			_, ok = s.AnswerPattern(patterns[0], testutil.T0.Add(time.Duration(i-3)*123456*time.Microsecond))
		}
		require.True(t, ok)
		if sitting.Keyer != "" {
			profile[keyer.Straight] = &keyer.Hand{
				Dit:    60*time.Millisecond + time.Duration(i)*time.Microsecond/3,
				Rhythm: keyer.Rhythm{keyer.DahLength: {Dits: 3.1, Spread: 0.3 / float64(i+1)}},
			}
		}
		require.NoError(t, db.Save(sitting, s.Answered(), profile))
	}
}

// count returns how many rows table holds.
func count(t *testing.T, db *DB, table string) int {
	t.Helper()
	var n int
	require.NoError(t, db.db.QueryRowContext(context.Background(), "SELECT count(*) FROM "+table).Scan(&n))
	return n
}

// exec runs a statement on db.
func exec(t *testing.T, db *DB, statement string) {
	t.Helper()
	_, err := db.db.ExecContext(context.Background(), statement)
	require.NoError(t, err)
}

// requirePrivate checks that the user alone can use the file or directory at
// path, where the platform has modes.
func requirePrivate(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	want := os.FileMode(0o600)
	if info.IsDir() {
		want = 0o700
	}
	if runtime.GOOS != "windows" {
		require.Equal(t, want, info.Mode().Perm(), path)
	}
}
