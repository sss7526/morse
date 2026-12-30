package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// The full layout needs a window of fullWidth by fullHeight. A smaller one gets
// the compact layout, down to minWidth by minHeight: the full layout's window
// with the text at twice the size.
const (
	fullWidth  = 80
	fullHeight = 24
	minWidth   = 40
	minHeight  = 12
)

// helpLines is the height the compact lists and drills keep for the key help, so
// what is above it stays in place as the help changes.
const helpLines = 2

// compact reports whether the window is too small for the full layout. Until
// the terminal reports its size, the window counts as large enough.
func (c *Config) compact() bool { return c.smaller(fullWidth, fullHeight) }

// tooSmall reports whether the window is too small for any layout.
func (c *Config) tooSmall() bool { return c.smaller(minWidth, minHeight) }

func (c *Config) smaller(width, height int) bool {
	return c.width > 0 && c.height > 0 && (c.width < width || c.height < height)
}

// columns is the width the lines of a screen may take.
func (c *Config) columns() int {
	if c.compact() {
		return min(c.width, fullWidth)
	}
	return fullWidth
}

// sizeNotice says that what needs a window of width by height, and names the
// size of this one.
func (c *Config) sizeNotice(what string, width, height int) string {
	return fmt.Sprintf("%s a window of %d by %d. This one is %d by %d.", what, width, height, c.width, c.height)
}

// flow joins entries with sep, and starts a new line where the next entry would
// pass width.
func flow(entries []string, sep string, width int) string {
	var b strings.Builder
	at := 0
	for i, entry := range entries {
		w := lipgloss.Width(entry)
		switch {
		case i == 0:
		case at+lipgloss.Width(sep)+w > width:
			b.WriteByte('\n')
			at = 0
		default:
			b.WriteString(sep)
			at += lipgloss.Width(sep)
		}
		b.WriteString(entry)
		at += w
	}
	return b.String()
}

// compactList draws a list in the compact layout: as many of rows as fit around
// the selected one, between title and the text under them. The cursor goes on the
// selected row.
func (c *Config) compactList(title string, rows []string, selected int, status, help string) (string, *tea.Cursor) {
	width := c.columns()
	help = lipgloss.NewStyle().Height(helpLines).Render(help)
	left := c.height - lipgloss.Height(title) - lipgloss.Height(help)
	under := lipgloss.NewStyle().Width(width).Height(statusLines).Render(clip(status, width, left-1))
	height := min(len(rows), max(1, left-lipgloss.Height(under)))
	top := clamp(selected-height/2, 0, len(rows)-height)
	return lipgloss.JoinVertical(lipgloss.Left, title, window(rows, width, height, top), under, help),
		cursorAt(lipgloss.Height(title) + selected - top)
}

// cursorAt returns a steady cursor on the mark that starts line y.
func cursorAt(y int) *tea.Cursor {
	c := tea.NewCursor(0, y)
	c.Blink = false
	return c
}

// window draws height of rows from top on, or from the nearest row that fills
// it. A row wider than width ends in a mark for the rest.
func window(rows []string, width, height, top int) string {
	cut := make([]string, len(rows))
	for i, r := range rows {
		cut[i] = ansi.Truncate(r, width, "…")
	}
	v := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	v.SetContentLines(cut)
	v.SetYOffset(top)
	return v.View()
}

// clip wraps text to width, and ends it in a mark for the rest where it takes
// more than height lines.
func clip(text string, width, height int) string {
	lines := strings.Split(lipgloss.Wrap(text, width, ""), "\n")
	if height < 1 || len(lines) <= height {
		return strings.Join(lines, "\n")
	}
	last := strings.TrimRight(ansi.Truncate(lines[height-1], width-1, ""), " ")
	return strings.Join(append(lines[:height-1], last+"…"), "\n")
}
