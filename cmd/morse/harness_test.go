package main

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/tui"
)

// fakeStream renders continuously, as fast as the CPU allows, until Close.
type fakeStream struct {
	opts     output.Options
	latency  time.Duration
	stop     chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	rendered int
}

func fakeOutput(t *testing.T) *fakeStream {
	t.Helper()
	f := &fakeStream{latency: time.Millisecond, stop: make(chan struct{})}
	testutil.Swap(t, &openOutput, func(render output.Render, opts output.Options) (output.Stream, error) {
		f.opts = opts
		f.wg.Go(func() {
			buf := make([]float32, 480)
			for {
				select {
				case <-f.stop:
					return
				default:
					render(buf)
					f.mu.Lock()
					f.rendered += len(buf)
					f.mu.Unlock()
				}
			}
		})
		return f, nil
	})
	return f
}

func (f *fakeStream) Latency() (time.Duration, error) { return f.latency, nil }

func (f *fakeStream) Err() error { return nil }

func (f *fakeStream) Close() error {
	close(f.stop)
	f.wg.Wait()
	return nil
}

// fakeProgram replaces runProgram and records the config it was given.
func fakeProgram(t *testing.T) **tui.Config {
	t.Helper()
	var got *tui.Config
	testutil.Swap(t, &runProgram, func(cfg *tui.Config) error {
		got = cfg
		return nil
	})
	return &got
}

// saveCourses writes a database with an answer in each course of levels, at
// its level, and a straight key dit of 100 ms when one is a Send course. It
// returns the database's path.
func saveCourses(t *testing.T, levels map[drill.Course]int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "my morse.db")
	db, err := store.Open(path)
	require.NoError(t, err)
	for c, level := range levels {
		s := &store.Sitting{Course: c, Speed: timing.Speed{WPM: 20}}
		if c.Kind == drill.Send {
			s.Keyer = keyer.Straight
		}
		require.NoError(t, db.Save(s, drill.Answered{Level: level, Next: level, Answers: []bool{true}},
			keyer.Profile{keyer.Straight: {Dit: 100 * time.Millisecond}}))
	}
	require.NoError(t, db.Close())
	return path
}

// load returns the progress the database at path holds.
func load(t *testing.T, path string) *store.Progress {
	t.Helper()
	db, err := store.Open(path)
	require.NoError(t, err)
	p, err := db.Load()
	require.NoError(t, errors.Join(err, db.Close()))
	return p
}

// saveSettings writes a database that holds s alone and returns its path.
func saveSettings(t *testing.T, s store.Settings) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "morse.db")
	db, err := store.Open(path)
	require.NoError(t, err)
	require.NoError(t, errors.Join(db.SaveSettings(s), db.Close()))
	return path
}

// loadSettings returns the settings the database at path holds.
func loadSettings(t *testing.T, path string) store.Settings {
	t.Helper()
	db, err := store.Open(path)
	require.NoError(t, err)
	s, err := db.Settings()
	require.NoError(t, errors.Join(err, db.Close()))
	return s
}

// damage blanks the page of the database at path where the course table
// starts, so that the database opens and then fails.
func damage(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	var page, size int64
	err = db.QueryRowContext(t.Context(), "SELECT rootpage, (SELECT page_size FROM pragma_page_size) FROM sqlite_schema WHERE name = 'course'").
		Scan(&page, &size)
	require.NoError(t, errors.Join(err, db.Close()))
	f, err := os.OpenFile(path, os.O_WRONLY, 0o600) // #nosec G304 -- the test's own database.
	require.NoError(t, err)
	_, err = f.WriteAt(make([]byte, size), (page-1)*size)
	require.NoError(t, errors.Join(err, f.Close()))
}

// spoilSettings gives the database at path a speed no build accepts.
func spoilSettings(t *testing.T, path string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT OR REPLACE INTO setting (name, value) VALUES ('wpm', 'fast')")
	require.NoError(t, errors.Join(err, db.Close()))
}
