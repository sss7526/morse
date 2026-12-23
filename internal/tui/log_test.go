package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/store"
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

// slowScreen takes took over each message.
type slowScreen struct {
	h    *harness
	took time.Duration
}

func (s slowScreen) init() tea.Cmd { return nil }
func (s slowScreen) update(tea.Msg) (screen, tea.Cmd) {
	s.h.now = s.h.now.Add(s.took)
	return s, nil
}
func (s slowScreen) view() string { return "" }

func TestASlowUpdateIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()

	h.app.current = slowScreen{h, slowStep - time.Millisecond}
	h.app.Update(nextMsg{})
	assert.NotContains(t, log(), "msg=slow")

	h.app.current = slowScreen{h, slowStep}
	h.app.Update(nextMsg{})
	assert.Contains(t, log(), "msg=slow step=update screen=tui.slowScreen msg_type=tui.nextMsg took=50\n")
}

func TestTheTerminalIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	h.cfg.releases = false
	log := h.logged()

	h.send(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	h.send(tea.WindowSizeMsg{Width: 120, Height: 40})
	h.send(tea.KeyReleaseMsg{})
	h.send(tea.KeyReleaseMsg{})

	assert.Contains(t, log(), "msg=terminal colors=TrueColor\n")
	assert.Contains(t, log(), "msg=terminal size=120x40\n")
	assert.Equal(t, 1, strings.Count(log(), "releases=true"))
}

func TestTerminalValues(t *testing.T) {
	env := map[string]string{"TERM": "xterm-256color", "WT_SESSION": "1", "TMUX": "/tmp/tmux"}
	assert.Equal(t, []any{"term", "xterm-256color", "program", "Windows Terminal", "tmux", true, "ssh", false},
		terminalValues(func(name string) string { return env[name] }))
}

func TestTheDelayQueryIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	h.cfg.Meter = diag.NewMeter(func([]float32) {}, h.cfg.Now)
	h.cfg.Meter.Render(make([]float32, 256))

	h.cfg.measureLatency()
	h.output.latencyErr = errors.New("pulseaudio: timeout")
	h.cfg.measureLatency()

	assert.Contains(t, log(), "msg=sound delay=20 query=0 calls=1 max_samples=256 max_wait=0\n")
	assert.Contains(t, log(), `msg=error in="delay query" err="pulseaudio: timeout"`)
}

func TestAChangeIsLoggedWithoutCallsigns(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()

	h.cfg.change(func(s *store.Settings) { s.WPM, s.Callsign, s.Contacts, s.DitKey = 25, "K7ABC", []string{"W1AW"}, "z" })
	h.cfg.change(func(*store.Settings) {})

	assert.Contains(t, log(), `msg=change wpm=25 unshown="callsign contacts keys"`)
	assert.Equal(t, 1, strings.Count(log(), "msg=change"))
	assert.NotContains(t, log(), "K7ABC")
	assert.NotContains(t, log(), "W1AW")
}
