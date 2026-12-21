// Package timingtest holds test helpers for code that uses timing.
package timingtest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/timing"
)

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
