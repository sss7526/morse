package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCourseKey(t *testing.T) {
	assert.Equal(t, "listen", listenCharacters.Key())
	assert.Equal(t, "listen", Course{Kind: Listen}.Key(), "no material means characters")
	assert.Equal(t, "listen:groups", Course{Kind: Listen, Material: Groups}.Key())
	assert.Equal(t, "send", Course{Kind: Send, Material: Characters}.Key())
}

func TestCourseName(t *testing.T) {
	assert.Equal(t, "listen", Course{Kind: Listen}.Name())
	assert.Equal(t, "listen characters", Course{Kind: Listen, Material: Characters}.Name())
	assert.Equal(t, "flash groups", Course{Kind: Flash, Material: Groups}.Name())
	assert.Equal(t, "send Q-codes", Course{Kind: Send, Material: QCodes}.Name())
	assert.Equal(t, "send my calls", Course{Kind: Send, Material: MyCalls}.Name())
}

func TestParseCourse(t *testing.T) {
	for key, want := range map[string]Course{
		"listen":        {Kind: Listen, Material: Characters},
		"read":          {Kind: Read, Material: Characters},
		"flash":         {Kind: Flash, Material: Characters},
		"flash:groups":  {Kind: Flash, Material: Groups},
		"listen:groups": {Kind: Listen, Material: Groups},
	} {
		got, err := ParseCourse(key)
		require.NoError(t, err, key)
		assert.Equal(t, want, got, key)
		assert.Equal(t, key, got.Key())
	}
}

func TestParseCourseRejects(t *testing.T) {
	_, err := ParseCourse("copy")
	require.EqualError(t, err, `drill: unknown mode "copy", want listen, read, flash or send`)
	for _, key := range []string{"", "copy:groups", "listen:", "listen:poetry", "listen:characters", "flash:characters"} {
		_, err := ParseCourse(key)
		assert.Error(t, err, key)
	}
}
