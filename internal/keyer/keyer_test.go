package keyer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKinds(t *testing.T) {
	for _, k := range Kinds {
		got, err := ParseKind(string(k))
		require.NoError(t, err)
		assert.Equal(t, k, got)
		assert.NotEqual(t, string(k), k.Label())
	}
	_, err := ParseKind("bug")
	require.EqualError(t, err, `keyer: unknown keyer "bug", want straight, iambic-a, iambic-b or tap`)

	assert.True(t, Straight.NeedsReleases())
	assert.True(t, IambicA.NeedsReleases())
	assert.True(t, IambicB.NeedsReleases())
	assert.False(t, Tap.NeedsReleases())
}
