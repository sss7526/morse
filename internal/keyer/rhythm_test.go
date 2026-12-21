package keyer

import (
	"encoding/json"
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
	profile *Profile
}

func newLearner(t *testing.T) *learner {
	t.Helper()
	p := &Profile{}
	return &learner{keying: newKeying(t, Straight, p, true), profile: p}
}

// answer keys marks for text and reports whether they read as text.
func (l *learner) answer(text string, marks []Mark) bool {
	l.keying.Reset()
	keyMarks(l.keying, marks)
	keyed := l.keying.Item()
	l.keying.LearnItem(keyed, patterns(text))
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

// loneChars keys n characters one at a time on a straight key Keying of
// characters, as the Send characters drill takes them. With learn, the
// Keying learns from each answer and ends the characters that follow at its
// rhythm's loneCharEnd. Without, it keeps the textbook rhythm, whose
// loneCharEnd is timing.CharGapDits. It counts the answers misread among the
// first 50 and the rest.
func loneChars(t *testing.T, g rhythmGen, seed uint64, n int, learn bool) (early, late int) {
	t.Helper()
	rng := testutil.Rand(seed, 7)
	k := newKeying(t, Straight, &Profile{}, false)
	for i := range n {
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
	r := Textbook()
	require.NoError(t, r.validate())
	assert.InDelta(t, math.Exp(0.9), r.CharEnd(Dit), 1e-9)
	assert.InDelta(t, math.Exp(0.9), r.CharEnd(Dah), 1e-9)
}

func TestRhythmValidate(t *testing.T) {
	tests := map[string]func(*Rhythm){
		"dah of 1":              func(r *Rhythm) { r.Dah = 1 },
		"dah not a number":      func(r *Rhythm) { r.Dah = math.NaN() },
		"zero variance":         func(r *Rhythm) { r.Inside[0].Var = 0 },
		"infinite mean":         func(r *Rhythm) { r.Between[1].Mean = math.Inf(1) },
		"negative count":        func(r *Rhythm) { r.Inside[1].N = -1 },
		"negative variance":     func(r *Rhythm) { r.Between[0].Var = -0.1 },
		"zero dah variance":     func(r *Rhythm) { r.DahVar = 0 },
		"negative dah variance": func(r *Rhythm) { r.DahVar = -0.1 },
		"dah variance NaN":      func(r *Rhythm) { r.DahVar = math.NaN() },
		"infinite dah variance": func(r *Rhythm) { r.DahVar = math.Inf(1) },
	}
	for name, fault := range tests {
		t.Run(name, func(t *testing.T) {
			r := Textbook()
			fault(&r)
			assert.Error(t, r.validate())
		})
	}
}

func TestRhythmJSON(t *testing.T) {
	data, err := json.Marshal(Textbook())
	require.NoError(t, err)
	var back Rhythm
	require.NoError(t, json.Unmarshal(data, &back))
	assert.Equal(t, Textbook(), back)
}

func TestLoneCharEnd(t *testing.T) {
	r := Textbook()
	assert.InDelta(t, 3.0, r.loneCharEnd(Dit), 1e-9, "the textbook start ends under the standard gap")
	r.Inside[1] = Spread{Mean: math.Log(2), Var: 0.04, N: 9}
	assert.InDelta(t, 2*math.Exp(0.6), r.loneCharEnd(Dah), 1e-9, "long gaps after a dah wait past it")
	assert.InDelta(t, 3.0, r.loneCharEnd(Dit), 1e-9, "each element keeps its own end")
}

func TestCharEndBetweenLearnedClasses(t *testing.T) {
	r := Textbook()
	r.Inside[0] = Spread{Mean: 0, Var: 0.09, N: 1}
	r.Between[0] = Spread{Mean: math.Log(3), Var: 0.09, N: 1}
	assert.InDelta(t, math.Sqrt(3), r.CharEnd(Dit), 1e-6, "equal spreads meet halfway in log terms")

	r.Between[0].Var = 0.36
	assert.Less(t, r.CharEnd(Dit), math.Sqrt(3), "a wider between class reaches further down")

	r.Between[0] = Spread{Mean: -0.5, Var: 0.09, N: 1}
	assert.InDelta(t, math.Exp(-0.25), r.CharEnd(Dit), 1e-9, "a between class below the inside one meets it halfway")

	assert.InDelta(t, math.Exp(0.9), r.CharEnd(Dah), 1e-9, "each element keeps its own classes")
}

func TestLearnFromGapsMeasuredTogetherKeepsCharEndInBounds(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 180 * ms},
		{Element: Dah, Start: testutil.T0.Add(180 * ms), Length: 180 * ms},
	}
	r := Textbook()
	for range 20 {
		require.True(t, r.learn(read(marks, 60*ms, r), []string{"--"}))
		require.NoError(t, r.validate())
	}
	assert.Less(t, r.CharEnd(Dah), 3.0, "twenty gaps of nothing pull the end in, not out")
}

func TestLearnLabelsGapsFromTheTarget(t *testing.T) {
	// M keyed with a 2.5 dit gap reads as TT from the textbook rhythm.
	marks := []Mark{
		{Start: testutil.T0, Length: 180 * ms},
		{Start: testutil.T0.Add(330 * ms), Length: 180 * ms},
	}
	r := Textbook()
	k := read(marks, 60*ms, r)
	require.Equal(t, []string{"-", "-"}, k.Patterns())

	require.True(t, r.learn(k, []string{"--"}))
	assert.Equal(t, 1, r.Inside[1].N, "the target labels the gap inside M")
	assert.Equal(t, 0, r.Between[1].N)
	assert.Greater(t, r.Inside[1].Mean, 0.0)
	assert.Equal(t, Textbook().Inside[0], r.Inside[0], "no gap followed a dit")
}

func TestLearnSkipsOtherElements(t *testing.T) {
	marks := []Mark{
		{Start: testutil.T0, Length: 60 * ms},
		{Start: testutil.T0.Add(120 * ms), Length: 60 * ms},
		{Start: testutil.T0.Add(240 * ms), Length: 60 * ms},
	}
	r := Textbook()
	assert.False(t, r.learn(read(marks, 60*ms, r), []string{"-.-"}))
	assert.Equal(t, Textbook(), r)
}

func TestLearnMovesTheDahRatio(t *testing.T) {
	marks := []Mark{
		{Start: testutil.T0, Length: 240 * ms},
		{Start: testutil.T0.Add(300 * ms), Length: 60 * ms},
	}
	r := Textbook()
	require.True(t, r.learn(read(marks, 60*ms, r), []string{"-."}))
	d, v := math.Log(4.0/3), startSpread*startSpread
	assert.InDelta(t, 3*math.Exp(learnRate*d), r.Dah, 1e-9, "Dah moves a step toward 4 in log terms")
	assert.InDelta(t, v+learnRate*(d*d-v), r.DahVar, 1e-12)
}

func TestLearnClipsAFarDahRatio(t *testing.T) {
	r := Textbook()
	k := read(keyedA(50*time.Microsecond), 60*ms, r)
	dah, ok := k.Dah()
	require.True(t, ok)
	require.InDelta(t, 3600, dah, 1e-6, "a dit the clock measured near zero")

	require.True(t, r.learn(k, []string{".-"}))
	assert.InDelta(t, 3*math.Exp(learnRate*tail*startSpread), r.Dah, 1e-9, "the ratio counts as one at the class's edge")
	v := startSpread * startSpread
	assert.InDelta(t, v+learnRate*(tail*tail*v-v), r.DahVar, 1e-12, "the clipped step widens the class")

	for range 6 {
		require.True(t, r.learn(read(keyedA(60*ms), 60*ms, r), []string{".-"}))
	}
	assert.InEpsilon(t, 3, r.Dah, 0.05, "six clean answers bring Dah back")
}

func TestLearnFollowsAFarDahRatio(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 480 * ms},
		{Element: Dit, Start: testutil.T0.Add(540 * ms), Length: 60 * ms},
	}
	r := Textbook()
	for range 40 {
		require.True(t, r.learn(read(marks, 60*ms, r), []string{"-."}))
	}
	assert.InEpsilon(t, 8, r.Dah, 0.02, "a learner's dahs of 8 dits move Dah past the clip a step at a time")
}

func TestLearnKeepsTheDahRatioAboveOne(t *testing.T) {
	marks := []Mark{
		{Element: Dah, Start: testutil.T0, Length: 120 * ms},
		{Element: Dit, Start: testutil.T0.Add(180 * ms), Length: 136 * ms},
	}
	r := Textbook()
	for range 30 {
		k := read(marks, 60*ms, r)
		dah, ok := k.Dah()
		require.True(t, ok)
		require.Less(t, dah, 1.0)
		require.True(t, r.learn(k, []string{"-."}), "the gap still teaches")
	}
	assert.InDelta(t, 3.0, r.Dah, 1e-12)
	assert.NoError(t, r.validate())
}

func TestSpreadNeverNarrowsPastItsFloor(t *testing.T) {
	s := Spread{Mean: 0, Var: 0.09}
	for range 100 {
		s.add(0)
	}
	assert.InDelta(t, 0.01, s.Var, 1e-12, "a standard deviation of 0.1")
	assert.Equal(t, 100, s.N)
}

func TestSpreadClipsAFarGap(t *testing.T) {
	s := Spread{Mean: 0, Var: 0.09}
	s.add(math.Log(1e-6 / 0.06))
	assert.InDelta(t, learnRate*-0.9, s.Mean, 1e-12, "the gap counts as one at the class's edge")
	assert.InDelta(t, 0.09+learnRate*(0.81-0.09), s.Var, 1e-12)
}

func TestFollow(t *testing.T) {
	assert.Equal(t, 120*ms, follow(100*ms, 200*ms))
	assert.Equal(t, 100*ms, follow(100*ms, 100*ms))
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
				e, l := loneChars(t, g, seed, 300, false)
				fixed[0], fixed[1] = fixed[0]+e, fixed[1]+l
				e, l = loneChars(t, g, seed, 300, true)
				learned[0], learned[1] = learned[0]+e, learned[1]+l
			}
			t.Logf("misread of 500 and 2500: the standard gap %v, learned %v", fixed, learned)
			assert.LessOrEqual(t, learned[0], fixed[0], "first 50 characters")
			assert.LessOrEqual(t, learned[1], fixed[1], "the other 250")
		})
	}
	var fixed, learned int
	for seed := range uint64(10) {
		_, l := loneChars(t, rhythmGens[6], seed, 300, false)
		fixed += l
		_, l = loneChars(t, rhythmGens[6], seed, 300, true)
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
		require.Contains(t, l.profile.Rhythms, Straight)
		means = append(means, l.profile.Rhythms[Straight].Between[0].Mean)
	}
	assert.LessOrEqual(t, misread, words/100, "at most 1 percent of the last 25 words misread")
	for _, m := range means {
		toTextbook := math.Abs(m - math.Log(math.Sqrt(2.8*4.5)))
		toBeginner := math.Abs(m - math.Log(math.Sqrt(5*10.0)))
		assert.Less(t, toTextbook, toBeginner, "the between class follows the learner to textbook spacing")
	}
}
