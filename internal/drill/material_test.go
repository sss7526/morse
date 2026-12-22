package drill

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/koch"
)

func TestMaterialShape(t *testing.T) {
	for m, want := range map[Material]struct {
		sequence, whole bool
		noun, counts    string
		label           string
	}{
		Characters:    {counts: "answer", label: "Characters"},
		Groups:        {sequence: true, noun: "group", counts: "answer", label: "Groups"},
		Prosigns:      {counts: "answer", label: "Prosigns"},
		Words:         {sequence: true, whole: true, noun: "word", counts: "word", label: "Words"},
		Callsigns:     {sequence: true, whole: true, noun: "callsign", counts: "callsign", label: "Callsigns"},
		MyCalls:       {sequence: true, whole: true, noun: "callsign", counts: "callsign", label: "My calls"},
		QCodes:        {sequence: true, whole: true, noun: "Q-code", counts: "Q-code", label: "Q-codes"},
		Abbreviations: {sequence: true, whole: true, noun: "abbreviation", counts: "abbreviation", label: "Abbreviations"},
		Phrases:       {sequence: true, whole: true, noun: "phrase", counts: "word", label: "Phrases"},
	} {
		assert.Equal(t, want.sequence, m.Sequence(), m)
		assert.Equal(t, want.whole, m.Whole(), m)
		assert.Equal(t, want.noun, m.Noun(), m)
		assert.Equal(t, want.counts, m.Counts(), m)
		assert.Equal(t, want.label, m.Label(), m)
	}
	assert.Equal(t, "bogus", Material("bogus").Label(), "a material the program lacks")
}

func TestListenWaits(t *testing.T) {
	var waits []Material
	for _, m := range Offers(Listen) {
		if m.ListenWaits() {
			waits = append(waits, m)
		}
	}
	assert.Equal(t, []Material{Callsigns, MyCalls, QCodes, Abbreviations, Phrases}, waits)
	assert.False(t, Material("poems").ListenWaits())
}

func TestMaterialName(t *testing.T) {
	assert.Equal(t, "Q-codes", QCodes.Name())
	assert.Equal(t, "my calls", MyCalls.Name())
	assert.Equal(t, "abbreviations", Abbreviations.Name())
	assert.Equal(t, "prosigns", Prosigns.Name())
}

func TestMaterialOpens(t *testing.T) {
	assert.Equal(t, 8, Words.Opens(koch.Order), "A is the eighth character of the base order")
	assert.Equal(t, 9, Words.Opens("KM.URESNAPTLWIJZFOYVGQHBCDX"), "the base order puts . before A")
	assert.Equal(t, 24, Callsigns.Opens(koch.Order), "5 is the 24th character of the base order")
	assert.Zero(t, Characters.Opens(koch.Order))
	assert.Zero(t, Groups.Opens(koch.Order))
	assert.Zero(t, Prosigns.Opens(koch.Order), "open from the start")
	assert.Zero(t, MyCalls.Opens(koch.Order))
	assert.Equal(t, 26, QCodes.Opens(koch.Order), "Q is the 26th character of the base order")
	assert.Equal(t, 10, Abbreviations.Opens(koch.Order), "T is the tenth")
	assert.Equal(t, 32, Phrases.Opens(koch.Order), "B is the 32nd")
}

func TestMaterialOrder(t *testing.T) {
	assert.Equal(t, letterOrder, Words.order(koch.Order))
	assert.Equal(t, callsignOrder, Callsigns.order(koch.Order))
	assert.Equal(t, koch.Order, Characters.order(koch.Order))
	assert.Equal(t, koch.Order, Material("").order(koch.Order), "a Course's empty material is Characters")
	assert.Equal(t, koch.Prosigns, Prosigns.order(koch.Order))
	assert.Equal(t, koch.Prosigns, Prosigns.order("KM"), "the prosigns keep their own order")
	assert.Equal(t, koch.Order, Groups.order(koch.Order))
	assert.Equal(t, koch.Order, MyCalls.order(koch.Order), "a session narrows it to the learner's callsigns")
	assert.Equal(t, qcodeOrder, QCodes.order(koch.Order))
	assert.Equal(t, abbreviationOrder, Abbreviations.order(koch.Order))
	assert.Equal(t, phraseOrder, Phrases.order(koch.Order), "the prosigns follow the base order")
}

func TestMaterialStartLevel(t *testing.T) {
	assert.Equal(t, 8, Words.startLevel(koch.Order))
	assert.Equal(t, 21, Callsigns.startLevel(koch.Order), "G and 5")
	assert.Equal(t, koch.StartLevel, Characters.startLevel(koch.Order))
	assert.Equal(t, koch.StartLevel, Groups.startLevel(koch.Order))
	assert.Equal(t, koch.StartLevel, Prosigns.startLevel(koch.Order))
	assert.Zero(t, MyCalls.startLevel(koch.Order), "outside the Koch progression")
	assert.Equal(t, 15, QCodes.startLevel(koch.Order), "Q, the 15th character the Q-codes use")
	assert.Equal(t, 10, Abbreviations.startLevel(koch.Order))
	assert.Equal(t, 26, Phrases.startLevel(koch.Order))
}

func TestOffers(t *testing.T) {
	assert.Equal(t, every, Offers(Listen))
	assert.Equal(t, every[:len(every)-1], Offers(Send), "all but Phrases")
	assert.Equal(t, []Material{Characters}, Offers(Read))
	assert.Equal(t, []Material{Characters, Groups}, Offers(Flash))
	assert.Nil(t, Offers("sing"))
}
