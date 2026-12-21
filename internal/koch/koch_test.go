package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
)

func TestOrder(t *testing.T) {
	assert.Len(t, Order, 41)
	assert.Equal(t, "KM", Order[:2])
	require.NoError(t, NewProgress(Order).Validate())
}

func TestProsignsOrder(t *testing.T) {
	var labels []string
	for _, r := range Prosigns {
		labels = append(labels, code.Label(string(r)))
	}
	assert.Equal(t, []string{"AR", "SK", "KN", "BT", "BK", "AS", "SN", "CL", "HH", "CT", "SOS"}, labels)

	p := Progress{Order: Prosigns, Level: 11}
	require.NoError(t, p.Validate())
	assert.True(t, p.Complete())
	assert.Equal(t, code.SOS, p.Newest())
}
