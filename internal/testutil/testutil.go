// Package testutil holds test setup that several packages' tests share.
// Only tests import it. It imports koch and timing, and through them code
// and running, so a test inside one of those four packages cannot import it;
// a package_test file can.
package testutil

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/timing"
)

// T0 is the fixed time tests start their clocks at.
var T0 = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

// Rand returns a source that repeats its sequence for a seed and stream. A
// test that records counts drawn from the sequence keeps its seed and
// stream, or the counts change.
func Rand(seed, stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, stream)) // #nosec G404 -- tests need a repeatable sequence.
}

// Fill sets p's window to n right answers.
func Fill(p *koch.Progress, n int) {
	p.Recent = slices.Repeat([]bool{true}, n)
}

// Swap sets *v to value for the rest of the test.
func Swap[T any](t *testing.T, v *T, value T) {
	t.Helper()
	previous := *v
	t.Cleanup(func() { *v = previous })
	*v = value
}

// Durations returns the lengths for s, failing t when s is invalid.
func Durations(t *testing.T, s timing.Speed) timing.Durations {
	t.Helper()
	d, err := s.Durations()
	require.NoError(t, err)
	return d
}

// Timeline encodes text and lays it out at s, failing t on an error.
func Timeline(t *testing.T, text string, s timing.Speed) []timing.Span {
	t.Helper()
	spans, err := timing.TextTimeline(text, s)
	require.NoError(t, err)
	return spans
}
