package drill

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

// Material is what a drill plays or shows.
type Material string

const (
	// Characters presents one character at a time.
	Characters Material = "characters"
	// Groups presents GroupLength characters at a time.
	Groups Material = "groups"
	// Prosigns presents one prosign at a time, from a course of its own
	// (koch.Prosigns) that is open from the start.
	Prosigns Material = "prosigns"
	// Words presents one word from the embedded list at a time.
	Words Material = "words"
	// Callsigns presents one generated callsign at a time.
	Callsigns Material = "callsigns"
	// MyCalls presents one callsign at a time from those the learner
	// enters in the settings: their own and their contacts'. It sits
	// outside the Koch progression, with every character its callsigns use
	// open from the start.
	MyCalls Material = "mycalls"
	// QCodes presents one Q-code from the embedded list at a time.
	QCodes Material = "qcodes"
	// Abbreviations presents one abbreviation from the embedded list at a
	// time.
	Abbreviations Material = "abbreviations"
)

// MaxTyped is the longest answer a word-like material takes: one more than
// the longest word in the list.
const MaxTyped = 16

// Source draws the items of a material made of whole items.
type Source interface {
	// Uses reports whether r can appear in an item.
	Uses(r rune) bool
	// Start returns the first level of order, which holds only runes Uses
	// accepts, at which the source has enough items to drill.
	Start(order string) int
	// Draw returns an item spelled only with chars, or "" when chars spell
	// no item. Each source's Draw says how it uses favor.
	Draw(chars []rune, favor rune, rng *rand.Rand) string
}

type materialInfo struct {
	material Material
	label    string
	noun     string
	source   Source
}

// materials lists the materials in the order ParseMaterial's error names
// them.
var materials = []materialInfo{
	{Characters, "Characters", "", nil},
	{Groups, "Groups", "", nil},
	{Prosigns, "Prosigns", "", nil},
	{Words, "Words", "word", content.Words},
	{Callsigns, "Callsigns", "callsign", content.Callsigns},
	{MyCalls, "My calls", "callsign", nil},
	{QCodes, "Q-codes", "Q-code", content.QCodes},
	{Abbreviations, "Abbreviations", "abbreviation", content.Abbreviations},
}

func (m Material) info() (materialInfo, bool) {
	i := slices.IndexFunc(materials, func(r materialInfo) bool { return r.material == m })
	if i < 0 {
		return materialInfo{}, false
	}
	return materials[i], true
}

// ParseMaterial returns the material named name.
func ParseMaterial(name string) (Material, error) {
	if info, ok := Material(name).info(); ok {
		return info.material, nil
	}
	names := make([]string, len(materials))
	for i, r := range materials {
		names[i] = string(r.material)
	}
	return "", fmt.Errorf("drill: unknown material %q, want %s", name, either(names))
}

// either joins names as a choice: "a, b or c".
func either(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}

// Label returns the material's display name, or m itself for a material the
// program lacks.
func (m Material) Label() string {
	if info, ok := m.info(); ok {
		return info.label
	}
	return string(m)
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

// Whole reports whether one item is one answer, right only when copied
// exactly.
func (m Material) Whole() bool { return m == MyCalls || m.source() != nil }

// Noun names one item of a whole material, such as "word". It returns "" for
// Characters, Groups and Prosigns.
func (m Material) Noun() string {
	info, _ := m.info()
	return info.noun
}

// Meaning returns what item stands for in a material whose items have
// meanings, Q-codes and abbreviations, or "".
func (m Material) Meaning(item string) string {
	if v, ok := m.source().(content.Vocabulary); ok {
		return v.Meaning(item)
	}
	return ""
}

// Order returns the characters of base that m's items use, in base's order;
// Q-codes and Abbreviations order theirs as content.Vocabulary.Order says.
// Prosigns returns koch.Prosigns whatever base is. Characters, Groups and
// MyCalls return base: the learner's list sets MyCalls' characters when a
// session starts (NewCallsSession).
func (m Material) Order(base string) string {
	if m == Prosigns {
		return koch.Prosigns
	}
	src := m.source()
	if src == nil {
		return base
	}
	if v, ok := src.(content.Vocabulary); ok {
		return v.Order(base)
	}
	return sourceOrder(src, base)
}

// sourceOrder returns the characters of base that src uses, in base's
// order.
func sourceOrder(src Source, base string) string {
	var b strings.Builder
	for _, r := range base {
		if src.Uses(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// StartLevel returns the level m's course starts at over base, at least
// koch.StartLevel. A MyCalls course starts with every character unlocked.
func (m Material) StartLevel(base string) int {
	if m == MyCalls {
		return utf8.RuneCountInString(base)
	}
	src := m.source()
	if src == nil {
		return koch.StartLevel
	}
	return max(koch.StartLevel, src.Start(m.Order(base)))
}

// Opens returns the level of the skill's character course over base at which
// m opens: the position in base of the last character of m's first lesson,
// so the character course has unlocked every character that lesson plays. It
// returns 0 for a material that is always open.
func (m Material) Opens(base string) int {
	if m.source() == nil {
		return 0
	}
	order := []rune(m.Order(base))
	last := order[m.StartLevel(base)-1]
	return slices.Index([]rune(base), last) + 1
}

func (m Material) source() Source {
	info, _ := m.info()
	return info.source
}

// NewCourseRecord starts a record for course c over the base order: its
// material's order (see Order), at the level its material starts at.
func NewCourseRecord(c Course, base string) *Record {
	r := NewRecord(c.Material.Order(base))
	r.Course.Level = c.Material.StartLevel(base)
	return r
}
