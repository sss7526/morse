//go:build !linux && !darwin && !windows

package output

import (
	"errors"
	"runtime"
)

// Open reports that this platform has no audio backend.
func Open(Render, Options) (Stream, error) {
	return nil, errors.New("output: no audio backend for " + runtime.GOOS)
}
