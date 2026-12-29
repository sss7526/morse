package tui

import (
	"image/color"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

// darkPalette and lightPalette reach the 4.5:1 contrast WCAG 2 asks for on the
// common backgrounds of each kind.
var (
	darkPalette = palette{
		accent: lipgloss.Color("#A78BFA"),
		good:   lipgloss.Color("#3FB950"),
		bad:    lipgloss.Color("#FF7B72"),
		dim:    lipgloss.Color("#9198A1"),
	}
	lightPalette = palette{
		accent: lipgloss.Color("#6639BA"),
		good:   lipgloss.Color("#116329"),
		bad:    lipgloss.Color("#A40E26"),
		dim:    lipgloss.Color("#59636E"),
	}
)

// The lamp's colors, the same on every terminal: lit, the shade of the dark
// lamp, and the ground under both.
var (
	colorLamp  = lipgloss.Color("#FFEBC2")
	colorShade = lipgloss.Color("#6E7681")
	colorUnlit = lipgloss.Color("#21262D")
)

// usePalette sets the styles that hold a color of the palette.
var (
	titleStyle lipgloss.Style
	dimStyle   lipgloss.Style
	goodStyle  lipgloss.Style
	badStyle   lipgloss.Style
	// wrongStyle marks a mismatch by its underline too, which stays under
	// NO_COLOR and for a learner who cannot tell red from green.
	wrongStyle lipgloss.Style
	panelStyle lipgloss.Style
	// fieldStyle and areaStyle draw the callsign editor's fields.
	fieldStyle textinput.Styles
	areaStyle  textarea.Styles
)

var (
	// tabStyle marks the page shown by its underline too, under NO_COLOR.
	tabStyle     = lipgloss.NewStyle().Bold(true).Underline(true)
	keyStyle     = lipgloss.NewStyle().Bold(true)
	cellStyle    = lipgloss.NewStyle().Padding(0, 1)
	litCellStyle = lipgloss.NewStyle().Padding(0, 1).Reverse(true).Bold(true)
)

// palette holds the colors of text on one kind of background.
type palette struct {
	accent, good, bad, dim color.Color
}

func init() { usePalette(darkPalette) }

// followBackground picks the palette for the background the terminal
// reports.
func followBackground(msg tea.BackgroundColorMsg) {
	if msg.IsDark() {
		usePalette(darkPalette)
	} else {
		usePalette(lightPalette)
	}
}

// usePalette draws every screen in the colors of p from the next view on.
func usePalette(p palette) {
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(p.accent)
	dimStyle = lipgloss.NewStyle().Foreground(p.dim)
	goodStyle = lipgloss.NewStyle().Bold(true).Foreground(p.good)
	badStyle = lipgloss.NewStyle().Bold(true).Foreground(p.bad)
	wrongStyle = badStyle.Underline(true)
	panelStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.dim).
		Width(panelWidth).
		Height(panelHeight).
		Align(lipgloss.Center, lipgloss.Center).
		Padding(1, 2)

	plain := lipgloss.NewStyle()
	fieldStyle = textinput.Styles{
		Focused: textinput.StyleState{Text: plain, Prompt: dimStyle},
		Blurred: textinput.StyleState{Text: dimStyle, Prompt: dimStyle},
		Cursor:  textinput.CursorStyle{Color: p.accent, Shape: tea.CursorBlock, Blink: true},
	}
	selected := plain.Reverse(true)
	areaStyle = textarea.Styles{
		Focused: textarea.StyleState{
			LineNumber: dimStyle, CursorLineNumber: titleStyle, Prompt: dimStyle, Selection: selected,
		},
		Blurred: textarea.StyleState{
			Text: dimStyle, CursorLine: dimStyle, LineNumber: dimStyle, CursorLineNumber: dimStyle, Prompt: dimStyle,
			Selection: selected,
		},
		Cursor: textarea.CursorStyle{Color: p.accent, Shape: tea.CursorBlock, Blink: true},
	}
}

// statusBlock draws text at the size kept for it.
func statusBlock(text string) string {
	return lipgloss.NewStyle().Width(statusWidth).Height(statusLines).Render(text)
}
