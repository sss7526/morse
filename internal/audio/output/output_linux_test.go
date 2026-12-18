package output

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPulseStreamReportsARenderPanic(t *testing.T) {
	panicked := errors.New("output: render: boom")
	p := &pulseStream{guard: &guard{err: panicked}}

	require.ErrorIs(t, p.Err(), panicked)
	_, err := p.Latency()
	assert.ErrorIs(t, err, panicked)
}
