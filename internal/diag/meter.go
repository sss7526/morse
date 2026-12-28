package diag

import (
	"sync/atomic"
	"time"
)

// Meter times the calls an audio output makes to its render function. It runs
// on the audio goroutine and never waits.
type Meter struct {
	render func(out []float32)
	now    func() time.Time
	// last is when the latest call began, which only Render reads.
	last time.Time
	// fresh says that the next call begins a new stream.
	fresh atomic.Bool

	calls      atomic.Int64
	maxSamples atomic.Int64
	maxWait    atomic.Int64
}

// NewMeter returns a meter around render that takes its times from now.
func NewMeter(render func(out []float32), now func() time.Time) *Meter {
	return &Meter{render: render, now: now}
}

// Render fills out through the render function the meter wraps.
func (m *Meter) Render(out []float32) {
	at := m.now()
	if m.fresh.Swap(false) {
		m.last = time.Time{}
	}
	if !m.last.IsZero() {
		raise(&m.maxWait, int64(at.Sub(m.last)))
	}
	m.last = at
	m.calls.Add(1)
	raise(&m.maxSamples, int64(len(out)))
	m.render(out)
}

// Restart leaves the time up to the next call out of the waits, for an output
// that a new stream takes over.
func (m *Meter) Restart() { m.fresh.Store(true) }

// Take returns how many calls came since the last Take, the most samples one
// asked for, and the longest time from one call to the next.
func (m *Meter) Take() (calls, maxSamples int, maxWait time.Duration) {
	return int(m.calls.Swap(0)), int(m.maxSamples.Swap(0)), time.Duration(m.maxWait.Swap(0))
}

// raise sets v to x when x is higher.
func raise(v *atomic.Int64, x int64) {
	for {
		old := v.Load()
		if x <= old || v.CompareAndSwap(old, x) {
			return
		}
	}
}
