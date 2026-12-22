package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
)

func TestOpensFollowsTheModesCharacterCourse(t *testing.T) {
	levels := map[drill.Material]int{
		drill.Words:         8,
		drill.Abbreviations: 10,
		drill.Callsigns:     24,
		drill.QCodes:        26,
	}
	for _, k := range drill.Kinds {
		chars := drill.Course{Kind: k, Material: drill.Characters}
		for _, m := range drill.Offers(k) {
			c := drill.Course{Kind: k, Material: m}
			f := NewProgress()

			o := f.Opens(c)

			assert.Equal(t, Opening{Level: levels[m], Now: koch.StartLevel}, o, c.Name())
			if o.Level == 0 {
				assert.True(t, o.Open(), "%s opens with the course", c.Name())
				continue
			}
			assert.False(t, o.Open(), "%s is locked on a new character course", c.Name())
			recordOf(f, chars).Standing.Level = o.Level - 1
			assert.False(t, f.Opens(c).Open(), c.Name())
			recordOf(f, chars).Standing.Level = o.Level
			assert.True(t, f.Opens(c).Open(), c.Name())
		}
	}
}

func TestOpensReadsTheCourseOfItsOwnMode(t *testing.T) {
	f := NewProgress()
	recordOf(f, send).Standing.Level = 40
	recordOf(f, listen).Standing.Level = 5

	o := f.Opens(listenWords)

	assert.Equal(t, Opening{Level: 8, Now: 5}, o)
	assert.False(t, o.Open(), "Send characters open no Listen material")
}

func TestStartedCourseStaysOpen(t *testing.T) {
	f := NewProgress()
	recordOf(f, listenWords).Stats['K'] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}

	assert.True(t, f.Opens(listenWords).Open(), "the character course is at its start")
	assert.False(t, f.Opens(drill.Course{Kind: drill.Send, Material: drill.Words}).Open(), "Send words hold no answer")
}
