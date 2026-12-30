//go:build !windows

package main

import (
	"os"

	"github.com/charmbracelet/x/term"
)

// readEscapes reports whether out is a terminal, which reads escape sequences as
// it is. restore does nothing.
func readEscapes(out *os.File) (restore func(), ok bool) {
	return func() {}, term.IsTerminal(out.Fd())
}
