package running

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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
