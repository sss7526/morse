package drill

import (
	"math/rand/v2"
	"slices"
	"strings"
	"sync"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

// materials lists the materials in the order ParseCourse's error names
// them and Listen and Send offer them.
var materials = []materialInfo{
	{material: Characters, label: "Characters", answer: "answer"},
	{material: Groups, label: "Groups", noun: "group", answer: "answer"},
	{material: Prosigns, label: "Prosigns", answer: "answer"},
	{material: Words, label: "Words", noun: "word", answer: "word", source: content.Words},
	{material: Callsigns, label: "Callsigns", noun: "callsign", answer: "callsign", source: content.Callsigns, listenWaits: true},
	{material: MyCalls, label: "My calls", noun: "callsign", answer: "callsign", listenWaits: true},
	{material: QCodes, label: "Q-codes", noun: "Q-code", answer: "Q-code", source: content.QCodes, listenWaits: true},
	{material: Abbreviations, label: "Abbreviations", noun: "abbreviation", answer: "abbreviation", source: content.Abbreviations, listenWaits: true},
	{material: Phrases, label: "Phrases", noun: "phrase", answer: "word", source: content.Phrases, listenWaits: true},
}

// orders holds each order Material.order has worked out, by orderKey. Words and
// Phrases search their whole list for one, and the menu asks on every draw.
var orders sync.Map

// itemSource draws the items of a material made of whole items.
type itemSource interface {
	// Uses reports whether r can appear in an item.
	Uses(r rune) bool
	// Start returns the first level of order, which holds only runes Uses
	// accepts, at which the source has enough items to drill.
	Start(order string) int
	// Draw returns an item spelled only with chars, or the zero Item when
	// chars spell none. Each source's Draw says how it uses favor.
	Draw(chars []rune, favor rune, rng *rand.Rand) content.Item
}

type orderKey struct {
	material Material
	base     string
}

type materialInfo struct {
	material Material
	label    string
	// noun names one item, or is "" for a material of single characters.
	noun string
	// answer names what counts as one answer.
	answer string
	source itemSource
	// listenWaits keeps every Listen result on screen until Enter, so the
	// learner can check a callsign letter by letter or read a meaning.
	listenWaits bool
}

// Material is what a drill plays or shows.
type Material string

const (
	// Characters presents one character at a time.
	Characters Material = "characters"
	// Groups presents groupLength characters at a time.
	Groups Material = "groups"
	// Prosigns presents one prosign at a time, from a course of its own
	// (koch.Prosigns) that is open from the start.
	Prosigns Material = "prosigns"
	// Words presents one word at a time, from content.Words.
	Words Material = "words"
	// Callsigns presents one generated callsign at a time.
	Callsigns Material = "callsigns"
	// MyCalls presents one callsign at a time from those the learner
	// enters in the settings: their own and their contacts'. It sits
	// outside the Koch progression, with every character its callsigns use
	// open from the start.
	MyCalls Material = "mycalls"
	// QCodes presents one Q-code at a time, from content.QCodes.
	QCodes Material = "qcodes"
	// Abbreviations presents one abbreviation at a time, from
	// content.Abbreviations.
	Abbreviations Material = "abbreviations"
	// Phrases presents one line of a contact at a time, from
	// content.Phrases, over the characters and prosigns its phrases use.
	Phrases Material = "phrases"
)

// Label returns the material's display name, or m itself for a material the
// program lacks.
func (m Material) Label() string {
	if info, ok := m.info(); ok {
		return info.label
	}
	return string(m)
}

// ListenWaits reports whether every Listen result for m stays on screen
// until Enter, whatever its prompt. A result whose prompt has a meaning,
// such as a prosign's, waits in any material.
func (m Material) ListenWaits() bool {
	info, _ := m.info()
	return info.listenWaits
}

// Name returns the material's name inside a sentence: its label in lower
// case, except that Q-codes keeps its capital Q.
func (m Material) Name() string {
	if m == QCodes {
		return m.Label()
	}
	return strings.ToLower(m.Label())
}

// Sequence reports whether m plays several characters at a time.
func (m Material) Sequence() bool { return m == Groups || m.Whole() }

// Whole reports whether m's items are made of words, each one answer, right
// only when copied exactly.
func (m Material) Whole() bool { return m == MyCalls || m.source() != nil }

// Noun names one item of a Sequence material, such as "word". It returns ""
// for Characters and Prosigns.
func (m Material) Noun() string {
	info, _ := m.info()
	return info.noun
}

// Counts names what m counts as one answer: "word" for Words, and "answer"
// for Characters, Groups and Prosigns, which count each character.
func (m Material) Counts() string {
	info, _ := m.info()
	return info.answer
}

// Opens returns the level of the skill's character course over base at which
// m opens: the position in base of the last character of m's first lesson,
// so the character course has unlocked every character that lesson plays. It
// returns 0 for a material that is always open.
func (m Material) Opens(base string) int {
	if m.source() == nil {
		return 0
	}
	order := []rune(m.order(base))
	last := order[m.startLevel(base)-1]
	return slices.Index([]rune(base), last) + 1
}

func (m Material) info() (materialInfo, bool) {
	i := slices.IndexFunc(materials, func(r materialInfo) bool { return r.material == m })
	if i < 0 {
		return materialInfo{}, false
	}
	return materials[i], true
}

// order returns the characters of base that m's items use, in base's order;
// a source with an Order method, such as content.Words, orders its own.
// Phrases takes the prosigns too, as if koch.Prosigns followed base.
// Prosigns returns koch.Prosigns whatever base is. Characters, Groups and
// MyCalls return base: the learner's list sets MyCalls' characters when a
// session starts (NewCallsSession).
func (m Material) order(base string) string {
	if m == Prosigns {
		return koch.Prosigns
	}
	src := m.source()
	if src == nil {
		return base
	}
	key := orderKey{m, base}
	if order, ok := orders.Load(key); ok {
		return order.(string)
	}
	if m == Phrases {
		base += koch.Prosigns
	}
	order := content.Usable(base, src.Uses)
	if o, ok := src.(interface{ Order(base string) string }); ok {
		order = o.Order(base)
	}
	orders.Store(key, order)
	return order
}

// startLevel returns the level m's course starts at over base, at least
// koch.StartLevel. A MyCalls course has no level, so every character is open.
func (m Material) startLevel(base string) int {
	if m == MyCalls {
		return 0
	}
	src := m.source()
	if src == nil {
		return koch.StartLevel
	}
	return max(koch.StartLevel, src.Start(m.order(base)))
}

func (m Material) source() itemSource {
	info, _ := m.info()
	return info.source
}

// Offers returns the materials skill plays, in menu order, or nil for a skill
// the program lacks.
func Offers(skill Skill) []Material {
	switch skill {
	case Listen, Send:
		return allMaterials()
	case Read:
		return []Material{Characters}
	case Flash:
		return []Material{Characters, Groups, Prosigns, Words, Callsigns}
	}
	return nil
}

func allMaterials() []Material {
	all := make([]Material, len(materials))
	for i, r := range materials {
		all[i] = r.material
	}
	return all
}
