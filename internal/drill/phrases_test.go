package drill

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

// phraseSession starts a Listen phrases session of length answers at level,
// with every unlocked character introduced.
func phraseSession(level, length int) (*Session, *Record) {
	record := seen(listenPhrases, level)
	return NewPhraseSession(Listen, "W1XYZ", record, length, testutil.Rand(1, 2)), record
}

func TestPhraseSessionDraws(t *testing.T) {
	s, _ := phraseSession(42, 1000)
	signed := 0
	for range 200 {
		p := next(t, s)
		text := p.Word().Text()
		assert.False(t, p.Intro, text)
		assert.GreaterOrEqual(t, len(p.Words), 2, text)
		assert.LessOrEqual(t, len(p.Words), 6, text)
		assert.NotEmpty(t, p.Meaning, text)
		if strings.Contains(text, "DEW1XYZ") {
			signed++
		}
	}
	assert.Positive(t, signed, "some phrases sign the own callsign")
}

func TestAnswerPhraseCountsWords(t *testing.T) {
	s, record := phraseSession(26, 50)
	learn(record, koch.Window-3)
	setItem(s, "UR RST 599")

	scored, ok := s.AnswerItem("UR RST 599")

	require.True(t, ok)
	right, answered := s.Score()
	assert.Equal(t, 3, right)
	assert.Equal(t, 3, answered)
	assert.Equal(t, '7', scored.Unlocked, "the phrase completes the window")
}

func TestPhraseSessionEndsAfterAWholePhrase(t *testing.T) {
	s, _ := phraseSession(42, 5)
	setItem(s, "TNX FER QSO BOB")
	_, ok := s.AnswerItem("")
	require.True(t, ok)

	p := next(t, s)
	_, ok = s.AnswerItem("")
	require.True(t, ok, "a fifth answer is still open")

	_, answered := s.Score()
	assert.Equal(t, 4+len(p.Words), answered, "the last phrase counts all its words")
	_, ok = s.Next()
	assert.False(t, ok)
}

func TestAnswerPhraseReadsProsigns(t *testing.T) {
	sent := "HW CPY? " + string(code.AR)
	for _, typed := range []string{"HW CPY? AR", "hw cpy? ar", "HW CPY? +", "HWCPY?+"} {
		s, _ := phraseSession(42, 50)
		setItem(s, sent)
		scored, ok := s.AnswerItem(typed)
		require.True(t, ok, typed)
		assert.True(t, scored.Full(), typed)
	}

	s, _ := phraseSession(42, 50)
	setItem(s, sent)
	scored, ok := s.AnswerKeyed([]string{"....", ".--", "-.-.", ".--.", "-.--", "..--..", ".-.-."})
	require.True(t, ok)
	assert.True(t, scored.Full())

	s, _ = phraseSession(42, 50)
	setItem(s, sent)
	scored, ok = s.AnswerItem("HW CPY?AR")
	require.True(t, ok)
	assert.Equal(t, []bool{true, true, false}, scored.Words, "AR inside a word reads as its letters")
}

func TestPhraseMaxTyped(t *testing.T) {
	s, _ := phraseSession(42, 50)
	setItem(s, "PSE RPT RST")

	_, ok := s.AnswerItem(strings.Repeat("K ", 20) + "K")
	assert.False(t, ok, "41 characters, spaces included")

	_, ok = s.AnswerItem(strings.Repeat("K ", 20))
	assert.True(t, ok)
}
