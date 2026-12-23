package keyer

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

const simLetters = "KMURESNAPTLWIJZFOYVGQHBCDX"

// simWords mixes common words, groups, an item of dits alone (HISS), one of
// dahs alone (MOM) and one with no gap inside a character (EETTE).
var simWords = strings.Fields("SEE MAKE NAME TIME LIKE KNOW THINK GOOD WANT RIGHT COME BACK JUST WORK HERE WELL DOWN NEED LOOK THANK PEOPLE NEVER QUITE ZERO JAZZ FOX VERY HELP SORRY MONEY WATER QUIZ HOUSE NIGHT KMRSU EETTE HISS MOM")

// learner keys answers on a straight key Keying of items, as the Send drill
// keys a word, and learns from each into profile the way the drill does.
type learner struct {
	keying  *Keying
	profile Profile
}

func newLearner(t *testing.T) *learner {
	t.Helper()
	p := Profile{}
	return &learner{keying: newKeying(t, Straight, p, ReadItems), profile: p}
}

// answer keys marks for text and reports whether they read as text.
func (l *learner) answer(text string, marks []Mark) bool {
	l.keying.Reset()
	keyMarks(l.keying, marks)
	keyed := l.keying.Item()
	l.keying.LearnItem(keyed, encode(text))
	return spell(keyed.Patterns()) == text
}

// keyedA returns an A whose marks the decoder named, keyed with a dit of
// dit and a 180 ms dah one 60 ms gap apart.
func keyedA(dit time.Duration) []Mark {
	return []Mark{
		{Element: Dit, Start: testutil.T0, Length: dit},
		{Element: Dah, Start: testutil.T0.Add(dit + 60*ms), Length: 180 * ms},
	}
}

// session keys letters single letters, then words words, from a new learner,
// and counts the words misread among the first five and the rest.
func session(t *testing.T, g rhythmGen, seed uint64, letters, words int) (early, late int) {
	t.Helper()
	rng := testutil.Rand(seed, 11)
	l := newLearner(t)
	for range letters {
		c := string(simLetters[rng.IntN(len(simLetters))])
		l.answer(c, g.key(c, testutil.T0, rng))
	}
	for i := range words {
		w := simWords[rng.IntN(len(simWords))]
		if !l.answer(w, g.key(w, testutil.T0, rng)) {
			if i < 5 {
				early++
			} else {
				late++
			}
		}
	}
	return early, late
}

// loneChars keys 300 characters one at a time on a straight key Keying of
// characters, as the Send characters drill takes them. With learn, the
// Keying learns from each answer and ends the characters that follow at its
// rhythm's loneCharEnd. Without, it keeps the textbook rhythm, whose
// loneCharEnd is timing.CharGapDits. It counts the answers misread among the
// first 50 and the rest.
func loneChars(t *testing.T, g rhythmGen, seed uint64, learn bool) (early, late int) {
	t.Helper()
	rng := testutil.Rand(seed, 7)
	k := newKeying(t, Straight, Profile{}, ReadChars)
	for i := range 300 {
		text := string(simLetters[rng.IntN(len(simLetters))])
		k.Reset()
		var got Char
		ended := false
		for _, m := range g.key(text, testutil.T0, rng) {
			if got, ended = k.Down(m.Start); ended {
				break
			}
			k.Up(m.Start.Add(m.Length))
		}
		if !ended {
			end, _ := k.Deadline()
			got, _ = k.Flush(end)
		}
		want := patterns(text)
		if got.Pattern != want[0] {
			if i < 50 {
				early++
			} else {
				late++
			}
		}
		if learn {
			k.LearnChar(got, want[0])
		}
	}
	return early, late
}

func TestTextbookCharEnd(t *testing.T) {
	r := Rhythm{}
	assert.InDelta(t, math.Exp(0.9), r.charEnd(Dit), 1e-9)
	assert.InDelta(t, math.Exp(0.9), r.charEnd(Dah), 1e-9)
}

func TestRhythmValidate(t *testing.T) {
	require.NoError(t, Rhythm{}.validate())
	require.NoError(t, Rhythm{DahLength: {Dits: 3, Spread: 0.3}, InsideDit: {Dits: 0.5, Spread: 0.1}}.validate())
	for name, r := range map[string]Rhythm{
		"dah of 1":            {DahLength: {Dits: 1, Spread: 0.3}},
		"dah not a number":    {DahLength: {Dits: math.NaN(), Spread: 0.3}},
		"no length":           {InsideDit: {Spread: 0.3}},
		"infinite length":     {BetweenDah: {Dits: math.Inf(1), Spread: 0.3}},
		"no spread":           {InsideDit: {Dits: 1}},
		"negative spread":     {BetweenDit: {Dits: 3, Spread: -0.1}},
		"spread not a number": {DahLength: {Dits: 3, Spread: math.NaN()}},
		"infinite spread":     {DahLength: {Dits: 3, Spread: math.Inf(1)}},
		"unknown part":        {"word": {Dits: 7, Spread: 0.3}},
	} {
		assert.Error(t, r.validate(), name)
	}
}

func TestUnlearnedPartsReadAsTextbook(t *testing.T) {
	for p, dits := range textbook {
		assert.Equal(t, Spread{Dits: dits, Spread: startSpread}, Rhythm{}.part(p), p)
	}
	marks := exact("PARIS", 60*ms)
	assert.Equal(t, patterns("PARIS"), read(marks, 60*ms, nil).Patterns())
}

func TestLoneCharEnd(t *testing.T) {
	r := Rhythm{}
	assert.InDelta(t, 3.0, r.loneCharEnd(Dit), 1e-9, "the textbook start ends under the standard gap")
	r[InsideDah] = Spread{Dits: 2, Spread: 0.2}
	assert.InDelta(t, 2*math.Exp(0.6), r.loneCharEnd(Dah), 1e-9, "long gaps after a dah wait past it")
	assert.InDelta(t, 3.0, r.loneCharEnd(Dit), 1e-9, "each element keeps its own end")
}

func TestCharEndBetweenLearnedClasses(t *testing.T) {
	r := Rhythm{}
	r[InsideDit] = Spread{Dits: 1, Spread: 0.3}
	r[BetweenDit] = Spread{Dits: 3, Spread: 0.3}
	assert.InDelta(t, math.Sqrt(3), r.charEnd(Dit), 1e-6, "equal spreads meet halfway in log terms")

	r[BetweenDit] = Spread{Dits: 3, Spread: 0.6}
	assert.Less(t, r.charEnd(Dit), math.Sqrt(3), "a wider between class reaches further down")

	r[BetweenDit] = Spread{Dits: math.Exp(-0.5), Spread: 0.3}
	assert.InDelta(t, math.Exp(-0.25), r.charEnd(Dit), 1e-9, "a between class below the inside one meets it halfway")

	assert.InDelta(t, math.Exp(0.9), r.charEnd(Dah), 1e-9, "each element keeps its own classes")
}

func TestLearnFromGapsMeasuredTogetherKeepsCharEndInBounds(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 180 * ms},
		{Element: Dah, Start: testutil.T0.Add(180 * ms), Length: 180 * ms},
	}
	r := Rhythm{}
	for range 20 {
		require.True(t, r.learn(read(marks, 60*ms, r), [][]string{{"--"}}))
		require.NoError(t, r.validate())
	}
	assert.Less(t, r.charEnd(Dah), 3.0, "twenty gaps of nothing pull the end in, not out")
}

func TestLearnLabelsGapsFromTheTarget(t *testing.T) {
	// M keyed with a 2.5 dit gap reads as TT from the textbook rhythm.
	marks := []Mark{
		{Start: testutil.T0, Length: 180 * ms},
		{Start: testutil.T0.Add(330 * ms), Length: 180 * ms},
	}
	r := Rhythm{}
	k := read(marks, 60*ms, r)
	require.Equal(t, []string{"-", "-"}, k.Patterns())

	require.True(t, r.learn(k, [][]string{{"--"}}))
	require.Contains(t, r, InsideDah, "the target labels the gap inside M")
	assert.Greater(t, r[InsideDah].Dits, 1.0)
	assert.Len(t, r, 1, "M teaches no other part")
}

func TestLearnSkipsOtherElements(t *testing.T) {
	marks := []Mark{
		{Start: testutil.T0, Length: 60 * ms},
		{Start: testutil.T0.Add(120 * ms), Length: 60 * ms},
		{Start: testutil.T0.Add(240 * ms), Length: 60 * ms},
	}
	r := Rhythm{}
	assert.False(t, r.learn(read(marks, 60*ms, r), [][]string{{"-.-"}}))
	assert.Empty(t, r)
}

func TestLearnSkipsWordGaps(t *testing.T) {
	const phrase = "K1AB DE W1XYZ 73"
	target := wordPatterns(encode(phrase))
	for _, g := range rhythmGens {
		t.Run(g.name, func(t *testing.T) {
			learned := func(wordGap float64) Rhythm {
				r := Rhythm{}
				rng := testutil.Rand(3, 13)
				for range 10 {
					r.learn(read(g.keyWords(phrase, wordGap, rng), g.dit, r), target)
				}
				return r
			}

			r := learned(7.0 / 3)

			require.Contains(t, r, BetweenDit)
			require.Contains(t, r, BetweenDah)
			assert.Equal(t, r, learned(5), "the length of the word gaps changes nothing")
			for _, p := range []Part{BetweenDit, BetweenDah} {
				assert.Greater(t, r[p].Dits, g.between[0]*0.8, p)
				assert.Less(t, r[p].Dits, g.between[1]*1.2, p)
			}
		})
	}
}

func TestLearnMovesTheDahRatio(t *testing.T) {
	marks := []Mark{
		{Start: testutil.T0, Length: 240 * ms},
		{Start: testutil.T0.Add(300 * ms), Length: 60 * ms},
	}
	r := Rhythm{}
	require.True(t, r.learn(read(marks, 60*ms, r), [][]string{{"-."}}))
	d, v := math.Log(4.0/3), startSpread*startSpread
	assert.InDelta(t, 3*math.Exp(learnRate*d), r[DahLength].Dits, 1e-9, "the dah moves a step toward 4 in log terms")
	assert.InDelta(t, math.Sqrt(v+learnRate*(d*d-v)), r[DahLength].Spread, 1e-12)
}

func TestLearnClipsAFarDahRatio(t *testing.T) {
	r := Rhythm{}
	k := read(keyedA(50*time.Microsecond), 60*ms, r)
	dah, ok := k.Dah()
	require.True(t, ok)
	require.InDelta(t, 3600, dah, 1e-6, "a dit the clock measured near zero")

	require.True(t, r.learn(k, [][]string{{".-"}}))
	assert.InDelta(t, 3*math.Exp(learnRate*tail*startSpread), r[DahLength].Dits, 1e-9, "the ratio counts as one at the class's edge")
	v := startSpread * startSpread
	assert.InDelta(t, math.Sqrt(v+learnRate*(tail*tail*v-v)), r[DahLength].Spread, 1e-12, "the clipped step widens the class")

	for range 6 {
		require.True(t, r.learn(read(keyedA(60*ms), 60*ms, r), [][]string{{".-"}}))
	}
	assert.InEpsilon(t, 3, r[DahLength].Dits, 0.05, "six clean answers bring the dah back")
}

func TestLearnFollowsAFarDahRatio(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 480 * ms},
		{Element: Dit, Start: testutil.T0.Add(540 * ms), Length: 60 * ms},
	}
	r := Rhythm{}
	for range 40 {
		require.True(t, r.learn(read(marks, 60*ms, r), [][]string{{"-."}}))
	}
	assert.InEpsilon(t, 8, r[DahLength].Dits, 0.02, "a learner's dahs of 8 dits move it past the clip a step at a time")
}

func TestLearnKeepsTheDahRatioAboveOne(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 120 * ms},
		{Element: Dit, Start: testutil.T0.Add(180 * ms), Length: 136 * ms},
	}
	r := Rhythm{}
	for range 30 {
		k := read(marks, 60*ms, r)
		dah, ok := k.Dah()
		require.True(t, ok)
		require.Less(t, dah, 1.0)
		require.True(t, r.learn(k, [][]string{{"-."}}), "the gap still teaches")
	}
	assert.NotContains(t, r, DahLength)
	assert.NoError(t, r.validate())
}

func TestSpreadNeverNarrowsPastItsFloor(t *testing.T) {
	s := Spread{Dits: 1, Spread: 0.3}
	for range 100 {
		s.add(0)
	}
	assert.InDelta(t, 0.1, s.Spread, 1e-12)
}

func TestSpreadClipsAFarGap(t *testing.T) {
	s := Spread{Dits: 1, Spread: 0.3}
	s.add(math.Log(1e-6 / 0.06))
	assert.InDelta(t, learnRate*-0.9, math.Log(s.Dits), 1e-12, "the gap counts as one at the class's edge")
	assert.InDelta(t, math.Sqrt(0.09+learnRate*(0.81-0.09)), s.Spread, 1e-12)
}

func TestFollow(t *testing.T) {
	assert.Equal(t, 120*ms, follow(100*ms, 200*ms))
	assert.Equal(t, 100*ms, follow(100*ms, 100*ms))
}

func TestToward(t *testing.T) {
	assert.Equal(t, 120*time.Millisecond, toward(100*time.Millisecond, 200*time.Millisecond, 0.2))
	assert.Equal(t, 80*time.Millisecond, toward(100*time.Millisecond, 0, 0.2))
	assert.Equal(t, 100*time.Millisecond, toward(100*time.Millisecond, 200*time.Millisecond, 0), "a weight of 0 keeps the value")
	assert.Equal(t, 200*time.Millisecond, toward(100*time.Millisecond, 200*time.Millisecond, 1), "a weight of 1 takes the sample")

	assert.InDelta(t, 1.25, toward(1.0, 2.0, 0.25), 1e-12)
	assert.InDelta(t, -0.5, toward(0.0, -2.0, 0.25), 1e-12)
}

func TestRhythmLearnsEachRhythm(t *testing.T) {
	for _, g := range rhythmGens {
		t.Run(g.name, func(t *testing.T) {
			t.Parallel()
			early, late := 0, 0
			for seed := range uint64(100) {
				e, l := session(t, g, seed, 30, 50)
				early += e
				late += l
			}
			maxEarly, maxLate := 50, 45 // 10% of 500, 1% of 4,500
			if g.name == "sloppy" {
				maxEarly, maxLate = 75, 135
			}
			t.Logf("words 1 to 5 misread %d of 500, words 6 to 50 misread %d of 4500", early, late)
			assert.LessOrEqual(t, early, maxEarly, "words 1 to 5")
			assert.LessOrEqual(t, late, maxLate, "words 6 to 50")
		})
	}
}

func TestLoneCharactersReadNoWorseThanTheStandardGap(t *testing.T) {
	for _, g := range rhythmGens {
		t.Run(g.name, func(t *testing.T) {
			var fixed, learned [2]int
			for seed := range uint64(10) {
				e, l := loneChars(t, g, seed, false)
				fixed[0], fixed[1] = fixed[0]+e, fixed[1]+l
				e, l = loneChars(t, g, seed, true)
				learned[0], learned[1] = learned[0]+e, learned[1]+l
			}
			t.Logf("misread of 500 and 2500: the standard gap %v, learned %v", fixed, learned)
			assert.LessOrEqual(t, learned[0], fixed[0], "first 50 characters")
			assert.LessOrEqual(t, learned[1], fixed[1], "the other 250")
		})
	}
	var fixed, learned int
	for seed := range uint64(10) {
		_, l := loneChars(t, rhythmGens[6], seed, false)
		fixed += l
		_, l = loneChars(t, rhythmGens[6], seed, true)
		learned += l
	}
	require.Equal(t, "long inside", rhythmGens[6].name)
	assert.Less(t, learned*10, fixed, "long gaps inside characters read once learned")
}

func TestRhythmFollowsTheLearner(t *testing.T) {
	beginner, textbook := rhythmGens[3], rhythmGens[0]
	require.Equal(t, "beginner 10", beginner.name)
	misread, words := 0, 0
	var means []float64
	for seed := range uint64(20) {
		rng := testutil.Rand(seed, 5)
		l := newLearner(t)
		for i := range 100 {
			g := beginner
			if i >= 50 {
				g = textbook
			}
			w := simWords[rng.IntN(len(simWords))]
			ok := l.answer(w, g.key(w, testutil.T0, rng))
			if i >= 75 {
				words++
				if !ok {
					misread++
				}
			}
		}
		require.Contains(t, l.profile, Straight)
		require.Contains(t, l.profile[Straight].Rhythm, BetweenDit)
		means = append(means, math.Log(l.profile[Straight].Rhythm[BetweenDit].Dits))
	}
	assert.LessOrEqual(t, misread, words/100, "at most 1 percent of the last 25 words misread")
	for _, m := range means {
		toTextbook := math.Abs(m - math.Log(math.Sqrt(2.8*4.5)))
		toBeginner := math.Abs(m - math.Log(math.Sqrt(5*10.0)))
		assert.Less(t, toTextbook, toBeginner, "the between class follows the learner to textbook spacing")
	}
}
