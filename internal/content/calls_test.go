package content

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/testutil"
)

var testList = CallList{Own: "W1XYZ", Contacts: []string{"K2ABC", "N3DEF", "VE3QRS", "G4JKL", "JA1MNO"}}

// runesOf returns every character the list's callsigns use.
func runesOf(l CallList) []rune {
	var out []rune
	for _, c := range append([]string{l.Own}, l.Contacts...) {
		for _, r := range c {
			if !slices.Contains(out, r) {
				out = append(out, r)
			}
		}
	}
	return out
}

// draws counts n draws from l by callsign.
func draws(l CallList, chars []rune, favor rune, n int) map[string]int {
	rng := testutil.Rand(1, 2)
	got := map[string]int{}
	for range n {
		got[l.Draw(chars, favor, rng).Text]++
	}
	return got
}

func TestCallListEmpty(t *testing.T) {
	assert.True(t, CallList{}.Empty())
	assert.False(t, CallList{Own: "W1XYZ"}.Empty())
	assert.False(t, CallList{Contacts: []string{"K2ABC"}}.Empty())
	assert.Empty(t, CallList{}.Draw([]rune("KMW1"), 0, testutil.Rand(1, 2)))
}

func TestCallListUses(t *testing.T) {
	for _, r := range "W1XYZK2ABCVE3QRS" {
		assert.True(t, testList.Uses(r), "%c", r)
	}
	for _, r := range "PTU5/" {
		assert.False(t, testList.Uses(r), "%c", r)
	}
}

func TestCallListStart(t *testing.T) {
	assert.Equal(t, 5, testList.Start("KMW1/"))
}

func TestCallListDrawsYourCallsignAtItsShare(t *testing.T) {
	const n = 10000
	got := draws(testList, runesOf(testList), 0, n)
	assert.InDelta(t, 0.4, float64(got["W1XYZ"])/n, 0.02)
	for _, c := range testList.Contacts {
		assert.Positive(t, got[c], c)
	}
}

func TestCallListWithOnlyYourCallsign(t *testing.T) {
	l := CallList{Own: "W1XYZ"}
	assert.Equal(t, map[string]int{"W1XYZ": 100}, draws(l, runesOf(l), 'W', 100))
}

func TestCallListWithOnlyContacts(t *testing.T) {
	l := CallList{Contacts: testList.Contacts}
	got := draws(l, runesOf(l), 0, 1000)
	assert.Len(t, got, len(l.Contacts))
	for _, c := range l.Contacts {
		assert.Positive(t, got[c], c)
	}
}

func TestCallListFavorsContactsHoldingFavor(t *testing.T) {
	got := draws(testList, runesOf(testList), 'Q', 1000)
	assert.Equal(t, []string{"VE3QRS", "W1XYZ"}, slices.Sorted(maps.Keys(got)))

	got = draws(testList, runesOf(testList), '3', 1000)
	assert.Equal(t, []string{"N3DEF", "VE3QRS", "W1XYZ"}, slices.Sorted(maps.Keys(got)))
}

func TestCallListFavorNoContactHolds(t *testing.T) {
	got := draws(testList, runesOf(testList), 'Z', 1000)
	assert.Len(t, got, len(testList.Contacts)+1)
}

func TestCallListUsesOnlyChars(t *testing.T) {
	chars := slices.DeleteFunc(runesOf(testList), func(r rune) bool { return r == 'V' || r == 'W' })
	got := draws(testList, chars, 0, 1000)
	assert.NotContains(t, got, "VE3QRS")
	assert.NotContains(t, got, "W1XYZ")
	assert.Len(t, got, len(testList.Contacts)-1)

	assert.Empty(t, testList.Draw([]rune("KM"), 0, testutil.Rand(1, 2)))
}

func TestParseCallsign(t *testing.T) {
	for in, want := range map[string]string{
		" w1xyz ":          "W1XYZ",
		"VE3/W1XYZ/P":      "VE3/W1XYZ/P",
		"9A5XQ":            "9A5XQ",
		"K2ABCDEFGHIJKLMN": "K2ABCDEFGHIJKLMN",
	} {
		got, err := ParseCallsign(in)
		require.NoError(t, err, "%q", in)
		assert.Equal(t, want, got)
	}
}

func TestParseCallsignRejects(t *testing.T) {
	for in, want := range map[string]string{
		"":                  "callsign is empty",
		"   ":               "callsign is empty",
		"K2ABCDEFGHIJKLMNO": "K2ABCDEFGHIJKLMNO has 17 characters, at most 16 fit",
		"w1-xyz":            `W1-XYZ: "-" is not a letter, a digit or /`,
		"W1 XYZ":            `W1 XYZ: " " is not a letter, a digit or /`,
		"ABCDE":             "ABCDE has no digit",
		"12345":             "12345 has no letter",
		"W1XYZ/":            "W1XYZ/: a / needs a letter or digit on each side",
		"/W1XYZ":            "/W1XYZ: a / needs a letter or digit on each side",
		"W1//P":             "W1//P: a / needs a letter or digit on each side",
	} {
		_, err := ParseCallsign(in)
		assert.EqualError(t, err, want, "%q", in)
	}
}
