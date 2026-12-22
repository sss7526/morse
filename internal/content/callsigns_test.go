package content

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
)

var callsignOrder = usedOrder(Callsigns)

var callsignFormat = regexp.MustCompile(`^([A-Z]{1,2})([0-9])([A-Z]{1,3})(/[PM])?$`)

func TestCallsignsUses(t *testing.T) {
	for _, r := range "AZ09/" {
		assert.True(t, Callsigns.Uses(r), "%c", r)
	}
	for _, r := range "a.,?=" {
		assert.False(t, Callsigns.Uses(r), "%c", r)
	}
}

func TestCallsignsStart(t *testing.T) {
	assert.Equal(t, 21, Callsigns.Start(callsignOrder))
	assert.Equal(t, 2, Callsigns.Start("5K"), "the digit comes before the prefix")
	assert.Equal(t, 3, Callsigns.Start("5QK"), "Q spells no prefix")
	assert.Equal(t, 6, Callsigns.Start("KMURES"), "no level holds a digit")
}

func TestCallsignsMatchTheirFormat(t *testing.T) {
	known := map[string]bool{}
	for _, p := range prefixes {
		known[p] = true
	}
	rng := testutil.Rand(1, 2)
	var bad []string
	for n := 21; n <= len(callsignOrder); n++ {
		chars := level(callsignOrder, n)
		for i := range 10000 {
			call := Callsigns.Draw(chars, chars[i%len(chars)], rng).Text
			m := callsignFormat.FindStringSubmatch(call)
			switch {
			case m == nil:
				bad = append(bad, fmt.Sprintf("level %d: %q breaks the format", n, call))
			case !known[m[1]]:
				bad = append(bad, fmt.Sprintf("level %d: %s has an unknown prefix", n, call))
			case m[3][0] == 'Q':
				bad = append(bad, fmt.Sprintf("level %d: %s starts its suffix with Q", n, call))
			case len(m[1]) == 1 && len(m[3]) < 2:
				bad = append(bad, fmt.Sprintf("level %d: %s takes one letter after a one-letter prefix", n, call))
			}
		}
	}
	assert.Empty(t, bad[:min(len(bad), 10)], "%d calls break the rules", len(bad))
}

// 0 and X come last in the order, at levels 36 and 37, so at the other
// levels the favor is one chars do not hold.
func TestCallsignsUseOnlyChars(t *testing.T) {
	rng := testutil.Rand(1, 2)
	for _, n := range []int{21, 22, 26, 37} {
		chars := level(callsignOrder, n)
		for i := range 1000 {
			favor := []rune("X0")[i%2]
			call := Callsigns.Draw(chars, favor, rng).Text
			for _, r := range call {
				assert.Contains(t, chars, r, "level %d, favor %c: %s", n, favor, call)
			}
		}
	}
}

func TestCallsignsHoldFavor(t *testing.T) {
	rng := testutil.Rand(1, 2)
	for range 500 {
		call := Callsigns.Draw(level(callsignOrder, 26), '9', rng).Text
		assert.Equal(t, "9", callsignFormat.FindStringSubmatch(call)[2], "a digit: %s", call)

		call = Callsigns.Draw(level(callsignOrder, 26), 'Z', rng).Text
		assert.Contains(t, callsignFormat.FindStringSubmatch(call)[3], "Z", "a letter goes in the suffix: %s", call)

		call = Callsigns.Draw(level(callsignOrder, 23), 'Q', rng).Text
		suffix := callsignFormat.FindStringSubmatch(call)[3]
		assert.Contains(t, suffix[1:], "Q", "Q goes after the suffix's first letter: %s", call)

		call = Callsigns.Draw(level(callsignOrder, 22), '/', rng).Text
		assert.Regexp(t, `/[PM]$`, call, "/")
	}
}

func TestCallsignsPortableOnlyNowAndThen(t *testing.T) {
	rng := testutil.Rand(1, 2)
	portable := 0
	for range 10000 {
		if strings.Contains(Callsigns.Draw(level(callsignOrder, 22), 'K', rng).Text, "/") {
			portable++
		}
	}
	assert.InDelta(t, 1000, portable, 150, "one in ten")
}

func TestCallsignsHolds(t *testing.T) {
	assert.True(t, Callsigns.holds([]rune("K5M/"), '/'))
	assert.True(t, Callsigns.holds([]rune("K5P/"), '/'))
	assert.False(t, Callsigns.holds([]rune("K5A/"), '/'), "a / needs P or M after it")
	assert.True(t, Callsigns.holds([]rune("K5"), '5'))
	assert.False(t, Callsigns.holds([]rune("K5"), 'A'), "chars lack A")
	assert.False(t, Callsigns.holds([]rune("K5?"), '?'))
}

func TestCallsignsPortableNeedsItsLetter(t *testing.T) {
	rng := testutil.Rand(1, 2)
	chars := slices.DeleteFunc(level(callsignOrder, 22), func(r rune) bool { return r == 'M' })
	for range 500 {
		assert.Regexp(t, `/P$`, Callsigns.Draw(chars, '/', rng).Text)
	}
}

func TestCallsignsWithNoDigit(t *testing.T) {
	assert.Empty(t, Callsigns.Draw([]rune(letterOrder), 'K', testutil.Rand(1, 2)))
}

func TestCallsignsWithNoPrefix(t *testing.T) {
	assert.Empty(t, Callsigns.Draw([]rune("QX5"), 'Q', testutil.Rand(1, 2)))
}

func TestCallsignsVary(t *testing.T) {
	rng := testutil.Rand(1, 2)
	prefixesSeen := map[string]bool{}
	digits := map[string]bool{}
	lengths := map[int]bool{}
	portable := map[string]bool{}
	for range 5000 {
		m := callsignFormat.FindStringSubmatch(Callsigns.Draw(level(callsignOrder, len(callsignOrder)), 'K', rng).Text)
		prefixesSeen[m[1]] = true
		digits[m[2]] = true
		if len(m[1]) == 2 {
			lengths[len(m[3])] = true
		}
		if m[4] != "" {
			portable[m[4]] = true
		}
	}

	assert.Len(t, prefixesSeen, len(prefixes), "every prefix comes up")
	assert.Len(t, digits, 10, "every digit comes up")
	assert.Equal(t, map[int]bool{1: true, 2: true, 3: true}, lengths, "a two-letter prefix takes one to three letters")
	assert.Equal(t, map[string]bool{"/P": true, "/M": true}, portable)
}
