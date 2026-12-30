package tui

import (
	"image/color"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/store"
)

// The panel keeps one size in every phase, so the lines around it stay put.
// Inside its border and padding it holds panelInner columns and nine lines:
// enough for a Send answer on a straight key that unlocks a character.
const (
	panelWidth  = 48
	panelHeight = 13
	panelInner  = panelWidth - 6
)

// panelSize sizes what the panel holds: the columns of its text, and the lamp in
// cells.
//
// WCAG lets a light flash at any rate while it covers under 2.8% of the screen
// (25% of 341 by 256 of 1024 by 768 pixels). That is 53 cells of the smallest
// window with the full layout, and 13 of the smallest with the compact one.
type panelSize struct{ inner, lampWidth, lampHeight int }

var (
	fullPanel    = panelSize{inner: panelInner, lampWidth: 12, lampHeight: 3}
	compactPanel = panelSize{inner: minWidth, lampWidth: 6, lampHeight: 2}
)

// statusWidth and statusLines size the text under a list of settings or
// resets. The width holds the widest row, question and key help, and the
// lines a wrapped notice, so the centered screen stays in place as the text
// changes.
const (
	statusWidth = 72
	statusLines = 2
)

// darkPalette and lightPalette are the standard colors. Like every palette but
// the terminal's, they reach the 4.5:1 contrast WCAG 2 asks for on the common
// backgrounds of each kind.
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

// terminalPalette takes its colors from the terminal's theme. Hints keep the
// text color, since bright black nearly vanishes on some themes.
var terminalPalette = palette{accent: lipgloss.Magenta, good: lipgloss.Green, bad: lipgloss.Red, dim: lipgloss.NoColor{}}

// palettes holds the palettes of each color mode. The red-green and
// blue-yellow modes take every color but dim from the 256-color set, so true
// color and 256 colors show the same.
var palettes = map[store.Colors]struct{ dark, light palette }{
	store.StandardColors: {darkPalette, lightPalette},
	store.RedGreenColors: {
		dark: palette{
			accent: lipgloss.Color("#FFFFAF"),
			good:   lipgloss.Color("#5FAFFF"),
			bad:    lipgloss.Color("#FF5F00"),
			dim:    darkPalette.dim,
		},
		light: palette{
			accent: lipgloss.Color("#5F005F"),
			good:   lipgloss.Color("#005FD7"),
			bad:    lipgloss.Color("#875F00"),
			dim:    lightPalette.dim,
		},
	},
	store.BlueYellowColors: {
		dark: palette{
			accent: lipgloss.Color("#FFFF5F"),
			good:   lipgloss.Color("#00D7FF"),
			bad:    lipgloss.Color("#FF5F87"),
			dim:    darkPalette.dim,
		},
		light: palette{
			accent: lipgloss.Color("#8700AF"),
			good:   lipgloss.Color("#005F5F"),
			bad:    lipgloss.Color("#D70000"),
			dim:    lightPalette.dim,
		},
	},
	store.TerminalColors: {terminalPalette, terminalPalette},
}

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

// choosePalette draws every screen in mode's colors for a dark or a light
// background.
func choosePalette(mode store.Colors, dark bool) {
	if dark {
		usePalette(palettes[mode].dark)
	} else {
		usePalette(palettes[mode].light)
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

// statusBlock draws text at the size kept for it, and cuts what does not fit.
func statusBlock(text string) string {
	return lipgloss.NewStyle().Width(statusWidth).Height(statusLines).Render(clip(text, statusWidth, statusLines))
}
