package main

import (
	"os"

	"github.com/charmbracelet/x/term"
)

// withRawInput runs f while tty hands over each key as the learner presses it,
// without printing it, then restores tty's settings. Bubble Tea sets this up
// only along with its renderer, which the screen reader mode leaves out. When
// tty is no terminal, withRawInput only runs f.
func withRawInput(tty *os.File, f func() error) error {
	saved, err := term.MakeRaw(tty.Fd())
	if err != nil {
		return f()
	}
	defer func() { _ = term.Restore(tty.Fd(), saved) }()
	return f()
}
