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

func TestParseSkillReadsEachName(t *testing.T) {
	assert.Equal(t, []Skill{Listen, Read, Flash, Send}, Skills)
	for _, want := range Skills {
		skill, err := ParseSkill(string(want))
		require.NoError(t, err, want)
		assert.Equal(t, want, skill)
	}
}
