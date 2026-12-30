package tui

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

func TestBars(t *testing.T) {
	d := timingtest.Durations(t, timing.Speed{WPM: 20})
	k, _ := code.Character('K')

	assert.Equal(t, "▄▄▄▄▄▄  ▄▄  ▄▄▄▄▄▄", bars(timing.Timeline([]code.Word{{k}}, d), d, panelInner))
}

func TestBarsFitThePanel(t *testing.T) {
	d := timingtest.Durations(t, timing.Speed{WPM: 20})
	cl, _ := code.Prosign("CL")
	sos, _ := code.Prosign("SOS")

	assert.Equal(t, panelInner, utf8.RuneCountInString(bars(timing.Timeline([]code.Word{{cl}}, d), d, panelInner)), "CL fits at two cells a dit")
	assert.Equal(t, panelInner, utf8.RuneCountInString(bars(timing.Timeline([]code.Word{{sos}}, d), d, panelInner)), "SOS draws narrower")
}

func TestStripAlignsRowsOnOneScale(t *testing.T) {
	d := timingtest.Durations(t, timing.Speed{WPM: 20})
	k, _ := code.Character('K')
	ideal := timing.Timeline([]code.Word{{k}}, d)
	keyed := []timing.Span{{Down: true, Duration: 150 * ms}, {Duration: 90 * ms}, {Down: true, Duration: 60 * ms}}

	rows := strip([][]timing.Span{ideal, keyed}, d.Dit, 40)

	assert.Equal(t, "▄▄▄▄▄▄  ▄▄  ▄▄▄▄▄▄", rows[0])
	assert.Equal(t, "▄▄▄▄▄   ▄▄        ", rows[1])
}

func TestStripNarrowsToFit(t *testing.T) {
	long := []timing.Span{{Down: true, Duration: 4 * time.Second}}
	rows := strip([][]timing.Span{long}, 60*ms, 32)
	assert.Equal(t, strings.Repeat("▄", 32), rows[0])
}

func TestStripKeepsShortSpans(t *testing.T) {
	spans := []timing.Span{{Down: true, Duration: 5 * ms}, {Duration: 5 * ms}, {Down: true, Duration: 5 * ms}}
	assert.Equal(t, []string{"▄ ▄"}, strip([][]timing.Span{spans}, 60*ms, 40))
}
