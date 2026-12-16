package keyer

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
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

// readKeytest parses morse keytest output: "seconds press|release key"
// lines, and a "# expect: TEXT" comment. Repeats and other lines are skipped.
func readKeytest(t *testing.T, path string) ([]paddleEvent, string) {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- test fixture path.
	require.NoError(t, err)
	var events []paddleEvent
	var expect string
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSuffix(line, "\n")
		if rest, ok := strings.CutPrefix(line, "# expect: "); ok {
			expect = rest
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || (fields[1] != "press" && fields[1] != "release") {
			continue
		}
		sec, err := strconv.ParseFloat(fields[0], 64)
		require.NoError(t, err, line)
		at := time.Duration(sec * float64(time.Second))
		events = append(events, paddleEvent{at: at, down: fields[1] == "press"})
	}
	require.NotEmpty(t, expect, "%s has no expect line", path)
	return events, expect
}

func TestDecoderFixtures(t *testing.T) {
	paths, err := filepath.Glob("testdata/*.txt")
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			events, expect := readKeytest(t, path)
			// Every fixture starts from a 20 WPM estimate, whatever its speed.
			d := NewDecoder(60*time.Millisecond, CharGap, true)
			got := text(t, decodeAll(d, events))
			assert.Equal(t, strings.ReplaceAll(expect, " ", ""), got)
		})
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
