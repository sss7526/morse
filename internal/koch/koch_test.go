package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
)

// checkOrder checks that each character of order has a Morse pattern, is
// written as code writes it, and appears once.
func checkOrder(t *testing.T, order string) {
	t.Helper()
	seen := map[rune]bool{}
	for _, r := range order {
		sym, ok := code.Character(r)
		require.True(t, ok, "%q", r)
		assert.Equal(t, string(r), sym.Text)
		assert.False(t, seen[r], "%q appears twice", r)
		seen[r] = true
	}
}

func TestOrder(t *testing.T) {
	assert.Len(t, Order, 41)
	assert.Equal(t, "KM", Order[:2])
	checkOrder(t, Order)
}

func TestProsignsOrder(t *testing.T) {
	var labels []string
	for _, r := range Prosigns {
		labels = append(labels, code.Label(string(r)))
	}
	assert.Equal(t, []string{"AR", "SK", "KN", "BT", "BK", "AS", "SN", "CL", "HH", "CT", "SOS"}, labels)

	checkOrder(t, Prosigns)

	s := Standing{Order: Prosigns, Level: 11}
	assert.True(t, s.Complete())
	assert.Equal(t, code.SOS, s.Newest())
}
