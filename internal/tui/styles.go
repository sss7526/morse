package tui

import (
	"strings"
	"time"
	"unicode/utf8"

	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/timing"
)

var (
	colorAccent = lipgloss.Color("#7D56F4")
	colorGood   = lipgloss.Color("#3FB950")
	colorBad    = lipgloss.Color("#F85149")
	colorLamp   = lipgloss.Color("#F2CC60")
	colorDim    = lipgloss.Color("#6E7681")

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	dimStyle   = lipgloss.NewStyle().Foreground(colorDim)
	goodStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorGood)
	badStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorBad)
	keyStyle   = lipgloss.NewStyle().Bold(true)
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorDim).
			Width(panelWidth).
			Height(panelHeight).
			Align(lipgloss.Center, lipgloss.Center).
			Padding(1, 2)
	cellStyle    = lipgloss.NewStyle().Padding(0, 1)
	litCellStyle = lipgloss.NewStyle().Padding(0, 1).Reverse(true).Bold(true)
)

// The panel keeps one size in every phase, so the lines around it stay put.
// Inside its border and padding it holds panelInner columns and nine lines:
// enough for a Send answer on a straight key that unlocks a character.
const (
	panelWidth  = 48
	panelHeight = 13
	panelInner  = panelWidth - 6
)

// unitCells is the number of terminal cells drawn per dit length.
const unitCells = 2

// bars draws a timeline as a timing diagram: a dit is a short bar, a dah a
// bar three times as long, and gaps are spaces in proportion. A timeline too
// long for the panel draws narrower.
func bars(spans []timing.Span, d timing.Durations) string {
	return strip([][]timing.Span{spans}, d.Dit, panelInner)[0]
}

// strip draws timelines one above another on a shared time scale, unitCells
// cells per dit, or narrower when the longest timeline would pass maxCells.
// Every row is padded to the same width, so centered rows stay aligned.
func strip(rows [][]timing.Span, dit time.Duration, maxCells int) []string {
	cell := dit / unitCells
	if longest := maxTotal(rows); longest > cell*time.Duration(maxCells) {
		cell = longest / time.Duration(maxCells)
	}
	out := make([]string, len(rows))
	width := 0
	for i, r := range rows {
		out[i] = draw(r, cell)
		width = max(width, utf8.RuneCountInString(out[i]))
	}
	for i := range out {
		out[i] += strings.Repeat(" ", width-utf8.RuneCountInString(out[i]))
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

// lamp draws the flash display, lit or dark.
func lamp(lit bool) string {
	block := strings.Repeat(strings.Repeat("█", 12)+"\n", 3)
	block = strings.TrimSuffix(block, "\n")
	if lit {
		return lipgloss.NewStyle().Foreground(colorLamp).Render(block)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("#30363D")).Render(block)
}
