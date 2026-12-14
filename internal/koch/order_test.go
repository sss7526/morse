package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/code"
)

func TestLCWOOrder(t *testing.T) {
	assert.Len(t, LCWO, 41)
	assert.Equal(t, "KM", LCWO[:2])

	seen := map[rune]bool{}
	for _, r := range LCWO {
		assert.False(t, seen[r], "%c appears twice", r)
		seen[r] = true
		_, ok := code.Character(r)
		assert.True(t, ok, "%c has no Morse code", r)
	}
}
