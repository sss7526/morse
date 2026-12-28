package diag

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestMeter(t *testing.T) {
	c := newClock()
	m := NewMeter(func(out []float32) { out[0] = 0.5 }, c.Now)
	out := make([]float32, 256)

	m.Render(out)
	c.pass(5 * ms)
	m.Render(out)
	c.pass(40 * ms)
	m.Render(make([]float32, 480))
	calls, samples, wait := m.Take()

	assert.InDelta(t, 0.5, out[0], 0)
	assert.Equal(t, 3, calls)
	assert.Equal(t, 480, samples)
	assert.Equal(t, 40*ms, wait)

	c.pass(6 * ms)
	m.Render(out)
	calls, samples, wait = m.Take()
	assert.Equal(t, 1, calls)
	assert.Equal(t, 256, samples)
	assert.Equal(t, 6*ms, wait, "the wait runs from the call before the last Take")

	calls, samples, wait = m.Take()
	assert.Zero(t, calls)
	assert.Zero(t, samples)
	assert.Equal(t, time.Duration(0), wait)
}

func TestMeterLeavesOutTheTimeBetweenStreams(t *testing.T) {
	c := newClock()
	m := NewMeter(func([]float32) {}, c.Now)
	out := make([]float32, 256)
	m.Render(out)
	c.pass(5 * ms)
	m.Render(out)

	m.Restart()
	c.pass(time.Minute)
	m.Render(out)
	c.pass(7 * ms)
	m.Render(out)

	calls, _, wait := m.Take()
	assert.Equal(t, 4, calls)
	assert.Equal(t, 7*ms, wait)
}
