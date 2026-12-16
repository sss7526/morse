package drill

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

// columns writes an alignment as sent/typed pairs, with _ for an empty side.
func columns(pairs []Pair) string {
	side := func(r rune) string {
		if r == 0 {
			return "_"
		}
		return string(r)
	}
	cols := make([]string, len(pairs))
	for i, p := range pairs {
		cols[i] = side(p.Sent) + side(p.Typed)
	}
	return strings.Join(cols, " ")
}

func TestAlign(t *testing.T) {
	tests := []struct {
		name  string
		typed string
		want  string
	}{
		{"exact copy", "KMRSU", "KK MM RR SS UU"},
		{"missed character", "KMSU", "KK MM R_ SS UU"},
		{"wrong character", "KMRXU", "KK MM RR SX UU"},
		{"swapped pair takes the alignment with more matches", "KMSRU", "KK MM R_ SS _R UU"},
		{"extra character beside a missed one", "KXMRS", "KK _X MM RR SS U_"},
		{"two wrong characters", "KMEEU", "KK MM RE SE UU"},
		{"empty answer", "", "K_ M_ R_ S_ U_"},
		{"first character missed", "MRSU", "K_ MM RR SS UU"},
		{"last character missed", "KMRS", "KK MM RR SS U_"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, columns(Align([]rune("KMRSU"), []rune(tt.typed))))
		})
	}
}

func TestAlignBreaksTies(t *testing.T) {
	// K wrong and M missed ties with K missed and M wrong.
	assert.Equal(t, "KE M_", columns(Align([]rune("KM"), []rune("E"))), "a wrong character goes before a missed one")
	// K missed and typed after M ties with M typed before K and M missed.
	assert.Equal(t, "K_ MM _K", columns(Align([]rune("KM"), []rune("MK"))), "a missed character goes before an extra one")
	assert.Equal(t, "KM", columns(Align([]rune("K"), []rune("M"))), "one wrong character costs less than a missed and an extra one")
}

// setGroup replaces the group awaiting an answer.
func setGroup(s *Session, text string) {
	s.item = nil
	for _, r := range text {
		s.item = append(s.item, symbol(r))
	}
}

func nextGroup(t *testing.T, s *Session) ItemPrompt {
	t.Helper()
	p, ok := s.NextItem()
	require.True(t, ok)
	return p
}

func groupText(p ItemPrompt) string {
	var b strings.Builder
	for _, sym := range p.Symbols {
		b.WriteString(sym.Text)
	}
	return b.String()
}

func TestNextGroupDrawsFromTheUnlockedSet(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, seenRecord(6), 500, seeded())
	unlocked := string(s.Course().Characters())

	var stream []rune
	for range 100 {
		p := nextGroup(t, s)
		assert.False(t, p.Intro)
		require.Len(t, p.Symbols, GroupLength)
		for _, sym := range p.Symbols {
			assert.Contains(t, unlocked, sym.Text)
			stream = append(stream, []rune(sym.Text)[0])
		}
		_, ok := s.AnswerItem("")
		require.True(t, ok)
	}

	for i := 2; i < len(stream); i++ {
		assert.False(t, stream[i] == stream[i-1] && stream[i] == stream[i-2],
			"%c three times in a row at %d, across groups of %d", stream[i], i, GroupLength)
	}
}

func TestNextGroupIntroducesUnseenCharactersFirst(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, NewRecord(koch.LCWO), 50, seeded())

	k := nextGroup(t, s)
	m := nextGroup(t, s)
	group := nextGroup(t, s)

	assert.Equal(t, ItemPrompt{Symbols: []code.Symbol{symbol('K')}, Intro: true}, k)
	assert.Equal(t, ItemPrompt{Symbols: []code.Symbol{symbol('M')}, Intro: true}, m)
	assert.False(t, group.Intro)
	_, ok := s.AnswerItem("K")
	assert.True(t, ok)
}

func TestIntroGroupTakesNoAnswer(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, NewRecord(koch.LCWO), 50, seeded())
	nextGroup(t, s)

	_, ok := s.AnswerItem("K")

	assert.False(t, ok)
	assert.Empty(t, s.Results())
}

func TestAnswerGroupRecordsEachSentCharacter(t *testing.T) {
	record := seenRecord(2)
	record.Stats["K"].Response = 300 * time.Millisecond
	s := NewSession(Course{Kind: Listen, Material: Groups}, record, 50, seeded())
	nextGroup(t, s)
	const sent = "KMKMK"
	setGroup(s, sent)

	g, ok := s.AnswerItem("kmmk")

	require.True(t, ok)
	require.Len(t, g.Results, GroupLength)
	assert.Equal(t, 4, g.Correct())
	assert.False(t, g.Full())
	for i, res := range g.Results {
		assert.Equal(t, sent[i:i+1], res.Prompt.Text)
		assert.Equal(t, i != 2, res.Correct, "character %d", i)
		assert.Zero(t, res.Response)
	}
	assert.Empty(t, g.Results[2].Answer.Text, "the missed character has no answer")
	assert.Len(t, record.Course.Recent, GroupLength)
	assert.Equal(t, 300*time.Millisecond, record.Stats["K"].Response, "group answers leave response times alone")
	answers := 0
	for _, r := range "KM" {
		answers += len(record.Stats[string(r)].Results) - 1
	}
	assert.Equal(t, GroupLength, answers)
	assert.Len(t, s.Results(), GroupLength)
}

func TestAnswerGroupRefusesBadAnswers(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, seenRecord(2), 50, seeded())

	_, ok := s.AnswerItem("KMKMK")
	assert.False(t, ok, "no group drawn yet")

	nextGroup(t, s)
	for _, typed := range []string{"KMKMKM", "KM#"} {
		_, ok := s.AnswerItem(typed)
		assert.False(t, ok, typed)
	}
	assert.Empty(t, s.Results())

	_, ok = s.AnswerItem("KMKMK")
	assert.True(t, ok)
	_, ok = s.AnswerItem("KMKMK")
	assert.False(t, ok, "the group was already answered")
}

func TestAnswerGroupCountsFullGroups(t *testing.T) {
	s := NewSession(Course{Kind: Listen, Material: Groups}, seenRecord(2), 10, seeded())

	g, ok := s.AnswerItem(groupText(nextGroup(t, s)))
	require.True(t, ok)
	assert.True(t, g.Full())
	nextGroup(t, s)
	_, ok = s.AnswerItem("")
	require.True(t, ok)

	sum := s.Summary()
	assert.Equal(t, 2, sum.Items)
	assert.Equal(t, 1, sum.FullItems)
	assert.Equal(t, 10, sum.Answers)
	assert.Equal(t, 5, sum.Correct)
}

func TestUnlockMidGroupIntroducesBeforeTheNextGroup(t *testing.T) {
	record := seenRecord(2)
	for range koch.Window - 2 {
		record.Course.Record(true)
	}
	s := NewSession(Course{Kind: Listen, Material: Groups}, record, 50, seeded())
	sent := groupText(nextGroup(t, s))

	g, ok := s.AnswerItem(sent)

	require.True(t, ok)
	assert.Equal(t, 'U', g.Results[1].Unlocked, "the second character fills the window")
	assert.Equal(t, []rune{'U'}, g.Unlocked)
	assert.Len(t, record.Course.Recent, GroupLength-2, "the rest of the group starts the next window")
	intro := nextGroup(t, s)
	assert.Equal(t, ItemPrompt{Symbols: []code.Symbol{symbol('U')}, Intro: true}, intro)
	assert.Equal(t, []rune{'U'}, s.Summary().Unlocked)
}

func TestGroupSessionRunsTheFewestGroupsThatReachItsLength(t *testing.T) {
	for _, tt := range []struct{ length, groups int }{{50, 10}, {5, 1}, {12, 3}} {
		s := NewSession(Course{Kind: Listen, Material: Groups}, seenRecord(4), tt.length, seeded())
		groups := 0
		for {
			p, ok := s.NextItem()
			if !ok {
				break
			}
			if p.Intro {
				continue
			}
			groups++
			_, ok = s.AnswerItem(groupText(p))
			require.True(t, ok)
		}
		assert.Equal(t, tt.groups, groups, "length %d", tt.length)
		assert.True(t, s.Done())
		assert.Len(t, s.Results(), tt.groups*GroupLength)
	}
}

func TestNextGroupFavorsWeakCharacters(t *testing.T) {
	record := seenRecord(4)
	record.Stats["U"].Results = slices.Repeat([]bool{false}, historyLength)
	s := NewSession(Course{Kind: Listen, Material: Groups}, record, 5000, seeded())

	counts := map[rune]int{}
	for range 200 {
		for _, sym := range nextGroup(t, s).Symbols {
			counts[[]rune(sym.Text)[0]]++
		}
	}

	assert.Greater(t, counts['U'], counts['K'])
}

var listenWords = Course{Kind: Listen, Material: Words}

// seenWords returns a words record at level whose letters all have stats, so
// sessions skip the introductions.
func seenWords(level int) *Record {
	r := NewCourseRecord(listenWords, koch.LCWO)
	r.Course.Level = level
	for _, c := range r.Course.Characters() {
		r.Stats[string(c)] = &CharStats{Results: []bool{true}}
	}
	return r
}

func TestWordSessionDrawsSpellableWords(t *testing.T) {
	s := NewSession(listenWords, seenWords(8), 500, seeded())
	list := content.Words.All()
	for range 200 {
		w := groupText(nextGroup(t, s))

		assert.Regexp(t, `^[KMURESNA]+$`, w)
		assert.Contains(t, list, w)
	}
}

func TestWordSessionRarelyRepeatsAnItem(t *testing.T) {
	record := seenWords(15)
	record.Stats["Z"] = &CharStats{Results: []bool{false, false, false, false}}
	s := NewSession(listenWords, record, 5000, seeded())
	last, repeats := "", 0
	for range 2000 {
		w := groupText(nextGroup(t, s))
		if w == last {
			repeats++
		}
		last = w
	}

	assert.Less(t, repeats, 20, "a weak Z favors REALIZE and SIZE; one draw per item repeats about 100 times")
}

func TestWordSessionFavorsWeakLetters(t *testing.T) {
	record := seenWords(14)
	record.Stats["J"] = &CharStats{Results: []bool{false, false, false, false}}
	s := NewSession(listenWords, record, 1000, seeded())
	holding := 0
	for range 500 {
		if strings.ContainsRune(groupText(nextGroup(t, s)), 'J') {
			holding++
		}
	}

	assert.Greater(t, holding, 100, "J words are 3 of the 279 the letters spell")
}

func TestWordSessionBelowItsStartLevelPlaysACharacter(t *testing.T) {
	s := NewSession(listenWords, seenWords(2), 50, seeded())

	assert.Regexp(t, `^[KM]$`, groupText(nextGroup(t, s)), "K and M spell no word")
}

func TestCallsignSessionDrawsCallsigns(t *testing.T) {
	course := Course{Kind: Listen, Material: Callsigns}
	record := NewCourseRecord(course, koch.LCWO)
	for _, c := range record.Course.Characters() {
		record.Stats[string(c)] = &CharStats{Results: []bool{true}}
	}
	s := NewSession(course, record, 500, seeded())
	for range 200 {
		call := groupText(nextGroup(t, s))

		assert.Regexp(t, `^[KMURESNAPTLWIJZFOYVG]{1,2}5[KMURESNAPTLWIJZFOYVG]{1,3}$`, call)
	}
}

func TestWordAnswerCountsOneAnswer(t *testing.T) {
	record := seenWords(8)
	s := NewSession(listenWords, record, 50, seeded())

	g, ok := s.AnswerItem(groupText(nextGroup(t, s)))
	require.True(t, ok)
	assert.True(t, g.Full())
	nextGroup(t, s)
	_, ok = s.AnswerItem("Q")
	require.True(t, ok)

	assert.Equal(t, []bool{true, false}, record.Course.Recent)
	right, answered := s.Score()
	assert.Equal(t, 1, right)
	assert.Equal(t, 2, answered)
}

func TestWordAnswerUpdatesLetterAccuracy(t *testing.T) {
	record := seenWords(8)
	s := NewSession(listenWords, record, 50, seeded())
	setGroup(s, "MAKE")

	g, ok := s.AnswerItem("MAKS")

	require.True(t, ok)
	assert.False(t, g.Full())
	assert.Equal(t, 3, g.Correct())
	for letter, want := range map[string][]bool{
		"M": {true, true}, "A": {true, true}, "K": {true, true}, "E": {true, false}, "S": {true},
	} {
		assert.Equal(t, want, record.Stats[letter].Results, letter)
	}
	assert.Equal(t, []bool{false}, record.Course.Recent, "the word is one answer")
	assert.Len(t, s.Results(), 4, "one result per sent letter")
}

func TestWordAnswerRefusesLongAnswers(t *testing.T) {
	s := NewSession(listenWords, seenWords(8), 50, seeded())
	setGroup(s, "MAKE")

	_, ok := s.AnswerItem(strings.Repeat("M", MaxTyped+1))
	assert.False(t, ok)
	assert.Empty(t, s.Course().Recent)

	_, ok = s.AnswerItem(strings.Repeat("M", MaxTyped))
	assert.True(t, ok)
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
			record := seenWords(8)
			for range koch.Window - 1 {
				record.Course.Record(true)
			}
			s := NewSession(listenWords, record, 50, seeded())
			s.Know(seenRecord(tc.known))

			g, ok := s.AnswerItem(groupText(nextGroup(t, s)))

			require.True(t, ok)
			assert.Equal(t, []rune{'P'}, g.Unlocked)
			assert.Equal(t, 9, s.Course().Level)
			p := nextGroup(t, s)
			if tc.intro {
				assert.Equal(t, ItemPrompt{Symbols: []code.Symbol{symbol('P')}, Intro: true}, p)
			} else {
				assert.False(t, p.Intro)
			}
		})
	}
}

func TestWordSummaryCountsWords(t *testing.T) {
	s := NewSession(listenWords, seenWords(8), 50, seeded())
	setGroup(s, "MAKE")
	_, ok := s.AnswerItem("MAKE")
	require.True(t, ok)
	setGroup(s, "NAME")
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

var sendWords = Course{Kind: Send, Material: Words}

func TestKeyedText(t *testing.T) {
	assert.Equal(t, []rune{'M', 'A', Unreadable, '/'}, KeyedText([]string{"--", ".-", "........", "-..-."}))
	assert.Empty(t, KeyedText(nil))
}

func TestAnswerKeyedScoresAWord(t *testing.T) {
	record := seenWords(8)
	s := NewSession(sendWords, record, 50, seeded())
	_, ok := s.AnswerKeyed([]string{"--"})
	assert.False(t, ok, "no word drawn yet")

	nextGroup(t, s)
	setGroup(s, "MAKE")
	g, ok := s.AnswerKeyed([]string{"--", ".-", "-.-", "."})

	require.True(t, ok)
	assert.True(t, g.Full())
	assert.Equal(t, []bool{true}, record.Course.Recent, "the word is one answer")
	_, ok = s.AnswerKeyed([]string{"--"})
	assert.False(t, ok, "the word was already answered")
}

func TestAnswerKeyedUnreadablePattern(t *testing.T) {
	record := seenWords(8)
	s := NewSession(sendWords, record, 50, seeded())
	setGroup(s, "MAKE")

	g, ok := s.AnswerKeyed([]string{"--", "........", "-.-", "."})

	require.True(t, ok)
	assert.False(t, g.Full())
	assert.Equal(t, "MM A� KK EE", columns(g.Pairs), "the unreadable pattern lines up with A")
	assert.False(t, g.Results[1].Correct)
	assert.Empty(t, g.Results[1].Answer.Text)
	assert.Equal(t, []bool{true, false}, record.Stats["A"].Results)
}

func TestAnswerKeyedTakesAnyLength(t *testing.T) {
	s := NewSession(sendWords, seenWords(8), 50, seeded())
	setGroup(s, "MAKE")
	keyed := make([]string, MaxTyped+4)
	for i := range keyed {
		keyed[i] = "--"
	}

	g, ok := s.AnswerKeyed(keyed)
	require.True(t, ok)
	assert.False(t, g.Full())
}

func TestAnswerKeyedGroupCountsEachCharacter(t *testing.T) {
	record := seenRecord(2)
	s := NewSession(Course{Kind: Send, Material: Groups}, record, 50, seeded())
	nextGroup(t, s)
	setGroup(s, "KMKMK")

	g, ok := s.AnswerKeyed([]string{"-.-", "--", "-.-", "-.-", "-.-"})

	require.True(t, ok)
	assert.Equal(t, 4, g.Correct())
	assert.Len(t, record.Course.Recent, GroupLength, "each character is one answer")
}
