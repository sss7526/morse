package keyer

import (
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
)

var t0 = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

// decodeAll feeds a decoder and collects its characters, flushing the last.
func decodeAll(d *Decoder, events []paddleEvent) []Char {
	var out []Char
	var last time.Time
	for _, ev := range events {
		last = t0.Add(ev.at)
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

func text(t *testing.T, chars []Char) string {
	t.Helper()
	var b strings.Builder
	for _, c := range chars {
		sym, ok := code.Decode(c.Pattern)
		if !assert.True(t, ok, "pattern %q decodes to no character", c.Pattern) {
			b.WriteString("#")
			continue
		}
		b.WriteString(sym.Text)
	}
	return b.String()
}

// courseText is the whole Koch course in groups of six.
const courseText = "KMURES NAPTLW I.JZ=F OY,VG5 /Q92H3 8B?47 C1D60X"

// keyCourse keys courseText on a straight key at wpm with the textbook
// spacing of rhythms[0], word gaps of 6 to 9 dits, and the dit growing 10
// percent longer from the first group to the last.
func keyCourse(wpm int, seed uint64) []paddleEvent {
	rng := rand.New(rand.NewPCG(seed, 3)) // #nosec G404 -- tests need a repeatable sequence.
	g := rhythms[0]
	base := float64(1200/wpm) * float64(time.Millisecond)
	groups := strings.Fields(courseText)
	var events []paddleEvent
	start := t0
	for i, group := range groups {
		g.dit = time.Duration(base * (1 + 0.1*float64(i)/float64(len(groups)-1)))
		marks := g.key(group, start, rng)
		for _, m := range marks {
			events = append(events, press(m.Start.Sub(t0), 0), release(m.Start.Add(m.Length).Sub(t0), 0))
		}
		end := marks[len(marks)-1].Start.Add(marks[len(marks)-1].Length)
		start = end.Add(time.Duration(draw(rng, [2]float64{6, 9}) * float64(g.dit)))
	}
	return events
}

func TestDecoderReadsTheWholeCourse(t *testing.T) {
	require.Equal(t, "textbook 20", rhythms[0].name)
	require.Equal(t, koch.LCWO, strings.ReplaceAll(courseText, " ", ""))
	for _, wpm := range []int{15, 20, 25} {
		for seed := range uint64(100) {
			// Every run starts from a 20 WPM estimate, whatever its speed.
			d := NewDecoder(60*time.Millisecond, CharGap, true)
			got := text(t, decodeAll(d, keyCourse(wpm, seed)))
			assert.Equal(t, strings.ReplaceAll(courseText, " ", ""), got, "%d WPM, seed %d", wpm, seed)
		}
	}
}

func TestDecoderFollowsSpeed(t *testing.T) {
	// Keyed at 12 WPM (100 ms dits) against a 20 WPM start.
	d := NewDecoder(60*time.Millisecond, CharGap, true)
	var events []paddleEvent
	at := time.Duration(0)
	for range 4 {
		for _, e := range "-.-" {
			length := 100 * ms
			if e == '-' {
				length = 300 * ms
			}
			events = append(events, press(at, 0), release(at+length, 0))
			at += length + 100*ms
		}
		at += 200 * ms
	}
	chars := decodeAll(d, events)
	assert.Equal(t, "KKKK", text(t, chars))
	assert.InDelta(t, float64(100*ms), float64(d.Dit()), float64(10*ms))
}

func TestFixedDecoderKeepsItsDit(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, false)
	decodeAll(d, []paddleEvent{press(0, 0), release(100*ms, 0)})
	assert.Equal(t, 60*time.Millisecond, d.Dit())
}

func TestDecoderClassifiesAtTwoDits(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, false)
	chars := decodeAll(d, []paddleEvent{
		press(0, 0), release(119*ms, 0),
		press(179*ms, 0), release(299*ms, 0),
	})
	require.Len(t, chars, 1)
	assert.Equal(t, ".-", chars[0].Pattern)
}

func TestDecoderDeadline(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, false)
	_, ok := d.Deadline()
	assert.False(t, ok, "no mark yet")

	d.Down(t0)
	_, ok = d.Deadline()
	assert.False(t, ok, "key down")

	d.Up(t0.Add(60 * ms))
	end, ok := d.Deadline()
	require.True(t, ok)
	assert.Equal(t, t0.Add(180*ms), end)

	_, ok = d.Flush(end.Add(-time.Nanosecond))
	assert.False(t, ok)
	c, ok := d.Flush(end)
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	assert.Equal(t, 60*time.Millisecond, c.Dit)

	_, ok = d.Flush(end.Add(time.Second))
	assert.False(t, ok, "a character flushes once")
}

func TestDecoderEndsCharactersAtItsGap(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, 3, false)
	d.Down(t0)
	d.Up(t0.Add(60 * ms))
	end, ok := d.Deadline()
	require.True(t, ok)
	assert.Equal(t, t0.Add(240*ms), end)
}

func TestDecoderCharGapsByElement(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, false)
	d.SetCharGaps(2, 4)
	d.Down(t0)
	d.Up(t0.Add(60 * ms))
	end, ok := d.Deadline()
	require.True(t, ok)
	assert.Equal(t, t0.Add(180*ms), end, "two dits after a dit")

	d.Down(t0.Add(120 * ms))
	d.Up(t0.Add(300 * ms))
	end, ok = d.Deadline()
	require.True(t, ok)
	assert.Equal(t, t0.Add(540*ms), end, "four dits after a dah")
}

func TestDecoderReadsFromTheLearnersDit(t *testing.T) {
	// A learner keys K and M with 100 ms dits, then R with a 135 ms first
	// dit. Started from 20 WPM, a decoder reads that dit as a dah. Started
	// from the estimate K and M left, it reads R.
	at := time.Duration(0)
	key := func(lengths ...time.Duration) []paddleEvent {
		var out []paddleEvent
		for _, length := range lengths {
			out = append(out, press(at, 0), release(at+length, 0))
			at += length + 100*ms
		}
		at += 300 * ms
		return out
	}
	km := append(key(300*ms, 100*ms, 300*ms), key(300*ms, 300*ms)...)
	r := key(135*ms, 300*ms, 100*ms)

	assert.Equal(t, "G", text(t, decodeAll(NewDecoder(60*time.Millisecond, CharGap, true), r)))

	earlier := NewDecoder(60*time.Millisecond, CharGap, true)
	require.Equal(t, "KM", text(t, decodeAll(earlier, km)))
	d := NewDecoder(earlier.Dit(), CharGap, true)
	assert.Equal(t, "R", text(t, decodeAll(d, r)))
}

func TestDownAfterTheDeadlineReturnsTheCharacter(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, false)
	d.Down(t0)
	d.Up(t0.Add(180 * ms))
	c, ok := d.Down(t0.Add(400 * ms))
	require.True(t, ok)
	assert.Equal(t, "-", c.Pattern)

	d.Up(t0.Add(460 * ms))
	c, ok = d.Flush(t0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	assert.Equal(t, t0.Add(400*ms), c.Marks[0].Start)
}

func TestDecoderIgnoresUpWithoutDown(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, true)
	d.Up(t0)
	_, ok := d.Deadline()
	assert.False(t, ok)
	assert.Equal(t, 60*time.Millisecond, d.Dit())
}

func TestDecoderReset(t *testing.T) {
	d := NewDecoder(60*time.Millisecond, CharGap, true)
	d.Down(t0)
	d.Up(t0.Add(100 * ms))
	dit := d.Dit()
	d.Down(t0.Add(150 * ms))
	d.Reset()
	_, ok := d.Deadline()
	assert.False(t, ok)
	_, ok = d.Flush(t0.Add(time.Minute))
	assert.False(t, ok)
	assert.Equal(t, dit, d.Dit())
}

func TestDecoderClampsItsEstimate(t *testing.T) {
	assert.Equal(t, minDit, NewDecoder(time.Millisecond, CharGap, true).Dit())
	assert.Equal(t, maxDit, NewDecoder(time.Second, CharGap, true).Dit())

	d := NewDecoder(minDit, CharGap, true)
	for i := range 40 {
		at := time.Duration(i) * time.Second
		d.Down(t0.Add(at))
		d.Up(t0.Add(at + 5*ms))
	}
	assert.Equal(t, minDit, d.Dit())
}

func TestCharTiming(t *testing.T) {
	c := Char{Marks: []Mark{
		{Element: Dah, Start: t0, Length: 200 * ms},
		{Element: Dit, Start: t0.Add(260 * ms), Length: 50 * ms},
		{Element: Dah, Start: t0.Add(400 * ms), Length: 160 * ms},
		{Element: Dit, Start: t0.Add(620 * ms), Length: 70 * ms},
	}}
	assert.Equal(t, []time.Duration{60 * ms, 90 * ms, 60 * ms}, c.Gaps())
	assert.Equal(t, 60*ms, c.MeanDit())
	assert.Equal(t, 180*ms, c.MeanDah())

	one := Char{Marks: []Mark{{Element: Dit, Start: t0, Length: 50 * ms}}}
	assert.Empty(t, one.Gaps())
	assert.Zero(t, one.MeanDah())
}

func TestDecoderReadsPaddleOutput(t *testing.T) {
	// An iambic B squeeze keys C; a fixed decoder at the keyer's speed reads
	// the marks the keyer sent.
	d20 := durations20(t)
	events := []paddleEvent{press(0, Dah), press(10*ms, Dit), release(400*ms, Dah), release(400*ms, Dit)}
	sent := run(newPaddle(t, IambicB), d20, events, 2*time.Second)

	d := NewDecoder(d20.Dit, CharGap, false)
	var marks []paddleEvent
	for _, m := range sent {
		length := d20.Dit
		if m.e == Dah {
			length = d20.Dah
		}
		marks = append(marks, press(m.at, 0), release(m.at+length, 0))
	}
	assert.Equal(t, "C", text(t, decodeAll(d, marks)))
}
