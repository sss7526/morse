//go:build !linux && !darwin && !windows

package output

import (
	"errors"
	"runtime"
)

// open reports that this platform has no audio backend.
func open(*guard, Options) (Stream, error) {
	return nil, errors.New("output: no audio backend for " + runtime.GOOS)
}
