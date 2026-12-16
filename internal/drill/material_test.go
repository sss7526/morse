package drill

import (
	"testing"
	"unicode/utf8"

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
	assert.Equal(t, koch.LCWO+koch.Prosigns, Characters.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO+koch.Prosigns, Material("").Order(koch.LCWO), "a Course's empty material is Characters")
	assert.Equal(t, koch.LCWO, Groups.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, MyCalls.Order(koch.LCWO), "a session narrows it to the learner's callsigns")
}

func TestMaterialStartLevel(t *testing.T) {
	assert.Equal(t, 8, Words.StartLevel(koch.LCWO))
	assert.Equal(t, 21, Callsigns.StartLevel(koch.LCWO), "G and 5")
	assert.Equal(t, koch.StartLevel, Characters.StartLevel(koch.LCWO))
	assert.Equal(t, koch.StartLevel, Groups.StartLevel(koch.LCWO))
	assert.Equal(t, 41, MyCalls.StartLevel(koch.LCWO), "every character unlocked")
}

func TestMaterialOpens(t *testing.T) {
	assert.Equal(t, 8, Words.Opens(koch.LCWO), "A is the eighth character of the base order")
	assert.Equal(t, 9, Words.Opens("KM.URESNAPTLWIJZFOYVGQHBCDX"), "the base order puts . before A")
	assert.Equal(t, 24, Callsigns.Opens(koch.LCWO), "5 is the 24th character of the base order")
	assert.Zero(t, Characters.Opens(koch.LCWO))
	assert.Zero(t, Groups.Opens(koch.LCWO))
	assert.Zero(t, MyCalls.Opens(koch.LCWO))
}

func TestMaterialShape(t *testing.T) {
	for m, want := range map[Material]struct {
		sequence, whole bool
		noun, label     string
	}{
		Characters: {label: "Characters"},
		Groups:     {sequence: true, label: "Groups"},
		Words:      {sequence: true, whole: true, noun: "word", label: "Words"},
		Callsigns:  {sequence: true, whole: true, noun: "callsign", label: "Callsigns"},
		MyCalls:    {sequence: true, whole: true, noun: "callsign", label: "My calls"},
	} {
		assert.Equal(t, want.sequence, m.Sequence(), m)
		assert.Equal(t, want.whole, m.Whole(), m)
		assert.Equal(t, want.noun, m.Noun(), m)
		assert.Equal(t, want.label, m.Label(), m)
	}
}

func TestNewCourseRecord(t *testing.T) {
	words := NewCourseRecord(Course{Kind: Listen, Material: Words}, koch.LCWO)
	callsigns := NewCourseRecord(Course{Kind: Send, Material: Callsigns}, koch.LCWO)
	chars := NewCourseRecord(Course{Kind: Listen}, koch.LCWO)
	calls := NewCourseRecord(Course{Kind: Listen, Material: MyCalls}, koch.LCWO)

	assert.Equal(t, koch.Progress{Order: letterOrder, Level: 8}, words.Course)
	require.NoError(t, words.Validate())
	assert.Equal(t, koch.Progress{Order: callsignOrder, Level: 21}, callsigns.Course)
	require.NoError(t, callsigns.Validate())
	assert.Equal(t, NewRecord(koch.LCWO+koch.Prosigns), chars)
	assert.Equal(t, 51, utf8.RuneCountInString(chars.Course.Order))
	require.NoError(t, chars.Validate())
	assert.Equal(t, koch.Progress{Order: koch.LCWO, Level: 41}, calls.Course)
	require.NoError(t, calls.Validate())
}

func TestParseMaterial(t *testing.T) {
	for _, name := range []string{"characters", "groups", "words", "callsigns", "mycalls"} {
		m, err := ParseMaterial(name)
		require.NoError(t, err, name)
		assert.Equal(t, Material(name), m)
	}

	_, err := ParseMaterial("prosigns")

	assert.EqualError(t, err, `drill: unknown material "prosigns", want characters, groups, words, callsigns or mycalls`)
}

func TestMaxCallsignFitsTheAnswer(t *testing.T) {
	assert.LessOrEqual(t, content.MaxCallsign, MaxTyped)
}
