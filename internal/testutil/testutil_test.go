package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSwapRestoresTheValueAfterTheTest(t *testing.T) {
	v := 1
	t.Run("swapped", func(t *testing.T) {
		Swap(t, &v, 2)
		assert.Equal(t, 2, v)
	})
	assert.Equal(t, 1, v)
}

func TestConfigDir(t *testing.T) {
	before, err := os.UserConfigDir()
	require.NoError(t, err)
	t.Run("moved", func(t *testing.T) {
		dir := ConfigDir(t)
		now, err := os.UserConfigDir()
		require.NoError(t, err)
		assert.Equal(t, now, dir)
		assert.NotEqual(t, before, dir)
	})
	after, err := os.UserConfigDir()
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestSymlink(t *testing.T) {
	link := filepath.Join(t.TempDir(), "link")
	Symlink(t, "target", link)
	target, err := os.Readlink(link)
	require.NoError(t, err)
	assert.Equal(t, "target", target)
}
