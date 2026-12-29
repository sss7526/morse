package tui

import (
	"image/color"
	"math"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/stretchr/testify/assert"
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
		palette     palette
		dark        bool
		backgrounds []string
	}{
		// Black, GitHub, Ubuntu, Catppuccin Mocha, Dracula, Solarized Dark.
		"dark": {darkPalette, true, []string{"#000000", "#0D1117", "#300A24", "#1E1E2E", "#282A36", "#002B36"}},
		// White, Catppuccin Latte, Solarized Light, Gruvbox Light.
		"light": {lightPalette, false, []string{"#FFFFFF", "#EFF1F5", "#FDF6E3", "#FBF1C7"}},
	} {
		p := set.palette
		for _, background := range set.backgrounds {
			ground := lipgloss.Color(background)
			assert.Equal(t, set.dark, tea.BackgroundColorMsg{Color: ground}.IsDark(), background)
			for use, c := range map[string]color.Color{"accent": p.accent, "good": p.good, "bad": p.bad, "dim": p.dim} {
				assert.GreaterOrEqual(t, contrast(c, ground), least, "%s: %s on %s", name, use, background)
				assert.GreaterOrEqual(t, contrast(colorprofile.ANSI256.Convert(c), ground), least,
					"%s: %s on %s in 256 colors", name, use, background)
			}
		}
	}
}

func TestTheLampLooksTheSameOnEveryBackground(t *testing.T) {
	t.Cleanup(func() { usePalette(darkPalette) })
	usePalette(darkPalette)
	lit, unlit := lamp(true), lamp(false)

	usePalette(lightPalette)

	assert.Equal(t, lit, lamp(true))
	assert.Equal(t, unlit, lamp(false))
}
