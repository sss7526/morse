package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// readEscapes has the console at out read escape sequences, which it may
// otherwise print, and returns what undoes that. ok is false for a file that is
// no console and a console that cannot.
func readEscapes(out *os.File) (restore func(), ok bool) {
	console := windows.Handle(out.Fd())
	var mode uint32
	if windows.GetConsoleMode(console, &mode) != nil ||
		windows.SetConsoleMode(console, mode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING) != nil {
		return nil, false
	}
	return func() { _ = windows.SetConsoleMode(console, mode) }, true
}
