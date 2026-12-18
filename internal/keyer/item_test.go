package keyer

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/testutil"
)

// exact keys text with textbook timing at dit, as straight key marks with no
// elements.
func exact(text string, dit time.Duration) []Mark { return spaced(text, dit, 1, 3) }

// spaced keys text at dit as straight key marks with no elements, inside
// dits apart within a character and between dits apart from one character
// to the next.
func spaced(text string, dit time.Duration, inside, between float64) []Mark {
	var marks []Mark
	at := testutil.T0
	for i, r := range text {
		sym, _ := code.Character(r)
		if i > 0 {
			at = at.Add(time.Duration(between * float64(dit)))
		}
		for j, e := range sym.Pattern {
			if j > 0 {
				at = at.Add(time.Duration(inside * float64(dit)))
			}
			length := dit
			if e == '-' {
				length = 3 * dit
			}
			marks = append(marks, Mark{Start: at, Length: length})
			at = at.Add(length)
		}
	}
	return marks
}

func TestReadSplitsMarksWithinTheItem(t *testing.T) {
	for _, word := range []string{"K", "SAM"} {
		k := Read(exact(word, 200*ms), 60*ms, Textbook())
		assert.Equal(t, word, spell(k.Patterns()), "keyed at 6 WPM, read from a 20 WPM dit")
		assert.Equal(t, 200*ms, k.Dit)
	}
}

func TestReadOneClassOfMarksFromTheDit(t *testing.T) {
	marks := exact("SEE", 120*ms)
	assert.Equal(t, "SEE", spell(Read(marks, 120*ms, Textbook()).Patterns()))
	keyed := strings.Join(Read(marks, 60*ms, Textbook()).Patterns(), "")
	assert.Equal(t, "-----", keyed, "with no dah to compare, marks twice the dit read as dahs")
}

func TestReadOneClassCutFollowsTheLearnedDah(t *testing.T) {
	marks := exact("H", 60*ms)
	for i := range marks {
		marks[i].Length = 96 * ms
	}
	r := Textbook()
	assert.Equal(t, []string{"...."}, Read(marks, 60*ms, r).Patterns(), "1.6 dits is under the textbook cut of 1.73")
	r.Dah = 2.25
	assert.Equal(t, []string{"----"}, Read(marks, 60*ms, r).Patterns(), "a learned dah of 2.25 cuts at 1.5 dits")
}

func TestReadUnevenDitsStayOneClass(t *testing.T) {
	// H keyed with dits of 90 to 125 ms: the best cut through them leaves
	// two sides far closer than a dah ratio, so they stay dits.
	marks := exact("H", 100*ms)
	for i, length := range []time.Duration{90 * ms, 95 * ms, 120 * ms, 125 * ms} {
		marks[i].Length = length
	}
	assert.Equal(t, []string{"...."}, Read(marks, 100*ms, Textbook()).Patterns())
}

func TestReadKeepsPaddleElements(t *testing.T) {
	marks := exact("EEE", 60*ms)
	marks[0].Element = Dah
	marks[1].Element = Dit
	marks[2].Element = Dah
	assert.Equal(t, []string{"-", ".", "-"}, Read(marks, 60*ms, Textbook()).Patterns())
}

func TestReadClassifiesOnlyMarksWithNoElement(t *testing.T) {
	marks := exact("ET", 60*ms)
	marks[0].Element = Dah
	assert.Equal(t, []string{"-", "-"}, Read(marks, 60*ms, Textbook()).Patterns())
	assert.Equal(t, Element(0), marks[1].Element, "Read leaves the caller's marks alone")
}

func TestReadItemWithNoInsideGaps(t *testing.T) {
	k := Read(exact("EETTE", 60*ms), 60*ms, Textbook())
	assert.Equal(t, "EETTE", spell(k.Patterns()))
	_, ok := k.Inside()
	assert.False(t, ok)
	between, ok := k.Between()
	require.True(t, ok)
	assert.InDelta(t, 3, between, 1e-6)
}

func TestReadMeasuresTheItem(t *testing.T) {
	k := Read(exact("MAKE", 100*ms), 60*ms, Textbook())
	require.Equal(t, "MAKE", spell(k.Patterns()))
	assert.Equal(t, 100*ms, k.Dit)
	dah, ok := k.Dah()
	require.True(t, ok)
	assert.InDelta(t, 3, dah, 1e-6)
	inside, ok := k.Inside()
	require.True(t, ok)
	assert.InDelta(t, 1, inside, 1e-6)

	_, ok = Read(exact("EE", 100*ms), 100*ms, Textbook()).Dah()
	assert.False(t, ok, "an item with no dah has no dah ratio")
}

func TestReadItemOfDahsAloneTakesItsDitFromTheRhythm(t *testing.T) {
	k := Read(exact("MOM", 100*ms), 100*ms, Textbook())
	assert.Equal(t, "MOM", spell(k.Patterns()))
	assert.InDelta(t, float64(100*ms), float64(k.Dit), float64(time.Microsecond))
}

func TestReadNoMarks(t *testing.T) {
	k := Read(nil, 60*ms, Textbook())
	assert.Empty(t, k.chars)
	assert.Equal(t, 60*ms, k.Dit)
	_, ok := k.Done(Textbook())
	assert.False(t, ok)
}

func TestDoneWaitsTheLastElementsCharEnd(t *testing.T) {
	marks := exact("AT", 100*ms)
	r := Textbook()
	r.Inside[1] = Spread{Mean: 0, Var: 0.09}
	r.Between[1] = Spread{Mean: 2, Var: 0.09, N: 1}
	k := Read(marks, 100*ms, r)
	last := marks[len(marks)-1]
	done, ok := k.Done(r)
	require.True(t, ok)
	wait := time.Duration(r.CharEnd(Dah) * float64(100*ms))
	assert.Equal(t, last.Start.Add(last.Length+wait), done)
}

func TestItemReader(t *testing.T) {
	var r ItemReader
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
