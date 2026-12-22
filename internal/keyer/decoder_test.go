package keyer

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

// courseText is the whole Koch course in groups of six.
const courseText = "KMURES NAPTLW I.JZ=F OY,VG5 /Q92H3 8B?47 C1D60X"

// decodeAll feeds a decoder and collects its characters, flushing the last.
func decodeAll(d *decoder, events []paddleEvent) []Char {
	var out []Char
	var last time.Time
	for _, ev := range events {
		last = testutil.T0.Add(ev.at)
		if ev.down {
			if c, ok := d.Down(last); ok {
				out = append(out, c)
			}
		} else {
			d.Up(last)
		}
	}
	if c, ok := d.Flush(last.Add(time.Minute)); ok {
		out = append(out, c)
	}
	return out
}

// keyEvents returns the straight key presses and releases that key marks.
func keyEvents(marks []Mark) []paddleEvent {
	out := make([]paddleEvent, 0, 2*len(marks))
	for _, m := range marks {
		out = append(out, press(m.Start.Sub(testutil.T0), 0), release(m.Start.Add(m.Length).Sub(testutil.T0), 0))
	}
	return out
}

func text(chars []Char) string { return spell(Keyed{chars: chars}.Patterns()) }

// keyCourse keys courseText on a straight key at wpm with the textbook
// spacing of rhythmGens[0] inside each character, 4.5 to 6 dits between
// characters, 6 to 9 between words, and the dit growing 10 percent longer
// from the first group to the last.
func keyCourse(wpm int, seed uint64) []paddleEvent {
	rng := testutil.Rand(seed, 3)
	g := rhythmGens[0]
	g.between = [2]float64{4.5, 6}
	base := float64(1200/wpm) * float64(time.Millisecond)
	groups := strings.Fields(courseText)
	var events []paddleEvent
	start := testutil.T0
	for i, group := range groups {
		g.dit = time.Duration(base * (1 + 0.1*float64(i)/float64(len(groups)-1)))
		marks := g.key(group, start, rng)
		events = append(events, keyEvents(marks)...)
		end := marks[len(marks)-1].Start.Add(marks[len(marks)-1].Length)
		start = end.Add(time.Duration(draw(rng, [2]float64{6, 9}) * float64(g.dit)))
	}
	return events
}

func TestDecoderReadsTheWholeCourse(t *testing.T) {
	require.Equal(t, "textbook 20", rhythmGens[0].name)
	require.Equal(t, koch.Order, strings.ReplaceAll(courseText, " ", ""))
	for _, wpm := range []int{15, 20, 25} {
		for seed := range uint64(100) {
			// Every run starts from a 20 WPM estimate, whatever its speed.
			d := newDecoder(60*time.Millisecond, Rhythm{}, true)
			got := text(decodeAll(d, keyCourse(wpm, seed)))
			assert.Equal(t, strings.ReplaceAll(courseText, " ", ""), got, "%d WPM, seed %d", wpm, seed)
		}
	}
}

func TestDecoderFollowsSpeed(t *testing.T) {
	// Keyed at 12 WPM (100 ms dits) against a 20 WPM start.
	d := newDecoder(60*time.Millisecond, Rhythm{}, true)
	chars := decodeAll(d, keyEvents(exact("KKKK", 100*ms)))
	assert.Equal(t, "KKKK", text(chars))
	assert.InDelta(t, float64(100*ms), float64(d.Dit()), float64(10*ms))
}

func TestFixedDecoderKeepsItsDit(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{}, false)
	decodeAll(d, []paddleEvent{press(0, 0), release(100*ms, 0)})
	assert.Equal(t, 60*time.Millisecond, d.Dit())
}

func TestDecoderCutsAtTheLearnedDah(t *testing.T) {
	marks := []paddleEvent{
		press(0, 0), release(80*ms, 0),
		press(140*ms, 0), release(235*ms, 0),
		press(295*ms, 0), release(405*ms, 0),
	}
	for name, tc := range map[string]struct {
		rhythm Rhythm
		want   string
	}{
		"textbook, cut at 104 ms":        {Rhythm{}, "..-"},
		"a dah of 2.25 dits, cut at 90":  {Rhythm{DahLength: {Dits: 2.25, Spread: 0.3}}, ".--"},
		"a dah of 4 dits, cut at 120 ms": {Rhythm{DahLength: {Dits: 4, Spread: 0.3}}, "..."},
	} {
		chars := decodeAll(newDecoder(60*time.Millisecond, tc.rhythm, false), marks)
		require.Len(t, chars, 1, name)
		assert.Equal(t, tc.want, chars[0].Pattern, name)
	}
}

func TestDecoderTakesTheDitFromTheLearnedDah(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{DahLength: {Dits: 2, Spread: 0.3}}, true)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(160 * ms))
	assert.Equal(t, 65*ms, d.Dit(), "a quarter of the way to 80 ms")
}

func TestDecoderReadsEachLearner(t *testing.T) {
	for _, g := range rhythmGens {
		late := 0
		for seed := range uint64(20) {
			_, n := loneChars(t, g, seed, true)
			late += n
		}
		assert.LessOrEqual(t, late, 10, "%s: characters misread of 5000, past the first 50 of each run", g.name)
	}
}

func TestDecoderDeadline(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{}, false)
	_, ok := d.Deadline()
	assert.False(t, ok, "no mark yet")

	d.Down(testutil.T0)
	_, ok = d.Deadline()
	assert.False(t, ok, "key down")

	d.Up(testutil.T0.Add(60 * ms))
	end, ok := d.Deadline()
	require.True(t, ok)
	assert.Equal(t, testutil.T0.Add(240*ms), end)

	_, ok = d.Flush(end.Add(-time.Nanosecond))
	assert.False(t, ok)
	c, ok := d.Flush(end)
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	assert.Equal(t, 60*time.Millisecond, c.dit)

	_, ok = d.Flush(end.Add(time.Second))
	assert.False(t, ok, "a character flushes once")
}

func TestDecoderEndsCharactersAtTheLearnedGap(t *testing.T) {
	// The gap after a dah ends a character tail deviations above its mean.
	rhythm := Rhythm{InsideDah: {Dits: 4 * math.Exp(-tail*startSpread), Spread: startSpread}}
	d := newDecoder(60*time.Millisecond, rhythm, false)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(60 * ms))
	end, ok := d.Deadline()
	require.True(t, ok)
	assert.Equal(t, testutil.T0.Add(240*ms), end, "three dits after a dit")

	d.Down(testutil.T0.Add(120 * ms))
	d.Up(testutil.T0.Add(300 * ms))
	end, ok = d.Deadline()
	require.True(t, ok)
	assert.WithinDuration(t, testutil.T0.Add(540*ms), end, time.Microsecond, "four dits after a dah")
}

func TestDecoderReadsFromTheLearnersDit(t *testing.T) {
	// A learner keys K and M with 100 ms dits, then R with a 135 ms first
	// dit. Started from 20 WPM, a decoder reads that dit as a dah. Started
	// from the estimate K and M left, it reads R.
	at := time.Duration(0)
	key := func(lengths ...time.Duration) []paddleEvent {
		var marks []Mark
		for _, length := range lengths {
			marks = append(marks, Mark{Start: testutil.T0.Add(at), Length: length})
			at += length + 100*ms
		}
		at += 300 * ms
		return keyEvents(marks)
	}
	km := append(key(300*ms, 100*ms, 300*ms), key(300*ms, 300*ms)...)
	r := key(135*ms, 300*ms, 100*ms)

	assert.Equal(t, "G", text(decodeAll(newDecoder(60*time.Millisecond, Rhythm{}, true), r)))

	earlier := newDecoder(60*time.Millisecond, Rhythm{}, true)
	require.Equal(t, "KM", text(decodeAll(earlier, km)))
	d := newDecoder(earlier.Dit(), Rhythm{}, true)
	assert.Equal(t, "R", text(decodeAll(d, r)))
}

func TestDownAfterTheDeadlineReturnsTheCharacter(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{}, false)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(180 * ms))
	c, ok := d.Down(testutil.T0.Add(400 * ms))
	require.True(t, ok)
	assert.Equal(t, "-", c.Pattern)

	d.Up(testutil.T0.Add(460 * ms))
	c, ok = d.Flush(testutil.T0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	assert.Equal(t, testutil.T0.Add(400*ms), c.Marks[0].Start)
}

func TestDecoderIgnoresUpWithoutDown(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{}, true)
	d.Up(testutil.T0)
	_, ok := d.Deadline()
	assert.False(t, ok)
	assert.Equal(t, 60*time.Millisecond, d.Dit())
}

func TestDecoderReset(t *testing.T) {
	d := newDecoder(60*time.Millisecond, Rhythm{}, true)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(100 * ms))
	dit := d.Dit()
	d.Down(testutil.T0.Add(150 * ms))
	d.Reset()
	_, ok := d.Deadline()
	assert.False(t, ok)
	_, ok = d.Flush(testutil.T0.Add(time.Minute))
	assert.False(t, ok)
	assert.Equal(t, dit, d.Dit())
}

func TestDecoderClipsEachSample(t *testing.T) {
	// A 900 ms dah samples a 300 ms dit, clipped to twice the 60 ms estimate;
	// a 10 ms dit clips to half of it.
	d := newDecoder(60*time.Millisecond, Rhythm{}, true)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(900 * ms))
	assert.Equal(t, 60*ms+time.Duration(adaptWeight*float64(60*ms)), d.Dit())

	d = newDecoder(60*time.Millisecond, Rhythm{}, true)
	d.Down(testutil.T0)
	d.Up(testutil.T0.Add(10 * ms))
	assert.Equal(t, 60*ms-time.Duration(adaptWeight*float64(30*ms)), d.Dit())
}

func TestDecoderClampsItsEstimate(t *testing.T) {
	assert.Equal(t, minDit, newDecoder(time.Millisecond, Rhythm{}, true).Dit())
	assert.Equal(t, maxDit, newDecoder(time.Second, Rhythm{}, true).Dit())

	d := newDecoder(minDit, Rhythm{}, true)
	for i := range 40 {
		at := time.Duration(i) * time.Second
		d.Down(testutil.T0.Add(at))
		d.Up(testutil.T0.Add(at + 5*ms))
	}
	assert.Equal(t, minDit, d.Dit())
}

func TestDecoderReadsPaddleOutput(t *testing.T) {
	// An iambic B squeeze keys C; a fixed decoder at the keyer's speed reads
	// the marks the keyer sent.
	d20 := timingtest.Durations(t, speed20)
	events := []paddleEvent{press(0, Dah), press(10*ms, Dit), release(400*ms, Dah), release(400*ms, Dit)}
	sent := run(paddleOf(t, IambicB), d20, events, 2*time.Second)

	d := newDecoder(d20.Dit, Rhythm{}, false)
	var marks []Mark
	for _, m := range sent {
		marks = append(marks, Mark{Start: testutil.T0.Add(m.at), Length: d20.Mark(m.e == Dah)})
	}
	assert.Equal(t, "C", text(decodeAll(d, keyEvents(marks))))
}

func TestCharGaps(t *testing.T) {
	c := Char{Marks: []Mark{
		{Element: Dah, Start: testutil.T0, Length: 200 * ms},
		{Element: Dit, Start: testutil.T0.Add(260 * ms), Length: 50 * ms},
		{Element: Dah, Start: testutil.T0.Add(400 * ms), Length: 160 * ms},
		{Element: Dit, Start: testutil.T0.Add(620 * ms), Length: 70 * ms},
	}}
	assert.Equal(t, []time.Duration{60 * ms, 90 * ms, 60 * ms}, c.Gaps())

	one := Char{Marks: []Mark{{Element: Dit, Start: testutil.T0, Length: 50 * ms}}}
	assert.Empty(t, one.Gaps())
}
