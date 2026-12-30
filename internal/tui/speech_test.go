package tui

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

func TestSentence(t *testing.T) {
	for text, want := range map[string]string{
		"":                             "",
		" … ":                          "",
		"20 WPM":                       "20 words per minute.",
		"tone, 600 Hz":                 "Tone, 600 hertz.",
		"last 50: 86%":                 "Last 50: 86 percent.",
		"[ dit":                        "Left bracket dit.",
		"; is the dah paddle.":         "Semicolon is the dah paddle.",
		"Press a key. Esc cancels.":    "Press a key. Escape cancels.",
		badStyle.Render("Reset all?"):  "Reset all?",
		"the first line\nand the next": "The first line and the next.",
	} {
		assert.Equal(t, want, sentence(text), "%q", text)
	}
}

func TestSentenceNamesAQuotedCharacter(t *testing.T) {
	assert.Equal(t, "K1-ABC: "+code.Spoken("-")+" is not a letter, a digit or slash.", sentence(`K1-ABC: "-" is not a letter, a digit or /`))
}

func TestSayStartsASentenceAtEachLine(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.say("Audio stopped: server gone\nprogress not saved: disk full", "\n")
	h.cfg.writeLine()
	assert.Equal(t, "Audio stopped: server gone. Progress not saved: disk full.", h.lines[len(h.lines)-1])
}

func TestTheKeysLeaveTheLastLine(t *testing.T) {
	h, d, _ := startSpoken(t, seen(2, drill.Send), sendCharacters)
	prompt := h.saidFor("enter")
	assert.Contains(t, h.saidFor("?"), "Escape pause.")
	assert.Equal(t, prompt, h.saidFor("."))
	assert.Equal(t, phasePrompt, d.phase)
}

func TestSpell(t *testing.T) {
	assert.Equal(t, "W 1 X slash P", spell("w1x/P"))
	assert.Empty(t, spell(""))
}

func TestTheAppIsSilentWhileItDrawsScreens(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("o")
	assert.Empty(t, h.cfg.spoken)
	assert.NotContains(t, h.view(), "Question mark")
}

func TestTheSpokenAppIgnoresTheWindowsSize(t *testing.T) {
	h := newSpokenHarness(t)
	assert.Empty(t, h.said(tea.WindowSizeMsg{Width: 20, Height: 5}))
	assert.False(t, h.cfg.tooSmall(), "a drill in a small window goes on")
}

func TestLeadWaitsForTheNameOfAKey(t *testing.T) {
	h := newSpokenHarness(t)
	assert.Zero(t, h.cfg.lead())
	for _, name := range []string{"enter", "tab", "down", "backspace", "space"} {
		h.cfg.noteNamed(keyMsg(name))
		assert.Equal(t, nameLead, h.cfg.lead(), name)
	}
	h.now = h.now.Add(200 * time.Millisecond)
	assert.Equal(t, nameLead-200*time.Millisecond, h.cfg.lead())
	h.now = h.now.Add(time.Second)
	assert.Zero(t, h.cfg.lead(), "the name is over")
	h.cfg.noteNamed(keyMsg("enter"))
	h.cfg.noteNamed(keyMsg("k"))
	assert.Zero(t, h.cfg.lead(), "a character ends the name")

	h = newHarness(t, nil)
	h.cfg.noteNamed(keyMsg("enter"))
	assert.Zero(t, h.cfg.lead(), "the screens never wait")
}

func TestSpokenTime(t *testing.T) {
	for d, want := range map[time.Duration]string{
		0: "0 minutes", time.Second: "less than a minute", 24 * time.Minute: "24 minutes",
		time.Hour: "1 hour", 61 * time.Minute: "1 hour and 1 minute",
	} {
		assert.Equal(t, want, spokenTime(d))
	}
}

func TestSpokenCourseSaysWhatHoldsTheNextCharacter(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress = seen(2, drill.Listen)
	r := h.cfg.Progress.Courses[listenCharacters]
	for range koch.Window {
		r.Standing.Add(true)
	}
	assert.Equal(t, "level 2 of 41, 100%, M, mike has 1 of the 8 right answers it needs", spokenCourse(h.cfg, listenCharacters))
}

func TestSpokenCourseOfMyCalls(t *testing.T) {
	h := newSpokenHarness(t)
	assert.Equal(t, "add your callsign and contacts in the settings", spokenCourse(h.cfg, listenMyCalls))
	h.cfg.Settings.Callsign = "W1X"
	assert.Equal(t, "W 1 X, not started", spokenCourse(h.cfg, listenMyCalls))
}
