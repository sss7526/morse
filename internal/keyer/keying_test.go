package keyer

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

func newKeying(t *testing.T, kind Kind, p *Profile, sequence bool) *Keying {
	t.Helper()
	k, err := NewKeying(kind, testutil.Durations(t, speed20), p, sequence)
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
	_, err := NewKeying("bug", testutil.Durations(t, speed20), &Profile{}, false)
	require.Error(t, err)
}

func TestKeyingStartsAStraightKeyFromTheLearnedDit(t *testing.T) {
	mark := []Mark{{Start: testutil.T0, Length: 150 * ms}}

	learned := keyChar(t, newKeying(t, Straight, &Profile{StraightDit: 100 * ms}, false), mark)
	fresh := keyChar(t, newKeying(t, Straight, &Profile{}, false), mark)

	assert.Equal(t, ".", learned.Pattern, "150 ms is under two of the learned 100 ms dits")
	assert.Equal(t, "-", fresh.Pattern, "150 ms passes two of 20 WPM's 60 ms dits")
}

func TestKeyingKeysAPaddleAtTheSetSpeed(t *testing.T) {
	k := newKeying(t, IambicB, &Profile{StraightDit: 100 * ms}, false)

	_, ok := k.Element(Dah, testutil.T0)
	require.False(t, ok)
	end, ok := k.Deadline()
	require.True(t, ok)
	c, ok := k.Flush(end)

	require.True(t, ok)
	assert.Equal(t, "-", c.Pattern, "a 180 ms dah against the set 60 ms dit, whatever the straight key learned")
	assert.Equal(t, testutil.T0.Add(180*ms+3*60*ms), end, "the textbook rhythm ends it 3 dits after the dah")
}

func TestKeyingEndsCharactersAtTheLearnedRhythm(t *testing.T) {
	rhythm := Textbook()
	rhythm.Inside[1].Mean = math.Log(4) - tail*math.Sqrt(rhythm.Inside[1].Var)
	require.InDelta(t, 4, rhythm.LoneCharEnd(Dah), 1e-9)

	for name, tc := range map[string]struct {
		kind    Kind
		profile *Profile
		dits    float64
	}{
		"its own rhythm":   {Straight, &Profile{Rhythms: map[Kind]Rhythm{Straight: rhythm}}, 4},
		"a paddle's own":   {IambicB, &Profile{Rhythms: map[Kind]Rhythm{IambicB: rhythm}}, 4},
		"another's rhythm": {IambicB, &Profile{Rhythms: map[Kind]Rhythm{Straight: rhythm}}, StandardCharGap},
		"the textbook's":   {Straight, &Profile{}, StandardCharGap},
	} {
		k := newKeying(t, tc.kind, tc.profile, false)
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
	p := &Profile{}
	k := newKeying(t, Straight, p, false)
	marks := spaced("O", 72*ms, 2.5, 3)

	keyed := k.LearnChar(keyChar(t, k, marks), "---")

	assert.Equal(t, "---", strings.Join(keyed.Patterns(), ""), "read against the rhythm it started from")
	assert.InDelta(t, float64(72*ms), float64(keyed.Dit), float64(time.Microsecond), "the character's own dit")
	require.Contains(t, p.Rhythms, Straight)
	learned := p.Rhythms[Straight]
	assert.Equal(t, 2, learned.Inside[1].N, "one gap after a dah per pair of dahs")
	assert.Zero(t, learned.Inside[0].N)
	assert.Zero(t, learned.Between[0].N+learned.Between[1].N)
	assert.Equal(t, k.decoder.Dit(), p.StraightDit, "the decoder's running estimate")
	assert.Greater(t, p.StraightDit, 60*ms, "which moved from 20 WPM's dit toward the 72 ms keyed")

	require.Greater(t, learned.LoneCharEnd(Dah), Textbook().LoneCharEnd(Dah))
	next := []Mark{{Start: lastUp(marks).Add(time.Second), Length: 3 * p.StraightDit}}
	keyMarks(k, next)
	end, ok := k.Deadline()
	require.True(t, ok)
	assert.Equal(t, lastUp(next).Add(time.Duration(learned.LoneCharEnd(Dah)*float64(k.decoder.Dit()))), end,
		"the learned rhythm ends the next character")
}

func TestKeyingLearnsNothingFromAWrongCharacter(t *testing.T) {
	p := &Profile{StraightDit: 100 * ms}
	k := newKeying(t, Straight, p, false)

	k.LearnChar(keyChar(t, k, spaced("O", 120*ms, 1, 3)), ".-")

	assert.Empty(t, p.Rhythms)
	assert.Greater(t, p.StraightDit, 100*ms, "the decoder's estimate follows every mark, right or wrong")
	assert.Less(t, p.StraightDit, 120*ms, "and moves part of the way")
}

func TestKeyingClipsAGlitchInTheDahRatio(t *testing.T) {
	p := &Profile{}
	k := newKeying(t, Straight, p, false)
	// The press and release of the dit arrive together.
	glitch := []Mark{{Start: testutil.T0}, {Start: testutil.T0.Add(60 * ms), Length: 180 * ms}}

	k.LearnChar(keyChar(t, k, glitch), ".-")

	require.Contains(t, p.Rhythms, Straight)
	assert.InDelta(t, 3*math.Exp(learnRate*tail*startSpread), p.Rhythms[Straight].Dah, 1e-9,
		"one answer moves the dah ratio one clipped step")
}

func TestKeyingKeepsNoStraightKeyDitForAPaddle(t *testing.T) {
	p := &Profile{}
	k := newKeying(t, IambicB, p, false)
	_, ok := k.Element(Dit, testutil.T0)
	require.False(t, ok)
	_, ok = k.Element(Dah, testutil.T0.Add(120*ms))
	require.False(t, ok)
	end, ok := k.Deadline()
	require.True(t, ok)
	c, ok := k.Flush(end)
	require.True(t, ok)

	k.LearnChar(c, ".-")

	assert.Contains(t, p.Rhythms, IambicB)
	assert.NotContains(t, p.Rhythms, Straight, "each keyer learns its own rhythm")
	assert.Zero(t, p.StraightDit)
}

func TestKeyingLearnsFromARightItem(t *testing.T) {
	p := &Profile{}
	k := newKeying(t, Straight, p, true)
	keyMarks(k, spaced("KM", 100*ms, 1, 6))
	item := k.Item()
	require.Equal(t, []string{"-.-", "--"}, item.Patterns())

	k.LearnItem(item, patterns("KM"))

	require.Contains(t, p.Rhythms, Straight)
	learned := p.Rhythms[Straight]
	assert.Positive(t, learned.Between[1].N)
	assert.Greater(t, learned.Between[1].Mean, Textbook().Between[1].Mean, "the gap between letters moves toward the six dits keyed")
	assert.InDelta(t, float64(Follow(60*ms, 100*ms)), float64(p.StraightDit), float64(time.Microsecond),
		"the dit moves part of the way from the set speed's toward the item's")

	k.Reset()
	keyMarks(k, spaced("KM", 100*ms, 1, 6))
	k.LearnItem(k.Item(), patterns("KM"))
	assert.InDelta(t, float64(Follow(Follow(60*ms, 100*ms), 100*ms)), float64(p.StraightDit), float64(time.Microsecond),
		"the next item moves on from there")
}

func TestKeyingLearnsNothingFromAMissedItem(t *testing.T) {
	p := &Profile{StraightDit: 80 * ms}
	k := newKeying(t, Straight, p, true)
	keyMarks(k, spaced("EEEE", 100*ms, 1, 3))

	k.LearnItem(k.Item(), patterns("KM"))

	assert.Empty(t, p.Rhythms)
	assert.Equal(t, 80*ms, p.StraightDit)
}

func TestKeyingKeepsNoStraightKeyDitAfterAPaddleItem(t *testing.T) {
	p := &Profile{}
	k := newKeying(t, IambicB, p, true)
	at := testutil.T0
	for _, e := range []Element{Dah, Dit, Dah} {
		_, ok := k.Element(e, at)
		require.False(t, ok, "a sequence ends no character on its own")
		at = at.Add(2 * k.durations.Mark(e == Dah))
	}

	k.LearnItem(k.Item(), patterns("K"))

	assert.Contains(t, p.Rhythms, IambicB)
	assert.Zero(t, p.StraightDit)
}

func TestKeyingReadsAnItemWithTheLearnedRhythm(t *testing.T) {
	rhythm := Textbook()
	for i := range 2 {
		rhythm.Inside[i] = Spread{Mean: 0.6, Var: 0.04, N: 20}
		rhythm.Between[i] = Spread{Mean: 2, Var: 0.04, N: 20}
	}
	marks := spaced("KM", 60*ms, 2.5, 7)

	learned := newKeying(t, Straight, &Profile{Rhythms: map[Kind]Rhythm{Straight: rhythm}}, true)
	keyMarks(learned, marks)
	textbook := newKeying(t, Straight, &Profile{}, true)
	keyMarks(textbook, marks)

	assert.Equal(t, patterns("KM"), learned.Item().Patterns(), "this learner leaves 2.5 dits inside a letter")
	assert.NotEqual(t, patterns("KM"), textbook.Item().Patterns(), "the textbook ends a character at 2.5 dits")
	end, ok := learned.Deadline()
	require.True(t, ok)
	want, ok := learned.Item().Done(rhythm)
	require.True(t, ok)
	assert.Equal(t, want, end, "an item ends where its last character would")
}

func TestKeyingReadsAnItemAgainstTheLearnedDit(t *testing.T) {
	marks := spaced("EE", 150*ms, 1, 3)

	learned := newKeying(t, Straight, &Profile{StraightDit: 150 * ms}, true)
	keyMarks(learned, marks)
	fresh := newKeying(t, Straight, &Profile{}, true)
	keyMarks(fresh, marks)

	assert.Equal(t, patterns("EE"), learned.Item().Patterns(), "marks of one length read as dits against the learned 150 ms")
	assert.Equal(t, patterns("TT"), fresh.Item().Patterns(), "and as dahs against 20 WPM's 60 ms")
}

func TestKeyingCountsAndForgetsTheMarksOfAnItem(t *testing.T) {
	k := newKeying(t, Straight, &Profile{}, true)
	keyMarks(k, spaced("K", 60*ms, 1, 3))
	k.Down(testutil.T0.Add(time.Second))

	assert.Equal(t, 3, k.MarkCount(), "a mark still held stays out")
	assert.Equal(t, []string{"-.-"}, k.Item().Patterns())
	_, ok := k.Flush(testutil.T0.Add(time.Hour))
	assert.False(t, ok, "a sequence flushes no character")

	k.Reset()
	assert.Zero(t, k.MarkCount())
	k.Up(testutil.T0.Add(2 * time.Second))
	assert.Zero(t, k.MarkCount(), "the reset dropped the held mark")
}

func TestKeyingResetDropsThePaddlesQueue(t *testing.T) {
	k := newKeying(t, Tap, &Profile{}, false)
	k.Paddle().Press(Dit)

	k.Reset()

	_, _, ok := k.Paddle().Next()
	assert.False(t, ok)
}

func TestKeyingOfCharactersHoldsNoItem(t *testing.T) {
	k := newKeying(t, Straight, &Profile{}, false)
	keyMarks(k, spaced("K", 60*ms, 1, 3))

	assert.Zero(t, k.MarkCount())
	assert.Empty(t, k.Item().Patterns())
	k.Reset()
	_, ok := k.Deadline()
	assert.False(t, ok, "the reset dropped the partial character")
}

func TestKeyingReturnsACharacterTheSilenceEnded(t *testing.T) {
	straight := newKeying(t, Straight, &Profile{}, false)
	keyMarks(straight, spaced("E", 60*ms, 1, 3))
	c, ok := straight.Down(testutil.T0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)

	paddle := newKeying(t, IambicB, &Profile{}, false)
	_, ok = paddle.Element(Dit, testutil.T0)
	require.False(t, ok)
	c, ok = paddle.Element(Dah, testutil.T0.Add(time.Second))
	require.True(t, ok)
	assert.Equal(t, ".", c.Pattern)
	_, pending := paddle.Deadline()
	assert.False(t, pending, "the element that ended the character starts nothing")
}

func TestProfileValidate(t *testing.T) {
	bad := Textbook()
	bad.Dah = 1
	for name, tc := range map[string]struct {
		p    Profile
		want string
	}{
		"empty":          {Profile{}, ""},
		"learned":        {Profile{StraightDit: 80 * ms, Rhythms: map[Kind]Rhythm{Straight: Textbook()}}, ""},
		"negative dit":   {Profile{StraightDit: -1}, "straight key dit -1ns is negative"},
		"unknown keyer":  {Profile{Rhythms: map[Kind]Rhythm{"bug": Textbook()}}, "rhythm: keyer: "},
		"invalid rhythm": {Profile{Rhythms: map[Kind]Rhythm{IambicA: bad}}, "iambic-a rhythm: "},
	} {
		err := tc.p.Validate()
		if tc.want == "" {
			require.NoError(t, err, name)
			continue
		}
		require.ErrorContains(t, err, tc.want, name)
	}
}

func TestProfileJSON(t *testing.T) {
	p := Profile{StraightDit: 80 * ms, Rhythms: map[Kind]Rhythm{Straight: Textbook()}}
	data, err := json.Marshal(p)
	require.NoError(t, err)
	var back Profile
	require.NoError(t, json.Unmarshal(data, &back))
	assert.Equal(t, p, back)

	data, err = json.Marshal(Profile{})
	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(data), "an empty profile writes nothing")
}
