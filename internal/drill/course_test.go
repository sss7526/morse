package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCourseName(t *testing.T) {
	assert.Equal(t, "listen", Course{Skill: Listen}.Name())
	assert.Equal(t, "listen characters", Course{Skill: Listen, Material: Characters}.Name())
	assert.Equal(t, "flash groups", Course{Skill: Flash, Material: Groups}.Name())
	assert.Equal(t, "send Q-codes", Course{Skill: Send, Material: QCodes}.Name())
	assert.Equal(t, "send my calls", Course{Skill: Send, Material: MyCalls}.Name())
}

func TestParseCourse(t *testing.T) {
	for _, m := range every {
		c, err := ParseCourse("listen", string(m))
		require.NoError(t, err, m)
		assert.Equal(t, Course{Skill: Listen, Material: m}, c)
	}

	for want, name := range map[string][2]string{
		`drill: unknown skill "lisen", want listen, read, flash or send`:                                                                   {"lisen", "words"},
		`drill: unknown material "poetry", want characters, groups, prosigns, words, callsigns, mycalls, qcodes, abbreviations or phrases`: {"listen", "poetry"},
		`drill: unknown material "", want characters, groups, prosigns, words, callsigns, mycalls, qcodes, abbreviations or phrases`:       {"listen", ""},
		"drill: read has no groups course; want characters":                                                                                {"read", "groups"},
		"drill: flash has no phrases course; want characters, groups, prosigns, words or callsigns":                                        {"flash", "phrases"},
	} {
		_, err := ParseCourse(name[0], name[1])
		assert.EqualError(t, err, want)
	}
}
