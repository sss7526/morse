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
