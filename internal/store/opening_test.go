package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

func TestOpensFollowsTheSkillsCharacterCourse(t *testing.T) {
	levels := map[drill.Material]int{
		drill.Words:         8,
		drill.Abbreviations: 10,
		drill.Callsigns:     24,
		drill.QCodes:        26,
		drill.Phrases:       32,
	}
	for _, skill := range drill.Skills {
		chars := drill.Course{Skill: skill, Material: drill.Characters}
		for _, m := range drill.Offers(skill) {
			c := drill.Course{Skill: skill, Material: m}
			p := NewProgress()

			o := p.Opens(c)

			assert.Equal(t, Opening{Level: levels[m], Now: koch.StartLevel}, o, c.Name())
			if o.Level == 0 {
				assert.True(t, o.Open(), "%s opens with the course", c.Name())
				continue
			}
			assert.False(t, o.Open(), "%s is locked on a new character course", c.Name())
			recordOf(p, chars).Standing.Level = o.Level - 1
			assert.False(t, p.Opens(c).Open(), c.Name())
			recordOf(p, chars).Standing.Level = o.Level
			assert.True(t, p.Opens(c).Open(), c.Name())
		}
	}
}

func TestOpensReadsTheCourseOfItsOwnSkill(t *testing.T) {
	p := NewProgress()
	recordOf(p, send).Standing.Level = 40
	recordOf(p, listen).Standing.Level = 5

	o := p.Opens(listenWords)

	assert.Equal(t, Opening{Level: 8, Now: 5}, o)
	assert.False(t, o.Open(), "Send characters open no Listen material")
}

func TestStartedCourseStaysOpen(t *testing.T) {
	p := NewProgress()
	recordOf(p, listenWords).Stats['K'] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}

	assert.True(t, p.Opens(listenWords).Open(), "the character course is at its start")
	assert.False(t, p.Opens(drill.Course{Skill: drill.Send, Material: drill.Words}).Open(), "Send words hold no answer")
}
