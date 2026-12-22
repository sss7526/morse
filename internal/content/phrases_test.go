package content

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

const phraseBase = koch.Order + koch.Prosigns

var phraseOrder = Phrases.Order(phraseBase)

// phraseColumns returns the columns text takes with each prosign at its
// label width.
func phraseColumns(text string) int {
	n := 0
	for _, r := range text {
		n += len(code.Label(string(r)))
	}
	return n
}

// drawMeaning draws from l until the phrase with meaning comes, and returns
// its words.
func drawMeaning(t *testing.T, l PhraseList, meaning string, chars []rune, rng *rand.Rand) []string {
	t.Helper()
	for range 10000 {
		if item := l.Draw(chars, 0, rng); item.Meaning == meaning {
			return strings.Fields(item.Text)
		}
	}
	require.Fail(t, "never drawn", meaning)
	return nil
}

func TestPhraseList(t *testing.T) {
	assert.Len(t, Phrases.phrases, 30)
	for _, p := range Phrases.phrases {
		text := strings.Join(p.words, " ")
		assert.LessOrEqual(t, p.width(), PhraseWidth, text)
		assert.GreaterOrEqual(t, len(p.words), 2, text)
		assert.LessOrEqual(t, len(p.words), 6, text)
		assert.NotEmpty(t, p.meaning, text)
		assert.LessOrEqual(t, utf8.RuneCountInString(p.meaning), 36, p.meaning)
		for _, w := range p.words {
			if name, slot := slotName(w); slot {
				assert.True(t, callsignSlot(name) || len(fillers[name]) > 0, "%s names no slot", w)
			}
		}
	}
	for name, list := range fillers {
		assert.Len(t, uniq(slices.Clone(list)), len(list), "%s repeats a filler", name)
	}
}

func TestNewPhraseListRefusesAnUnknownProsign(t *testing.T) {
	assert.PanicsWithValue(t, `content: phrase "73 <ZZ>": code: unknown prosign <ZZ> at byte 0`, func() {
		newPhraseList([]entry{{"73 <ZZ>", "best regards"}})
	})
}

func TestPhraseWordsSpellNoProsign(t *testing.T) {
	var words []string
	for _, p := range Phrases.phrases {
		words = append(words, p.words...)
	}
	for _, list := range fillers {
		words = append(words, list...)
	}
	for _, w := range words {
		_, ok := code.Prosign(w)
		assert.False(t, ok, "an answer of %s would read as the prosign", w)
	}
}

func TestPhrasesUses(t *testing.T) {
	for _, r := range []rune{'K', '7', '0', '/', '?', code.AR, code.SK, code.KN, code.BK} {
		assert.True(t, Phrases.Uses(r), code.Label(string(r)))
	}
	for _, r := range []rune{'.', ',', '=', code.BT, code.SOS, ' '} {
		assert.False(t, Phrases.Uses(r), code.Label(string(r)))
	}
}

func TestPhrasesStart(t *testing.T) {
	assert.Equal(t, 26, Phrases.Start(phraseOrder))
	assert.Equal(t, 3, Phrases.Start("KMU"), "no level draws minItems phrases")
}

func TestPhrasesOrder(t *testing.T) {
	want := "KMURESNAPTLWIJFOYVG5Q9H38B7XCD" + string(code.AR) + "?Z" +
		string(code.SK) + string(code.KN) + string(code.BK) + "/24160"
	assert.Equal(t, want, phraseOrder)

	order := []rune(phraseOrder)
	var drawn []int
	for n := 26; n <= len(order); n++ {
		phrases := Phrases.drawable(order[:n])
		drawn = append(drawn, len(phrases))
		for _, r := range order[:n] {
			assert.True(t, slices.ContainsFunc(phrases, func(p phrase) bool { return p.holds(order[:n], r) }),
				"no phrase at level %d can ask %s", n, code.Label(string(r)))
		}
	}
	assert.Equal(t, []int{11, 12, 15, 18, 20, 22, 23, 24, 28, 29, 30, 30, 30, 30, 30, 30, 30}, drawn)
}

func TestPhraseDrawHoldsFavor(t *testing.T) {
	rng := testutil.Rand(1, 2)
	order := []rune(phraseOrder)
	for _, own := range []string{"", "W1XYZ", "K2ABCDEFGHIJKLMN"} {
		l := Phrases.With(own)
		for n := 26; n <= len(order); n++ {
			for _, favor := range order[:n] {
				for range 50 {
					text := l.Draw(order[:n], favor, rng).Text
					// Plain checks keep 85,000 draws fast.
					if !spelledWith(strings.ReplaceAll(text, " ", ""), order[:n]) ||
						!strings.ContainsRune(text, favor) || phraseColumns(text) > PhraseWidth {
						assert.Fail(t, "bad phrase", "level %d, favor %s, own %q: %s", n, code.Label(string(favor)), own, code.Transcribe(text))
					}
				}
			}
		}
	}
}

func TestPhraseDrawWithoutFavor(t *testing.T) {
	item := Phrases.Draw([]rune(phraseOrder), '=', testutil.Rand(1, 2))
	assert.NotEmpty(t, item.Text, "no phrase holds =, so any comes")
	assert.Equal(t, Item{}, Phrases.Draw([]rune("KM"), 'K', testutil.Rand(1, 2)))
}

func TestPhraseFavorFillsOneSlot(t *testing.T) {
	rng := testutil.Rand(1, 2)
	without := func(template string, slot int) int {
		l := newPhraseList([]entry{{template, "a phrase"}})
		n := 0
		for range 200 {
			words := strings.Fields(l.Draw([]rune(phraseOrder), 'O', rng).Text)
			if !strings.Contains(words[slot], "O") {
				n++
			}
		}
		return n
	}

	assert.Zero(t, without("UR {NAME} {QTH}", 1), "the first slot that can hold O holds it")
	assert.Positive(t, without("UR {NAME} {QTH}", 2), "the next slot is free")
	assert.Positive(t, without("OP {NAME}", 1), "the text holds O already")
}

func TestPhraseOwnCallsign(t *testing.T) {
	rng := testutil.Rand(1, 2)
	all := []rune(phraseOrder)
	const calling, over = "calling any station", "how copy? over to you alone"

	l := Phrases.With("W1XYZ")
	words := drawMeaning(t, l, calling, all, rng)
	assert.Equal(t, []string{"CQ", "CQ", "DE", "W1XYZ", "W1XYZ", "K"}, words)

	locked := slices.DeleteFunc(slices.Clone(all), func(r rune) bool { return r == '1' })
	words = drawMeaning(t, l, calling, locked, rng)
	assert.Regexp(t, callsignFormat, words[3], "a generated callsign stands in while 1 is locked")
	assert.Equal(t, words[3], words[4], "a repeated slot repeats its filler")

	long := Phrases.With("VE3/W1XYZ/P")
	for range 20 {
		assert.Equal(t, "VE3/W1XYZ/P", drawMeaning(t, long, over, all, rng)[3])
		assert.Regexp(t, callsignFormat, drawMeaning(t, long, calling, all, rng)[3], "11 characters twice pass PhraseWidth")
	}
}

func TestPhraseCallsignsDiffer(t *testing.T) {
	rng := testutil.Rand(1, 2)
	// Three letters and one digit make few callsigns, so repeats come up.
	chars := []rune("DEA5" + string(code.AR))
	list := newPhraseList([]entry{{"{CALL} DE {MY} <AR>", "answering a call"}})
	for _, own := range []string{"", "DA5E"} {
		for range 2000 {
			words := strings.Fields(list.With(own).Draw(chars, 0, rng).Text)
			require.Len(t, words, 4)
			assert.NotEqual(t, words[0], words[2])
			assert.NotEqual(t, own, words[0], "the other station never signs the own callsign")
		}
	}
}
