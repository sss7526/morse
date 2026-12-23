package tui

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/diag"
)

// logged gives h a log and returns a function that reads it.
func (h *harness) logged() func() string {
	h.t.Helper()
	path := filepath.Join(h.t.TempDir(), "morse.log")
	log, err := diag.Open(path, h.cfg.Now)
	require.NoError(h.t, err)
	h.t.Cleanup(func() { _ = log.Close() })
	h.cfg.Log = log
	return func() string {
		b, err := os.ReadFile(path) // #nosec G304 -- the test names the file.
		require.NoError(h.t, err)
		return string(b)
	}
}

// brokenScreen panics on every message.
type brokenScreen struct{}

func (brokenScreen) init() tea.Cmd                    { return nil }
func (brokenScreen) update(tea.Msg) (screen, tea.Cmd) { panic("nil prompt") }
func (brokenScreen) view() string                     { panic("nil prompt") }

func TestACrashIsLoggedAndPassedOn(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	h.app.current = brokenScreen{}

	assert.PanicsWithValue(t, "nil prompt", func() { h.app.Update(nil) })
	assert.PanicsWithValue(t, "nil prompt", func() { h.app.View() })

	assert.Contains(t, log(), `msg=crash in=screen err="nil prompt" stack=`)
	assert.Contains(t, log(), "brokenScreen.update")
	assert.Contains(t, log(), "brokenScreen.view")
}

// stackedError is an error with the stack of a panic, as output returns.
type stackedError struct{ error }

func (stackedError) Stack() string { return "render.go:12" }

func TestAStoppedSoundIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	h.output.err = stackedError{errors.New("output: render: index out of range")}

	h.send(nil)

	assert.Contains(t, log(), `msg=error in=sound err="output: render: index out of range"`)
	assert.Contains(t, log(), `stack=render.go:12`)
}

func TestAFailedSaveIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	h.store.err = errors.New("disk full")

	h.start(readCharacters)
	h.advance()
	h.advance()
	h.press("k")

	assert.Contains(t, log(), `msg=error in=store err="disk full"`)
}

func TestResultsSayTheLogStopped(t *testing.T) {
	h := newHarness(t, nil)
	h.logged()
	require.NoError(t, h.cfg.Log.Close())
	h.cfg.Log.Record("start")

	h.start(readCharacters)
	h.press("esc")
	h.press("esc")

	assert.Contains(t, h.view(), "The log stopped: write ")
}
