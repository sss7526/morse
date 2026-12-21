//go:build linux || darwin || windows

package output

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestQueued(t *testing.T) {
	assert.Equal(t, time.Second, queued(4*48000, 48000))
	assert.Equal(t, 10*time.Millisecond, queued(4*480, 48000))
	assert.Equal(t, 20*time.Microsecond, queued(4, 50000), "one sample")
	assert.Zero(t, queued(0, 48000))
}

func TestBytesFor(t *testing.T) {
	assert.Equal(t, 4*48000, bytesFor(time.Second, 48000))
	assert.Equal(t, 4*480, bytesFor(10*time.Millisecond, 48000))
	assert.Equal(t, 4, bytesFor(30*time.Microsecond, 50000), "whole samples only")
	assert.Zero(t, bytesFor(0, 48000))
	assert.Equal(t, 10*time.Millisecond, queued(int64(bytesFor(10*time.Millisecond, 48000)), 48000))
}
