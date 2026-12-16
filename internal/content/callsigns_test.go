package content

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const callsignOrder = "KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X"

var callsignFormat = regexp.MustCompile(`^([A-Z]{1,2})([0-9])([A-Z]{1,3})(/[PM])?$`)

func callsignLevel(n int) []rune { return []rune(callsignOrder[:n]) }

func TestCallsignsUses(t *testing.T) {
	for _, r := range "AZ09/" {
		assert.True(t, Callsigns.Uses(r), "%c", r)
	}
	for _, r := range "a.,?=" {
		assert.False(t, Callsigns.Uses(r), "%c", r)
	}
}

func TestCallsignsMatchTheirFormat(t *testing.T) {
	rng := seeded()
	for n := 21; n <= len(callsignOrder); n++ {
		chars := callsignLevel(n)
		for i := range 10000 {
			call := Callsigns.Draw(chars, chars[i%len(chars)], rng)
			m := callsignFormat.FindStringSubmatch(call)
			require.NotNil(t, m, "level %d: %q", n, call)
			prefix, suffix := m[1], m[3]
			assert.Contains(t, prefixes, prefix, call)
			if len(prefix) == 1 {
				assert.GreaterOrEqual(t, len(suffix), 2, "%s: a one-letter prefix takes two or three letters", call)
			}
		}
	}
}

// X and 0 come last in the order, so below level 37 the favor is one chars
// do not hold.
func TestCallsignsUseOnlyChars(t *testing.T) {
	rng := seeded()
	for _, n := range []int{21, 22, 26, 37} {
		chars := callsignLevel(n)
		for i := range 1000 {
			favor := []rune("X0")[i%2]
			call := Callsigns.Draw(chars, favor, rng)
			for _, r := range call {
				assert.Contains(t, chars, r, "level %d, favor %c: %s", n, favor, call)
			}
		}
	}
}

func TestCallsignsHoldFavor(t *testing.T) {
	rng := seeded()
	for range 500 {
		call := Callsigns.Draw(callsignLevel(26), '9', rng)
		assert.Equal(t, "9", callsignFormat.FindStringSubmatch(call)[2], "a digit: %s", call)

		call = Callsigns.Draw(callsignLevel(26), 'Z', rng)
		assert.Contains(t, callsignFormat.FindStringSubmatch(call)[3], "Z", "a letter goes in the suffix: %s", call)

		call = Callsigns.Draw(callsignLevel(23), 'Q', rng)
		suffix := callsignFormat.FindStringSubmatch(call)[3]
		assert.Contains(t, suffix[1:], "Q", "Q goes after the suffix's first letter: %s", call)

		call = Callsigns.Draw(callsignLevel(22), '/', rng)
		assert.Regexp(t, `/[PM]$`, call, "/")
	}
}

func TestCallsignSuffixNeverStartsWithQ(t *testing.T) {
	rng := seeded()
	chars := callsignLevel(len(callsignOrder))
	for i := range 10000 {
		call := Callsigns.Draw(chars, chars[i%len(chars)], rng)
		assert.NotEqual(t, byte('Q'), callsignFormat.FindStringSubmatch(call)[3][0], call)
	}
}

func TestCallsignsPortableOnlyNowAndThen(t *testing.T) {
	rng := seeded()
	portable := 0
	for range 10000 {
		if strings.Contains(Callsigns.Draw(callsignLevel(22), 'K', rng), "/") {
			portable++
		}
	}
	assert.InDelta(t, 1000, portable, 150, "one in ten")
}

func TestCallsignsPortableNeedsItsLetter(t *testing.T) {
	rng := seeded()
	chars := slices.DeleteFunc(callsignLevel(22), func(r rune) bool { return r == 'M' })
	for range 500 {
		assert.Regexp(t, `/P$`, Callsigns.Draw(chars, '/', rng))
	}
}

func TestCallsignsStart(t *testing.T) {
	assert.Equal(t, 21, Callsigns.Start(callsignOrder))
	assert.Equal(t, 6, Callsigns.Start("KMURES"), "no level holds a digit")
}

func TestCallsignsWithNoDigit(t *testing.T) {
	assert.Empty(t, Callsigns.Draw([]rune(letterOrder), 'K', seeded()))
}

func TestCallsignsWithNoPrefix(t *testing.T) {
	assert.Empty(t, Callsigns.Draw([]rune("QX5"), 'Q', seeded()))
}
