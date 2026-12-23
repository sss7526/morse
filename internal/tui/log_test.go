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

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/diag"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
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

// promptOf starts course c and returns its drill at the first prompt.
func (h *harness) promptOf(c drill.Course) *drillScreen {
	h.t.Helper()
	d := h.start(c)
	require.Equal(h.t, phasePrompt, d.phase)
	return d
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

func TestAListenSessionIsLogged(t *testing.T) {
	h := newHarness(t, seenCourses(2, listenCharacters))
	log := h.logged()

	d := h.promptOf(listenCharacters)
	text := d.prompt.Word().Text()
	h.now = h.now.Add(timing.Total(d.spans) + testLatency + 400*ms)
	h.press(h.other(text))
	h.press("tab")
	h.press("esc")
	h.press("esc")

	got := log()
	assert.Contains(t, got, `msg=session course="listen characters" level=2 window=0/0 newest=M newest_right=`)
	assert.Contains(t, got, "msg=prompt n=1 intro=false text="+text+"\n")
	assert.Contains(t, got, "msg=answer n=1 right=false text="+text+" answer="+h.other(text)+"\n")
	assert.Contains(t, got, "msg=pause\n")
	assert.Contains(t, got, `msg=end course="listen characters" answered=1 right=0 level=2 window=0/1`)
}

func TestAStraightKeyAnswerIsLogged(t *testing.T) {
	h := newHarness(t, seenCourses(2, sendCharacters))
	log := h.logged()
	d := h.promptOf(sendCharacters)
	text := d.prompt.Word().Text()

	h.press("x")
	h.keyStraight(d.prompt.Word().Patterns()[0])

	want := map[string]string{
		"K": `pattern=-.- dit=60 marks="3.00 1.00 3.00" gaps="1.00 1.00"`,
		"M": `pattern=-- dit=60 marks="3.00 3.00" gaps=1.00`,
	}
	assert.Contains(t, log(), "msg=key key=other down=true\n")
	assert.Contains(t, log(), "msg=key key=straight down=false\n")
	assert.Contains(t, log(), "right=true text="+text+" answer="+text+" response=")
	assert.Contains(t, log(), want[text])
	h.press("esc")
	h.press("esc")
	assert.Contains(t, log(), "keyer=straight dit=60 inside_dah=1.00")
}

func TestAFlashAnswerSaysHowLateTheLampCame(t *testing.T) {
	h := newHarness(t, seenCourses(2, flashCharacters))
	log := h.logged()
	d := h.promptOf(flashCharacters)
	first := d.spans[0].Duration

	h.send(lampMsg{d.token, true})
	h.now = h.now.Add(first + 30*ms)
	h.send(lampMsg{d.token, false})
	h.typeAnswer(d.prompt.Word()[0])

	assert.Contains(t, log(), "lamp_late=30\n")
}

func TestFreeKeyingIsLogged(t *testing.T) {
	h := newHarness(t, nil)
	log := h.logged()
	h.cfg.Settings.FreeKeying = true
	h.press("s")

	keyFree(h, "U")
	h.press("esc")

	assert.Contains(t, log(), `msg=session course="free keying" keyer=straight`)
	assert.Contains(t, log(), "msg=char pattern=..- reads=U word_start=false dit=60")
	assert.Contains(t, log(), `msg=end course="free keying"`)
}

func TestTheLogWithholdsCallsigns(t *testing.T) {
	calls := func(h *harness) {
		h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "K7ABC", []string{"W1AW"}
	}

	h := newHarness(t, nil)
	calls(h)
	log := h.logged()
	d := h.start(drill.Course{Skill: drill.Send, Material: drill.MyCalls})
	for d.phase == phaseIntro {
		h.advance()
	}
	h.keyItem(d.prompt.Word().Text(), 60*ms)
	h.press("enter")
	assert.Contains(t, log(), "msg=prompt n=1 intro=true withheld=true")
	assert.Contains(t, log(), "right=true withheld=true")
	assert.NotContains(t, log(), "msg=key")
	assert.NotContains(t, log(), "text=")

	h = newHarness(t, seenCourses(2, sendCharacters))
	calls(h)
	d = h.promptOf(sendCharacters)
	for text, withheld := range map[string]bool{"CQ DE K7ABC K": true, "R W1AW/7 K": true, "CQ DE K7AB K": false} {
		words, err := code.Encode(text)
		require.NoError(t, err)
		d.prompt.Words = words
		assert.Equal(t, withheld, d.withheld(), text)
	}
}

func TestNoCourseLogsACallsign(t *testing.T) {
	for _, skill := range drill.Skills {
		for _, m := range drill.Offers(skill) {
			c := drill.Course{Skill: skill, Material: m}
			t.Run(c.Name(), func(t *testing.T) {
				h := newHarness(t, seenCourses(30, c))
				h.cfg.Settings.Callsign, h.cfg.Settings.Contacts = "K7ABC", []string{"W1AW"}
				log := h.logged()

				d := h.start(c)
				for range 12 {
					switch {
					case d.phase != phasePrompt:
						h.now = h.now.Add(enterGuard)
						h.press("enter")
						if d.phase != phasePrompt {
							h.advance()
						}
					case d.keyingItem():
						h.keyItem(phraseText(d.prompt.Words), 60*ms)
						h.press("enter")
					case skill == drill.Send:
						h.keyStraight(d.prompt.Word().Patterns()[0])
					default:
						h.ended()
						h.typeText(phraseText(d.prompt.Words))
						if d.phase == phasePrompt {
							h.press("enter")
						}
					}
				}
				h.press("esc")
				h.press("esc")

				got := log()
				assert.Contains(t, got, "msg=answer n=2 ")
				assert.Contains(t, got, "msg=end ")
				for _, call := range []string{"K7ABC", "W1AW"} {
					assert.NotContains(t, got, call)
				}
			})
		}
	}
}
