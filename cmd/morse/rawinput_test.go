//go:build linux || darwin

package main

import (
	"errors"
	"testing"

	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestWithRawInput(t *testing.T) {
	control, tty, err := pty.Open()
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	t.Cleanup(func() { _ = errors.Join(tty.Close(), control.Close()) })
	before, err := term.GetState(tty.Fd())
	require.NoError(t, err)
	restored := func() {
		t.Helper()
		after, err := term.GetState(tty.Fd())
		require.NoError(t, err)
		assert.Equal(t, before, after)
	}

	failed := errors.New("the program failed")
	err = withRawInput(tty, func() error {
		during, err := term.GetState(tty.Fd())
		require.NoError(t, err)
		assert.Zero(t, during.Lflag&(unix.ICANON|unix.ECHO))
		return failed
	})
	require.ErrorIs(t, err, failed)
	restored()

	assert.Panics(t, func() { _ = withRawInput(tty, func() error { panic("crash") }) })
	restored()
}
