package keyer

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

const cqText = "CQ CQ DE W1XYZ K"

// newText returns a ReadText Keying of kind at speed s, from a straight key
// dit of dit, or none saved when dit is 0.
func newText(t *testing.T, kind Kind, s timing.Speed, dit time.Duration) *Keying {
	t.Helper()
	p := Profile{}
	if dit > 0 {
		p[Straight] = &Hand{Dit: dit}
	}
	k, err := NewKeying(kind, timingtest.Durations(t, s), p, ReadText)
	require.NoError(t, err)
	return k
}

// readText keys marks into k, as a paddle's elements when they have them, and
// returns the text of the characters it ends.
func readText(k *Keying, marks []Mark) string {
	var b strings.Builder
	add := func(c Char, ok bool) {
		if !ok {
			return
		}
		if c.WordStart {
			b.WriteByte(' ')
		}
		b.WriteString(spell([]string{c.Pattern}))
	}
	for _, m := range marks {
		if m.Element != 0 {
			add(k.Element(m.Element, m.Start))
			continue
		}
		add(k.Down(m.Start))
		k.Up(m.Start.Add(m.Length))
	}
	if end, ok := k.Deadline(); ok {
		add(k.Flush(end))
	}
	return b.String()
}

// steady returns a generator that keys exact marks and inside gaps at dit, and
// gaps of between dits after each character.
func steady(dit time.Duration, between float64) rhythmGen {
	one, three := [2]float64{1, 1}, [2]float64{3, 3}
	return rhythmGen{dit: dit, ditLen: one, dah: three, insideDit: one, insideDah: one, between: [2]float64{between, between}}
}

// asPaddle gives marks keyed at dit the elements a paddle would send.
func asPaddle(marks []Mark, dit time.Duration) []Mark {
	marks = slices.Clone(marks)
	for i := range marks {
		marks[i].Element = Dit
		if marks[i].Length > 2*dit {
			marks[i].Element = Dah
		}
	}
	return marks
}

func TestTextReadsStandardSpacing(t *testing.T) {
	marks := steady(60*ms, 3).keyWords(cqText, 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, cqText, readText(newText(t, Straight, speed20, 0), marks))
	assert.Equal(t, cqText, readText(newText(t, IambicB, speed20, 0), asPaddle(marks, 60*ms)))
}

func TestTextReadsTextbookKeying(t *testing.T) {
	misread := 0
	for _, g := range rhythmGens[:2] {
		require.Contains(t, g.name, "textbook")
		for seed := range uint64(40) {
			rng := testutil.Rand(seed, 21)
			words := make([]string, 60)
			for i := range words {
				words[i] = simWords[rng.IntN(len(simWords))]
			}
			text := strings.Join(words, " ")
			k := newText(t, Straight, speed20, g.dit)
			if readText(k, g.keyWords(text, 7.0/3, rng)) != text {
				misread++
			}
		}
	}
	// The longest gaps between letters, 4.5 dits, pass the cut for a word when
	// the dits around them run short.
	assert.LessOrEqual(t, misread, 6, "runs of 60 words with a misread, of 80")
}

func TestTextFollowsTheSpeed(t *testing.T) {
	for _, wpm := range []float64{8, 12, 15, 25, 30} {
		dit := timingtest.Durations(t, timing.Speed{WPM: wpm}).Dit
		marks := steady(dit, 3).keyWords(cqText, 7.0/3, testutil.Rand(0, 0))
		assert.Equal(t, cqText, readText(newText(t, Straight, speed20, dit), marks), "%v WPM", wpm)
	}

	k := newText(t, Straight, speed20, 0)
	for _, wpm := range []float64{20, 12, 25, 10, 30} {
		dit := timingtest.Durations(t, timing.Speed{WPM: wpm}).Dit
		k.Reset()
		got := readText(k, steady(dit, 3).keyWords("CQ CQ CQ TEST", 7.0/3, testutil.Rand(0, 0)))
		assert.True(t, strings.HasSuffix(got, " CQ CQ TEST"), "%v WPM read as %q", wpm, got)
	}
}

func TestTextRereadsTheCharacterAtANewSpeed(t *testing.T) {
	// From 100 ms dits, the 144 ms dah of a 25 WPM A reads as a dit until
	// the dit before it shows the speed.
	k := newText(t, Straight, speed20, 100*ms)
	keyMarks(k, exact("A", 48*ms))
	assert.Equal(t, ".-", k.Partial())
}

func TestTextShrugsOffASlip(t *testing.T) {
	const text = "CQ CQ DE W1XYZ W1XYZ K"
	marks := steady(60*ms, 3).keyWords(text, 7.0/3, testutil.Rand(0, 0))
	for _, slip := range []time.Duration{0, 5 * ms, 10 * ms, 30 * ms, 800 * ms, 3 * time.Second, time.Minute} {
		slipped := slices.Clone(marks)
		slipped[2].Length = slip // the second dah of the C
		for i := 3; i < len(slipped); i++ {
			slipped[i].Start = slipped[i].Start.Add(slip - marks[2].Length)
		}
		got := readText(newText(t, Straight, speed20, 60*ms), slipped)
		assert.True(t, strings.HasSuffix(got, "CQ DE W1XYZ W1XYZ K"), "a mark of %v reads %q", slip, got)
	}
}

func TestTextBoundsTheSpeed(t *testing.T) {
	for dit, want := range map[time.Duration]time.Duration{5 * ms: minDit, time.Second: maxDit} {
		k := newText(t, Straight, speed20, dit)
		keyMarks(k, exact("PARIS", dit))
		assert.Equal(t, want, k.decoder.Dit())
	}
}

func TestTextCutsHalfway(t *testing.T) {
	for _, tc := range []struct {
		gap  time.Duration
		want string
	}{
		{119 * ms, "I"},
		{120 * ms, "EE"},
		{299 * ms, "EE"},
		{300 * ms, "E E"},
	} {
		marks := []Mark{{Start: testutil.T0, Length: 60 * ms}, {Start: testutil.T0.Add(60*ms + tc.gap), Length: 60 * ms}}
		assert.Equal(t, tc.want, readText(newText(t, Straight, speed20, 0), marks), "straight key, %v", tc.gap)
		assert.Equal(t, tc.want, readText(newText(t, Tap, speed20, 0), asPaddle(marks, 60*ms)), "paddle, %v", tc.gap)
	}
}

func TestTextShowsLongGapsAsSpaces(t *testing.T) {
	marks := steady(60*ms, 8).keyWords("CQ K", 2, testutil.Rand(0, 0))
	assert.Equal(t, "C Q K", readText(newText(t, Straight, speed20, 0), marks))
}

func TestTextFarnsworth(t *testing.T) {
	speed := timing.Speed{WPM: 18, FWPM: 9}
	d := timingtest.Durations(t, speed)
	between := float64(d.CharGap) / float64(d.Dit)
	require.Greater(t, between, 10.0)
	spaced := steady(d.Dit, between).keyWords(cqText, 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, cqText, readText(newText(t, Straight, speed, d.Dit), spaced))

	standard := steady(d.Dit, 3).keyWords(cqText, 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, "CQCQDEW1XYZK", readText(newText(t, Straight, speed, d.Dit), standard), "words too close for the set spacing")
}

func TestTextIgnoresTheLearnedRhythm(t *testing.T) {
	learned := func() Profile {
		return Profile{Straight: {Dit: 60 * ms, Rhythm: Rhythm{
			DahLength: {Dits: 5, Spread: 0.1}, InsideDit: {Dits: 3, Spread: 0.1}, InsideDah: {Dits: 3, Spread: 0.1},
			BetweenDit: {Dits: 9, Spread: 0.1}, BetweenDah: {Dits: 9, Spread: 0.1},
		}}}
	}
	p := learned()
	k := newKeying(t, Straight, p, ReadText)
	marks := steady(60*ms, 3).keyWords(cqText, 7.0/3, testutil.Rand(0, 0))
	assert.Equal(t, cqText, readText(k, marks))
	assert.Equal(t, learned(), p, "nothing learned")
}

func TestTextKeepsTheMarkThatEndsACharacter(t *testing.T) {
	marks := steady(60*ms, 3).key("ET", testutil.T0, testutil.Rand(0, 0))
	for kind, keyed := range map[Kind][]Mark{Straight: marks, Tap: asPaddle(marks, 60*ms)} {
		k := newText(t, kind, speed20, 0)
		assert.Equal(t, "ET", readText(k, keyed), kind)
	}
}

func TestTextFirstCharacterStartsNoWord(t *testing.T) {
	k := newText(t, Straight, speed20, 0)
	first := exact("E", 60*ms)
	assert.Equal(t, "E", readText(k, first))
	k.Reset()
	later := first[0]
	later.Start = later.Start.Add(time.Minute)
	assert.Equal(t, "E", readText(k, []Mark{later}), "a minute after the text a reset cleared")
}

func TestTextTiming(t *testing.T) {
	k := newText(t, Straight, speed20, 0)
	assert.Equal(t, TextTiming{Dit: 60 * ms}, k.Timing(), "nothing keyed")

	readText(k, exact("PARIS", 60*ms))
	got := k.Timing()
	assert.InDelta(t, 60*ms, got.Dit, float64(ms))
	assert.InDelta(t, 3, got.Dah, 0.01)
	assert.InDelta(t, 1, got.Inside, 0.01)
	assert.Zero(t, got.Letter, "four gaps between letters show no spacing yet")

	for _, between := range []float64{3, 8} {
		k := newText(t, Straight, speed20, 0)
		readText(k, steady(60*ms, between).keyWords("PARIS PARIS PARIS", 7.0/3, testutil.Rand(0, 0)))
		got := k.Timing()
		assert.InDelta(t, between, got.Letter, 0.05)
		assert.InDelta(t, between*7/3, got.Word, 0.1)
	}
}

func TestTextTimingCoversTheLatestText(t *testing.T) {
	k := newText(t, Straight, speed20, 0)
	readText(k, steady(60*ms, 8).keyWords("PARIS PARIS PARIS PARIS PARIS", 7.0/3, testutil.Rand(0, 0)))
	require.InDelta(t, 8, k.Timing().Letter, 0.05)
	later := steady(90*ms, 3).keyWords("PARIS PARIS PARIS PARIS PARIS", 7.0/3, testutil.Rand(0, 0))
	for i := range later {
		later[i].Start = later[i].Start.Add(time.Minute)
	}
	readText(k, later)
	got := k.Timing()
	assert.InDelta(t, 90*ms, got.Dit, float64(ms), "the earlier 60 ms dits are out of the last 12 characters")
	assert.InDelta(t, 3, got.Letter, 0.05, "the earlier gaps are out of the last 20")

	k.Reset()
	got = k.Timing()
	assert.Zero(t, got.Dah)
	assert.Zero(t, got.Letter, "a reset forgets the timing")
}

func TestTextTimingTakesTheLetterGapLow(t *testing.T) {
	// Four gaps between letters and five between words: the middle one is a
	// word gap.
	k := newText(t, Straight, speed20, 0)
	readText(k, steady(60*ms, 3).keyWords("IS IS IS IS E E", 7.0/3, testutil.Rand(0, 0)))
	got := k.Timing()
	assert.InDelta(t, 3, got.Letter, 0.05)
	assert.InDelta(t, 7, got.Word, 0.1)

	// A few short gaps do not set the figure either.
	k = newText(t, Straight, speed20, 0)
	var marks []Mark
	at := testutil.T0
	for _, gap := range []float64{2.2, 2.2, 6, 6, 6, 6, 6, 6, 0} {
		marks = append(marks, Mark{Start: at, Length: 60 * ms})
		at = at.Add(60*ms + time.Duration(gap*float64(60*ms)))
	}
	readText(k, marks)
	assert.Greater(t, k.Timing().Letter, 4.0)
}

func TestTextTimingLeavesOutAPause(t *testing.T) {
	k := newText(t, Straight, speed20, 0)
	marks := steady(60*ms, 3).keyWords("PARIS PARIS", 7.0/3, testutil.Rand(0, 0))
	readText(k, marks)
	later := exact("K", 60*ms)
	for i := range later {
		later[i].Start = marks[len(marks)-1].Start.Add(later[i].Start.Sub(testutil.T0) + 10*time.Second)
	}
	readText(k, later)
	got := k.Timing()
	assert.InDelta(t, 3, got.Letter, 0.05)
	assert.InDelta(t, 7, got.Word, 0.1, "ten seconds of silence is no word gap")
}
