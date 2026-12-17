package main

import (
	"fmt"
	"io"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/tui"
)

// runKeytest runs the key event viewer. Tests replace it.
var runKeytest = func() error {
	_, err := tea.NewProgram(tui.NewKeytest(time.Now)).Run()
	return err
}

func keytest(stderr io.Writer) int {
	if err := runKeytest(); err != nil {
		_, _ = fmt.Fprintln(stderr, "morse keytest:", err)
		return 1
	}
	return 0
}
