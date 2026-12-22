package koch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mostWrong is the most wrong answers a full Window holds and still passes.
const mostWrong = Window * (100 - passPercent) / 100

func record(p *Progress, correct, wrong int) (promotions int) {
	for range wrong {
		if p.Record(false) {
			promotions++
		}
	}
	for range correct {
		if p.Record(true) {
			promotions++
		}
	}
	return promotions
}

func TestNewProgress(t *testing.T) {
	p := NewProgress(Order)

	require.NoError(t, p.Validate())
	assert.Equal(t, []rune("KM"), p.Characters())
	assert.Equal(t, 'M', p.Newest())
	assert.False(t, p.Complete())
}

func TestValidate(t *testing.T) {
	for _, p := range []Progress{
		{Order: "K", Level: 1},
		{Order: "KK", Level: 2},
		{Order: "Km", Level: 2},
		{Order: "K#", Level: 2},
		{Order: "KMU", Level: 1},
		{Order: "KMU", Level: 4},
		{Order: "KMU", Level: 2, Recent: make([]bool, Window+1)},
	} {
		assert.ErrorIs(t, p.Validate(), ErrProgress, "%+v", p)
	}
}

func TestAccuracy(t *testing.T) {
	right, total := Progress{}.Accuracy()
	assert.Zero(t, right)
	assert.Zero(t, total)

	right, total = Progress{Recent: []bool{true, false, true}}.Accuracy()
	assert.Equal(t, 2, right)
	assert.Equal(t, 3, total)
}

func TestPromotionNeedsAFullWindow(t *testing.T) {
	p := NewProgress(Order)

	assert.Zero(t, record(&p, Window-1, 0))
	assert.Equal(t, StartLevel, p.Level)

	assert.True(t, p.Record(true))
	assert.Equal(t, StartLevel+1, p.Level)
	assert.Equal(t, 'U', p.Newest())
	assert.Empty(t, p.Recent)
}

func TestPromotionAtExactlyPassPercent(t *testing.T) {
	p := NewProgress(Order)

	assert.Equal(t, 1, record(&p, Window-mostWrong, mostWrong))
}

func TestNoPromotionBelowPassPercent(t *testing.T) {
	p := NewProgress(Order)
	wrong := mostWrong + 1

	assert.Zero(t, record(&p, Window-wrong, wrong))
	assert.Equal(t, StartLevel, p.Level)
	assert.Len(t, p.Recent, Window)
}

func TestWindowSlides(t *testing.T) {
	p := NewProgress(Order)
	record(&p, 0, Window)

	// Each correct answer pushes out one wrong one; the window passes once
	// it holds no more than mostWrong wrong answers.
	needed := Window - mostWrong
	assert.Zero(t, record(&p, needed-1, 0))
	assert.True(t, p.Record(true))
}

func TestCompleteCourseStopsPromoting(t *testing.T) {
	p := Progress{Order: "KMU", Level: 3}
	require.NoError(t, p.Validate())
	require.True(t, p.Complete())

	assert.Zero(t, record(&p, Window, 0))
	assert.Equal(t, 3, p.Level)
}
