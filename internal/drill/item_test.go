package drill

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

var sendWords = Course{Skill: Send, Material: Words}

// setItem replaces the item awaiting an answer.
func setItem(s *Session, text string) { s.item = words(text) }

func TestWordAnswerRefusesLongAnswers(t *testing.T) {
	s := NewSession(listenWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")

	_, ok := s.AnswerItem(strings.Repeat("M", maxWholeTyped+1))
	assert.False(t, ok)
	assert.Empty(t, s.Standing().Recent)

	_, ok = s.AnswerItem(strings.Repeat("M", maxWholeTyped))
	assert.True(t, ok)
}

func TestAnswerGroupRefusesBadAnswers(t *testing.T) {
	s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 2), 50, testutil.Rand(1, 2))

	_, ok := s.AnswerItem("KMKMK")
	assert.False(t, ok, "no group drawn yet")

	next(t, s)
	for _, typed := range []string{"KMKMKM", "KM#"} {
		_, ok := s.AnswerItem(typed)
		assert.False(t, ok, typed)
	}
	assert.Empty(t, s.results)

	_, ok = s.AnswerItem("KMKMK")
	assert.True(t, ok)
	_, ok = s.AnswerItem("KMKMK")
	assert.False(t, ok, "the group was already answered")
}

func TestAnswerGroupRecordsEachSentCharacter(t *testing.T) {
	record := seen(listenCharacters, 2)
	record.Stats['K'].Results[0].Response = 300 * time.Millisecond
	s := NewSession(Course{Skill: Listen, Material: Groups}, record, 50, testutil.Rand(1, 2))
	next(t, s)
	const sent = "KMKMK"
	setItem(s, sent)

	scored, ok := s.AnswerItem("kmmk")

	require.True(t, ok)
	right, asked := scored.Score()
	assert.Equal(t, 4, right)
	assert.Equal(t, groupLength, asked)
	assert.False(t, scored.Full())
	assert.Equal(t, "KK MM K_ MM KK", columns(scored.Pairs), "the missed character has no answer")
	assert.Len(t, record.Standing.Recent, groupLength)
	assert.Equal(t, 300*time.Millisecond, record.Stats['K'].response(), "group answers leave response times alone")
	answers := 0
	for _, r := range "KM" {
		answers += len(record.Stats[r].Results) - 1
	}
	assert.Equal(t, groupLength, answers)
	assert.Len(t, s.results, groupLength)
}

func TestAnswerGroupCountsFullGroups(t *testing.T) {
	s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 2), 10, testutil.Rand(1, 2))

	scored, ok := s.AnswerItem(next(t, s).Word().Text())
	require.True(t, ok)
	assert.True(t, scored.Full())
	next(t, s)
	_, ok = s.AnswerItem("")
	require.True(t, ok)

	sum := s.Summary()
	assert.Equal(t, 2, sum.Items)
	assert.Equal(t, 1, sum.FullItems)
	assert.Equal(t, 10, sum.Answers)
	assert.Equal(t, 5, sum.Correct)
}

func TestGroupSessionRunsTheFewestGroupsThatReachItsLength(t *testing.T) {
	for _, tt := range []struct{ length, groups int }{{50, 10}, {5, 1}, {12, 3}} {
		s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 4), tt.length, testutil.Rand(1, 2))
		groups := 0
		for {
			p, ok := s.Next()
			if !ok {
				break
			}
			if p.Intro {
				continue
			}
			groups++
			_, ok = s.AnswerItem(p.Word().Text())
			require.True(t, ok)
		}
		assert.Equal(t, tt.groups, groups, "length %d", tt.length)
		assert.True(t, s.done())
		assert.Len(t, s.results, tt.groups*groupLength)
	}
}

func TestGroupUnlocksAfterItsLastCharacter(t *testing.T) {
	record := seen(listenCharacters, 2)
	learn(record, koch.Window-2)
	s := NewSession(Course{Skill: Listen, Material: Groups}, record, 50, testutil.Rand(1, 2))
	sent := next(t, s).Word().Text()

	scored, ok := s.AnswerItem(sent)

	require.True(t, ok)
	assert.Equal(t, 'U', scored.Unlocked)
	assert.Empty(t, record.Standing.Recent, "no answer from the old level counts toward the new one")
	intro := next(t, s)
	assert.Equal(t, Prompt{Words: []code.Word{{symbol('U')}}, Intro: true}, intro)
	assert.Equal(t, []rune{'U'}, s.Summary().Unlocked)
}

func TestWordAnswerCountsOneAnswer(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(listenWords, record, 50, testutil.Rand(1, 2))

	scored, ok := s.AnswerItem(next(t, s).Word().Text())
	require.True(t, ok)
	assert.True(t, scored.Full())
	next(t, s)
	_, ok = s.AnswerItem("Q")
	require.True(t, ok)

	assert.Equal(t, []bool{true, false}, record.Standing.Recent)
	right, answered := s.Score()
	assert.Equal(t, 1, right)
	assert.Equal(t, 2, answered)
}

func TestWordAnswerUpdatesLetterAccuracy(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(listenWords, record, 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")

	scored, ok := s.AnswerItem("MAKS")

	require.True(t, ok)
	assert.False(t, scored.Full())
	letters, _ := scored.Score()
	assert.Equal(t, 3, letters)
	right := CharResult{Correct: true}
	for letter, want := range map[rune][]CharResult{
		'M': {right, right}, 'A': {right, right}, 'K': {right, right}, 'E': {right, {}}, 'S': {right},
	} {
		assert.Equal(t, want, record.Stats[letter].Results, string(letter))
	}
	assert.Equal(t, []bool{false}, record.Standing.Recent, "the word is one answer")
	assert.Len(t, s.results, 4, "one result per sent letter")
}

func TestWordAnswerWithAnExtraLetterIsWrong(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(listenWords, record, 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")

	scored, ok := s.AnswerItem("MAKES")

	require.True(t, ok)
	assert.False(t, scored.Full())
	assert.Equal(t, []bool{false}, record.Standing.Recent)
}

func TestAnswerItemCountsEachWord(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(listenWords, record, 50, testutil.Rand(1, 2))
	setItem(s, "MAKE NAME SEA")

	scored, ok := s.AnswerItem("MAKENAMSEA")

	require.True(t, ok)
	assert.False(t, scored.Full())
	assert.Equal(t, []bool{true, false, true}, scored.Words)
	assert.Equal(t, []bool{true, false, true}, record.Standing.Recent)
	assert.Equal(t, []bool{true, false, true}, s.Answered().Answers)
	assert.Equal(t, "MAKE NAME SEA", s.Answered().Sent)
	sum := s.Summary()
	assert.Equal(t, 3, sum.Answers)
	assert.Equal(t, 2, sum.Correct)
	assert.Equal(t, 1, sum.Items)
	assert.Zero(t, sum.FullItems)
}

func TestAnswerItemReadsThroughTheCourse(t *testing.T) {
	s := NewSession(listenProsigns, seen(listenProsigns, 3), 50, testutil.Rand(1, 2))
	s.item = []code.Word{{symbol(code.AR)}}

	scored, ok := s.AnswerItem("+")

	require.True(t, ok)
	assert.Equal(t, []Pair{{Sent: code.AR, Typed: code.AR}}, scored.Pairs)
}

func TestAnswerItemReadsAWordThatNamesAProsign(t *testing.T) {
	s := NewSession(listenWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(s, "AS")

	scored, ok := s.AnswerItem("AS")

	require.True(t, ok)
	assert.True(t, scored.Full(), "the words course holds no prosign AS")

	setItem(s, "A")
	scored, ok = s.AnswerItem("AS")
	require.True(t, ok)
	assert.Equal(t, []Pair{{Sent: 'A', Typed: 'A'}, {Typed: 'S'}}, scored.Pairs)
}

func TestWordUnlockIntroducesTheLetter(t *testing.T) {
	for name, tc := range map[string]struct {
		known int
		intro bool
	}{
		"known":   {known: 9, intro: false},
		"unknown": {known: 8, intro: true},
	} {
		t.Run(name, func(t *testing.T) {
			record := seen(listenWords, 8)
			learn(record, koch.Window-1)
			s := NewSession(listenWords, record, 50, testutil.Rand(1, 2))
			s.Know(seen(listenCharacters, tc.known))

			scored, ok := s.AnswerItem(next(t, s).Word().Text())

			require.True(t, ok)
			assert.Equal(t, 'P', scored.Unlocked)
			assert.Equal(t, 9, s.Standing().Level)
			p := next(t, s)
			if tc.intro {
				assert.Equal(t, Prompt{Words: []code.Word{{symbol('P')}}, Intro: true}, p)
			} else {
				assert.False(t, p.Intro)
			}
		})
	}
}

func TestWordSummaryCountsWords(t *testing.T) {
	s := NewSession(listenWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")
	_, ok := s.AnswerItem("MAKE")
	require.True(t, ok)
	setItem(s, "NAME")
	_, ok = s.AnswerItem("NAM")
	require.True(t, ok)

	sum := s.Summary()

	assert.Equal(t, 2, sum.Answers)
	assert.Equal(t, 1, sum.Correct)
	assert.Equal(t, 2, sum.Items)
	assert.Equal(t, 1, sum.FullItems)
	letters := 0
	for _, cs := range sum.Chars {
		letters += cs.Answers
	}
	assert.Equal(t, 8, letters, "one row entry per sent letter")
}

func TestAnswerKeyedScoresAWord(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(sendWords, record, 50, testutil.Rand(1, 2))
	_, ok := s.AnswerKeyed([]string{"--"})
	assert.False(t, ok, "no word drawn yet")

	next(t, s)
	setItem(s, "MAKE")
	scored, ok := s.AnswerKeyed([]string{"--", ".-", "-.-", "."})

	require.True(t, ok)
	assert.True(t, scored.Full())
	assert.Equal(t, []bool{true}, record.Standing.Recent, "the word is one answer")
	_, ok = s.AnswerKeyed([]string{"--"})
	assert.False(t, ok, "the word was already answered")
}

func TestAnswerKeyedUnreadablePattern(t *testing.T) {
	record := seen(listenWords, 8)
	s := NewSession(sendWords, record, 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")

	scored, ok := s.AnswerKeyed([]string{"--", "........", "-.-", "."})

	require.True(t, ok)
	assert.False(t, scored.Full())
	assert.Equal(t, "MM A� KK EE", columns(scored.Pairs), "the unreadable pattern lines up with A")
	assert.Equal(t, []CharResult{{Correct: true}, {}}, record.Stats['A'].Results)
}

func TestAnswerKeyedTakesAnyLength(t *testing.T) {
	s := NewSession(sendWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")
	keyed := make([]string, maxWholeTyped+4)
	for i := range keyed {
		keyed[i] = "--"
	}

	scored, ok := s.AnswerKeyed(keyed)
	require.True(t, ok)
	assert.False(t, scored.Full())
}

func TestAnswerKeyedGroupCountsEachCharacter(t *testing.T) {
	record := seen(listenCharacters, 2)
	s := NewSession(Course{Skill: Send, Material: Groups}, record, 50, testutil.Rand(1, 2))
	next(t, s)
	setItem(s, "KMKMK")

	scored, ok := s.AnswerKeyed([]string{"-.-", "--", "-.-", "-.-", "-.-"})

	require.True(t, ok)
	right, _ := scored.Score()
	assert.Equal(t, 4, right)
	assert.Len(t, record.Standing.Recent, groupLength, "each character is one answer")
}

func TestSurplusCharactersOfAKeyedGroupAreWrongAnswers(t *testing.T) {
	const k, m, e = "-.-", "--", "."
	for name, tt := range map[string]struct {
		keyed          []string
		right, answers int
	}{
		"one before the group": {[]string{e, k, m, k, m, k}, 5, 6},
		"one inside it":        {[]string{k, m, e, k, m, k}, 5, 6},
		"one after it":         {[]string{k, m, k, m, k, e}, 5, 6},
		"three":                {[]string{e, e, k, m, k, m, k, e}, 5, 8},
		"an unreadable one":    {[]string{"........", k, m, k, m, k}, 5, 6},
		"beside a wrong one":   {[]string{e, k, m, k, m, e}, 4, 6},
		"beside a missed one":  {[]string{e, k, m, k, m}, 4, 5},
	} {
		t.Run(name, func(t *testing.T) {
			record := seen(listenCharacters, 2)
			s := NewSession(Course{Skill: Send, Material: Groups}, record, 50, testutil.Rand(1, 2))
			next(t, s)
			setItem(s, "KMKMK")

			scored, ok := s.AnswerKeyed(tt.keyed)

			require.True(t, ok)
			right, answers := scored.Score()
			assert.Equal(t, []int{tt.right, tt.answers}, []int{right, answers})
			right, answers = s.Score()
			assert.Equal(t, []int{tt.right, tt.answers}, []int{right, answers}, "the session counts the same")
			assert.Len(t, record.Standing.Recent, tt.answers, "and so does the course")
			assert.Len(t, s.Answered().Answers, tt.answers)
			assert.Len(t, s.Answered().Results, groupLength, "a surplus character counts against no character")
			assert.False(t, scored.Full())
		})
	}
}

func TestKeyedText(t *testing.T) {
	prosigns := NewSession(Course{Skill: Send, Material: Prosigns}, seen(listenProsigns, 3), 50, testutil.Rand(1, 2))
	assert.Equal(t, []rune{code.KN, code.Unreadable}, prosigns.KeyedText([]string{"-.--.", "......-"}))

	inWords := NewSession(sendWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	assert.Equal(t, []rune{'(', 'K'}, inWords.KeyedText([]string{"-.--.", "-.-"}), "the words course holds no KN")
}

func TestNextGroupDrawsFromTheUnlockedSet(t *testing.T) {
	s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 6), 500, testutil.Rand(1, 2))
	unlocked := string(s.Standing().Characters())

	var stream []rune
	for range 100 {
		p := next(t, s)
		assert.False(t, p.Intro)
		require.Len(t, p.Word(), groupLength)
		for _, sym := range p.Word() {
			assert.Contains(t, unlocked, sym.Text)
			stream = append(stream, sym.Rune())
		}
		_, ok := s.AnswerItem("")
		require.True(t, ok)
	}

	for i := 2; i < len(stream); i++ {
		assert.False(t, stream[i] == stream[i-1] && stream[i] == stream[i-2],
			"%c three times in a row at %d, across groups of %d", stream[i], i, groupLength)
	}
}

func TestNextGroupFavorsWeakCharacters(t *testing.T) {
	record := seen(listenCharacters, 4)
	record.Stats['U'].Results = make([]CharResult, HistoryLength)
	s := NewSession(Course{Skill: Listen, Material: Groups}, record, 5000, testutil.Rand(1, 2))

	counts := map[rune]int{}
	for range 200 {
		for _, sym := range next(t, s).Word() {
			counts[sym.Rune()]++
		}
	}

	assert.Greater(t, counts['U'], counts['K'])
}

func TestVocabularySessionDrawsItsItems(t *testing.T) {
	for _, m := range []Material{QCodes, Abbreviations} {
		c := Course{Skill: Listen, Material: m}
		s := NewSession(c, seen(c, m.startLevel(koch.Order)), 20, testutil.Rand(1, 2))
		for range 20 {
			p, ok := s.Next()
			require.True(t, ok, m)
			require.False(t, p.Intro, m)
			text := p.Word().Text()
			if text == "M" {
				assert.Empty(t, p.Meaning, "%s has no item holding M at its start level, so M comes alone", m)
			} else {
				assert.NotEmpty(t, p.Meaning, "%s draws %q with its meaning", m, text)
			}
			_, ok = s.AnswerItem(text)
			require.True(t, ok)
		}
	}
}

func TestWordSessionDrawsSpellableWords(t *testing.T) {
	s := NewSession(listenWords, seen(listenWords, 8), 500, testutil.Rand(1, 2))
	assert.Equal(t, content.Words, Words.source())
	for range 200 {
		assert.Regexp(t, `^[KMURESNA]+$`, next(t, s).Word().Text())
	}
}

func TestCallsignSessionDrawsCallsigns(t *testing.T) {
	course := Course{Skill: Listen, Material: Callsigns}
	record := seen(course, Callsigns.startLevel(koch.Order))
	s := NewSession(course, record, 500, testutil.Rand(1, 2))
	for range 200 {
		call := next(t, s).Word().Text()

		assert.Regexp(t, `^[KMURESNAPTLWIJZFOYVG]{1,2}5[KMURESNAPTLWIJZFOYVG]{1,3}$`, call)
	}
}

func TestWordSessionIntroducesItsLettersFirst(t *testing.T) {
	record := NewCourseRecord(listenWords, koch.Order)
	s := NewSession(listenWords, record, 5, testutil.Rand(1, 2))

	for _, r := range record.Standing.Characters() {
		assert.Equal(t, Prompt{Words: []code.Word{{symbol(r)}}, Intro: true}, next(t, s))
	}
	assert.False(t, next(t, s).Intro)
}

func TestWordSessionRarelyRepeatsAnItem(t *testing.T) {
	record := seen(listenWords, 26)
	record.Standing.Order, record.Standing.Level = "KMURESNAPTLWIJZ", 15
	record.Stats['Z'] = &CharStats{Results: []CharResult{{}, {}, {}, {}}}
	s := NewSession(listenWords, record, 5000, testutil.Rand(1, 2))
	last, repeats := "", 0
	for range 2000 {
		w := next(t, s).Word().Text()
		if w == last {
			repeats++
		}
		last = w
	}

	assert.Less(t, repeats, 20, "these letters spell only REALIZE and SIZE for a weak Z; one draw per item repeats about 50 times")
}

func TestWordSessionFavorsWeakLetters(t *testing.T) {
	record := seen(listenWords, 17)
	record.Stats['J'] = &CharStats{Results: []CharResult{{}, {}, {}, {}}}
	s := NewSession(listenWords, record, 1000, testutil.Rand(1, 2))
	holding := 0
	for range 500 {
		if strings.ContainsRune(next(t, s).Word().Text(), 'J') {
			holding++
		}
	}

	assert.Greater(t, holding, 100, "J words are 11 of the 578 the letters spell")
}

func TestWordSessionBelowItsStartLevelPlaysACharacter(t *testing.T) {
	s := NewSession(listenWords, seen(listenWords, 2), 50, testutil.Rand(1, 2))

	assert.Regexp(t, `^[KM]$`, next(t, s).Word().Text(), "K and M spell no word")
}

func TestAnsweredDescribesAnItem(t *testing.T) {
	results := []Sent{{Char: 'M', Correct: true}, {Char: 'A', Correct: true}, {Char: 'K', Correct: true}, {Char: 'E', Mistaken: 'S'}}

	word := NewSession(listenWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(word, "MAKE")
	word.AnswerItem("MAKS")
	assert.Equal(t, Answered{Level: 8, Next: 8, Sent: "MAKE", Text: "MAKS", Answers: []bool{false}, Results: results}, word.Answered())

	group := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 8), 50, testutil.Rand(1, 2))
	setItem(group, "MAKE")
	group.AnswerItem("MAKS")
	assert.Equal(t, []bool{true, true, true, false}, group.Answered().Answers, "a group counts each character")
}

func TestAnsweredNamesWhatStandsInForAnItemsCharacters(t *testing.T) {
	for typed, want := range map[string][]rune{
		"KMRSU":  {0, 0, 0, 0, 0},
		"KMRXU":  {0, 0, 0, 'X', 0},
		"KMSU":   {0, 0, 0, 0, 0},
		"KXMRSU": nil, // Longer than a group.
	} {
		s := NewSession(Course{Skill: Listen, Material: Groups}, seen(listenCharacters, 8), 50, testutil.Rand(1, 2))
		setItem(s, "KMRSU")
		s.AnswerItem(typed)
		assert.Equal(t, want, mistaken(s.Answered()), typed)
	}

	s := NewSession(listenWords, seen(listenWords, 8), 50, testutil.Rand(1, 2))
	setItem(s, "MAKE")
	s.AnswerItem("XMAKE")
	assert.Equal(t, []rune{0, 0, 0, 0}, mistaken(s.Answered()), "an extra character stands in for none")

	setItem(s, "MAKE")
	s.AnswerKeyed([]string{"--", ".-", "......-", "."})
	assert.Equal(t, []rune{0, 0, code.Unreadable, 0}, mistaken(s.Answered()))
}

func TestPairWords(t *testing.T) {
	pairs := []Pair{{Typed: 'E'}, {Sent: 'T', Typed: 'T'}, {Sent: 'U'}, {Typed: 'E'}, {Sent: 'K', Typed: 'K'}, {Typed: 'E'}}

	assert.Equal(t, []int{0, 0, 0, 0, 1, 1}, PairWords(pairs, words("TU K")))
}

func TestWordResults(t *testing.T) {
	sent := words("UR RST 599 599")
	for typed, want := range map[string][]bool{
		"URRST599599":  {true, true, true, true},
		"URXRST599559": {false, true, true, false},
		"RST599599":    {false, false, true, true},
		"XURRST599599": {false, true, true, true},
		"":             {false, false, false, false},
	} {
		pairs := align([]rune("URRST599599"), []rune(typed))
		assert.Equal(t, want, wordResults(pairs, sent), typed)
	}
}

func TestWords(t *testing.T) {
	assert.Equal(t, []code.Word{{symbol('U'), symbol('R')}, {symbol('5')}}, words("UR 5"))
	assert.Empty(t, words(""))
}
