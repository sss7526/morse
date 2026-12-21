package enum

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var colors = []color{"red", "green", "blue"}

type color string

func TestParse(t *testing.T) {
	for _, c := range colors {
		got, err := Parse("color", string(c), colors)
		require.NoError(t, err)
		assert.Equal(t, c, got)
	}

	for n, want := range map[int]string{
		1: `unknown color "pink", want red`,
		2: `unknown color "pink", want red or green`,
		3: `unknown color "pink", want red, green or blue`,
	} {
		_, err := Parse("color", "pink", colors[:n])
		assert.EqualError(t, err, want, "a list of %d", n)
	}
}

func TestSeries(t *testing.T) {
	assert.Empty(t, Series([]color{}, "and"))
	assert.Equal(t, "red", Series(colors[:1], "and"))
	assert.Equal(t, "red and green", Series(colors[:2], "and"))
	assert.Equal(t, "red, green or blue", Series(colors, "or"))
}

func TestStrings(t *testing.T) {
	assert.Equal(t, []string{"red", "green", "blue"}, Strings(colors))
	assert.Empty(t, Strings([]color(nil)))
}
