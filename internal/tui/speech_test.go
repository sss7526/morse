package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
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
