package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestProsignsFollowLCWO(t *testing.T) {
	var labels []string
	for _, r := range Prosigns {
		labels = append(labels, code.Label(string(r)))
	}
	assert.Equal(t, []string{"<AR>", "<SK>", "<KN>", "<BK>", "<AS>", "<CL>", "<HH>", "<CT>", "<SN>", "<SOS>"}, labels)

	p := Progress{Order: LCWO + Prosigns, Level: 51}
	require.NoError(t, p.Validate())
	assert.True(t, p.Complete())
	assert.Equal(t, code.SOS, p.Newest())
}
