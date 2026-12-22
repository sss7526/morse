package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestDateOfIsTheLocalDay(t *testing.T) {
	late := time.Date(2026, 12, 14, 23, 30, 0, 0, time.UTC)

	assert.Equal(t, time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), dateOf(late, time.UTC))
	assert.Equal(t, time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), dateOf(late, berlin(t)), "00:30 there")
}

func TestMonday(t *testing.T) {
	want := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	for d := range 7 {
		assert.Equal(t, want, monday(want.AddDate(0, 0, d)), "%d days after it", d)
	}
	assert.Equal(t, want.AddDate(0, 0, -7), monday(want.AddDate(0, 0, -1)))
}

func TestMedian(t *testing.T) {
	assert.Zero(t, median(nil))
	durations := []time.Duration{9, 1, 4}
	assert.Equal(t, time.Duration(4), median(durations))
	assert.Equal(t, []time.Duration{9, 1, 4}, durations, "the argument keeps its order")
	assert.Equal(t, time.Duration(3), median([]time.Duration{90, 2, 4, 1}))
}
