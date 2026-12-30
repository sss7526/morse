//go:build linux || darwin

package main

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

	const during, last = "the program's line", "|"
	// written returns what the terminal received up to last.
	written := func() string {
		t.Helper()
		_, err := tty.WriteString(last)
		require.NoError(t, err)
		text, err := bufio.NewReader(control).ReadString(last[0])
		require.NoError(t, err)
		return strings.TrimSuffix(text, last)
	}

	failed := errors.New("the program failed")
	err = withRawInput(tty, tty, func() error {
		_, err := tty.WriteString(during)
		require.NoError(t, err)
		raw, err := term.GetState(tty.Fd())
		require.NoError(t, err)
		assert.Zero(t, raw.Lflag&(unix.ICANON|unix.ECHO))
		return failed
	})
	require.ErrorIs(t, err, failed)
	restored()
	assert.Equal(t, askReleases+during+endReleases, written(), "the request, once, and its end")

	assert.Panics(t, func() { _ = withRawInput(tty, tty, func() error { panic("crash") }) })
	restored()
	assert.Equal(t, askReleases+endReleases, written())
}

func TestARedirectedOutputGetsNoRequest(t *testing.T) {
	control, tty, err := pty.Open()
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	t.Cleanup(func() { _ = errors.Join(tty.Close(), control.Close()) })
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = out.Close() })

	ran := false
	require.NoError(t, withRawInput(tty, out, func() error { ran = true; return nil }))
	assert.True(t, ran)
	info, err := out.Stat()
	require.NoError(t, err)
	assert.Zero(t, info.Size())
}
