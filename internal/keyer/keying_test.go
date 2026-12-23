package keyer

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
	"github.com/sss7526/morse/internal/timing/timingtest"
)

// keyChar keys marks as one character and returns it, ended by the silence
// after it.
func keyChar(t *testing.T, k *Keying, marks []Mark) Char {
	t.Helper()
	require.Empty(t, keyMarks(k, marks), "the marks key one character")
	end, ok := k.Deadline()
	require.True(t, ok)
	c, ok := k.Flush(end)
	require.True(t, ok)
	return c
}

// lastUp returns when the last of marks ends.
func lastUp(marks []Mark) time.Time {
	m := marks[len(marks)-1]
	return m.Start.Add(m.Length)
}

func TestNewKeyingRejectsAnUnknownKeyer(t *testing.T) {
	_, err := NewKeying("bug", timingtest.Durations(t, speed20), Profile{}, ReadChars)
	require.Error(t, err)
}

func TestKeyingStartsAStraightKeyFromTheLearnedDit(t *testing.T) {
	mark := []Mark{{Start: testutil.T0, Length: 150 * ms}}

	learned := keyChar(t, newKeying(t, Straight, Profile{Straight: {Dit: 100 * ms}}, ReadChars), mark)
	fresh := keyChar(t, newKeying(t, Straight, Profile{}, ReadChars), mark)

	assert.Equal(t, ".", learned.Pattern, "150 ms is under two of the learned 100 ms dits")
	assert.Equal(t, "-", fresh.Pattern, "150 ms passes two of 20 WPM's 60 ms dits")
}

func TestKeyingKeysAPaddleAtTheSetSpeed(t *testing.T) {
	k := newKeying(t, IambicB, Profile{Straight: {Dit: 100 * ms}}, ReadChars)

	_, ok := k.Element(Dah, testutil.T0)
	require.False(t, ok)
	end, ok := k.Deadline()
	require.True(t, ok)
	c, ok := k.Flush(end)

	require.True(t, ok)
	assert.Equal(t, "-", c.Pattern, "a 180 ms dah against the set 60 ms dit, whatever the straight key learned")
	assert.Equal(t, testutil.T0.Add(180*ms+3*60*ms), end, "the textbook rhythm ends it 3 dits after the dah")
}

func TestKeyingReadsAPaddleAtAnySpeed(t *testing.T) {
	for _, wpm := range []float64{1, 20, 95, 200} {
		d := timingtest.Durations(t, timing.Speed{WPM: wpm})
		k, err := NewKeying(IambicB, d, Profile{}, ReadChars)
		require.NoError(t, err)
		at := testutil.T0
		for _, e := range []Element{Dah, Dit, Dah, Dit} {
			_, ok := k.Element(e, at)
			require.False(t, ok, "%g WPM", wpm)
			at = at.Add(d.Mark(e == Dah) + d.ElementGap)
		}
		end, ok := k.Deadline()
		require.True(t, ok)
		c, ok := k.Flush(end)
		require.True(t, ok)
		assert.Equal(t, "-.-.", c.Pattern, "%g WPM", wpm)
	}
}

func TestKeyingEndsCharactersAtTheLearnedRhythm(t *testing.T) {
	rhythm := Rhythm{InsideDah: {Dits: 4 * math.Exp(-tail*startSpread), Spread: startSpread}}
	require.InDelta(t, 4, rhythm.loneCharEnd(Dah), 1e-9)

	for name, tc := range map[string]struct {
		kind    Kind
		profile Profile
		dits    float64
	}{
		"its own rhythm":   {Straight, Profile{Straight: {Rhythm: rhythm}}, 4},
		"a paddle's own":   {IambicB, Profile{IambicB: {Rhythm: rhythm}}, 4},
		"another's rhythm": {IambicB, Profile{Straight: {Rhythm: rhythm}}, timing.CharGapDits},
		"the textbook's":   {Straight, Profile{}, timing.CharGapDits},
	} {
		k := newKeying(t, tc.kind, tc.profile, ReadChars)
		if tc.kind == Straight {
			keyMarks(k, []Mark{{Start: testutil.T0, Length: 180 * ms}})
		} else {
			_, ok := k.Element(Dah, testutil.T0)
			require.False(t, ok, name)
		}

		end, ok := k.Deadline()

		require.True(t, ok, name)
		assert.Equal(t, testutil.T0.Add(180*ms+time.Duration(tc.dits*float64(60*ms))), end, name)
	}
}

func TestKeyingLearnsFromARightCharacter(t *testing.T) {
	p := Profile{}
	k := newKeying(t, Straight, p, ReadChars)
	marks := spaced("O", 72*ms, 2.5, 3)

	keyed := k.LearnChar(keyChar(t, k, marks), "---")

	assert.Equal(t, "---", strings.Join(keyed.Patterns(), ""), "read against the rhythm it started from")
	assert.InDelta(t, float64(72*ms), float64(keyed.Dit), float64(time.Microsecond), "the character's own dit")
	require.Contains(t, p, Straight)
	learned := p[Straight].Rhythm
	require.Contains(t, learned, InsideDah)
	assert.Len(t, learned, 1, "dahs alone teach the gap after a dah and nothing else")
	assert.Equal(t, k.decoder.Dit(), p[Straight].Dit, "the decoder's running estimate")
	assert.Greater(t, p[Straight].Dit, 60*ms, "which moved from 20 WPM's dit toward the 72 ms keyed")

	require.Greater(t, learned.loneCharEnd(Dah), Rhythm{}.loneCharEnd(Dah))
	next := []Mark{{Start: lastUp(marks).Add(time.Second), Length: 3 * p[Straight].Dit}}
	keyMarks(k, next)
	end, ok := k.Deadline()
	require.True(t, ok)
	assert.Equal(t, lastUp(next).Add(time.Duration(learned.loneCharEnd(Dah)*float64(k.decoder.Dit()))), end,
		"the learned rhythm ends the next character")
}

func TestKeyingLearnsNothingFromAWrongCharacter(t *testing.T) {
	p := Profile{Straight: {Dit: 100 * ms}}
	k := newKeying(t, Straight, p, ReadChars)

	k.LearnChar(keyChar(t, k, spaced("O", 120*ms, 1, 3)), ".-")

	assert.Empty(t, p[Straight].Rhythm)
	assert.Greater(t, p[Straight].Dit, 100*ms, "the decoder's estimate follows every mark, right or wrong")
	assert.Less(t, p[Straight].Dit, 120*ms, "and moves part of the way")
}

func TestKeyingClipsAGlitchInTheDahRatio(t *testing.T) {
	p := Profile{}
	k := newKeying(t, Straight, p, ReadChars)
	// The press and release of the dit arrive together.
	glitch := []Mark{{Start: testutil.T0}, {Start: testutil.T0.Add(60 * ms), Length: 180 * ms}}

	k.LearnChar(keyChar(t, k, glitch), ".-")

	require.Contains(t, p, Straight)
	assert.InDelta(t, 3*math.Exp(learnRate*tail*startSpread), p[Straight].Rhythm[DahLength].Dits, 1e-9,
		"one answer moves the dah ratio one clipped step")
}

func TestKeyingKeepsNoStraightKeyDitForAPaddle(t *testing.T) {
	p := Profile{}
	k := newKeying(t, IambicB, p, ReadChars)
	_, ok := k.Element(Dit, testutil.T0)
	require.False(t, ok)
	_, ok = k.Element(Dah, testutil.T0.Add(120*ms))
	require.False(t, ok)
	end, ok := k.Deadline()
	require.True(t, ok)
	c, ok := k.Flush(end)
	require.True(t, ok)

	k.LearnChar(c, ".-")

	require.Contains(t, p, IambicB)
	assert.NotContains(t, p, Straight, "each keyer learns its own rhythm")
	assert.Zero(t, p[IambicB].Dit)
	assert.Contains(t, p[IambicB].Rhythm, InsideDit)
	assert.NotContains(t, p[IambicB].Rhythm, DahLength, "the keyer times a paddle's dahs")
}

func TestKeyingLearnsFromARightItem(t *testing.T) {
	p := Profile{}
	k := newKeying(t, Straight, p, ReadItems)
	keyMarks(k, spaced("KM", 100*ms, 1, 6))
	item := k.Item()
	require.Equal(t, []string{"-.-", "--"}, item.Patterns())

	k.LearnItem(item, encode("KM"))

	require.Contains(t, p, Straight)
	learned := p[Straight].Rhythm
	require.Contains(t, learned, BetweenDah)
	assert.Greater(t, learned[BetweenDah].Dits, float64(timing.CharGapDits), "the gap between letters moves toward the six dits keyed")
	assert.InDelta(t, float64(follow(60*ms, 100*ms)), float64(p[Straight].Dit), float64(time.Microsecond),
		"the dit moves part of the way from the set speed's toward the item's")

	k.Reset()
	keyMarks(k, spaced("KM", 100*ms, 1, 6))
	k.LearnItem(k.Item(), encode("KM"))
	assert.InDelta(t, float64(follow(follow(60*ms, 100*ms), 100*ms)), float64(p[Straight].Dit), float64(time.Microsecond),
		"the next item moves on from there")
}

func TestKeyingLearnsNothingFromAMissedItem(t *testing.T) {
	p := Profile{Straight: {Dit: 80 * ms}}
	k := newKeying(t, Straight, p, ReadItems)
	keyMarks(k, spaced("EEEE", 100*ms, 1, 3))

	k.LearnItem(k.Item(), encode("KM"))

	assert.Empty(t, p[Straight].Rhythm)
	assert.Equal(t, 80*ms, p[Straight].Dit)
}

func TestKeyingKeepsNoStraightKeyDitAfterAPaddleItem(t *testing.T) {
	p := Profile{}
	k := newKeying(t, IambicB, p, ReadItems)
	at := testutil.T0
	for _, e := range []Element{Dah, Dit, Dah} {
		_, ok := k.Element(e, at)
		require.False(t, ok, "a sequence ends no character on its own")
		at = at.Add(2 * k.durations.Mark(e == Dah))
	}

	k.LearnItem(k.Item(), encode("K"))

	require.Contains(t, p, IambicB)
	assert.Zero(t, p[IambicB].Dit)
}

func TestKeyingReadsAnItemWithTheLearnedRhythm(t *testing.T) {
	in, between := Spread{Dits: 1.8, Spread: 0.2}, Spread{Dits: 7.4, Spread: 0.2}
	rhythm := Rhythm{InsideDit: in, InsideDah: in, BetweenDit: between, BetweenDah: between}
	marks := spaced("KM", 60*ms, 2.5, 7)

	learned := newKeying(t, Straight, Profile{Straight: {Rhythm: rhythm}}, ReadItems)
	keyMarks(learned, marks)
	textbook := newKeying(t, Straight, Profile{}, ReadItems)
	keyMarks(textbook, marks)

	assert.Equal(t, patterns("KM"), learned.Item().Patterns(), "this learner leaves 2.5 dits inside a letter")
	assert.NotEqual(t, patterns("KM"), textbook.Item().Patterns(), "the textbook ends a character at 2.5 dits")
	end, ok := learned.Deadline()
	require.True(t, ok)
	want, ok := learned.Item().done(rhythm)
	require.True(t, ok)
	assert.Equal(t, want, end, "an item ends where its last character would")
}

func TestKeyingReadsAnItemAgainstTheLearnedDit(t *testing.T) {
	marks := spaced("EE", 150*ms, 1, 3)

	learned := newKeying(t, Straight, Profile{Straight: {Dit: 150 * ms}}, ReadItems)
	keyMarks(learned, marks)
	fresh := newKeying(t, Straight, Profile{}, ReadItems)
	keyMarks(fresh, marks)

	assert.Equal(t, patterns("EE"), learned.Item().Patterns(), "marks of one length read as dits against the learned 150 ms")
	assert.Equal(t, patterns("TT"), fresh.Item().Patterns(), "and as dahs against 20 WPM's 60 ms")
}

func TestKeyingCountsAndForgetsTheMarksOfAnItem(t *testing.T) {
	k := newKeying(t, Straight, Profile{}, ReadItems)
	keyMarks(k, spaced("K", 60*ms, 1, 3))
	k.Down(testutil.T0.Add(time.Second))

	assert.Equal(t, 3, k.MarkCount(), "a mark still held stays out")
	_, ok := k.Deadline()
	assert.False(t, ok, "an item does not end while the key is down")
	assert.Equal(t, []string{"-.-"}, k.Item().Patterns())
	_, ok = k.Flush(testutil.T0.Add(time.Hour))
	assert.False(t, ok, "a sequence flushes no character")

	k.Reset()
	assert.Zero(t, k.MarkCount())
	k.Up(testutil.T0.Add(2 * time.Second))
	assert.Zero(t, k.MarkCount(), "the reset dropped the held mark")
}

func TestKeyingResetDropsThePaddlesQueue(t *testing.T) {
	k := newKeying(t, Tap, Profile{}, ReadChars)
	k.Paddle().Press(Dit)

	k.Reset()

	_, _, ok := k.Paddle().Next()
	assert.False(t, ok)
}

func TestKeyingOfCharactersHoldsNoItem(t *testing.T) {
	k := newKeying(t, Straight, Profile{}, ReadChars)
	keyMarks(k, spaced("K", 60*ms, 1, 3))

	assert.Zero(t, k.MarkCount())
	assert.Empty(t, k.Item().Patterns())
	k.Reset()
	_, ok := k.Deadline()
	assert.False(t, ok, "the reset dropped the partial character")
}

func TestKeyingReturnsACharacterTheSilenceEnded(t *testing.T) {
	straight := newKeying(t, Straight, Profile{}, ReadChars)
	keyMarks(straight, spaced("E", 60*ms, 1, 3))
	c, ok := straight.Down(testutil.T0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)

	paddle := newKeying(t, IambicB, Profile{}, ReadChars)
	_, ok = paddle.Element(Dit, testutil.T0)
	require.False(t, ok)
	c, ok = paddle.Element(Dah, testutil.T0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	_, pending := paddle.Deadline()
	assert.True(t, pending, "the element that ended the character starts the next")
}

func TestKeyingPartial(t *testing.T) {
	for _, reading := range []Reading{ReadChars, ReadText} {
		k := newKeying(t, Straight, Profile{}, reading)
		assert.Empty(t, k.Partial(), "nothing keyed")
		k.Down(testutil.T0)
		assert.Empty(t, k.Partial(), "the first mark is still held")
		k.Up(testutil.T0.Add(180 * ms))
		assert.Equal(t, "-", k.Partial())
		end, ok := k.Deadline()
		require.True(t, ok)
		_, ok = k.Flush(end)
		require.True(t, ok)
		assert.Empty(t, k.Partial(), "the character ended")
	}
	items := newKeying(t, Straight, Profile{}, ReadItems)
	keyMarks(items, exact("K", 60*ms))
	assert.Empty(t, items.Partial())
	assert.Equal(t, TextTiming{}, items.Timing())
}

func TestProfileValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		p    Profile
		want string
	}{
		"empty":          {Profile{}, ""},
		"learned":        {Profile{Straight: {Dit: 80 * ms, Rhythm: Rhythm{InsideDit: {Dits: 1, Spread: 0.3}}}}, ""},
		"negative dit":   {Profile{Straight: {Dit: -1}}, "keyer: straight dit -1ns is negative"},
		"unknown keyer":  {Profile{"bug": {}}, "keyer: "},
		"no keying":      {Profile{Straight: nil}, "keyer: straight has no keying"},
		"invalid rhythm": {Profile{IambicA: {Rhythm: Rhythm{DahLength: {Dits: 1, Spread: 0.3}}}}, "iambic-a: keyer: dah "},
	} {
		err := tc.p.Validate()
		if tc.want == "" {
			require.NoError(t, err, name)
			continue
		}
		require.ErrorContains(t, err, tc.want, name)
	}
}
