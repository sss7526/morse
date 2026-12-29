package code

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// morseTree lists the letters of the Morse binary tree in breadth-first order,
// with '_' for nodes that hold no letter. A pattern walks from the root at
// node 1: a dit to node 2n, a dah to node 2n+1. Node n sits at morseTree[n-2].
const morseTree = "ETIANMSURWDKGOHVF_L_PJBXCYZQ__"

// allCharacters returns every character symbol: letters, then digits, then
// punctuation.
func allCharacters() []Symbol {
	out := make([]Symbol, len(characters))
	for i, e := range characters {
		out[i] = Symbol{Text: e.text, Pattern: e.pattern}
	}
	return out
}

// allProsigns returns every prosign symbol in alphabetical order.
func allProsigns() []Symbol {
	out := make([]Symbol, len(prosigns))
	for i, p := range prosigns {
		out[i] = p.symbol()
	}
	return out
}

func treeLetter(t *testing.T, pattern string) byte {
	t.Helper()
	node := 1
	for _, el := range pattern {
		node *= 2
		if el == Dah {
			node++
		}
	}
	require.Less(t, node-2, len(morseTree), "pattern %q runs past the tree", pattern)
	return morseTree[node-2]
}

func patterns(words []Word) [][]string {
	out := make([][]string, len(words))
	for i, w := range words {
		for _, sym := range w {
			out[i] = append(out[i], sym.Label()+" "+sym.Pattern)
		}
	}
	return out
}

func TestPatternsUseOnlyDitsAndDahs(t *testing.T) {
	for _, sym := range append(allCharacters(), allProsigns()...) {
		assert.NotEmpty(t, sym.Pattern, sym.Text)
		assert.Empty(t, strings.Trim(sym.Pattern, string(Dit)+string(Dah)), "%s = %q", sym.Text, sym.Pattern)
	}
}

func TestLettersMatchTree(t *testing.T) {
	for r := 'A'; r <= 'Z'; r++ {
		sym, ok := Character(r)
		require.True(t, ok, "missing %c", r)
		assert.Equal(t, byte(r), treeLetter(t, sym.Pattern), "%c = %s", r, sym.Pattern)
	}
}

// Digits 1 to 5 start with n dits, 6 to 9 with n-5 dahs; 0 is five dahs.
func TestDigitsFollowCountRule(t *testing.T) {
	for n := 1; n <= 10; n++ {
		var want string
		if n <= 5 {
			want = strings.Repeat(string(Dit), n) + strings.Repeat(string(Dah), 5-n)
		} else {
			want = strings.Repeat(string(Dah), n-5) + strings.Repeat(string(Dit), 10-n)
		}
		r := rune('0' + n%10)
		sym, ok := Character(r)
		require.True(t, ok, "missing %c", r)
		assert.Equal(t, want, sym.Pattern, "digit %c", r)
	}
}

func TestPunctuation(t *testing.T) {
	want := map[rune]string{
		'.': ".-.-.-", ',': "--..--", '?': "..--..", '\'': ".----.",
		'!': "-.-.--", '/': "-..-.", '(': "-.--.", ')': "-.--.-",
		'&': ".-...", ':': "---...", ';': "-.-.-.", '=': "-...-",
		'+': ".-.-.", '-': "-....-", '_': "..--.-", '"': ".-..-.",
		'$': "...-..-", '@': ".--.-.",
	}
	for r, pattern := range want {
		sym, ok := Character(r)
		require.True(t, ok, "missing %q", r)
		assert.Equal(t, pattern, sym.Pattern, "%q", r)
	}
	assert.Len(t, allCharacters(), 26+10+len(want))
}

func TestProsignRunes(t *testing.T) {
	runes := map[string]rune{
		"AR": AR, "AS": AS, "BK": BK, "BT": BT, "CL": CL, "CT": CT,
		"HH": HH, "KN": KN, "SK": SK, "SN": SN, "SOS": SOS,
	}
	for name, r := range runes {
		sym, ok := Prosign(name)
		require.True(t, ok, name)
		assert.Equal(t, string(r), sym.Text, name)
		got, ok := Character(r)
		require.True(t, ok, name)
		assert.Equal(t, sym, got, name)
	}
}

func TestProsigns(t *testing.T) {
	want := map[string]string{
		"AR": ".-.-.", "AS": ".-...", "BK": "-...-.-", "BT": "-...-",
		"CL": "-.-..-..", "CT": "-.-.-", "HH": "........", "KN": "-.--.",
		"SK": "...-.-", "SN": "...-.", "SOS": "...---...",
	}
	for name, pattern := range want {
		sym, ok := Prosign(name)
		require.True(t, ok, "missing <%s>", name)
		assert.Equal(t, pattern, sym.Pattern, "<%s>", name)
		assert.Equal(t, name, sym.Label())
	}
	assert.Len(t, allProsigns(), len(want))
}

func TestBTSendsAsEquals(t *testing.T) {
	bt, ok := Prosign("BT")
	require.True(t, ok)
	equals, ok := Character('=')
	require.True(t, ok)
	assert.Equal(t, equals.Pattern, bt.Pattern)
	assert.NotEqual(t, equals.Text, bt.Text, "BT has a rune of its own")
}

func TestPatternCollisions(t *testing.T) {
	byPattern := map[string]string{}
	for _, sym := range allCharacters() {
		other, dup := byPattern[sym.Pattern]
		assert.False(t, dup, "%s and %s share %s", other, sym.Text, sym.Pattern)
		byPattern[sym.Pattern] = sym.Text
	}

	prosignPatterns := map[string]string{}
	shared := map[string]string{}
	for _, sym := range allProsigns() {
		other, dup := prosignPatterns[sym.Pattern]
		assert.False(t, dup, "%s and %s share %s", other, sym.Text, sym.Pattern)
		prosignPatterns[sym.Pattern] = sym.Text
		if char, ok := byPattern[sym.Pattern]; ok {
			shared[sym.Label()] = char
		}
	}
	assert.Equal(t, map[string]string{"AR": "+", "AS": "&", "BT": "=", "KN": "("}, shared)
}

func TestSymbolProsign(t *testing.T) {
	for _, sym := range allProsigns() {
		assert.True(t, sym.Prosign(), sym.Label())
	}
	for _, sym := range allCharacters() {
		assert.False(t, sym.Prosign(), sym.Text)
	}
}

func TestSymbolRune(t *testing.T) {
	a, ok := Character('A')
	require.True(t, ok)
	assert.Equal(t, 'A', a.Rune())
	ar, ok := Prosign("AR")
	require.True(t, ok)
	assert.Equal(t, AR, ar.Rune())
	assert.Equal(t, utf8.RuneError, Symbol{}.Rune(), "a symbol with no text")
}

func TestWordTextRunesAndPatterns(t *testing.T) {
	words, err := Encode("ab <ar>")
	require.NoError(t, err)
	require.Len(t, words, 2)
	assert.Equal(t, "AB", words[0].Text())
	assert.Equal(t, []rune("AB"), words[0].Runes())
	assert.Equal(t, []string{".-", "-..."}, words[0].Patterns())
	assert.Equal(t, string(AR), words[1].Text())
	assert.Equal(t, []rune{AR}, words[1].Runes())
	assert.Equal(t, []string{".-.-."}, words[1].Patterns())
	assert.Empty(t, Word(nil).Text())
	assert.Empty(t, Word(nil).Runes())
	assert.Empty(t, Word(nil).Patterns())
}

func TestDecodeInvertsCharacters(t *testing.T) {
	for _, sym := range allCharacters() {
		got, ok := Decode(sym.Pattern)
		if assert.True(t, ok, sym.Text) {
			assert.Equal(t, sym, got)
		}
	}
	for _, pattern := range []string{"", "........", ".-.-.-.-", "x"} {
		_, ok := Decode(pattern)
		assert.False(t, ok, pattern)
	}
	sk, ok := Decode("...-.-")
	assert.False(t, ok, "SK is a prosign with no character")
	assert.Empty(t, sk)
}

func TestCharacterFoldsCase(t *testing.T) {
	sym, ok := Character('k')
	require.True(t, ok)
	assert.Equal(t, Symbol{Text: "K", Pattern: "-.-"}, sym)

	_, ok = Character('#')
	assert.False(t, ok)
}

func TestProsignFoldsCase(t *testing.T) {
	sym, ok := Prosign("sk")
	require.True(t, ok)
	assert.Equal(t, Symbol{Text: string(SK), Pattern: "...-.-"}, sym)

	_, ok = Prosign("XX")
	assert.False(t, ok)
}

func TestProsignNames(t *testing.T) {
	assert.Equal(t, []string{"AR", "AS", "BK", "BT", "CL", "CT", "HH", "KN", "SK", "SN", "SOS"}, ProsignNames())
	for _, name := range ProsignNames() {
		_, ok := Prosign(name)
		assert.True(t, ok, name)
	}
}

func TestProsignNamesArePrefixFree(t *testing.T) {
	for _, a := range ProsignNames() {
		for _, b := range ProsignNames() {
			if a != b {
				assert.False(t, strings.HasPrefix(b, a), "%s begins %s", a, b)
			}
		}
	}
}

func TestLabel(t *testing.T) {
	for text, want := range map[string]string{
		string(AR): "AR", string(BT): "BT", string(SOS): "SOS", "K": "K", "=": "=", "+": "+",
		"": "", string(AR) + "K": string(AR) + "K", string(SOS + 1): string(SOS + 1),
	} {
		assert.Equal(t, want, Label(text), "%q", text)
	}
	sk, ok := Prosign("SK")
	require.True(t, ok)
	assert.Equal(t, "SK", sk.Label())
}

func TestMeaning(t *testing.T) {
	for _, sym := range allProsigns() {
		assert.NotEmpty(t, Meaning(sym.Text), sym.Label())
	}
	assert.Equal(t, "end of message", Meaning(string(AR)))
	assert.Equal(t, "distress call", Meaning(string(SOS)))
	assert.Equal(t, "new section", Meaning(string(BT)))
	assert.Equal(t, "BT, new section", Meaning("="))
	for _, text := range []string{"K", "+", "&", "(", "", string(AR) + string(AR)} {
		assert.Empty(t, Meaning(text), "%q", text)
	}
}

func TestAlike(t *testing.T) {
	for pair, want := range map[string]bool{
		"90": true, "DK": true, "B6": true, "CY": true, "H5": true, "GO": true, "QZ": true,
		"ET": true, "MN": true, "EI": true, "BX": true, "JP": true, "V4": true,
		"KE": false, "KM": false, "EA": false, "EN": false, "AW": true, "RK": false, "KK": false,
		"+(": false, "=/": false, "=6": true,
	} {
		runes := []rune(pair)
		a, ok := Character(runes[0])
		require.True(t, ok, pair)
		b, ok := Character(runes[1])
		require.True(t, ok, pair)
		assert.Equal(t, want, Alike(a, b), pair)
	}
	ar, _ := Prosign("AR")
	ct, _ := Prosign("CT")
	as, _ := Prosign("AS")
	plus, _ := Character('+')
	assert.True(t, Alike(ar, as), "prosigns follow the rule too")
	assert.False(t, Alike(ar, ct), "an element more, but no run longer")
	assert.False(t, Alike(ar, plus), "one pattern")
	assert.False(t, Alike(Symbol{}, Symbol{}))

	all := append(allCharacters(), allProsigns()...)
	for _, a := range all {
		for _, b := range all {
			assert.Equal(t, Alike(a, b), Alike(b, a), "%s and %s", a.Label(), b.Label())
		}
	}
}

func TestEncode(t *testing.T) {
	tests := []struct {
		name string
		text string
		want [][]string
	}{
		{"empty", "", [][]string{}},
		{"whitespace only", " \t\n ", [][]string{}},
		{"one word", "cq", [][]string{{"C -.-.", "Q --.-"}}},
		{
			"whitespace runs separate words",
			"  CQ \t DE\nK1  ",
			[][]string{{"C -.-.", "Q --.-"}, {"D -..", "E ."}, {"K -.-", "1 .----"}},
		},
		{"prosign alone", "<ar>", [][]string{{"AR .-.-."}}},
		{"prosign inside a word", "73<SK>", [][]string{{"7 --...", "3 ...--", "SK ...-.-"}}},
		{"punctuation", "5NN?", [][]string{{"5 .....", "N -.", "N -.", "? ..--.."}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			words, err := Encode(tt.text)
			require.NoError(t, err)
			assert.Equal(t, tt.want, patterns(words))
		})
	}
}

func TestEncodeErrors(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{"CQ #", `code: '#' at byte 3 has no Morse code`},
		{"73 <SK", `code: unterminated prosign at byte 3`},
		{"<XX>", `code: unknown prosign <XX> at byte 0`},
		{"A\xffB", `code: '�' at byte 1 has no Morse code`},
		{"é", `code: 'é' at byte 0 has no Morse code`},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			words, err := Encode(tt.text)
			require.EqualError(t, err, tt.want)
			assert.Nil(t, words)
		})
	}
}

func TestTranscribe(t *testing.T) {
	words, err := Encode("CQ<AR>")
	require.NoError(t, err)
	assert.Equal(t, "CQ<AR>", Transcribe(words[0].Text()))
	assert.Equal(t, "K#", Transcribe("K"+string(Unreadable)))
	_, err = Encode("#")
	require.Error(t, err, "no character shares the mark")
}
