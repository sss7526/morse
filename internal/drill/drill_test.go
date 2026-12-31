package drill

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/koch/kochtest"
	"github.com/sss7526/morse/internal/testutil"
)

var (
	readCharacters = Course{Skill: Read, Material: Characters}
	sendCharacters = Course{Skill: Send, Material: Characters}
)

// ask sets the prompt awaiting an answer.
func ask(s *Session, sym code.Symbol) {
	s.current, s.waiting = sym, true
}

func prosignSession(level int) *Session {
	return NewSession(listenProsigns, seen(listenProsigns, level), 5, testutil.Rand(1, 2))
}

func TestPromptWordJoinsItsWords(t *testing.T) {
	assert.Equal(t, words("UR599")[0], Prompt{Words: words("UR 599")}.Word())
}

func TestIntroducesUnseenCharacters(t *testing.T) {
	s := NewSession(listenCharacters, newRecord(koch.Order), 5, testutil.Rand(1, 2))

	k := next(t, s)
	m := next(t, s)
	drilled := next(t, s)

	assert.Equal(t, Prompt{Words: []code.Word{{symbol('K')}}, Intro: true}, k)
	assert.Equal(t, Prompt{Words: []code.Word{{symbol('M')}}, Intro: true}, m)
	assert.False(t, drilled.Intro)
	assert.Contains(t, []string{"K", "M"}, drilled.Word()[0].Text)
}

func TestKnowSkipsIntroductionsTheOtherCourseGave(t *testing.T) {
	chars := seen(listenCharacters, 3)
	groups := newRecord(koch.Order)
	groups.Standing.Level = 4
	s := NewSession(Course{Skill: Listen, Material: Groups}, groups, 50, testutil.Rand(1, 2))

	s.Know(chars)

	assert.Equal(t, Prompt{Words: []code.Word{{symbol('R')}}, Intro: true}, next(t, s),
		"K, M and U have answers in the character course")
	assert.False(t, next(t, s).Intro)
}

func TestKnowWithoutAnotherCourseIntroducesEverything(t *testing.T) {
	s := NewSession(Course{Skill: Listen, Material: Groups}, newRecord(koch.Order), 50, testutil.Rand(1, 2))

	s.Know(nil)

	assert.True(t, next(t, s).Intro)
	assert.True(t, next(t, s).Intro)
	assert.False(t, next(t, s).Intro)
}

func TestKnowSeveralRecords(t *testing.T) {
	c := listenPhrases
	s := NewSession(c, NewCourseRecord(c, koch.Order), 50, testutil.Rand(1, 2))
	first, second := newRecord(koch.Order), newRecord(koch.Prosigns)
	for _, r := range phraseOrder {
		if r != 'B' && r != 'Q' {
			first.Stats[r] = &CharStats{Results: []CharResult{{Correct: true}}}
		}
	}
	second.Stats['B'] = &CharStats{Results: []CharResult{{Correct: true}}}

	s.Know(first, nil, second)

	assert.Equal(t, Prompt{Words: words("Q"), Intro: true}, next(t, s))
	assert.False(t, next(t, s).Intro)
}

func TestKnowSkipsTheIntroductionOfAnUnlockedCharacter(t *testing.T) {
	for name, tc := range map[string]struct {
		known int
		intro bool
	}{
		"known":   {known: 3, intro: false},
		"unknown": {known: 2, intro: true},
	} {
		t.Run(name, func(t *testing.T) {
			record := seen(listenCharacters, 2)
			learn(record, koch.Window-1)
			s := NewSession(Course{Skill: Listen, Material: Groups}, record, 50, testutil.Rand(1, 2))
			s.Know(seen(listenCharacters, tc.known))
			sent := next(t, s).Word().Text()

			scored, ok := s.AnswerItem(sent)

			require.True(t, ok)
			assert.Equal(t, 'U', scored.Unlocked)
			assert.Equal(t, tc.intro, next(t, s).Intro)
		})
	}
}

func TestScoreCountsAnswers(t *testing.T) {
	t.Run("characters", func(t *testing.T) {
		s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
		p := next(t, s)
		_, ok := s.Answer(p.Word()[0].Text, testutil.T0)
		require.True(t, ok)
		next(t, s)
		_, ok = s.Answer("Q", testutil.T0)
		require.True(t, ok)

		right, answered := s.Score()

		assert.Equal(t, 1, right)
		assert.Equal(t, 2, answered)
	})
	t.Run("groups", func(t *testing.T) {
		s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 2), 50, testutil.Rand(1, 2))
		_, ok := s.AnswerItem(next(t, s).Word().Text())
		require.True(t, ok)

		right, answered := s.Score()

		assert.Equal(t, groupLength, right)
		assert.Equal(t, groupLength, answered)
	})
}

func TestIntroTakesNoAnswer(t *testing.T) {
	s := NewSession(listenCharacters, newRecord(koch.Order), 5, testutil.Rand(1, 2))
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

	groups := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	next(t, groups)
	groups.intros = []rune{'U'}
	require.True(t, next(t, groups).Intro)
	_, ok = groups.AnswerItem("U")
	assert.False(t, ok, "the intro after an unanswered group takes no answer")
}

func TestNextGivesAProsignsMeaning(t *testing.T) {
	meanings := map[string]string{string(code.AR): "end of message", string(code.SK): "end of contact"}
	s := prosignSession(2)
	for range 5 {
		p := next(t, s)
		assert.Equal(t, meanings[p.Word().Text()], p.Meaning)
		_, ok := s.Answer(p.Word().Text(), testutil.T0)
		require.True(t, ok)
	}
}

func TestAnswerScoresAndTimes(t *testing.T) {
	s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	s.Expect(testutil.T0)

	res, ok := s.Answer(p.Word()[0].Text, testutil.T0.Add(400*time.Millisecond))

	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, p.Word()[0], res.Prompt)
	assert.Equal(t, 400*time.Millisecond, res.Response)
	assert.Zero(t, res.Unlocked)
}

func TestEarlyAnswerHasNegativeResponse(t *testing.T) {
	s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	s.Expect(testutil.T0.Add(time.Second))

	res, ok := s.Answer(p.Word()[0].Text, testutil.T0.Add(700*time.Millisecond))

	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, -300*time.Millisecond, res.Response)
}

func TestAnUntimedSessionRecordsNoResponse(t *testing.T) {
	record := seen(sendCharacters, 2)
	s := NewSession(sendCharacters, record, 5, testutil.Rand(1, 2))
	s.Untimed()
	p := next(t, s)
	s.Expect(testutil.T0)

	res, ok := s.Answer(p.Word()[0].Text, testutil.T0.Add(time.Second))

	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Zero(t, res.Response)
	assert.Equal(t, CharResult{Correct: true}, s.Answered().Results[0].CharResult)
	assert.Zero(t, s.Summary().MeanResponse)
}

func TestWrongAnswer(t *testing.T) {
	s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)
	wrong := "K"
	if p.Word()[0].Text == "K" {
		wrong = "M"
	}

	res, ok := s.Answer(wrong, testutil.T0)

	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Equal(t, wrong, res.Answer.Text)
	assert.Equal(t, []CharResult{{Correct: true}, {}}, s.record.Stats[p.Word()[0].Rune()].Results)
}

func TestAnswerFoldsCaseAndAcceptsLockedCharacters(t *testing.T) {
	s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer("q", testutil.T0)

	require.True(t, ok)
	assert.Equal(t, "Q", res.Answer.Text)
	assert.False(t, res.Correct, "prompt %s", p.Word()[0].Text)
}

func TestAnswerIgnoresNonAnswers(t *testing.T) {
	s := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	_, ok := s.Answer("K", testutil.T0)
	assert.False(t, ok, "before any prompt")

	p := next(t, s)
	for _, text := range []string{"", "KM", "#", " "} {
		_, ok := s.Answer(text, testutil.T0)
		assert.False(t, ok, "text %q", text)
	}

	_, ok = s.Answer(p.Word()[0].Text, testutil.T0)
	require.True(t, ok)
	_, ok = s.Answer(p.Word()[0].Text, testutil.T0)
	assert.False(t, ok, "second answer to one prompt")
	assert.Len(t, s.results, 1)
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
	assert.Equal(t, []CharResult{{Correct: true}, {}}, s.record.Stats[code.AR].Results)
	assert.Equal(t, []bool{false}, s.record.Standing.Recent)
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

func TestAnswerPattern(t *testing.T) {
	s := NewSession(sendCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	_, ok := s.AnswerPattern("-.-", testutil.T0)
	assert.False(t, ok, "before any prompt")

	p := next(t, s)
	s.Expect(testutil.T0)
	res, ok := s.AnswerPattern(p.Word()[0].Pattern, testutil.T0.Add(300*time.Millisecond))
	require.True(t, ok)
	assert.True(t, res.Correct)
	assert.Equal(t, p.Word()[0], res.Answer)
	assert.Equal(t, 300*time.Millisecond, res.Response)

	_, ok = s.AnswerPattern(p.Word()[0].Pattern, testutil.T0)
	assert.False(t, ok, "second answer to one prompt")

	p = next(t, s)
	res, ok = s.AnswerPattern(".-.-.-.-", testutil.T0)
	require.True(t, ok)
	assert.False(t, res.Correct)
	assert.Empty(t, res.Answer.Text)
	assert.Equal(t, ".-.-.-.-", res.Answer.Pattern)
	assert.Equal(t, []CharResult{{Correct: true}, {}}, s.record.Stats[p.Word()[0].Rune()].Results)

	next(t, s)
	res, ok = s.AnswerPattern("-...-", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, "=", res.Answer.Text, "a pattern shared with BT decodes to the character")
}

func TestAnswerPatternProsign(t *testing.T) {
	sk := code.Symbol{Text: string(code.SK), Pattern: "...-.-"}
	ar := code.Symbol{Text: string(code.AR), Pattern: ".-.-."}

	s := NewSession(Course{Skill: Send, Material: Prosigns}, seen(listenProsigns, 2), 5, testutil.Rand(1, 2))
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

	s = NewSession(sendCharacters, seen(listenCharacters, 41), 5, testutil.Rand(1, 2))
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

func TestMissScoresAPromptWithNoAnswer(t *testing.T) {
	record := seen(listenCharacters, 2)
	s := NewSession(listenCharacters, record, 5, testutil.Rand(1, 2))
	_, ok := s.Miss(testutil.T0)
	assert.False(t, ok, "no prompt yet")
	p := next(t, s)
	s.Expect(testutil.T0)
	prompt := p.Word()[0]

	res, ok := s.Miss(testutil.T0.Add(3 * time.Second))

	require.True(t, ok)
	assert.Equal(t, Result{Prompt: prompt, Response: 3 * time.Second}, res)
	assert.Equal(t, Answered{Level: 2, Next: 2, Sent: prompt.Text, Answers: []bool{false}, Results: []Sent{{Char: prompt.Rune()}}}, s.Answered(),
		"it took no other character's place")
	assert.Empty(t, record.Mixed)
	results := record.Stats[prompt.Rune()].Results
	assert.Equal(t, CharResult{}, results[len(results)-1], "it counts against the character")

	_, ok = s.Miss(testutil.T0)
	assert.False(t, ok, "the prompt is over")
	_, ok = s.Answer(prompt.Text, testutil.T0)
	assert.False(t, ok)
	right, answered := s.Score()
	assert.Equal(t, []int{0, 1}, []int{right, answered})
	assert.Equal(t, 1, s.Summary().Late)
}

func TestMissesHoldTheLevel(t *testing.T) {
	record := seen(listenCharacters, 2)
	s := NewSession(listenCharacters, record, 200, testutil.Rand(1, 2))
	for i := range 200 {
		p := next(t, s)
		var ok bool
		if i%5 == 0 {
			_, ok = s.Miss(testutil.T0)
		} else {
			_, ok = s.Answer(p.Word()[0].Text, testutil.T0)
		}
		require.True(t, ok)
	}
	right, answered := s.Score()
	assert.Equal(t, []int{160, 200}, []int{right, answered})
	assert.Equal(t, 2, record.Standing.Level, "one miss in five is under the 90%")
}

func TestSessionEndsAfterLength(t *testing.T) {
	s := NewSession(readCharacters, seen(listenCharacters, 4), 3, testutil.Rand(1, 2))
	for range 3 {
		p := next(t, s)
		_, ok := s.Answer(p.Word()[0].Text, testutil.T0)
		require.True(t, ok)
	}

	_, ok := s.Next()

	assert.False(t, ok)
	assert.True(t, s.done())
}

func TestUnlockQueuesIntroduction(t *testing.T) {
	r := seen(listenCharacters, 2)
	learn(r, koch.Window-1)
	s := NewSession(listenCharacters, r, 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer(p.Word()[0].Text, testutil.T0)

	require.True(t, ok)
	assert.Equal(t, 'U', res.Unlocked)
	assert.Equal(t, Prompt{Words: []code.Word{{symbol('U')}}, Intro: true}, next(t, s))
	assert.Equal(t, 3, s.Standing().Level)
}

func TestUnlockSkipsTheIntroductionOfACharacterTheCourseHasAnswersFor(t *testing.T) {
	r := seen(listenCharacters, 2)
	learn(r, koch.Window-1)
	r.Stats['U'] = &CharStats{Results: []CharResult{{Correct: true}}}
	s := NewSession(listenCharacters, r, 5, testutil.Rand(1, 2))

	res, ok := s.Answer(next(t, s).Word().Text(), testutil.T0)

	require.True(t, ok)
	require.Equal(t, 'U', res.Unlocked)
	assert.False(t, next(t, s).Intro, "an earlier order of the course unlocked U sooner")
}

func TestUnlockWaitsForTheNewestCharacter(t *testing.T) {
	r := seen(listenCharacters, 2)
	kochtest.Fill(&r.Standing, koch.Window)
	r.Stats['M'] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, NewestNeeds-1)}
	s := NewSession(listenCharacters, r, 100, testutil.Rand(1, 2))

	ask(s, symbol('K'))
	res, ok := s.Answer("K", testutil.T0)
	require.True(t, ok)
	require.Zero(t, res.Unlocked, "a right K says nothing about M")

	ask(s, symbol('M'))
	res, ok = s.Answer("M", testutil.T0)
	require.True(t, ok)
	assert.Equal(t, 'U', res.Unlocked)
}

func TestSessionUnlocksAProsign(t *testing.T) {
	r := seen(listenProsigns, 2)
	learn(r, koch.Window-1)
	s := NewSession(listenProsigns, r, 5, testutil.Rand(1, 2))
	p := next(t, s)

	res, ok := s.Answer(p.Word()[0].Text, testutil.T0)

	require.True(t, ok)
	assert.Equal(t, code.KN, res.Unlocked)
	kn := Prompt{Words: []code.Word{{{Text: string(code.KN), Pattern: "-.--."}}}, Intro: true, Meaning: "go ahead, named station only"}
	assert.Equal(t, kn, next(t, s))
	assert.Equal(t, 3, s.Standing().Level)
}

func TestAnswersFollowTheMaterial(t *testing.T) {
	chars := NewSession(listenCharacters, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p := next(t, chars)
	_, ok := chars.AnswerItem(p.Word().Text())
	assert.False(t, ok, "a character takes no typed item")
	_, ok = chars.AnswerKeyed(p.Word().Patterns())
	assert.False(t, ok, "a character takes no keyed item")

	groups := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 2), 5, testutil.Rand(1, 2))
	p = next(t, groups)
	_, ok = groups.Answer(p.Word()[0].Text, testutil.T0)
	assert.False(t, ok, "a group takes no character")
	_, ok = groups.AnswerPattern(p.Word()[0].Pattern, testutil.T0)
	assert.False(t, ok, "a group takes no keyed character")
	assert.Empty(t, chars.results)
	assert.Empty(t, groups.results)
}

func TestAnsweredDescribesTheLastPrompt(t *testing.T) {
	record := seen(listenCharacters, 3)
	s := NewSession(listenCharacters, record, 50, testutil.Rand(1, 2))
	assert.Equal(t, Answered{}, s.Answered())

	ask(s, symbol('K'))
	s.Expect(testutil.T0)
	s.Answer("k", testutil.T0.Add(420*time.Millisecond))
	assert.Equal(t, Answered{
		Level: 3, Next: 3, Sent: "K", Text: "K", Answers: []bool{true},
		Results: []Sent{{Char: 'K', Correct: true, Response: 420 * time.Millisecond}},
	}, s.Answered())

	ask(s, symbol('M'))
	s.AnswerPattern("......-", testutil.T0)
	assert.Equal(t, Answered{
		Level: 3, Next: 3, Sent: "M", Text: "#", Answers: []bool{false}, Results: []Sent{{Char: 'M', Mistaken: code.Unreadable}},
	}, s.Answered())
}

func TestAnsweredNamesTheMistakenCharacter(t *testing.T) {
	ar := code.Symbol{Text: string(code.AR), Pattern: ".-.-."}
	for letters, want := range map[string]rune{"AR": 0, "+": 0, "SK": code.SK, "A": 'A', "AX": code.Unreadable} {
		s := prosignSession(2)
		ask(s, ar)
		if letters == "+" {
			s.Answer(letters, testutil.T0)
		} else {
			s.AnswerName(letters, testutil.T0)
		}
		assert.Equal(t, []rune{want}, mistaken(s.Answered()), letters)
	}
}

func TestAnsweredGivesTheLevelsAroundAnUnlock(t *testing.T) {
	record := seen(listenCharacters, 3)
	learn(record, koch.Window-1)
	s := NewSession(listenCharacters, record, 50, testutil.Rand(1, 2))
	ask(s, symbol('K'))

	res, ok := s.Answer("K", testutil.T0)

	require.True(t, ok)
	require.NotZero(t, res.Unlocked)
	assert.Equal(t, 3, s.Answered().Level)
	assert.Equal(t, 4, s.Answered().Next)
}
