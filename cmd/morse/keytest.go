package main

import (
	"io"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/tui"
)

// runKeytest runs the key event viewer. Tests replace it.
var runKeytest = func() error {
	return withoutTabs(os.Stdin, func() error {
		_, err := tea.NewProgram(tui.NewKeytest(time.Now)).Run()
		return err
	})
}

func keytest(stderr io.Writer) int {
	if err := runKeytest(); err != nil {
		return failure(stderr, "morse keytest", err, 1)
	}
	return 0
}
