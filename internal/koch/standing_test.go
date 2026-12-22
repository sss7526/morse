package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mostWrong is the most wrong answers a full Window holds and still passes.
const mostWrong = Window * (100 - passPercent) / 100

// add adds an answer and reports whether it unlocked a character.
func add(s *Standing, correct bool) bool {
	s.Add(correct)
	return s.Unlock(true)
}

func record(s *Standing, correct, wrong int) (promotions int) {
	for range wrong {
		if add(s, false) {
			promotions++
		}
	}
	for range correct {
		if add(s, true) {
			promotions++
		}
	}
	return promotions
}

func TestNewStanding(t *testing.T) {
	s := NewStanding(Order)

	require.NoError(t, s.Validate())
	assert.Equal(t, []rune("KM"), s.Characters())
	assert.Equal(t, 'M', s.Newest())
	assert.False(t, s.Complete())
}

func TestLevelZeroOpensEveryCharacter(t *testing.T) {
	s := Standing{Order: "KMU"}
	require.NoError(t, s.Validate())

	assert.Equal(t, []rune("KMU"), s.Characters())
	assert.Zero(t, s.Newest())
	assert.True(t, s.Complete())
	assert.Zero(t, record(&s, Window, 0))
	assert.Zero(t, s.Level)
}

func TestValidate(t *testing.T) {
	for _, s := range []Standing{
		{Order: "K", Level: 1},
		{Order: "KK", Level: 2},
		{Order: "Km", Level: 2},
		{Order: "K#", Level: 2},
		{Order: "KMU", Level: 1},
		{Order: "KMU", Level: 4},
		{Order: "KMU", Level: 2, Recent: make([]bool, Window+1)},
	} {
		assert.ErrorIs(t, s.Validate(), ErrStanding, "%+v", s)
	}
}

func TestPassesAtNinetyPercentOfFifty(t *testing.T) {
	for _, tc := range []struct {
		right, wrong int
		want         bool
	}{{44, 6, false}, {45, 5, true}, {49, 0, false}} {
		s := NewStanding(Order)
		for i := range tc.right + tc.wrong {
			s.Add(i >= tc.wrong)
		}
		assert.Equal(t, tc.want, s.Passes(), "%d right, %d wrong", tc.right, tc.wrong)
	}
}

func TestAccuracy(t *testing.T) {
	right, total := Standing{}.Accuracy()
	assert.Zero(t, right)
	assert.Zero(t, total)

	right, total = Standing{Recent: []bool{true, false, true}}.Accuracy()
	assert.Equal(t, 2, right)
	assert.Equal(t, 3, total)
}

func TestPromotionNeedsAFullWindow(t *testing.T) {
	s := NewStanding(Order)

	assert.Zero(t, record(&s, Window-1, 0))
	assert.Equal(t, StartLevel, s.Level)

	assert.True(t, add(&s, true))
	assert.Equal(t, StartLevel+1, s.Level)
	assert.Equal(t, 'U', s.Newest())
	assert.Empty(t, s.Recent)
}

func TestPromotionWaitsForTheNewestCharacter(t *testing.T) {
	s := NewStanding(Order)
	for range Window {
		s.Add(true)
	}

	assert.False(t, s.Unlock(false))
	assert.Len(t, s.Recent, Window, "the window stays")
	assert.True(t, s.Unlock(true))
}

func TestPromotionAtExactlyPassPercent(t *testing.T) {
	s := NewStanding(Order)

	assert.Equal(t, 1, record(&s, Window-mostWrong, mostWrong))
}

func TestNoPromotionBelowPassPercent(t *testing.T) {
	s := NewStanding(Order)
	wrong := mostWrong + 1

	assert.Zero(t, record(&s, Window-wrong, wrong))
	assert.Equal(t, StartLevel, s.Level)
	assert.Len(t, s.Recent, Window)
}

func TestWindowSlides(t *testing.T) {
	s := NewStanding(Order)
	record(&s, 0, Window)

	// Each correct answer pushes out one wrong one; the window passes once
	// it holds no more than mostWrong wrong answers.
	needed := Window - mostWrong
	assert.Zero(t, record(&s, needed-1, 0))
	assert.True(t, add(&s, true))
}

func TestCompleteCourseStopsPromoting(t *testing.T) {
	s := Standing{Order: "KMU", Level: 3}
	require.NoError(t, s.Validate())
	require.True(t, s.Complete())

	assert.Zero(t, record(&s, Window, 0))
	assert.Equal(t, 3, s.Level)
}
