package keyer

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

const ms = time.Millisecond

// speed20 keys a 60 ms dit, a 180 ms dah and a 60 ms element gap.
var speed20 = timing.Speed{WPM: 20}

// ditSpread is the range of dit lengths, in dits, that each generator in
// rhythmGens keys.
var ditSpread = [2]float64{0.85, 1.2}

// rhythmGens covers textbook keying to a beginner's: long gaps after dahs,
// short dahs, and spacing whose classes overlap (sloppy). Each test draws its
// timing from testutil.Rand with its own stream, and a change of seed or
// stream changes the misread counts the rhythm tests log.
var rhythmGens = []rhythmGen{
	{"textbook 20", 60 * ms, ditSpread, [2]float64{2.7, 3.5}, [2]float64{0.7, 1.5}, [2]float64{0.7, 1.5}, [2]float64{2.8, 4.5}},
	{"textbook 30", 40 * ms, ditSpread, [2]float64{2.7, 3.5}, [2]float64{0.7, 1.5}, [2]float64{0.7, 1.5}, [2]float64{2.8, 4.5}},
	{"farnsworth", 67 * ms, ditSpread, [2]float64{2.8, 3.3}, [2]float64{0.8, 1.2}, [2]float64{0.8, 1.2}, [2]float64{7, 12}},
	{"beginner 10", 120 * ms, ditSpread, [2]float64{2.5, 4}, [2]float64{0.4, 1.2}, [2]float64{1.5, 2.6}, [2]float64{5, 10}},
	{"beginner 6", 200 * ms, ditSpread, [2]float64{2.5, 4}, [2]float64{0.4, 1.2}, [2]float64{1.5, 2.6}, [2]float64{4, 12}},
	{"short dahs", 80 * ms, ditSpread, [2]float64{2.0, 2.5}, [2]float64{0.7, 1.3}, [2]float64{0.7, 1.3}, [2]float64{3, 5}},
	{"long inside", 150 * ms, ditSpread, [2]float64{2.6, 3.4}, [2]float64{1.8, 3.0}, [2]float64{1.8, 3.0}, [2]float64{7, 11}},
	{"sloppy", 100 * ms, ditSpread, [2]float64{2.2, 4.2}, [2]float64{0.5, 2.0}, [2]float64{0.5, 2.0}, [2]float64{3.5, 9}},
}

type paddleEvent struct {
	at   time.Duration
	e    Element
	down bool
}

func press(at time.Duration, e Element) paddleEvent   { return paddleEvent{at, e, true} }
func release(at time.Duration, e Element) paddleEvent { return paddleEvent{at, e, false} }

type sentMark struct {
	at time.Duration
	e  Element
}

// rhythmGen keys text with random timing in set ranges, each in dits: the
// dit, the dah, the gap inside a character after a dit and after a dah, and
// the gap between characters. A range whose ends are equal keys that length
// exactly.
type rhythmGen struct {
	name                                       string
	dit                                        time.Duration
	ditLen, dah, insideDit, insideDah, between [2]float64
}

// keyWords keys the words of text from testutil.T0 as straight key marks, with
// word gaps wordGap times as long as g's gaps between characters.
func (g rhythmGen) keyWords(text string, wordGap float64, rng *rand.Rand) []Mark {
	var marks []Mark
	at := testutil.T0
	for i, w := range strings.Fields(text) {
		if i > 0 {
			at = at.Add(time.Duration(draw(rng, g.between) * wordGap * float64(g.dit)))
		}
		marks = append(marks, g.key(w, at, rng)...)
		last := marks[len(marks)-1]
		at = last.Start.Add(last.Length)
	}
	return marks
}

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
			length := units(draw(rng, g.ditLen))
			if e == '-' {
				length = units(draw(rng, g.dah))
			}
			marks = append(marks, Mark{Start: at, Length: length})
			at = at.Add(length)
		}
	}
	return marks
}

func paddleOf(t *testing.T, kind Kind) Paddle {
	t.Helper()
	k, err := newPaddle(kind, timingtest.Durations(t, speed20))
	require.NoError(t, err)
	return k
}

// run drives k the way the synthesizer does: Next at each element boundary,
// and once a millisecond while idle. Events at a millisecond apply before
// that millisecond's call.
func run(k Paddle, d timing.Durations, events []paddleEvent, until time.Duration) []sentMark {
	var out []sentMark
	var free time.Duration
	for t := time.Duration(0); t <= until; t += ms {
		for _, ev := range events {
			if ev.at != t {
				continue
			}
			if ev.down {
				k.Press(ev.e)
			} else {
				k.Release(ev.e)
			}
		}
		if t < free {
			continue
		}
		mark, space, ok := k.Next()
		if !ok {
			continue
		}
		e := Dit
		if mark == d.Mark(true) {
			e = Dah
		}
		out = append(out, sentMark{t, e})
		free = t + mark + space
	}
	return out
}

func newKeying(t *testing.T, kind Kind, p Profile, reading Reading) *Keying {
	t.Helper()
	k, err := NewKeying(kind, timingtest.Durations(t, speed20), p, reading)
	require.NoError(t, err)
	return k
}

// keyMarks presses and releases a straight key for each mark, and returns
// the characters the presses ended.
func keyMarks(k *Keying, marks []Mark) []Char {
	var out []Char
	for _, m := range marks {
		if c, ok := k.Down(m.Start); ok {
			out = append(out, c)
		}
		k.Up(m.Start.Add(m.Length))
	}
	return out
}

// exact keys text with textbook timing at dit, as straight key marks with no
// elements.
func exact(text string, dit time.Duration) []Mark { return spaced(text, dit, 1, 3) }

// spaced keys text at dit as straight key marks with no elements, inside
// dits apart within a character and between dits apart from one character
// to the next.
func spaced(text string, dit time.Duration, inside, between float64) []Mark {
	g := rhythmGen{
		dit:       dit,
		ditLen:    [2]float64{1, 1},
		dah:       [2]float64{3, 3},
		insideDit: [2]float64{inside, inside},
		insideDah: [2]float64{inside, inside},
		between:   [2]float64{between, between},
	}
	return g.key(text, testutil.T0, testutil.Rand(0, 0))
}

func draw(rng *rand.Rand, r [2]float64) float64 { return r[0] + rng.Float64()*(r[1]-r[0]) }

// patterns returns text's character patterns.
func patterns(text string) []string {
	out := make([]string, 0, len(text))
	for _, r := range text {
		sym, _ := code.Character(r)
		out = append(out, sym.Pattern)
	}
	return out
}

// encode returns text's words.
func encode(text string) []code.Word {
	words, err := code.Encode(text)
	if err != nil {
		panic(err)
	}
	return words
}

// spell returns the text patterns key, with code.Unreadable for a pattern
// that keys no character.
func spell(patterns []string) string {
	var b strings.Builder
	for _, p := range patterns {
		if sym, ok := code.Decode(p); ok {
			b.WriteString(sym.Text)
		} else {
			b.WriteRune(code.Unreadable)
		}
	}
	return b.String()
}
