package tui

import (
	"strings"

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
const (
	panelWidth  = 44
	panelHeight = 11
)

// unitCells is the number of terminal cells drawn per dit length.
const unitCells = 2

// bars draws a timeline as a timing diagram: a dit is a short bar, a dah a
// bar three times as long, and gaps are spaces in proportion.
func bars(spans []timing.Span, d timing.Durations) string {
	var b strings.Builder
	for _, s := range spans {
		units := int((s.Duration + d.Dit/2) / d.Dit)
		cells := strings.Repeat(" ", units*unitCells)
		if s.Down {
			cells = strings.Repeat("▄", units*unitCells)
		}
		b.WriteString(cells)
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
