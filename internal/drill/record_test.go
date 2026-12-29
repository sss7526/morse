package drill

import (
	"maps"
	"slices"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/testutil"
)

func TestNewCourseRecord(t *testing.T) {
	words := NewCourseRecord(Course{Skill: Listen, Material: Words}, koch.Order)
	callsigns := NewCourseRecord(Course{Skill: Send, Material: Callsigns}, koch.Order)
	chars := NewCourseRecord(listenCharacters, koch.Order)
	calls := NewCourseRecord(Course{Skill: Listen, Material: MyCalls}, koch.Order)
	prosigns := NewCourseRecord(Course{Skill: Send, Material: Prosigns}, koch.Order)
	qcodes := NewCourseRecord(Course{Skill: Listen, Material: QCodes}, koch.Order)
	abbreviations := NewCourseRecord(Course{Skill: Send, Material: Abbreviations}, koch.Order)

	assert.Equal(t, koch.Standing{Order: letterOrder, Level: 8}, words.Standing)
	assert.Equal(t, koch.Standing{Order: callsignOrder, Level: 21}, callsigns.Standing)
	assert.Equal(t, newRecord(koch.Order), chars)
	assert.Equal(t, koch.Standing{Order: koch.Prosigns, Level: 2}, prosigns.Standing)
	assert.Equal(t, 11, utf8.RuneCountInString(prosigns.Standing.Order))
	assert.Equal(t, koch.Standing{Order: koch.Order}, calls.Standing)
	assert.Equal(t, koch.Standing{Order: qcodeOrder, Level: 15}, qcodes.Standing)
	assert.Equal(t, koch.Standing{Order: abbreviationOrder, Level: 10}, abbreviations.Standing)
}

func TestFitMovesTheLevel(t *testing.T) {
	for name, tc := range map[string]struct {
		course      Course
		level, want int
	}{
		"in range":        {listenWords, 9, 9},
		"under the start": {listenWords, 2, 8},
		"past the end":    {listenWords, 40, 26},
		"my calls":        {listenCalls, 12, 0},
	} {
		r := &Record{Standing: koch.Standing{Order: "KM", Level: tc.level}}

		r.Fit(tc.course, koch.Order)

		assert.Equal(t, tc.course.Material.order(koch.Order), r.Standing.Order, name)
		assert.Equal(t, tc.want, r.Standing.Level, name)
	}
}

func TestCompletedCourseTakesANewCharacter(t *testing.T) {
	shorter := koch.Order[:len(koch.Order)-1]
	r := &Record{Standing: koch.Standing{Order: shorter, Level: len(shorter)}}
	require.True(t, r.Standing.Complete())

	r.Fit(listenCharacters, koch.Order)

	assert.Equal(t, len(shorter), r.Standing.Level)
	assert.False(t, r.Standing.Complete(), "the new character waits to be unlocked")
}

func TestHeldNamesWhatTheNextCharacterWaitsFor(t *testing.T) {
	newest := func(right int) Hold { return Hold{Char: 'D', Right: right, Needs: NewestNeeds} }
	for name, tc := range map[string]struct {
		window, right int
		streaks       map[rune]int
		want          Hold
	}{
		"the newest is one short": {koch.Window, NewestNeeds - 1, nil, newest(NewestNeeds - 1)},
		"the newest comes first":  {koch.Window, 0, map[rune]int{'K': 0}, newest(0)},
		"then the lookalikes":     {koch.Window, NewestNeeds, map[rune]int{'N': 0, 'B': 1}, Hold{'N', 0, LookalikeNeeds}},
		"the last lookalike":      {koch.Window, NewestNeeds, map[rune]int{'B': 1}, Hold{'B', 1, LookalikeNeeds}},
		"nothing is left":         {koch.Window, NewestNeeds, nil, Hold{}},
		"the window is short":     {koch.Window - 1, 0, map[rune]int{'K': 0}, Hold{}},
	} {
		t.Run(name, func(t *testing.T) {
			r := seen(listenCharacters, 38)
			learn(r, tc.window)
			r.Stats['D'] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, tc.right)}
			maps.Copy(r.Streaks, tc.streaks)

			got, held := r.Held()

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.want != Hold{}, held)
		})
	}

	full := seen(listenCharacters, len(koch.Order))
	kochtest.Fill(&full.Standing, koch.Window)
	_, held := full.Held()
	assert.False(t, held, "a complete course has no next character")
}

func TestUnlockNeedsEightOfTheNewestCharactersLastTen(t *testing.T) {
	for right, want := range map[int]bool{7: false, 8: true} {
		r := seen(listenCharacters, 2)
		kochtest.Fill(&r.Standing, koch.Window)
		m := &CharStats{}
		for range 20 {
			m.add(CharResult{Correct: true})
		}
		for i := range 10 {
			m.add(CharResult{Correct: i < right})
		}
		r.Stats['M'] = m
		settle(r)

		assert.Equal(t, want, r.unlock(), "%d of 10", right)
	}
}

func TestUnlockWaitsForTheLookalikes(t *testing.T) {
	r := seen(listenCharacters, 38)
	learn(r, koch.Window)
	right, wrong := Sent{Char: 'K', Correct: true}, Sent{Char: 'K', Mistaken: 'D'}

	r.Note(wrong)
	assert.False(t, r.unlock(), "K is lost")
	r.Note(right)
	assert.False(t, r.unlock(), "one right answer")
	r.Note(wrong)
	r.Note(right)
	assert.False(t, r.unlock(), "a wrong answer starts the count again")
	r.Note(right)
	assert.True(t, r.unlock())
	assert.Empty(t, r.Streaks, "the new level starts over")
	assert.Empty(t, r.Mixed)
}

func TestLookalikes(t *testing.T) {
	r := seen(listenCharacters, 38)
	assert.Equal(t, "KSNZGB", string(r.lookalikes()), "D by its pattern")

	r.Note(Sent{Char: 'L', Mistaken: 'D'})
	r.Note(Sent{Char: 'D', Mistaken: 'W'})
	assert.Equal(t, "KSNLWZGB", string(r.lookalikes()), "D by the learner's own mistakes too")

	r.Note(Sent{Char: 'M', Mistaken: 'T'})
	r.Note(Sent{Char: 'D', Mistaken: '0'})
	r.Note(Sent{Char: 'D', Mistaken: code.Unreadable})
	r.Note(Sent{Char: 'D'})
	assert.Equal(t, "KSNLWZGB", string(r.lookalikes()),
		"a mix-up without D, a character still locked, and answers with no character add none")

	learn(r, koch.Window)
	require.True(t, r.unlock())
	assert.NotContains(t, r.lookalikes(), 'L', "a mix-up lasts a level")

	calls := NewCourseRecord(listenCalls, koch.Order)
	calls.Note(Sent{Char: 'K'})
	calls.Note(Sent{Char: 'K', Mistaken: 'D'})
	assert.Empty(t, calls.lookalikes(), "a My calls course has no newest character")
	assert.Empty(t, calls.Mixed)
}

func TestAnswersMixCharactersUp(t *testing.T) {
	r := seen(listenCharacters, 38)
	s := NewSession(listenCharacters, r, 200, testutil.Rand(1, 2))
	p := next(t, s)
	for p.Word().Text() != "L" {
		s.Answer(p.Word().Text(), testutil.T0)
		p = next(t, s)
	}
	_, ok := s.Answer("D", testutil.T0)
	require.True(t, ok)
	assert.Contains(t, r.lookalikes(), 'L')

	r = seen(listenProsigns, 4)
	s = NewSession(listenProsigns, r, 200, testutil.Rand(1, 2))
	p = next(t, s)
	for p.Word().Runes()[0] == code.BT {
		s.AnswerPattern("-...-", testutil.T0)
		p = next(t, s)
	}
	_, ok = s.Answer("=", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, map[rune]bool{p.Word().Runes()[0]: true}, r.Mixed, "= has BT's pattern")
	assert.Equal(t, []rune{code.BT}, mistaken(s.Answered()))
}

func TestEarlyAnswerCounts(t *testing.T) {
	assert.Equal(t, CharResult{Correct: true, Response: time.Millisecond}, NewCharResult(true, -200*time.Millisecond))
	assert.Equal(t, CharResult{Correct: true, Response: 801 * time.Millisecond}, NewCharResult(true, 800600*time.Microsecond))
	assert.Equal(t, CharResult{}, NewCharResult(false, 5*time.Second), "a wrong answer has no time")
}

func TestCharStatsKeepsTheLatestAnswers(t *testing.T) {
	var c CharStats
	c.add(CharResult{})
	for range HistoryLength {
		c.add(CharResult{Correct: true})
	}
	assert.Equal(t, slices.Repeat([]CharResult{{Correct: true}}, HistoryLength), c.Results)
}

func TestResponseIsTheMeanOfRecentRightAnswers(t *testing.T) {
	var c *CharStats
	assert.Zero(t, c.response(), "no answers")
	c = &CharStats{}
	c.add(CharResult{Correct: true})
	assert.Zero(t, c.response(), "none timed")

	c.add(NewCharResult(true, 400*time.Millisecond))
	c.add(NewCharResult(false, 9*time.Second))
	c.add(NewCharResult(true, 800*time.Millisecond))

	assert.Equal(t, 600*time.Millisecond, c.response())
}
