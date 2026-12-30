package tui

import (
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/timing"
)

// unitCells is the number of terminal cells drawn per dit length.
const unitCells = 2

// bars draws a timeline as a timing diagram: a dit is a short bar, a dah a
// bar three times as long, and gaps are spaces in proportion. A timeline longer
// than maxCells draws narrower.
func bars(spans []timing.Span, d timing.Durations, maxCells int) string {
	return strip([][]timing.Span{spans}, d.Dit, maxCells)[0]
}

// strip draws timelines one above another on a shared time scale, unitCells
// cells per dit, or narrower when the longest timeline would pass maxCells.
// strip pads every row to the same width, so centered rows stay aligned.
func strip(rows [][]timing.Span, dit time.Duration, maxCells int) []string {
	cell := dit / unitCells
	if longest := maxTotal(rows); longest > cell*time.Duration(maxCells) {
		cell = longest / time.Duration(maxCells)
	}
	out := make([]string, len(rows))
	width := 0
	for i, r := range rows {
		out[i] = draw(r, cell)
		width = max(width, lipgloss.Width(out[i]))
	}
	for i := range out {
		out[i] = lipgloss.PlaceHorizontal(width, lipgloss.Left, out[i])
	}
	return out
}

func maxTotal(rows [][]timing.Span) time.Duration {
	var longest time.Duration
	for _, r := range rows {
		longest = max(longest, timing.Total(r))
	}
	return longest
}

// draw renders spans with each edge on the cell nearest its cumulative time,
// so rounding never accumulates. Every span gets at least one cell, so marks
// stay apart.
func draw(spans []timing.Span, cell time.Duration) string {
	var b strings.Builder
	var elapsed time.Duration
	drawn := 0
	for _, s := range spans {
		if s.Duration <= 0 {
			continue
		}
		elapsed += s.Duration
		n := max(int((elapsed+cell/2)/cell)-drawn, 1)
		glyph := " "
		if s.Down {
			glyph = "▄"
		}
		b.WriteString(strings.Repeat(glyph, n))
		drawn += n
	}
	return b.String()
}
