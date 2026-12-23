//go:build linux || darwin

package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

func TestWithoutTabs(t *testing.T) {
	control, tty, err := pty.Open()
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	t.Cleanup(func() { _ = errors.Join(tty.Close(), control.Close()) })
	before, err := term.GetState(tty.Fd())
	require.NoError(t, err)
	require.NotEqualValues(t, unix.TAB3, before.Oflag&unix.TABDLY, "the terminal starts with tabs")

	failed := errors.New("the program failed")
	err = withoutTabs(tty, func() error {
		during, err := term.GetState(tty.Fd())
		require.NoError(t, err)
		assert.EqualValues(t, unix.TAB3, during.Oflag&unix.TABDLY)
		return failed
	})
	require.ErrorIs(t, err, failed)
	after, err := term.GetState(tty.Fd())
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestWithoutTabsOffATerminal(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "input"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = file.Close() })
	ran := false
	require.NoError(t, withoutTabs(file, func() error { ran = true; return nil }))
	assert.True(t, ran)
}
