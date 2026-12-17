package drill

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
)

const (
	letterOrder       = "KMURESNAPTLWIJZFOYVGQHBCDX"
	callsignOrder     = "KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X"
	qcodeOrder        = "KMURSNPTLZOYVGQHBX"
	abbreviationOrder = "KMURESNAPTWIFOGLYV5H8BCQDX37"
)

func TestMaterialOrder(t *testing.T) {
	assert.Equal(t, letterOrder, Words.Order(koch.LCWO))
	assert.Equal(t, callsignOrder, Callsigns.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, Characters.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, Material("").Order(koch.LCWO), "a Course's empty material is Characters")
	assert.Equal(t, koch.Prosigns, Prosigns.Order(koch.LCWO))
	assert.Equal(t, koch.Prosigns, Prosigns.Order("KM"), "the prosigns keep their own order")
	assert.Equal(t, koch.LCWO, Groups.Order(koch.LCWO))
	assert.Equal(t, koch.LCWO, MyCalls.Order(koch.LCWO), "a session narrows it to the learner's callsigns")
	assert.Equal(t, qcodeOrder, QCodes.Order(koch.LCWO))
	assert.Equal(t, abbreviationOrder, Abbreviations.Order(koch.LCWO))
}

func TestMaterialStartLevel(t *testing.T) {
	assert.Equal(t, 8, Words.StartLevel(koch.LCWO))
	assert.Equal(t, 21, Callsigns.StartLevel(koch.LCWO), "G and 5")
	assert.Equal(t, koch.StartLevel, Characters.StartLevel(koch.LCWO))
	assert.Equal(t, koch.StartLevel, Groups.StartLevel(koch.LCWO))
	assert.Equal(t, koch.StartLevel, Prosigns.StartLevel(koch.LCWO))
	assert.Equal(t, 41, MyCalls.StartLevel(koch.LCWO), "every character unlocked")
	assert.Equal(t, 15, QCodes.StartLevel(koch.LCWO), "Q, the 15th character the Q-codes use")
	assert.Equal(t, 10, Abbreviations.StartLevel(koch.LCWO))
}

func TestMaterialOpens(t *testing.T) {
	assert.Equal(t, 8, Words.Opens(koch.LCWO), "A is the eighth character of the base order")
	assert.Equal(t, 9, Words.Opens("KM.URESNAPTLWIJZFOYVGQHBCDX"), "the base order puts . before A")
	assert.Equal(t, 24, Callsigns.Opens(koch.LCWO), "5 is the 24th character of the base order")
	assert.Zero(t, Characters.Opens(koch.LCWO))
	assert.Zero(t, Groups.Opens(koch.LCWO))
	assert.Zero(t, Prosigns.Opens(koch.LCWO), "open from the start")
	assert.Zero(t, MyCalls.Opens(koch.LCWO))
	assert.Equal(t, 26, QCodes.Opens(koch.LCWO), "Q is the 26th character of the base order")
	assert.Equal(t, 10, Abbreviations.Opens(koch.LCWO), "T is the tenth")
}

func TestMaterialShape(t *testing.T) {
	for m, want := range map[Material]struct {
		sequence, whole bool
		noun, label     string
	}{
		Characters:    {label: "Characters"},
		Groups:        {sequence: true, label: "Groups"},
		Prosigns:      {label: "Prosigns"},
		Words:         {sequence: true, whole: true, noun: "word", label: "Words"},
		Callsigns:     {sequence: true, whole: true, noun: "callsign", label: "Callsigns"},
		MyCalls:       {sequence: true, whole: true, noun: "callsign", label: "My calls"},
		QCodes:        {sequence: true, whole: true, noun: "Q-code", label: "Q-codes"},
		Abbreviations: {sequence: true, whole: true, noun: "abbreviation", label: "Abbreviations"},
	} {
		assert.Equal(t, want.sequence, m.Sequence(), m)
		assert.Equal(t, want.whole, m.Whole(), m)
		assert.Equal(t, want.noun, m.Noun(), m)
		assert.Equal(t, want.label, m.Label(), m)
	}
	assert.Equal(t, "bogus", Material("bogus").Label(), "a material the program lacks")
}

func TestNewCourseRecord(t *testing.T) {
	words := NewCourseRecord(Course{Kind: Listen, Material: Words}, koch.LCWO)
	callsigns := NewCourseRecord(Course{Kind: Send, Material: Callsigns}, koch.LCWO)
	chars := NewCourseRecord(Course{Kind: Listen}, koch.LCWO)
	calls := NewCourseRecord(Course{Kind: Listen, Material: MyCalls}, koch.LCWO)
	prosigns := NewCourseRecord(Course{Kind: Send, Material: Prosigns}, koch.LCWO)
	qcodes := NewCourseRecord(Course{Kind: Listen, Material: QCodes}, koch.LCWO)
	abbreviations := NewCourseRecord(Course{Kind: Send, Material: Abbreviations}, koch.LCWO)

	assert.Equal(t, koch.Progress{Order: letterOrder, Level: 8}, words.Course)
	require.NoError(t, words.Validate())
	assert.Equal(t, koch.Progress{Order: callsignOrder, Level: 21}, callsigns.Course)
	require.NoError(t, callsigns.Validate())
	assert.Equal(t, NewRecord(koch.LCWO), chars)
	assert.Equal(t, koch.Progress{Order: koch.Prosigns, Level: 2}, prosigns.Course)
	assert.Equal(t, 11, utf8.RuneCountInString(prosigns.Course.Order))
	require.NoError(t, prosigns.Validate())
	assert.Equal(t, koch.Progress{Order: koch.LCWO, Level: 41}, calls.Course)
	require.NoError(t, calls.Validate())
	assert.Equal(t, koch.Progress{Order: qcodeOrder, Level: 15}, qcodes.Course)
	require.NoError(t, qcodes.Validate())
	assert.Equal(t, koch.Progress{Order: abbreviationOrder, Level: 10}, abbreviations.Course)
	require.NoError(t, abbreviations.Validate())
}

func TestMaterialName(t *testing.T) {
	assert.Equal(t, "Q-codes", QCodes.Name())
	assert.Equal(t, "my calls", MyCalls.Name())
	assert.Equal(t, "abbreviations", Abbreviations.Name())
	assert.Equal(t, "prosigns", Prosigns.Name())
}

func TestMaterialMeaning(t *testing.T) {
	assert.Equal(t, "interference from stations", QCodes.Meaning("QRM"))
	assert.Equal(t, "thanks", Abbreviations.Meaning("TNX"))
	assert.Empty(t, Abbreviations.Meaning("QRM"))
	assert.Empty(t, Words.Meaning("THE"))
	assert.Empty(t, Characters.Meaning("K"))
}

func TestVocabularySessionDrawsItsItems(t *testing.T) {
	for _, m := range []Material{QCodes, Abbreviations} {
		record := NewCourseRecord(Course{Kind: Listen, Material: m}, koch.LCWO)
		for _, r := range record.Course.Characters() {
			record.Stats[string(r)] = &CharStats{Results: []bool{true}}
		}
		s := NewSession(Course{Kind: Listen, Material: m}, record, 20, seeded())
		for range 20 {
			p, ok := s.NextItem()
			require.True(t, ok, m)
			require.False(t, p.Intro, m)
			var text strings.Builder
			for _, sym := range p.Symbols {
				text.WriteString(sym.Text)
			}
			if len(p.Symbols) == 1 && m.Meaning(text.String()) == "" {
				assert.Equal(t, 'M', []rune(text.String())[0], "%s has no item holding M at its start level, so M comes alone", m)
			} else {
				assert.NotEmpty(t, m.Meaning(text.String()), "%s draws %q from its list", m, text.String())
			}
			_, ok = s.AnswerItem(text.String())
			require.True(t, ok)
		}
	}
}

func TestParseMaterial(t *testing.T) {
	for _, name := range []string{"characters", "groups", "prosigns", "words", "callsigns", "mycalls", "qcodes", "abbreviations"} {
		m, err := ParseMaterial(name)
		require.NoError(t, err, name)
		assert.Equal(t, Material(name), m)
	}

	_, err := ParseMaterial("phrases")

	assert.EqualError(t, err, `drill: unknown material "phrases", want characters, groups, prosigns, words, callsigns, mycalls, qcodes or abbreviations`)
}

func TestMaterialTableNamesEachMaterialOnce(t *testing.T) {
	want := []Material{Characters, Groups, Prosigns, Words, Callsigns, MyCalls, QCodes, Abbreviations}
	got := make([]Material, len(materials))
	for i, r := range materials {
		got[i] = r.material
		m, err := ParseMaterial(string(r.material))
		require.NoError(t, err, r.material)
		assert.Equal(t, r.material, m)
	}
	assert.Equal(t, want, got)
}

func TestEither(t *testing.T) {
	assert.Empty(t, either(nil))
	assert.Equal(t, "a", either([]string{"a"}))
	assert.Equal(t, "a or b", either([]string{"a", "b"}))
	assert.Equal(t, "a, b or c", either([]string{"a", "b", "c"}))
}

func TestMaxCallsignFitsTheAnswer(t *testing.T) {
	assert.LessOrEqual(t, content.MaxCallsign, MaxTyped)
}
