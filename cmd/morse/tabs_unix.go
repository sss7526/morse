//go:build linux || darwin

package main

import (
	"os"

	"github.com/charmbracelet/x/term"
	"golang.org/x/sys/unix"
)

// withoutTabs runs f while tty's settings say that it expands tabs, then
// restores them. Bubble Tea moves the cursor with tab characters unless the
// settings say so. iTerm2 keeps a tab in the cells it crossed, and shows a
// question mark beside text drawn over part of one. When tty is no terminal,
// withoutTabs only runs f.
func withoutTabs(tty *os.File, f func() error) error {
	saved, err := term.GetState(tty.Fd())
	if err != nil {
		return f()
	}
	expanding := *saved
	expanding.Oflag = expanding.Oflag&^unix.TABDLY | unix.TAB3
	if term.SetState(tty.Fd(), &expanding) == nil {
		defer func() { _ = term.Restore(tty.Fd(), saved) }()
	}
	return f()
}
