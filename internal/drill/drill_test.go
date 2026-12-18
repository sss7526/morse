package drill

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

var (
	listenCharacters = Course{Kind: Listen, Material: Characters}
	listenProsigns   = Course{Kind: Listen, Material: Prosigns}
)

// seen returns c's record at level, with an answer for each character
// unlocked, so sessions skip the introductions.
func seen(c Course, level int) *Record {
	r := NewCourseRecord(c, koch.LCWO)
	r.Course.Level = level
	for _, ch := range r.Course.Characters() {
		r.Stats[string(ch)] = &CharStats{Results: []bool{true}}
	}
	return r
}

func next(t *testing.T, s *Session) Prompt {
	t.Helper()
	p, ok := s.Next()
	require.True(t, ok)
	return p
}

func TestIntroducesUnseenCharacters(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, NewRecord(koch.LCWO), 5, testutil.Rand(1, 2))

	k := next(t, s)
	m := next(t, s)
	drilled := next(t, s)

	assert.Equal(t, Prompt{Word: code.Word{symbol('K')}, Intro: true}, k)
	assert.Equal(t, Prompt{Word: code.Word{symbol('M')}, Intro: true}, m)
	assert.False(t, drilled.Intro)
	assert.Contains(t, []string{"K", "M"}, drilled.Word[0].Text)
}

func TestIntroTakesNoAnswer(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, NewRecord(koch.LCWO), 5, testutil.Rand(1, 2))
	next(t, s)

	_, ok := s.Answer("K", testutil.T0)

	assert.False(t, ok)
	assert.Empty(t, s.results)
}

func TestNextDropsAnUnansweredPrompt(t *testing.T) {
	chars := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	next(t, chars)
	chars.intros = []rune{'U'}
	require.True(t, next(t, chars).Intro)
	_, ok := chars.Answer("U", testutil.T0)
	assert.False(t, ok, "the intro after an unanswered character takes no answer")

	groups := NewSession(Course{Kind: Listen, Material: Groups}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	next(t, groups)
	groups.intros = []rune{'U'}
	require.True(t, next(t, groups).Intro)
	_, ok = groups.AnswerItem("U")
	assert.False(t, ok, "the intro after an unanswered group takes no answer")
}

func TestAnswersFollowTheMaterial(t *testing.T) {
	chars := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, chars)
	_, ok := chars.AnswerItem(p.Word.Text())
	assert.False(t, ok, "a character takes no typed item")
	_, ok = chars.AnswerKeyed(p.Word.Patterns())
	assert.False(t, ok, "a character takes no keyed item")

	groups := NewSession(Course{Kind: Listen, Material: Groups}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p = next(t, groups)
	_, ok = groups.Answer(p.Word[0].Text, testutil.T0)
	assert.False(t, ok, "a group takes no character")
	_, ok = groups.AnswerPattern(p.Word[0].Pattern, testutil.T0)
	assert.False(t, ok, "a group takes no keyed character")
	assert.Empty(t, chars.results)
	assert.Empty(t, groups.results)
}

func TestAnswerScoresAndTimes(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	s.Expect(testutil.T0)

	res, ok := s.Answer(p.Word[0].Text, testutil.T0.Add(400*time.Millisecond))

	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, p.Word[0], res.Prompt)
	assert.Equal(t, 400*time.Millisecond, res.Response)
	assert.Zero(t, res.Unlocked)
}

func TestEarlyAnswerHasNegativeResponse(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	s.Expect(testutil.T0.Add(time.Second))

	res, ok := s.Answer(p.Word[0].Text, testutil.T0.Add(700*time.Millisecond))

	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, -300*time.Millisecond, res.Response)
}

func TestWrongAnswer(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	wrong := "K"
	if p.Word[0].Text == "K" {
		wrong = "M"
	}

	res, ok := s.Answer(wrong, testutil.T0)

	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Equal(t, wrong, res.Answer.Text)
	assert.Equal(t, []bool{true, false}, s.record.Stats[p.Word[0].Text].Results)
}

func TestAnswerFoldsCaseAndAcceptsLockedCharacters(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer("q", testutil.T0)

	require.True(t, ok)
	assert.Equal(t, "Q", res.Answer.Text)
	assert.False(t, res.Correct, "prompt %s", p.Word[0].Text)
}

func TestAnswerIgnoresNonAnswers(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	_, ok := s.Answer("K", testutil.T0)
	assert.False(t, ok, "before any prompt")

	p := next(t, s)
	for _, text := range []string{"", "KM", "#", " "} {
		_, ok := s.Answer(text, testutil.T0)
		assert.False(t, ok, "text %q", text)
	}

	_, ok = s.Answer(p.Word[0].Text, testutil.T0)
	require.True(t, ok)
	_, ok = s.Answer(p.Word[0].Text, testutil.T0)
	assert.False(t, ok, "second answer to one prompt")
	assert.Len(t, s.results, 1)
}

func TestAnswerPattern(t *testing.T) {
	s := NewSession(Course{Kind: Send}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	_, ok := s.AnswerPattern("-.-", testutil.T0)
	assert.False(t, ok, "before any prompt")

	p := next(t, s)
	s.Expect(testutil.T0)
	res, ok := s.AnswerPattern(p.Word[0].Pattern, testutil.T0.Add(300*time.Millisecond))
	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, p.Word[0], res.Answer)
	assert.Equal(t, 300*time.Millisecond, res.Response)

	_, ok = s.AnswerPattern(p.Word[0].Pattern, testutil.T0)
	assert.False(t, ok, "second answer to one prompt")

	p = next(t, s)
	res, ok = s.AnswerPattern(".-.-.-.-", testutil.T0)
	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Empty(t, res.Answer.Text)
	assert.Equal(t, ".-.-.-.-", res.Answer.Pattern)
	assert.Equal(t, []bool{true, false}, s.record.Stats[p.Word[0].Text].Results)

	next(t, s)
	res, ok = s.AnswerPattern("-...-", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, "=", res.Answer.Text, "a pattern shared with BT decodes to the character")
}

func TestUnlockQueuesIntroduction(t *testing.T) {
	r := seen(listenCharacters, 2)
	testutil.Fill(&r.Course, koch.Window-1)
	s := NewSession(Course{Kind: Listen}, r, 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer(p.Word[0].Text, testutil.T0)

	require.True(t, ok)
	assert.Equal(t, 'U', res.Unlocked)
	assert.Equal(t, Prompt{Word: code.Word{symbol('U')}, Intro: true}, next(t, s))
	assert.Equal(t, 3, s.Course().Level)
}

func TestSessionEndsAfterLength(t *testing.T) {
	s := NewSession(Course{Kind: Read}, seen(listenCharacters, 4), 3, testutil.Rand(1, 2))
	for range 3 {
		p := next(t, s)
		_, ok := s.Answer(p.Word[0].Text, testutil.T0)
		require.True(t, ok)
	}

	_, ok := s.Next()

	assert.False(t, ok)
	assert.True(t, s.done())
}

func TestSessionMaterial(t *testing.T) {
	assert.Equal(t, Characters, NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2)).material)
	assert.Equal(t, Groups, NewSession(Course{Kind: Listen, Material: Groups}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2)).material)
}

func TestScoreCountsAnswers(t *testing.T) {
	t.Run("characters", func(t *testing.T) {
		s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
		p := next(t, s)
		_, ok := s.Answer(p.Word[0].Text, testutil.T0)
		require.True(t, ok)
		next(t, s)
		_, ok = s.Answer("Q", testutil.T0)
		require.True(t, ok)

		right, answered := s.Score()

		assert.Equal(t, 1, right)
		assert.Equal(t, 2, answered)
	})
	t.Run("groups", func(t *testing.T) {
		s := NewSession(Course{Kind: Listen, Material: Groups}, seen(listenCharacters, 2), 50, testutil.Rand(1, 2))
		_, ok := s.AnswerItem(next(t, s).Word.Text())
		require.True(t, ok)

		right, answered := s.Score()

		assert.Equal(t, GroupLength, right)
		assert.Equal(t, GroupLength, answered)
	})
}

func TestSummaryUnlockedComesFromTheSession(t *testing.T) {
	r := seen(listenCharacters, 2)
	testutil.Fill(&r.Course, koch.Window-1)
	s := NewSession(Course{Kind: Listen}, r, 5, testutil.Rand(1, 2))
	p := next(t, s)
	_, ok := s.Answer(p.Word[0].Text, testutil.T0)
	require.True(t, ok)

	assert.Equal(t, []rune{'U'}, s.Summary().Unlocked)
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

func TestWeights(t *testing.T) {
	chars := []rune("KMU")
	stats := map[string]*CharStats{
		"K": {Results: []bool{true, true}, Response: 400 * time.Millisecond},
		"M": {Results: []bool{true, false}, Response: 400 * time.Millisecond},
		"U": {Results: []bool{true, true}, Response: 800 * time.Millisecond},
	}

	w := weights(chars, stats, 'U', nil)

	assert.InDelta(t, 1.0, w[0], 1e-9, "accurate and at the median")
	assert.InDelta(t, 2.0, w[1], 1e-9, "50% errors add 1")
	assert.InDelta(t, 2.0, w[2], 1e-9, "twice the median response adds 1")
}

func TestWeightsDoubleTrailingNewest(t *testing.T) {
	chars := []rune("KMU")
	stats := map[string]*CharStats{
		"K": {Results: []bool{true}},
		"M": {Results: []bool{true}},
	}

	w := weights(chars, stats, 'U', nil)

	assert.InDelta(t, 6.0, w[2], 1e-9, "unseen newest: 1 + 2 for no accuracy, doubled")
}

func TestWeightsBlockThirdRepeat(t *testing.T) {
	w := weights([]rune("KM"), map[string]*CharStats{}, 'M', []rune("KK"))

	assert.Zero(t, w[0])
	assert.Positive(t, w[1])
}

func TestPickFavorsWeakCharacters(t *testing.T) {
	r := seen(listenCharacters, 3)
	r.Stats["M"] = &CharStats{Results: []bool{false, false, false, false}}
	s := NewSession(Course{Kind: Listen}, r, 1, testutil.Rand(1, 2))

	counts := map[rune]int{}
	for range 3000 {
		counts[s.pick()]++
	}

	// Weights K 1, M 3, U 1.
	assert.InDelta(t, 600, counts['K'], 90)
	assert.InDelta(t, 1800, counts['M'], 90)
	assert.InDelta(t, 600, counts['U'], 90)
}

func TestSummary(t *testing.T) {
	s := NewSession(Course{Kind: Listen}, seen(listenCharacters, 3), 4, testutil.Rand(1, 2))
	answers := []struct {
		correct  bool
		response time.Duration
	}{{true, 300 * time.Millisecond}, {true, -100 * time.Millisecond}, {false, 0}, {true, 600 * time.Millisecond}}
	for _, a := range answers {
		p := next(t, s)
		s.Expect(testutil.T0)
		text := p.Word[0].Text
		if !a.correct {
			text = "Q"
		}
		_, ok := s.Answer(text, testutil.T0.Add(a.response))
		require.True(t, ok)
	}

	sum := s.Summary()

	assert.Equal(t, Listen, sum.Kind)
	assert.Equal(t, 4, sum.Answers)
	assert.Equal(t, 3, sum.Correct)
	assert.Equal(t, 300*time.Millisecond, sum.MeanResponse)
	total := 0
	for i, cs := range sum.Chars {
		total += cs.Answers
		if i > 0 {
			assert.Less(t, indexIn(sum.Chars[i-1].Text), indexIn(cs.Text), "course order")
		}
	}
	assert.Equal(t, 4, total)
}

func indexIn(text string) int {
	for i, r := range koch.LCWO {
		if string(r) == text {
			return i
		}
	}
	return -1
}

func TestRecordValidate(t *testing.T) {
	r := NewRecord(koch.LCWO)
	require.NoError(t, r.Validate())

	r.Stats["KM"] = &CharStats{}
	require.Error(t, r.Validate())

	r = NewRecord(koch.LCWO)
	r.Stats["K"] = nil
	require.Error(t, r.Validate())

	r = NewRecord(koch.LCWO)
	r.Course.Level = 99
	require.ErrorIs(t, r.Validate(), koch.ErrProgress)
}

func TestPercentAndLabel(t *testing.T) {
	assert.Equal(t, "-", Percent(0, 0))
	assert.Equal(t, "66%", Percent(2, 3))
	assert.Equal(t, "Listen", Listen.Label())
	assert.Equal(t, "Read", Read.Label())
	assert.Equal(t, "Send", Send.Label())
}

// ask sets the prompt awaiting an answer.
func ask(s *Session, sym code.Symbol) {
	s.current, s.waiting = sym, true
}

func prosignSession(level int) *Session {
	return NewSession(listenProsigns, seen(listenProsigns, level), 5, testutil.Rand(1, 2))
}

func TestNextGivesAProsignsMeaning(t *testing.T) {
	meanings := map[string]string{string(code.AR): "end of message", string(code.SK): "end of contact"}
	s := prosignSession(2)
	for range 5 {
		p := next(t, s)
		assert.Equal(t, meanings[p.Word.Text()], p.Meaning)
		_, ok := s.Answer(p.Word.Text(), testutil.T0)
		require.True(t, ok)
	}
}

func TestAnswerProsign(t *testing.T) {
	ar := code.Symbol{Text: string(code.AR), Pattern: ".-.-."}
	for text, correct := range map[string]bool{"+": true, string(code.AR): true, "K": false} {
		s := prosignSession(2)
		ask(s, ar)
		res, ok := s.Answer(text, testutil.T0)
		require.True(t, ok, text)
		assert.Equal(t, correct, res.Correct, text)
		assert.Equal(t, ar, res.Prompt, text)
	}
}

func TestAnswerName(t *testing.T) {
	ar := code.Symbol{Text: string(code.AR), Pattern: ".-.-."}
	sk := code.Symbol{Text: string(code.SK), Pattern: "...-.-"}
	for letters, want := range map[string]code.Symbol{
		"AR": ar, "ar": ar, "SK": sk,
		"AX": {Text: "AX"}, "a": {Text: "A"}, "S+": {Text: "S+"},
	} {
		s := prosignSession(2)
		ask(s, ar)
		res, ok := s.AnswerName(letters, testutil.T0)
		require.True(t, ok, letters)
		assert.Equal(t, want, res.Answer, letters)
		assert.Equal(t, want == ar, res.Correct, letters)
	}
	for _, letters := range []string{"", "A~", "<AR>"} {
		s := prosignSession(2)
		ask(s, ar)
		_, ok := s.AnswerName(letters, testutil.T0)
		assert.False(t, ok, letters)
		assert.True(t, s.waiting, "a refused answer leaves the prompt waiting: %q", letters)
	}
	s := prosignSession(2)
	_, ok := s.AnswerName("AR", testutil.T0)
	assert.False(t, ok, "before any prompt")
}

func TestAnswerNameCountsAMiss(t *testing.T) {
	s := prosignSession(2)
	ask(s, code.Symbol{Text: string(code.AR), Pattern: ".-.-."})

	_, ok := s.AnswerName("AX", testutil.T0)

	require.True(t, ok)
	assert.Equal(t, []bool{true, false}, s.record.Stats[string(code.AR)].Results)
	assert.Equal(t, []bool{false}, s.record.Course.Recent)
}

func TestAnswerBT(t *testing.T) {
	s := prosignSession(4)
	bt := code.Symbol{Text: string(code.BT), Pattern: "-...-"}
	ask(s, bt)
	res, ok := s.AnswerName("BT", testutil.T0)
	require.True(t, ok)
	assert.True(t, res.Correct)
	ask(s, bt)
	res, ok = s.Answer("=", testutil.T0)
	require.True(t, ok)
	assert.True(t, res.Correct, "= sends BT's pattern")
}

func TestAnswerPatternProsign(t *testing.T) {
	sk := code.Symbol{Text: string(code.SK), Pattern: "...-.-"}
	ar := code.Symbol{Text: string(code.AR), Pattern: ".-.-."}

	s := NewSession(Course{Kind: Send, Material: Prosigns}, seen(listenProsigns, 2), 5, testutil.Rand(1, 2))
	ask(s, sk)
	res, ok := s.AnswerPattern("...-.-", testutil.T0)
	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, sk, res.Answer)

	ask(s, sk)
	res, ok = s.AnswerPattern(".-.-.", testutil.T0)
	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Equal(t, ar, res.Answer, "the course holds AR, so its pattern reads as AR")

	ask(s, sk)
	res, ok = s.AnswerPattern("-...-", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, string(code.BT), res.Answer.Text, "BT is locked at level 2, and its pattern still reads as BT")

	ask(s, sk)
	res, ok = s.AnswerPattern("...", testutil.T0)
	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Equal(t, "S", res.Answer.Text, "S's pattern alone reads as S")

	s = NewSession(Course{Kind: Send}, seen(listenCharacters, 41), 5, testutil.Rand(1, 2))
	ask(s, symbol('K'))
	res, ok = s.AnswerPattern(".-.-.", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, "+", res.Answer.Text, "the character course holds no prosign, so the pattern reads as the character")
	ask(s, symbol('K'))
	res, ok = s.AnswerPattern("...-.-", testutil.T0)
	require.True(t, ok)
	assert.Empty(t, res.Answer.Text, "a prosign with no twin reads as no character")
	assert.Equal(t, "...-.-", res.Answer.Pattern)
}

func TestSessionUnlocksAProsign(t *testing.T) {
	r := seen(listenProsigns, 2)
	testutil.Fill(&r.Course, koch.Window-1)
	s := NewSession(listenProsigns, r, 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer(p.Word[0].Text, testutil.T0)

	require.True(t, ok)
	assert.Equal(t, code.KN, res.Unlocked)
	kn := Prompt{Word: code.Word{{Text: string(code.KN), Pattern: "-.--."}}, Intro: true, Meaning: "go ahead, named station only"}
	assert.Equal(t, kn, next(t, s))
	assert.Equal(t, 3, s.Course().Level)
}
