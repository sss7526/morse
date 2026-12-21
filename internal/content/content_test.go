package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUsable(t *testing.T) {
	notM := func(r rune) bool { return r != 'M' }
	assert.Equal(t, "KUR", Usable("KMUR", notM))
	assert.Empty(t, Usable("", notM))
	assert.Empty(t, Usable("MM", notM))
	assert.Equal(t, "KMUR", Usable("KMUR", func(rune) bool { return true }), "the base order stays")
}
