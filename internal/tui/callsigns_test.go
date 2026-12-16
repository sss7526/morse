package tui

import (
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

var (
	listenCallsigns = drill.Course{Kind: drill.Listen, Material: drill.Callsigns}
	sendCallsigns   = drill.Course{Kind: drill.Send, Material: drill.Callsigns}
)

// callsignAt24 matches a callsign spelled with the first 24 characters of
// the callsign order.
const callsignAt24 = `^[KMURESNAPTLWIJZFOYVGQ]{1,2}[59][KMURESNAPTLWIJZFOYVGQ]{1,3}(/[PM])?$`

func TestMenuLocksCallsignsBelowTheirLevel(t *testing.T) {
	h := newHarness(t, seen(23, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Callsigns
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen  ‹ Callsigns ›   opens at Listen level 24")
	assert.Contains(t, view, "locked until characters reach level 24 (now 23)")

	h.press("l")

	_, ok := h.app.current.(*menu)
	assert.True(t, ok, "the menu stays open")
	assert.Contains(t, h.app.View().Content, "Callsigns open when Listen characters reach level 24.")
	assert.Nil(t, h.cfg.Progress.Find(listenCallsigns))
}

func TestListenCallsignsRun(t *testing.T) {
	progress := seenCourses(24, listenCharacters, listenCallsigns)
	h := newHarness(t, progress)
	h.cfg.Settings.Materials.Listen = drill.Callsigns
	h.press("l")
	h.advance()
	d := h.drill()
	require.Equal(t, phasePrompt, d.phase)
	call := sentText(d)
	assert.Regexp(t, callsignAt24, call)
	require.Len(t, h.sound.plays, 1)
	assert.Equal(t, timing.Timeline([]code.Word{d.sent}, d.durations), h.sound.plays[0].spans, "the callsign plays as one word")
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen · Callsigns")
	assert.Contains(t, view, "callsigns   0/50")
	assert.Contains(t, view, "type the callsign you hear")

	h.typeText(call)
	panel := ansi.Strip(d.typingPanel())
	assert.Contains(t, panel, call+"_")
	assert.NotContains(t, panel, gapMark)
	h.ended()
	h.press("enter")

	require.NotNil(t, d.item)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, progress.Modes["listen:callsigns"].Course.Recent)
	assert.Empty(t, progress.Modes["listen"].Course.Recent)
	assert.Contains(t, h.app.View().Content, "copied right")
}

func TestSendCallsignsRun(t *testing.T) {
	h, d := startSend(t, seenCourses(24, sendCharacters, sendCallsigns), drill.Callsigns, keyer.Straight)
	call := sentText(d)
	assert.Regexp(t, callsignAt24, call)
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Send · Callsigns")
	assert.Contains(t, view, "key the callsign shown")

	h.keyItem(call, 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase, "a right callsign ends on its own")
	assert.True(t, d.item.Full())
	progress := h.cfg.Progress
	assert.Equal(t, []bool{true}, progress.Modes["send:callsigns"].Course.Recent)
	assert.Empty(t, progress.Modes["send"].Course.Recent)
	assert.Contains(t, progress.Modes["send"].Rhythms, keyer.Straight, "the rhythm lives on the characters course")
	assert.Nil(t, progress.Modes["send:callsigns"].Rhythms)
	assert.Contains(t, ansi.Strip(h.app.View().Content), "keyed right")
}
