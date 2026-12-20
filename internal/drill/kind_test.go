package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLabel(t *testing.T) {
	assert.Equal(t, "Listen", Listen.Label())
	assert.Equal(t, "Read", Read.Label())
	assert.Equal(t, "Flash", Flash.Label())
	assert.Equal(t, "Send", Send.Label())
}

func TestParseKindReadsEachMode(t *testing.T) {
	assert.Equal(t, []Kind{Listen, Read, Flash, Send}, Kinds)
	for _, want := range Kinds {
		k, err := ParseKind(string(want))
		require.NoError(t, err, want)
		assert.Equal(t, want, k)
	}
}
