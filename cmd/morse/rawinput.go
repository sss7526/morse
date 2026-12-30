package main

import (
	"os"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// The request for key releases, which the terminal answers on its input with
// what it reports, and its end. A terminal that has none ignores both.
var (
	askReleases = ansi.PushKittyKeyboard(ansi.KittyDisambiguateEscapeCodes|ansi.KittyReportEventTypes) + ansi.RequestKittyKeyboard
	endReleases = ansi.PopKittyKeyboard(1)
)

// withRawInput runs f while the terminal at in hands over each key as the
// learner presses it, without printing it, and each release where it can. Then
// it restores the terminal at in and out. Bubble Tea sets this up only along with
// its renderer, which the screen reader mode leaves out. When in is no terminal,
// withRawInput only runs f.
func withRawInput(in, out *os.File, f func() error) error {
	saved, err := term.MakeRaw(in.Fd())
	if err != nil {
		return f()
	}
	defer func() { _ = term.Restore(in.Fd(), saved) }()
	restore, ok := readEscapes(out)
	if !ok {
		return f()
	}
	defer restore()
	_, _ = out.WriteString(askReleases)
	defer func() { _, _ = out.WriteString(endReleases) }()
	return f()
}
