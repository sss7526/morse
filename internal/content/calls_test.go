package content

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
