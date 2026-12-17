package drill

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

var listenCalls = Course{Kind: Listen, Material: MyCalls}

// callsSession starts a My calls session over list, with known as the record
// passed to Know when it is not nil.
func callsSession(t *testing.T, list content.CallList, known *Record, length int) (*Session, *Record) {
	t.Helper()
	record := NewCourseRecord(listenCalls, koch.LCWO)
	s, err := NewCallsSession(Listen, list, record, koch.LCWO, length, testutil.Rand(1, 2))
	require.NoError(t, err)
	if known != nil {
		s.Know(known)
	}
	return s, record
}

// nextCall returns the next callsign, passing over introductions.
func nextCall(t *testing.T, s *Session) string {
	t.Helper()
	p := nextGroup(t, s)
	for p.Intro {
		p = nextGroup(t, s)
	}
	return p.Symbols.Text()
}

func TestNewCallsSessionSetsTheCourse(t *testing.T) {
	record := NewCourseRecord(listenCalls, koch.LCWO)
	record.Course.Recent = []bool{true, false}

	_, err := NewCallsSession(Listen, content.CallList{Own: "W1XYZ", Contacts: []string{"K2ABC"}}, record, koch.LCWO, 50, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, koch.Progress{Order: "KAWZY2BC1X", Level: 10, Recent: []bool{true, false}}, record.Course)
	assert.True(t, record.Course.Complete())
	require.NoError(t, record.Validate())
}

func TestNewCallsSessionTakesTwoCharacters(t *testing.T) {
	record := NewCourseRecord(listenCalls, koch.LCWO)

	_, err := NewCallsSession(Listen, content.CallList{Own: "K1"}, record, koch.LCWO, 50, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, koch.Progress{Order: "K1", Level: 2}, record.Course)
}

func TestCallsSessionFollowsAnEditedList(t *testing.T) {
	first, record := callsSession(t, content.CallList{Own: "W1XYZ", Contacts: []string{"K2ABC"}}, nil, 50)
	for range 4 {
		_, ok := first.AnswerItem(nextCall(t, first))
		require.True(t, ok)
	}

	edited := content.CallList{Own: "W1XYZ", Contacts: []string{"N3DEF"}}
	s, err := NewCallsSession(Listen, edited, record, koch.LCWO, 50, testutil.Rand(1, 2))
	require.NoError(t, err)

	assert.Equal(t, "ENWZFY31DX", record.Course.Order)
	assert.Equal(t, 10, record.Course.Level)
	assert.Len(t, record.Course.Recent, 4, "the recent answers carry over")
	require.NoError(t, record.Validate())
	var intros []string
	calls := map[string]bool{}
	for range 20 {
		p := nextGroup(t, s)
		if p.Intro {
			intros = append(intros, p.Symbols.Text())
			continue
		}
		calls[p.Symbols.Text()] = true
		_, ok := s.AnswerItem(p.Symbols.Text())
		require.True(t, ok)
	}
	assert.Equal(t, map[string]bool{"W1XYZ": true, "N3DEF": true}, calls)
	assert.ElementsMatch(t, []string{"N", "3", "D", "E", "F"}, intros, "only the new contact's new characters come in")
}

func TestCallsSessionGivesNoNewestBonus(t *testing.T) {
	s, record := callsSession(t, content.CallList{Own: "W1XYZ"}, nil, 50)
	require.Equal(t, "WZY1X", record.Course.Order)
	for _, r := range "WZY1" {
		record.Stats[string(r)] = &CharStats{Results: []bool{true}}
	}
	record.Stats["X"] = &CharStats{Results: []bool{true, false}}

	const draws = 10000
	x := 0
	for range draws {
		if s.favor() == 'X' {
			x++
		}
	}

	assert.InDelta(t, 2.0/6, float64(x)/draws, 0.03, "X weighs 2 against 1 for each of the others, with no doubling for coming last")
}

func TestNewCallsSessionRefusesAnEmptyList(t *testing.T) {
	_, err := NewCallsSession(Listen, content.CallList{}, NewCourseRecord(listenCalls, koch.LCWO), koch.LCWO, 50, testutil.Rand(1, 2))

	assert.EqualError(t, err, "drill: the callsigns use 0 characters of the course order, want at least 2")
}

func TestCallsSessionIntroducesBeforeFirstUse(t *testing.T) {
	known := NewRecord(koch.LCWO)
	known.Stats["W"] = &CharStats{Results: []bool{true}}
	s, _ := callsSession(t, content.CallList{Own: "W1XYZ"}, known, 50)

	var intros []string
	p := nextGroup(t, s)
	for p.Intro {
		intros = append(intros, p.Symbols.Text())
		p = nextGroup(t, s)
	}

	assert.Equal(t, []string{"1", "X", "Y", "Z"}, intros)
	assert.Equal(t, "W1XYZ", p.Symbols.Text())
	_, ok := s.AnswerItem("W1XYZ")
	require.True(t, ok)
	p = nextGroup(t, s)
	assert.False(t, p.Intro)
	assert.Equal(t, "W1XYZ", p.Symbols.Text())
}

func TestCallsSessionIntroducesEachCharacterOnce(t *testing.T) {
	for _, contacts := range [][]string{{"N3DEF", "N3DEG"}, {"K2ABC", "N3DEF"}} {
		s, _ := callsSession(t, content.CallList{Contacts: contacts}, nil, 50)

		var intros, since []string
		calls := map[string]bool{}
		for range 40 {
			p := nextGroup(t, s)
			if p.Intro {
				intros = append(intros, p.Symbols.Text())
				since = append(since, p.Symbols.Text())
				continue
			}
			call := p.Symbols.Text()
			for _, r := range call {
				assert.Contains(t, intros, string(r), "%c comes in before %s", r, call)
			}
			for _, r := range since {
				assert.Contains(t, call, r, "%s brought the introduction of %s", call, r)
			}
			since = nil
			calls[call] = true
			_, ok := s.AnswerItem(call)
			require.True(t, ok)
		}

		assert.Len(t, calls, 2, contacts)
		var want []string
		for _, c := range contacts {
			for _, r := range c {
				if !slices.Contains(want, string(r)) {
					want = append(want, string(r))
				}
			}
		}
		assert.ElementsMatch(t, want, intros, contacts)
	}
}

func TestCallsSessionSkipsCharactersAnEarlierSessionAnswered(t *testing.T) {
	list := content.CallList{Own: "W1XYZ"}
	first, record := callsSession(t, list, nil, 50)
	_, ok := first.AnswerItem(nextCall(t, first))
	require.True(t, ok)

	second, err := NewCallsSession(Listen, list, record, koch.LCWO, 50, testutil.Rand(1, 2))
	require.NoError(t, err)
	p := nextGroup(t, second)

	assert.False(t, p.Intro)
	assert.Equal(t, "W1XYZ", p.Symbols.Text())
}

func TestCallsSessionIntroducesOnceWithoutAnAnswer(t *testing.T) {
	s, _ := callsSession(t, content.CallList{Own: "W1XYZ"}, nil, 50)
	require.Equal(t, "W1XYZ", nextCall(t, s))

	p := nextGroup(t, s)

	assert.False(t, p.Intro, "a character comes in once, answered or not")
	assert.Equal(t, "W1XYZ", p.Symbols.Text())
}

func TestCallsSessionCountsWholeCallsigns(t *testing.T) {
	other := NewRecord(koch.LCWO)
	s, record := callsSession(t, content.CallList{Own: "W1XYZ"}, other, 50)
	require.Equal(t, "W1XYZ", nextCall(t, s))

	res, ok := s.AnswerItem("W1XYZ")

	require.True(t, ok)
	assert.True(t, res.Full())
	assert.Equal(t, []bool{true}, record.Course.Recent)
	for _, r := range "W1XYZ" {
		assert.Equal(t, []bool{true}, record.Stats[string(r)].Results, "%c", r)
	}
	right, answered := s.Score()
	assert.Equal(t, 1, right)
	assert.Equal(t, 1, answered)
	assert.Empty(t, other.Stats)
	assert.Empty(t, other.Course.Recent)
}

func TestCallsSessionNeverUnlocks(t *testing.T) {
	s, record := callsSession(t, content.CallList{Own: "W1XYZ"}, nil, 60)

	for range 60 {
		call := nextCall(t, s)
		res, ok := s.AnswerItem(call)
		require.True(t, ok)
		assert.Empty(t, res.Unlocked)
	}

	assert.Equal(t, 5, record.Course.Level)
	assert.Len(t, record.Course.Recent, koch.Window, "a full window stays for the menu's accuracy")
	assert.Empty(t, s.Summary().Unlocked)
}

func TestSessionNewest(t *testing.T) {
	calls, _ := callsSession(t, content.CallList{Own: "W1XYZ"}, nil, 50)
	chars := NewSession(Course{Kind: Listen}, NewRecord(koch.LCWO), 50, testutil.Rand(1, 2))

	assert.Zero(t, calls.newest())
	assert.Equal(t, 'M', chars.newest())
}

func TestCallsSessionOwnShare(t *testing.T) {
	const items = 5000
	list := content.CallList{Own: "W1XYZ", Contacts: []string{"K2ABC", "N3DEF", "VE3QRS", "G4JKL", "JA1MNO"}}
	for name, missed := range map[string]string{"every answer right": "", "VE3QRS always missed": "VE3QRS"} {
		s, _ := callsSession(t, list, nil, items)
		own := 0
		for range items {
			call := nextCall(t, s)
			if call == list.Own {
				own++
			}
			answer := call
			if call == missed {
				answer = "VE3"
			}
			_, ok := s.AnswerItem(answer)
			require.True(t, ok)
		}

		share := float64(own) / items
		t.Logf("%s: own callsign share %.1f%%", name, 100*share)
		assert.InDelta(t, 0.34, share, 0.06, "%s: between 28%% and 40%%", name)
	}
}
