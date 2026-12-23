//go:build !linux && !darwin

package main

import "os"

// withoutTabs runs f. Bubble Tea reads no tab setting on Windows.
func withoutTabs(_ *os.File, f func() error) error { return f() }
