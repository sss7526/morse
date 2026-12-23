package output

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

// clockedGuard returns a guard around render that reads its time from the
// returned clock.
func clockedGuard(render Render) (*guard, *time.Time) {
	now := testutil.T0
	g := newGuard(render)
	g.now = func() time.Time { return now }
	g.last = now
	return g, &now
}

func TestGuardPassesRenderThrough(t *testing.T) {
	g := newGuard(func(out []float32) {
		for i := range out {
			out[i] = 0.5
		}
	})
	out := make([]float32, 4)

	g.fill(out)

	assert.Equal(t, []float32{0.5, 0.5, 0.5, 0.5}, out)
	assert.NoError(t, g.failed())
}

func TestGuardTurnsAPanicIntoSilenceAndAnError(t *testing.T) {
	calls := 0
	g, now := clockedGuard(func(out []float32) {
		calls++
		out[0] = 0.5
		panic("index out of range")
	})
	out := []float32{1, 1, 1}

	require.NotPanics(t, func() { g.fill(out) })
	assert.Equal(t, []float32{0, 0, 0}, out, "the block that panicked plays as silence")
	require.EqualError(t, g.failed(), "output: render: index out of range")

	out = []float32{1, 1, 1}
	g.fill(out)
	assert.Equal(t, []float32{0, 0, 0}, out)
	assert.Equal(t, 1, calls, "render runs no more after a panic")

	*now = now.Add(time.Minute)
	require.EqualError(t, g.failed(), "output: render: index out of range", "the panic outranks the stall it causes")
}

func TestGuardReportsAStreamThatStopsTakingSamples(t *testing.T) {
	g, now := clockedGuard(func([]float32) {})

	*now = now.Add(stallLimit)
	require.NoError(t, g.failed(), "a stream may go stallLimit between blocks")

	*now = now.Add(time.Millisecond)
	require.ErrorIs(t, g.failed(), errStalled)
	require.EqualError(t, g.failed(), "output: no samples taken for 3s")

	g.fill(make([]float32, 4))
	assert.NoError(t, g.failed(), "a block taken clears the stall")
}

func panicInRender([]float32) { panic("index out of range") }

func TestGuardKeepsTheStackOfAPanic(t *testing.T) {
	g := newGuard(panicInRender)
	g.fill(make([]float32, 1))

	p, ok := errors.AsType[*renderPanic](g.failed())

	require.True(t, ok)
	assert.Contains(t, p.Stack(), "panicInRender")
}
