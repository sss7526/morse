package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

func TestUpdateCheckKeepsTheLastAnswer(t *testing.T) {
	db := newDB(t)
	checked, latest, err := db.UpdateCheck()
	require.NoError(t, err)
	assert.Zero(t, checked)
	assert.Empty(t, latest)

	require.NoError(t, db.SaveUpdateCheck(testutil.T0.Add(-time.Hour), "v0.4.0"))
	require.NoError(t, db.SaveUpdateCheck(testutil.T0, "v0.5.0"))
	checked, latest, err = db.UpdateCheck()

	require.NoError(t, err)
	assert.True(t, testutil.T0.Equal(checked))
	assert.Equal(t, "v0.5.0", latest)
	assert.Equal(t, 1, count(t, db, "update_check"))
}
