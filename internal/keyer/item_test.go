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

func TestReadSplitsMarksWithinTheItem(t *testing.T) {
	for _, word := range []string{"K", "SAM"} {
		k := read(exact(word, 200*ms), 60*ms, Rhythm{})
		assert.Equal(t, word, spell(k.Patterns()), "keyed at 6 WPM, read from a 20 WPM dit")
		assert.Equal(t, 200*ms, k.Dit)
	}
}

func TestReadOneClassOfMarksFromTheDit(t *testing.T) {
	marks := exact("SEE", 120*ms)
	assert.Equal(t, "SEE", spell(read(marks, 120*ms, Rhythm{}).Patterns()))
	keyed := strings.Join(read(marks, 60*ms, Rhythm{}).Patterns(), "")
	assert.Equal(t, "-----", keyed, "with no dah to compare, marks twice the dit read as dahs")
}

func TestReadOneClassCutFollowsTheLearnedDah(t *testing.T) {
	marks := exact("H", 60*ms)
	for i := range marks {
		marks[i].Length = 96 * ms
	}
	r := Rhythm{}
	assert.Equal(t, []string{"...."}, read(marks, 60*ms, r).Patterns(), "1.6 dits is under the textbook cut of 1.73")
	r[DahLength] = Spread{Dits: 2.25, Spread: 0.3}
	assert.Equal(t, []string{"----"}, read(marks, 60*ms, r).Patterns(), "a learned dah of 2.25 cuts at 1.5 dits")
}

func TestReadUnevenDitsStayOneClass(t *testing.T) {
	// H keyed with dits of 90 to 125 ms: the best cut through them leaves
	// two sides far closer than a dah ratio, so they stay dits.
	marks := exact("H", 100*ms)
	for i, length := range []time.Duration{90 * ms, 95 * ms, 120 * ms, 125 * ms} {
		marks[i].Length = length
	}
	assert.Equal(t, []string{"...."}, read(marks, 100*ms, Rhythm{}).Patterns())
}

func TestReadKeepsPaddleElements(t *testing.T) {
	marks := exact("EEE", 60*ms)
	marks[0].Element = Dah
	marks[1].Element = Dit
	marks[2].Element = Dah
	assert.Equal(t, []string{"-", ".", "-"}, read(marks, 60*ms, Rhythm{}).Patterns())
}

func TestReadClassifiesOnlyMarksWithNoElement(t *testing.T) {
	marks := exact("ET", 60*ms)
	marks[0].Element = Dah
	assert.Equal(t, []string{"-", "-"}, read(marks, 60*ms, Rhythm{}).Patterns())
	assert.Equal(t, Element(0), marks[1].Element, "read leaves the caller's marks alone")
}

func TestReadItemWithNoInsideGaps(t *testing.T) {
	k := read(exact("EETTE", 60*ms), 60*ms, Rhythm{})
	assert.Equal(t, "EETTE", spell(k.Patterns()))
	_, ok := k.Inside()
	assert.False(t, ok)
	between, ok := k.Between()
	require.True(t, ok)
	assert.InDelta(t, 3, between, 1e-6)
}

func TestReadMeasuresTheItem(t *testing.T) {
	k := read(exact("MAKE", 100*ms), 60*ms, Rhythm{})
	require.Equal(t, "MAKE", spell(k.Patterns()))
	assert.Equal(t, 100*ms, k.Dit)
	dah, ok := k.Dah()
	require.True(t, ok)
	assert.InDelta(t, 3, dah, 1e-6)
	inside, ok := k.Inside()
	require.True(t, ok)
	assert.InDelta(t, 1, inside, 1e-6)

	_, ok = read(exact("EE", 100*ms), 100*ms, Rhythm{}).Dah()
	assert.False(t, ok, "an item with no dah has no dah ratio")
}

func TestReadSplitsWords(t *testing.T) {
	const phrase = "K1AB DE W1XYZ 73"
	target := wordPatterns(encode(phrase))
	places := gapPlaces(target)
	for _, g := range rhythmGens {
		t.Run(g.name, func(t *testing.T) {
			rng := testutil.Rand(5, 17)
			r := Rhythm{}
			wrong, gaps := 0, 0
			for i := range 210 {
				k := read(g.keyWords(phrase, 7.0/3, rng), g.dit, r)
				require.Len(t, k.gaps, len(places))
				for j, gp := range k.gaps {
					if i < 10 || places[j] == insideChar {
						continue
					}
					gaps++
					if gp.wordEnd != (places[j] == betweenWords) {
						wrong++
					}
				}
				r.learn(k, target)
			}
			limit := 0.01
			if g.between[1] > g.between[0]*7/3 {
				limit = 0.1 // The longest gaps between characters outlast the shortest word gaps.
			}
			assert.LessOrEqual(t, float64(wrong)/float64(gaps), limit, "%d of %d gaps", wrong, gaps)
		})
	}
}

func TestWords(t *testing.T) {
	marks := exact("KMK", 60*ms)
	assert.Equal(t, [][]string{patterns("KMK")}, read(marks, 60*ms, Rhythm{}).Words())
	assert.Nil(t, read(nil, 60*ms, Rhythm{}).Words())

	g := rhythmGen{
		dit: 60 * ms, ditLen: [2]float64{1, 1}, dah: [2]float64{3, 3},
		insideDit: [2]float64{1, 1}, insideDah: [2]float64{1, 1}, between: [2]float64{3, 3},
	}
	marks = g.keyWords("UR 5NN TU", 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, wordPatterns(encode("UR 5NN TU")), read(marks, 60*ms, Rhythm{}).Words())
	wide := Rhythm{BetweenDit: {Dits: 7, Spread: 0.2}, BetweenDah: {Dits: 7, Spread: 0.2}}
	assert.Len(t, read(marks, 60*ms, wide).Words(), 1, "a gap of 7 dits is this learner's gap between characters")

	uneven := Rhythm{BetweenDit: {Dits: 3, Spread: 0.2}, BetweenDah: {Dits: 6, Spread: 0.2}}
	marks = g.keyWords("UR K TU", 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, wordPatterns(encode("UR KTU")), read(marks, 60*ms, uneven).Words(), "7 dits end a word after a dit alone")
}

func TestWordGaps(t *testing.T) {
	g := rhythmGen{
		dit: 60 * ms, ditLen: [2]float64{1, 1}, dah: [2]float64{3, 3},
		insideDit: [2]float64{1, 1}, insideDah: [2]float64{1, 1}, between: [2]float64{3, 3},
	}
	k := read(g.keyWords("UR 5NN TU", 7.0/3, testutil.Rand(0, 0)), 60*ms, Rhythm{})

	between, word, ok := k.WordGaps(encode("UR 5NN TU"))
	require.True(t, ok)
	assert.InDelta(t, 3, between, 1e-6)
	assert.InDelta(t, 7, word, 1e-6)
	all, ok := k.Between()
	require.True(t, ok)
	assert.Greater(t, all, between, "Between takes the word gaps in")

	_, _, ok = k.WordGaps(encode("UR 5NN TA"))
	assert.False(t, ok, "a wrong character")
	_, _, ok = k.WordGaps(encode("UR5NNTU"))
	assert.False(t, ok, "one word has no word gap")
	_, _, ok = k.WordGaps(encode("U R 5 N N T U"))
	assert.False(t, ok, "words of one character have no gap between characters")
}

func TestReadItemOfDahsAloneTakesItsDitFromTheRhythm(t *testing.T) {
	k := read(exact("MOM", 100*ms), 100*ms, Rhythm{})
	assert.Equal(t, "MOM", spell(k.Patterns()))
	assert.InDelta(t, float64(100*ms), float64(k.Dit), float64(time.Microsecond))
}

func TestReadNoMarks(t *testing.T) {
	k := read(nil, 60*ms, Rhythm{})
	assert.Empty(t, k.chars)
	assert.Equal(t, 60*ms, k.Dit)
	_, ok := k.done(Rhythm{})
	assert.False(t, ok)
}

func TestDoneWaitsTheLastElementsCharEnd(t *testing.T) {
	marks := exact("AT", 100*ms)
	r := Rhythm{}
	r[InsideDah] = Spread{Dits: 1, Spread: 0.3}
	r[BetweenDah] = Spread{Dits: math.Exp(2), Spread: 0.3}
	k := read(marks, 100*ms, r)
	last := marks[len(marks)-1]
	done, ok := k.done(r)
	require.True(t, ok)
	wait := time.Duration(r.charEnd(Dah) * float64(100*ms))
	assert.Equal(t, last.Start.Add(last.Length+wait), done)
}

func TestItemReader(t *testing.T) {
	var r itemReader
	r.Up(testutil.T0)
	assert.Empty(t, r.Marks(), "an Up with no Down adds nothing")

	r.Down(testutil.T0)
	r.Up(testutil.T0.Add(60 * ms))
	r.Down(testutil.T0.Add(120 * ms))
	assert.Equal(t, []Mark{{Start: testutil.T0, Length: 60 * ms}}, r.Marks(), "a held mark is left out")

	r.Up(testutil.T0.Add(300 * ms))
	r.Add(Mark{Element: Dit, Start: testutil.T0.Add(400 * ms), Length: 60 * ms})
	assert.Equal(t, []Mark{
		{Start: testutil.T0, Length: 60 * ms},
		{Start: testutil.T0.Add(120 * ms), Length: 180 * ms},
		{Element: Dit, Start: testutil.T0.Add(400 * ms), Length: 60 * ms},
	}, r.Marks())

	r.Down(testutil.T0.Add(500 * ms))
	r.Reset()
	assert.Empty(t, r.Marks())
	r.Up(testutil.T0.Add(560 * ms))
	assert.Empty(t, r.Marks(), "Reset forgets the mark held")
}
