package tui

import (
	"charm.land/lipgloss/v2"
)

var (
	colorAccent = lipgloss.Color("#7D56F4")
	colorGood   = lipgloss.Color("#3FB950")
	colorBad    = lipgloss.Color("#F85149")
	colorLamp   = lipgloss.Color("#FFEBC2")
	colorUnlit  = lipgloss.Color("#21262D")
	colorDim    = lipgloss.Color("#6E7681")

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccent)
	dimStyle   = lipgloss.NewStyle().Foreground(colorDim)
	goodStyle  = lipgloss.NewStyle().Bold(true).Foreground(colorGood)
	badStyle   = lipgloss.NewStyle().Bold(true).Foreground(colorBad)
	// wrongStyle marks a mismatch by its underline too, which stays under
	// NO_COLOR and for a learner who cannot tell red from green.
	wrongStyle = badStyle.Underline(true)
	// tabStyle marks the page shown by its underline too, under NO_COLOR.
	tabStyle   = lipgloss.NewStyle().Bold(true).Underline(true)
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

// statusWidth and statusLines size the text under a list of settings or
// resets. The width holds the widest row, question and key help, and the
// lines a wrapped notice, so the centered screen stays in place as the text
// changes.
const (
	statusWidth = 72
	statusLines = 2
)

// statusBlock draws text at the size kept for it.
func statusBlock(text string) string {
	return lipgloss.NewStyle().Width(statusWidth).Height(statusLines).Render(text)
}
