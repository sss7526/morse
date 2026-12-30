package tui

import (
	"image/color"
	"math"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/store"
)

// contrast returns the contrast ratio of a and b as WCAG 2 defines it.
func contrast(a, b color.Color) float64 {
	luminance := func(c color.Color) float64 {
		linear := func(v uint32) float64 {
			x := float64(v) / 0xffff
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		r, g, b, _ := c.RGBA()
		return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
	}
	x, y := luminance(a), luminance(b)
	return (max(x, y) + 0.05) / (min(x, y) + 0.05)
}

func TestTheColorsReadOnCommonBackgrounds(t *testing.T) {
	assert.InDelta(t, 21, contrast(color.Black, color.White), 1e-9)

	const least = 4.5 // WCAG 2.2, 1.4.3
	for name, set := range map[string]struct {
		dark        bool
		backgrounds []string
	}{
		// Black, GitHub, Ubuntu, Catppuccin Mocha, Dracula, Solarized Dark.
		"dark": {true, []string{"#000000", "#0D1117", "#300A24", "#1E1E2E", "#282A36", "#002B36"}},
		// White, Catppuccin Latte, Solarized Light, Gruvbox Light.
		"light": {false, []string{"#FFFFFF", "#EFF1F5", "#FDF6E3", "#FBF1C7"}},
	} {
		for _, background := range set.backgrounds {
			ground := lipgloss.Color(background)
			assert.Equal(t, set.dark, tea.BackgroundColorMsg{Color: ground}.IsDark(), background)
			for mode, colors := range palettes {
				if mode == store.TerminalColors {
					continue
				}
				p := colors.light
				if set.dark {
					p = colors.dark
				}
				for use, c := range map[string]color.Color{"accent": p.accent, "good": p.good, "bad": p.bad, "dim": p.dim} {
					assert.GreaterOrEqual(t, contrast(c, ground), least, "%s %s: %s on %s", mode, name, use, background)
					assert.GreaterOrEqual(t, contrast(colorprofile.ANSI256.Convert(c), ground), least,
						"%s %s: %s on %s in 256 colors", mode, name, use, background)
				}
			}
		}
	}
}

func TestEveryColorModeHasItsPalettes(t *testing.T) {
	assert.Len(t, palettes, len(store.ColorModes))
	for _, mode := range store.ColorModes {
		for name, p := range map[string]palette{"dark": palettes[mode].dark, "light": palettes[mode].light} {
			distinct := map[color.Color]bool{}
			for _, c := range []color.Color{p.accent, p.good, p.bad} {
				require.NotNil(t, c, "%s %s", mode, name)
				distinct[colorprofile.ANSI.Convert(c)] = true
			}
			assert.Len(t, distinct, 3, "%s %s: right, wrong and headings differ in 16 colors", mode, name)
			assert.NotNil(t, p.dim, "%s %s", mode, name)
		}
	}
}

func TestChoosePaletteFollowsTheBackground(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	for mode, colors := range palettes {
		choosePalette(mode, true)
		assert.Equal(t, colors.dark.good, goodStyle.GetForeground(), mode)
		choosePalette(mode, false)
		assert.Equal(t, colors.light.good, goodStyle.GetForeground(), mode)
	}
}

func TestEachStyleTakesItsColorFromThePalette(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	for name, p := range map[string]palette{"dark": darkPalette, "light": lightPalette} {
		usePalette(p)
		for use, got := range map[string]struct{ want, color color.Color }{
			"title":                {p.accent, titleStyle.GetForeground()},
			"dim":                  {p.dim, dimStyle.GetForeground()},
			"good":                 {p.good, goodStyle.GetForeground()},
			"bad":                  {p.bad, badStyle.GetForeground()},
			"wrong":                {p.bad, wrongStyle.GetForeground()},
			"panel border":         {p.dim, panelStyle.GetBorderTopForeground()},
			"field cursor":         {p.accent, fieldStyle.Cursor.Color},
			"field prompt":         {p.dim, fieldStyle.Focused.Prompt.GetForeground()},
			"blurred field prompt": {p.dim, fieldStyle.Blurred.Prompt.GetForeground()},
			"blurred field":        {p.dim, fieldStyle.Blurred.Text.GetForeground()},
			"area cursor":          {p.accent, areaStyle.Cursor.Color},
			"area prompt":          {p.dim, areaStyle.Focused.Prompt.GetForeground()},
			"area number":          {p.dim, areaStyle.Focused.LineNumber.GetForeground()},
			"area cursor number":   {p.accent, areaStyle.Focused.CursorLineNumber.GetForeground()},
			"blurred area":         {p.dim, areaStyle.Blurred.Text.GetForeground()},
			"blurred area line":    {p.dim, areaStyle.Blurred.CursorLine.GetForeground()},
			"blurred area number":  {p.dim, areaStyle.Blurred.LineNumber.GetForeground()},
			"blurred area cursor":  {p.dim, areaStyle.Blurred.CursorLineNumber.GetForeground()},
			"blurred area prompt":  {p.dim, areaStyle.Blurred.Prompt.GetForeground()},
		} {
			assert.Equal(t, got.want, got.color, "%s: %s", name, use)
		}
	}
}

func TestTheLampLooksTheSameOnEveryBackground(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	usePalette(darkPalette)
	lit, unlit := fullPanel.lamp(true), fullPanel.lamp(false)

	usePalette(lightPalette)

	assert.Equal(t, lit, fullPanel.lamp(true))
	assert.Equal(t, unlit, fullPanel.lamp(false))
}
