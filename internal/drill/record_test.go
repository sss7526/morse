package drill

import (
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
)

func TestNewCourseRecord(t *testing.T) {
	words := NewCourseRecord(Course{Kind: Listen, Material: Words}, koch.Order)
	callsigns := NewCourseRecord(Course{Kind: Send, Material: Callsigns}, koch.Order)
	chars := NewCourseRecord(Course{Kind: Listen}, koch.Order)
	calls := NewCourseRecord(Course{Kind: Listen, Material: MyCalls}, koch.Order)
	prosigns := NewCourseRecord(Course{Kind: Send, Material: Prosigns}, koch.Order)
	qcodes := NewCourseRecord(Course{Kind: Listen, Material: QCodes}, koch.Order)
	abbreviations := NewCourseRecord(Course{Kind: Send, Material: Abbreviations}, koch.Order)

	assert.Equal(t, koch.Standing{Order: letterOrder, Level: 8}, words.Standing)
	require.NoError(t, words.Validate())
	assert.Equal(t, koch.Standing{Order: callsignOrder, Level: 21}, callsigns.Standing)
	require.NoError(t, callsigns.Validate())
	assert.Equal(t, newRecord(koch.Order), chars)
	assert.Equal(t, koch.Standing{Order: koch.Prosigns, Level: 2}, prosigns.Standing)
	assert.Equal(t, 11, utf8.RuneCountInString(prosigns.Standing.Order))
	require.NoError(t, prosigns.Validate())
	assert.Equal(t, koch.Standing{Order: koch.Order, Level: 41}, calls.Standing)
	require.NoError(t, calls.Validate())
	assert.Equal(t, koch.Standing{Order: qcodeOrder, Level: 15}, qcodes.Standing)
	require.NoError(t, qcodes.Validate())
	assert.Equal(t, koch.Standing{Order: abbreviationOrder, Level: 10}, abbreviations.Standing)
	require.NoError(t, abbreviations.Validate())
}

func TestRecordValidate(t *testing.T) {
	r := newRecord(koch.Order)
	require.NoError(t, r.Validate())

	r.Stats["KM"] = &CharStats{}
	require.Error(t, r.Validate())

	r = newRecord(koch.Order)
	r.Stats["K"] = nil
	require.Error(t, r.Validate())

	r = newRecord(koch.Order)
	r.Standing.Level = 99
	require.ErrorIs(t, r.Validate(), koch.ErrStanding)
}

func TestCharStatsAdd(t *testing.T) {
	var c CharStats
	c.add(true, 800*time.Millisecond)
	assert.Equal(t, 800*time.Millisecond, c.Response)

	c.add(true, -200*time.Millisecond)
	assert.Equal(t, 560*time.Millisecond, c.Response, "early answers count as zero")

	c.add(false, 5*time.Second)
	assert.Equal(t, 560*time.Millisecond, c.Response, "wrong answers leave the average")

	for range historyLength {
		c.add(true, 0)
	}
	assert.Len(t, c.Results, historyLength)
}
