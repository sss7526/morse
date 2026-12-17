package running

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestToward(t *testing.T) {
	assert.Equal(t, 120*time.Millisecond, Toward(100*time.Millisecond, 200*time.Millisecond, 0.2))
	assert.Equal(t, 80*time.Millisecond, Toward(100*time.Millisecond, 0, 0.2))
	assert.Equal(t, 100*time.Millisecond, Toward(100*time.Millisecond, 200*time.Millisecond, 0), "a weight of 0 keeps the value")
	assert.Equal(t, 200*time.Millisecond, Toward(100*time.Millisecond, 200*time.Millisecond, 1), "a weight of 1 takes the sample")

	assert.InDelta(t, 1.25, Toward(1.0, 2.0, 0.25), 1e-12)
	assert.InDelta(t, -0.5, Toward(0.0, -2.0, 0.25), 1e-12)
}

func TestCount(t *testing.T) {
	assert.Zero(t, Count(nil))
	assert.Zero(t, Count([]bool{false, false}))
	assert.Equal(t, 2, Count([]bool{true, false, true}))
}

func TestAppend(t *testing.T) {
	var w []int
	w = Append(w, 1, 3)
	assert.Equal(t, []int{1}, w, "a nil window takes its first value")
	w = Append(w, 2, 3)
	w = Append(w, 3, 3)
	assert.Equal(t, []int{1, 2, 3}, w, "a window fills to n")
	w = Append(w, 4, 3)
	assert.Equal(t, []int{2, 3, 4}, w, "past n the oldest value goes")
	for v := 5; v < 100; v++ {
		w = Append(w, v, 3)
	}
	assert.Equal(t, []int{97, 98, 99}, w)
	assert.LessOrEqual(t, cap(w), 8, "the window's array stays near its length")
}
