package keyer

import (
	"math/rand/v2"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/code"
)

// rhythmGen keys text with random timing in set ranges, each in dits: the
// dah, the gap inside a character after a dit and after a dah, and the gap
// between characters. Every dit runs 0.85 to 1.2 dits.
type rhythmGen struct {
	name                               string
	dit                                time.Duration
	dah, insideDit, insideDah, between [2]float64
}

// rhythms covers textbook keying to a beginner's: long gaps after dahs, short
// dahs, and spacing whose classes overlap (sloppy).
var rhythms = []rhythmGen{
	{"textbook 20", 60 * ms, [2]float64{2.7, 3.5}, [2]float64{0.7, 1.5}, [2]float64{0.7, 1.5}, [2]float64{2.8, 4.5}},
	{"textbook 30", 40 * ms, [2]float64{2.7, 3.5}, [2]float64{0.7, 1.5}, [2]float64{0.7, 1.5}, [2]float64{2.8, 4.5}},
	{"farnsworth", 67 * ms, [2]float64{2.8, 3.3}, [2]float64{0.8, 1.2}, [2]float64{0.8, 1.2}, [2]float64{7, 12}},
	{"beginner 10", 120 * ms, [2]float64{2.5, 4}, [2]float64{0.4, 1.2}, [2]float64{1.5, 2.6}, [2]float64{5, 10}},
	{"beginner 6", 200 * ms, [2]float64{2.5, 4}, [2]float64{0.4, 1.2}, [2]float64{1.5, 2.6}, [2]float64{4, 12}},
	{"short dahs", 80 * ms, [2]float64{2.0, 2.5}, [2]float64{0.7, 1.3}, [2]float64{0.7, 1.3}, [2]float64{3, 5}},
	{"long inside", 150 * ms, [2]float64{2.6, 3.4}, [2]float64{1.8, 3.0}, [2]float64{1.8, 3.0}, [2]float64{7, 11}},
	{"sloppy", 100 * ms, [2]float64{2.2, 4.2}, [2]float64{0.5, 2.0}, [2]float64{0.5, 2.0}, [2]float64{3.5, 9}},
}

// simWords mixes common words, groups, an item of dits alone (HISS), one of
// dahs alone (MOM) and one with no gap inside a character (EETTE).
var simWords = strings.Fields("SEE MAKE NAME TIME LIKE KNOW THINK GOOD WANT RIGHT COME BACK JUST WORK HERE WELL DOWN NEED LOOK THANK PEOPLE NEVER QUITE ZERO JAZZ FOX VERY HELP SORRY MONEY WATER QUIZ HOUSE NIGHT KMRSU EETTE HISS MOM")

const simLetters = "KMURESNAPTLWIJZFOYVGQHBCDX"

func draw(rng *rand.Rand, r [2]float64) float64 { return r[0] + rng.Float64()*(r[1]-r[0]) }

// key keys text from start as straight key marks, with no elements.
func (g rhythmGen) key(text string, start time.Time, rng *rand.Rand) []Mark {
	var marks []Mark
	at := start
	units := func(n float64) time.Duration { return time.Duration(n * float64(g.dit)) }
	for i, r := range text {
		sym, ok := code.Character(r)
		if !ok {
			panic("no pattern for " + string(r))
		}
		if i > 0 {
			at = at.Add(units(draw(rng, g.between)))
		}
		for j, e := range sym.Pattern {
			if j > 0 {
				inside := g.insideDit
				if sym.Pattern[j-1] == '-' {
					inside = g.insideDah
				}
				at = at.Add(units(draw(rng, inside)))
			}
			length := units(draw(rng, [2]float64{0.85, 1.2}))
			if e == '-' {
				length = units(draw(rng, g.dah))
			}
			marks = append(marks, Mark{Start: at, Length: length})
			at = at.Add(length)
		}
	}
	return marks
}

// patterns returns text's character patterns.
func patterns(text string) []string {
	out := make([]string, 0, len(text))
	for _, r := range text {
		sym, _ := code.Character(r)
		out = append(out, sym.Pattern)
	}
	return out
}

// newRand returns a repeatable source. Each caller passes its own stream; a
// change of stream changes the misread counts docs/plans/dah-ratio.md
// records.
func newRand(seed, stream uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, stream)) // #nosec G404 -- tests need a repeatable sequence.
}

// spell returns the text patterns key, with # for a pattern that keys no
// character.
func spell(patterns []string) string {
	var b strings.Builder
	for _, p := range patterns {
		sym, ok := code.Decode(p)
		if !ok {
			b.WriteString("#")
			continue
		}
		b.WriteString(sym.Text)
	}
	return b.String()
}

// learner keys answers the way the send drill learns from them: it reads
// each against its dit and rhythm, and when the rhythm learns from it, moves
// the dit toward the answer's.
type learner struct {
	dit    time.Duration
	rhythm Rhythm
}

func newLearner() *learner { return &learner{dit: 60 * ms, rhythm: Textbook()} }

// answer reads marks keyed for text and reports whether they read as text.
func (l *learner) answer(text string, marks []Mark) bool {
	k := Read(marks, l.dit, l.rhythm)
	if l.rhythm.Learn(k, patterns(text)) {
		l.dit = Follow(l.dit, k.Dit)
	}
	return spell(k.Patterns()) == text
}
