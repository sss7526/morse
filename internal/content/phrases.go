package content

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/sss7526/morse/internal/code"
)

// phraseWidth is the widest a filled phrase may be, in columns, with each
// prosign at its label width.
const phraseWidth = 32

// The slots that take a callsign: the other station's and the learner's own.
const (
	callSlot = "CALL"
	mySlot   = "MY"
)

// Phrases holds the lines of an ordinary contact. A name in braces is a slot,
// and a name in angle brackets a prosign.
var Phrases = newPhraseList([]entry{
	{"CQ CQ DE {MY} {MY} K", "calling any station"},
	{"CQ CQ DE {CALL} {CALL} K", "a station calling any station"},
	{"{CALL} DE {MY} {MY} <AR>", "answering a call"},
	{"{MY} DE {CALL} {CALL} <AR>", "a station answering you"},
	{"QRZ? DE {MY} K", "who is calling me?"},
	{"GM OM TNX FER CALL", "good morning, old man, thanks for the call"},
	{"GA TNX FER CALL", "good afternoon, thanks for the call"},
	{"GE ES TNX FER CALL", "good evening and thanks for the call"},
	{"UR RST {RST} {RST}", "your signal report"},
	{"RST {RST} {RST}", "signal report"},
	{"NAME {NAME} {NAME}", "my name"},
	{"OP {NAME} {NAME}", "the operator's name"},
	{"QTH {QTH} {QTH}", "my location"},
	{"HW CPY? <AR>", "how do you copy?"},
	{"HW? {CALL} DE {MY} <KN>", "how copy? over to you alone"},
	{"R R TNX {NAME}", "received, thanks"},
	{"FB {NAME} UR {RST}", "excellent, your report is"},
	{"PWR HR {PWR}", "my power"},
	{"ANT {ANT}", "my antenna"},
	{"WX {WX}", "my weather"},
	{"TNX FER QSO {NAME}", "thanks for the contact"},
	{"73 ES GL {NAME}", "best regards and good luck"},
	{"TNX QSO 73 <SK>", "thanks for the contact, best regards, end"},
	{"{CALL} DE {MY} 73 <SK>", "best regards, signing off"},
	{"CUL 73 <SK>", "see you later, best regards, end"},
	{"TU 73 <SK>", "thank you, best regards, end"},
	{"PSE QSL VIA BURO", "please send your card by the bureau"},
	{"QRS PSE", "please send slower"},
	{"<BK> NAME? <BK>", "break: your name?"},
	{"PSE RPT RST", "please repeat the signal report"},
})

// fillers holds what each slot without a callsign takes.
var fillers = map[string][]string{
	"RST": {"599", "579", "589", "569", "559", "549", "449", "339"},
	"NAME": {
		"AL", "ANN", "BEN", "BILL", "BOB", "CARL", "DAN", "DAVE", "DON", "ED",
		"FRED", "GARY", "JACK", "JIM", "JOE", "KEN", "LEE", "MARK", "MIKE",
		"PAT", "PAUL", "PETE", "RAY", "RICK", "ROB", "RON", "SAM", "STAN",
		"SUE", "TED", "TIM", "HANS", "KARL", "LUIS", "IVAN", "YURI", "OLGA",
		"ANNA", "RAJ", "KENJI",
	},
	"QTH": {
		"ROME", "OSLO", "LIMA", "PARIS", "TOKYO", "BERLIN", "MADRID", "DENVER",
		"BOSTON", "DALLAS", "OTTAWA", "SYDNEY", "DUBLIN", "VIENNA", "PRAGUE",
		"WARSAW", "KYIV", "MUNICH", "LYON", "MILAN", "OSAKA", "PERTH", "CAIRO",
		"DELHI", "QUITO", "SEOUL",
	},
	"PWR": {"5W", "10W", "20W", "50W", "100W", "500W", "1KW"},
	"ANT": {"DIPOLE", "VERT", "YAGI", "LOOP", "WIRE", "BEAM"},
	"WX":  {"SUNNY", "CLOUDY", "RAIN", "SNOW", "WARM", "COLD", "FOG", "WINDY"},
}

// PhraseList draws the lines of a contact from templates.
type PhraseList struct {
	phrases []phrase
	// own is the learner's callsign, or "".
	own string
}

// newPhraseList parses the templates. It panics on one it cannot read.
func newPhraseList(templates []entry) PhraseList {
	var l PhraseList
	for _, t := range templates {
		p := phrase{meaning: t.meaning}
		for w := range strings.FieldsSeq(t.item) {
			if _, ok := slotName(w); !ok {
				words, err := code.Encode(w)
				if err != nil {
					panic(fmt.Sprintf("content: phrase %q: %v", t.item, err))
				}
				w = words[0].Text()
			}
			p.words = append(p.words, w)
		}
		l.phrases = append(l.phrases, p)
	}
	return l
}

// With returns the list with own as the callsign that {MY} takes. Draw says
// when a generated callsign stands in for it.
func (l PhraseList) With(own string) PhraseList {
	l.own = own
	return l
}

// Uses reports whether some phrase can hold r.
func (l PhraseList) Uses(r rune) bool {
	return slices.ContainsFunc(l.phrases, func(p phrase) bool { return p.uses(r) })
}

// Start returns the first level n at which minItems phrases draw from
// order[:n], or len(order) when no level does. order holds only runes Uses
// accepts.
func (l PhraseList) Start(order string) int {
	return firstLevel(order, func(chars []rune) bool { return len(l.drawable(chars)) >= minItems })
}

// Order returns the characters of base that the phrases use. The first
// lesson is the shortest stretch of base from which minItems phrases draw,
// less the characters none of those phrases can hold, which join later. Each
// later level takes the earliest character left in base that lets another
// phrase draw, or the earliest left when none does.
func (l PhraseList) Order(base string) string {
	used := []rune(Usable(base, l.Uses))
	n := l.Start(string(used))
	drawable := l.drawable(used[:n])
	var order, rest []rune
	for _, r := range used[:n] {
		if slices.ContainsFunc(drawable, func(p phrase) bool { return p.holds(used[:n], r) }) {
			order = append(order, r)
		} else {
			rest = append(rest, r)
		}
	}
	return extend(order, append(rest, used[n:]...), l.completes)
}

// Draw returns a phrase spelled only with chars, chosen uniformly among those
// that can hold favor, or among all chars can draw when none can hold it. It
// returns the zero Item when chars draw no phrase.
//
// The own callsign takes {MY} when chars spell it and the phrase then fits
// phraseWidth, and a generated callsign takes it otherwise. A slot named
// twice takes the same filler both times, and a generated callsign differs
// from every other callsign in the phrase and from the own callsign.
func (l PhraseList) Draw(chars []rune, favor rune, rng *rand.Rand) Item {
	pool := l.drawable(chars)
	if len(pool) == 0 {
		return Item{}
	}
	var holding []phrase
	for _, p := range pool {
		if p.holds(chars, favor) {
			holding = append(holding, p)
		}
	}
	if len(holding) > 0 {
		pool = holding
	}
	p := pool[rng.IntN(len(pool))]
	return Item{Text: l.fill(p, chars, favor, rng), Meaning: p.meaning}
}

// drawable returns the phrases that draw from chars, each with the own
// callsign in {MY} where Draw puts it.
func (l PhraseList) drawable(chars []rune) []phrase {
	signs := l.own != "" && spelledWith(l.own, chars)
	var out []phrase
	for _, p := range l.phrases {
		if signs {
			if signed := p.signed(l.own); signed.width() <= phraseWidth {
				p = signed
			}
		}
		if p.draws(chars) {
			out = append(out, p)
		}
	}
	return out
}

// completes reports whether r lets a phrase draw that chars alone do not.
func (l PhraseList) completes(chars []rune, r rune) bool {
	with := append(slices.Clone(chars), r)
	return slices.ContainsFunc(l.phrases, func(p phrase) bool { return !p.draws(chars) && p.draws(with) })
}

// fill returns p's text with a filler in each slot. When p's own text lacks
// favor, the first slot that can hold it takes a filler that does.
func (l PhraseList) fill(p phrase, chars []rune, favor rune, rng *rand.Rand) string {
	if slices.ContainsFunc(p.words, func(w string) bool {
		_, slot := slotName(w)
		return !slot && strings.ContainsRune(w, favor)
	}) {
		favor = 0
	}
	taken := map[string]string{}
	words := slices.Clone(p.words)
	for i, w := range words {
		name, slot := slotName(w)
		if !slot {
			continue
		}
		if _, ok := taken[name]; !ok {
			taken[name] = l.filler(name, taken, chars, favor, rng)
			if strings.ContainsRune(taken[name], favor) {
				favor = 0
			}
		}
		words[i] = taken[name]
	}
	return strings.Join(words, " ")
}

// filler draws what the slot name takes, holding favor when it can. taken
// holds the fillers of the phrase's other slots.
func (l PhraseList) filler(name string, taken map[string]string, chars []rune, favor rune, rng *rand.Rand) string {
	if !callsignSlot(name) {
		return draw(fillers[name], chars, favor, rng)
	}
	for {
		call := Callsigns.callsign(chars, favor, rng)
		if call != l.own && call != taken[callSlot] && call != taken[mySlot] {
			return call
		}
	}
}

// phrase is a parsed template.
type phrase struct {
	// words holds each word's text, with a prosign as its rune, or a slot's
	// name in braces.
	words   []string
	meaning string
}

// signed returns p with own in each {MY}.
func (p phrase) signed(own string) phrase {
	p.words = slices.Clone(p.words)
	for i, w := range p.words {
		if name, _ := slotName(w); name == mySlot {
			p.words[i] = own
		}
	}
	return p
}

// width returns the most columns p takes, its words one column apart.
func (p phrase) width() int {
	total := len(p.words) - 1
	for _, w := range p.words {
		name, slot := slotName(w)
		switch {
		case !slot:
			for _, r := range w {
				total += len(code.Label(string(r)))
			}
		case callsignSlot(name):
			total += longestGenerated
		default:
			widest := 0
			for _, f := range fillers[name] {
				widest = max(widest, len(f))
			}
			total += widest
		}
	}
	return total
}

// uses reports whether p can hold r once every character is open.
func (p phrase) uses(r rune) bool {
	return slices.ContainsFunc(p.words, func(w string) bool {
		name, slot := slotName(w)
		switch {
		case !slot:
			return strings.ContainsRune(w, r)
		case callsignSlot(name):
			return Callsigns.Uses(r)
		}
		return slices.ContainsFunc(fillers[name], func(f string) bool { return strings.ContainsRune(f, r) })
	})
}

// draws reports whether chars spell p's text and a filler for each slot.
func (p phrase) draws(chars []rune) bool {
	return !slices.ContainsFunc(p.words, func(w string) bool {
		name, slot := slotName(w)
		switch {
		case !slot:
			return !spelledWith(w, chars)
		case callsignSlot(name):
			return !Callsigns.draws(chars)
		}
		return !slices.ContainsFunc(fillers[name], func(f string) bool { return spelledWith(f, chars) })
	})
}

// holds reports whether p, which draws from chars, can hold r.
func (p phrase) holds(chars []rune, r rune) bool {
	return slices.ContainsFunc(p.words, func(w string) bool {
		name, slot := slotName(w)
		switch {
		case !slot:
			return strings.ContainsRune(w, r)
		case callsignSlot(name):
			return Callsigns.holds(chars, r)
		}
		return slices.ContainsFunc(fillers[name], func(f string) bool { return strings.ContainsRune(f, r) && spelledWith(f, chars) })
	})
}

// slotName returns the name in braces that is all of word, and whether word
// is a slot.
func slotName(word string) (string, bool) {
	name, ok := strings.CutPrefix(word, "{")
	if !ok {
		return "", false
	}
	return strings.CutSuffix(name, "}")
}

// callsignSlot reports whether the slot name takes a callsign.
func callsignSlot(name string) bool { return name == callSlot || name == mySlot }
