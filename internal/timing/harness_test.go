package timing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
)

const ms = time.Millisecond

func encode(t *testing.T, text string) []code.Word {
	t.Helper()
	words, err := code.Encode(text)
	require.NoError(t, err)
	return words
}

func durations(t *testing.T, s Speed) Durations {
	t.Helper()
	d, err := s.Durations()
	require.NoError(t, err)
	return d
}
