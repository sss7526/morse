package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
)

func TestCourseKey(t *testing.T) {
	assert.Equal(t, "listen", Course{Kind: Listen, Material: Characters}.Key())
	assert.Equal(t, "listen", Course{Kind: Listen}.Key(), "no material means characters")
	assert.Equal(t, "listen:groups", Course{Kind: Listen, Material: Groups}.Key())
	assert.Equal(t, "send", Course{Kind: Send, Material: Characters}.Key())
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

func TestParseKindReadsEachMode(t *testing.T) {
	assert.Equal(t, []Kind{Listen, Read, Flash, Send}, Kinds)
	for _, want := range Kinds {
		k, err := ParseKind(string(want))
		require.NoError(t, err, want)
		assert.Equal(t, want, k)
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

func TestKnowSkipsIntroductionsTheOtherCourseGave(t *testing.T) {
	chars := seenRecord(3)
	groups := NewRecord(koch.LCWO)
	groups.Course.Level = 4
	s := NewSession(Course{Kind: Listen, Material: Groups}, groups, 50, seeded())

	s.Know(chars)

	assert.Equal(t, ItemPrompt{Symbols: []code.Symbol{symbol('R')}, Intro: true}, nextGroup(t, s),
		"K, M and U have answers in the character course")
	assert.False(t, nextGroup(t, s).Intro)
}

func TestKnowWithoutAnotherCourseIntroducesEverything(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, NewRecord(koch.LCWO), 50, seeded())

	s.Know(nil)

	assert.True(t, nextGroup(t, s).Intro)
	assert.True(t, nextGroup(t, s).Intro)
	assert.False(t, nextGroup(t, s).Intro)
}

func TestKnowSkipsTheIntroductionOfAnUnlockedCharacter(t *testing.T) {
	for name, tc := range map[string]struct {
		known int
		intro bool
	}{
		"known":   {known: 3, intro: false},
		"unknown": {known: 2, intro: true},
	} {
		t.Run(name, func(t *testing.T) {
			record := seenRecord(2)
			for range koch.Window - 1 {
				record.Course.Record(true)
			}
			s := NewSession(Course{Kind: Listen, Material: Groups}, record, 50, seeded())
			s.Know(seenRecord(tc.known))
			sent := groupText(nextGroup(t, s))

			g, ok := s.AnswerItem(sent)

			require.True(t, ok)
			assert.Equal(t, 'U', g.Results[0].Unlocked)
			assert.Equal(t, tc.intro, nextGroup(t, s).Intro)
		})
	}
}
