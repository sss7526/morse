package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

const (
	letterOrder   = "KMURESNAPTLWIJZFOYVGQHBCDX"
	callsignOrder = "KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X"
)

func TestMaterialOrder(t *testing.T) {
	assert.Equal(t, letterOrder, Words.Order(koch.LCWO))
	assert.Equal(t, callsignOrder, Callsigns.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, Characters.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, Groups.Order(koch.LCWO))
}

func TestMaterialStartLevel(t *testing.T) {
	assert.Equal(t, 8, Words.StartLevel(koch.LCWO))
	assert.Equal(t, 21, Callsigns.StartLevel(koch.LCWO), "G and 5")
	assert.Equal(t, koch.StartLevel, Characters.StartLevel(koch.LCWO))
	assert.Equal(t, koch.StartLevel, Groups.StartLevel(koch.LCWO))
}

func TestMaterialOpens(t *testing.T) {
	assert.Equal(t, 8, Words.Opens(koch.LCWO), "A is the eighth character of the base order")
	assert.Equal(t, 9, Words.Opens("KM.URESNAPTLWIJZFOYVGQHBCDX"), "the base order puts . before A")
	assert.Equal(t, 24, Callsigns.Opens(koch.LCWO), "5 is the 24th character of the base order")
	assert.Zero(t, Characters.Opens(koch.LCWO))
	assert.Zero(t, Groups.Opens(koch.LCWO))
}

func TestMaterialShape(t *testing.T) {
	for m, want := range map[Material]struct {
		sequence, whole bool
		noun            string
	}{
		Characters: {},
		Groups:     {sequence: true},
		Words:      {sequence: true, whole: true, noun: "word"},
		Callsigns:  {sequence: true, whole: true, noun: "callsign"},
	} {
		assert.Equal(t, want.sequence, m.Sequence(), m)
		assert.Equal(t, want.whole, m.Whole(), m)
		assert.Equal(t, want.noun, m.Noun(), m)
	}
}

func TestNewCourseRecord(t *testing.T) {
	words := NewCourseRecord(Course{Kind: Listen, Material: Words}, koch.LCWO)
	callsigns := NewCourseRecord(Course{Kind: Send, Material: Callsigns}, koch.LCWO)
	chars := NewCourseRecord(Course{Kind: Listen}, koch.LCWO)

	assert.Equal(t, koch.Progress{Order: letterOrder, Level: 8}, words.Course)
	require.NoError(t, words.Validate())
	assert.Equal(t, koch.Progress{Order: callsignOrder, Level: 21}, callsigns.Course)
	require.NoError(t, callsigns.Validate())
	assert.Equal(t, NewRecord(koch.LCWO), chars)
}

func TestParseMaterial(t *testing.T) {
	for _, name := range []string{"characters", "groups", "words", "callsigns"} {
		m, err := ParseMaterial(name)
		require.NoError(t, err, name)
		assert.Equal(t, Material(name), m)
	}

	_, err := ParseMaterial("prosigns")

	assert.EqualError(t, err, `drill: unknown material "prosigns", want characters, groups, words or callsigns`)
}

func TestMaxCallsignFitsTheAnswer(t *testing.T) {
	assert.LessOrEqual(t, content.MaxCallsign, MaxTyped)
}
