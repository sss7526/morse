package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCourseName(t *testing.T) {
	assert.Equal(t, "listen", Course{Kind: Listen}.Name())
	assert.Equal(t, "listen characters", Course{Kind: Listen, Material: Characters}.Name())
	assert.Equal(t, "flash groups", Course{Kind: Flash, Material: Groups}.Name())
	assert.Equal(t, "send Q-codes", Course{Kind: Send, Material: QCodes}.Name())
	assert.Equal(t, "send my calls", Course{Kind: Send, Material: MyCalls}.Name())
}
