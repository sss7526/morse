package code

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSpoken(t *testing.T) {
	for text, want := range map[string]string{
		"B": "B, bravo", "7": "7", "?": "question mark", "=": "equals",
		string(AR): "prosign A R, end of message",
		string(CT): "prosign C T, start of message, also KA",
	} {
		assert.Equal(t, want, Spoken(text))
	}
}

func TestSpokenNamesEverySymbol(t *testing.T) {
	var texts []string
	for _, c := range characters {
		texts = append(texts, c.text)
	}
	for _, p := range prosigns {
		texts = append(texts, string(p.char))
	}
	sayer := map[string]string{}
	for _, text := range texts {
		name := Spoken(text)
		assert.Regexp(t, `^[A-Za-z0-9]+([ ,] ?[A-Za-z0-9]+)*$`, name, "the name of %q", Label(text))
		assert.NotContains(t, sayer, name, "%q and %q share a name", Label(text), Label(sayer[name]))
		sayer[name] = text
	}
}

func TestPhonetic(t *testing.T) {
	for text, want := range map[string]string{"B": "bravo", "7": "7", ",": "comma", string(CT): "prosign C T"} {
		assert.Equal(t, want, Phonetic(text))
	}
}

func TestSpokenPattern(t *testing.T) {
	assert.Equal(t, "dah dit dit dit", SpokenPattern("-..."))
	assert.Equal(t, "dit", SpokenPattern("."))
	assert.Empty(t, SpokenPattern(""))
}
