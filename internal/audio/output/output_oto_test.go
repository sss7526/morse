//go:build darwin || windows

package output

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOtoStreamReportsARenderPanic(t *testing.T) {
	panicked := errors.New("output: render: boom")
	o := &otoStream{guard: &guard{err: panicked}}

	require.ErrorIs(t, o.Err(), panicked)
	_, err := o.Latency()
	assert.ErrorIs(t, err, panicked)
}
