package keyer

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTextbookCharEnd(t *testing.T) {
	r := Textbook()
	require.NoError(t, r.Validate())
	assert.InDelta(t, math.Exp(0.9), r.CharEnd(Dit), 1e-9)
	assert.InDelta(t, math.Exp(0.9), r.CharEnd(Dah), 1e-9)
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

func TestSpreadNeverNarrowsPastItsFloor(t *testing.T) {
	s := Spread{Mean: 0, Var: 0.09}
	for range 100 {
		s.add(0)
	}
	assert.InDelta(t, minVar, s.Var, 1e-12)
	assert.Equal(t, 100, s.N)
}

func TestRhythmValidate(t *testing.T) {
	tests := map[string]func(*Rhythm){
		"dah of 1":          func(r *Rhythm) { r.Dah = 1 },
		"dah not a number":  func(r *Rhythm) { r.Dah = math.NaN() },
		"zero variance":     func(r *Rhythm) { r.Inside[0].Var = 0 },
		"infinite mean":     func(r *Rhythm) { r.Between[1].Mean = math.Inf(1) },
		"negative count":    func(r *Rhythm) { r.Inside[1].N = -1 },
		"negative variance": func(r *Rhythm) { r.Between[0].Var = -0.1 },
	}
	for name, fault := range tests {
		t.Run(name, func(t *testing.T) {
			r := Textbook()
			fault(&r)
			assert.Error(t, r.Validate())
		})
	}
}

func TestLearnLabelsGapsFromTheTarget(t *testing.T) {
	// M keyed with a 2.5 dit gap reads as TT from the textbook rhythm.
	marks := []Mark{
		{Start: t0, Length: 180 * ms},
		{Start: t0.Add(330 * ms), Length: 180 * ms},
	}
	r := Textbook()
	k := Read(marks, 60*ms, r)
	require.Equal(t, []string{"-", "-"}, k.Patterns())

	require.True(t, r.Learn(k, []string{"--"}))
	assert.Equal(t, 1, r.Inside[1].N, "the target labels the gap inside M")
	assert.Equal(t, 0, r.Between[1].N)
	assert.Greater(t, r.Inside[1].Mean, 0.0)
	assert.Equal(t, Textbook().Inside[0], r.Inside[0], "no gap followed a dit")
}

func TestLearnSkipsOtherElements(t *testing.T) {
	marks := []Mark{
		{Start: t0, Length: 60 * ms},
		{Start: t0.Add(120 * ms), Length: 60 * ms},
		{Start: t0.Add(240 * ms), Length: 60 * ms},
	}
	r := Textbook()
	assert.False(t, r.Learn(Read(marks, 60*ms, r), []string{"-.-"}))
	assert.Equal(t, Textbook(), r)
}

func TestLearnMovesTheDahRatio(t *testing.T) {
	marks := []Mark{
		{Start: t0, Length: 240 * ms},
		{Start: t0.Add(300 * ms), Length: 60 * ms},
	}
	r := Textbook()
	require.True(t, r.Learn(Read(marks, 60*ms, r), []string{"-."}))
	assert.InDelta(t, 3+LearnRate*(4-3), r.Dah, 1e-9)
}

func TestFollow(t *testing.T) {
	assert.Equal(t, 120*ms, Follow(100*ms, 200*ms))
	assert.Equal(t, 100*ms, Follow(100*ms, 100*ms))
}

// session keys letters single letters, then words words, from a new learner,
// and counts the words misread among the first five and the rest.
func session(g rhythmGen, seed uint64, letters, words int) (early, late int) {
	rng := rand.New(rand.NewPCG(seed, 11)) // #nosec G404 -- tests need a repeatable sequence.
	l := newLearner()
	for range letters {
		c := string(simLetters[rng.IntN(len(simLetters))])
		l.answer(c, g.key(c, t0, rng))
	}
	for i := range words {
		w := simWords[rng.IntN(len(simWords))]
		if !l.answer(w, g.key(w, t0, rng)) {
			if i < 5 {
				early++
			} else {
				late++
			}
		}
	}
	return early, late
}

func TestRhythmLearnsEachRhythm(t *testing.T) {
	for _, g := range rhythms {
		t.Run(g.name, func(t *testing.T) {
			early, late := 0, 0
			for seed := range uint64(100) {
				e, l := session(g, seed, 30, 50)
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

func TestRhythmFollowsTheLearner(t *testing.T) {
	beginner, textbook := rhythms[3], rhythms[0]
	require.Equal(t, "beginner 10", beginner.name)
	misread, words := 0, 0
	var means []float64
	for seed := range uint64(20) {
		rng := rand.New(rand.NewPCG(seed, 5)) // #nosec G404 -- tests need a repeatable sequence.
		l := newLearner()
		for i := range 100 {
			g := beginner
			if i >= 50 {
				g = textbook
			}
			w := simWords[rng.IntN(len(simWords))]
			ok := l.answer(w, g.key(w, t0, rng))
			if i >= 75 {
				words++
				if !ok {
					misread++
				}
			}
		}
		means = append(means, l.rhythm.Between[0].Mean)
	}
	assert.LessOrEqual(t, misread, words/100, "at most 1 percent of the last 25 words misread")
	for _, m := range means {
		toTextbook := math.Abs(m - math.Log(math.Sqrt(2.8*4.5)))
		toBeginner := math.Abs(m - math.Log(math.Sqrt(5*10.0)))
		assert.Less(t, toTextbook, toBeginner, "the between class follows the learner to textbook spacing")
	}
}
