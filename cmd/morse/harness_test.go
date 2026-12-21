package main

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/audio/output"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/tui"
)

// fakeStream renders continuously, as fast as the CPU allows, until Close.
type fakeStream struct {
	opts     output.Options
	stop     chan struct{}
	wg       sync.WaitGroup
	mu       sync.Mutex
	rendered int
}

func fakeOutput(t *testing.T) *fakeStream {
	t.Helper()
	f := &fakeStream{stop: make(chan struct{})}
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

func (f *fakeStream) Latency() (time.Duration, error) { return time.Millisecond, nil }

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

// saveProgress writes the progress file that edit makes of an empty one and
// returns its path.
func saveProgress(t *testing.T, edit func(*store.File)) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "p.json")
	f, err := store.Load(path)
	require.NoError(t, err)
	edit(f)
	require.NoError(t, store.Save(path, f))
	return path
}
