package testutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSwapRestoresTheValueAfterTheTest(t *testing.T) {
	v := 1
	t.Run("swapped", func(t *testing.T) {
		Swap(t, &v, 2)
		assert.Equal(t, 2, v)
	})
	assert.Equal(t, 1, v)
}
