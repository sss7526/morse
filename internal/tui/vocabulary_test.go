package tui

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

var (
	listenQCodes      = drill.Course{Kind: drill.Listen, Material: drill.QCodes}
	sendQCodes        = drill.Course{Kind: drill.Send, Material: drill.QCodes}
	sendAbbreviations = drill.Course{Kind: drill.Send, Material: drill.Abbreviations}
)

// vocabularyProgress returns progress with the skill's characters at level
// 26, where both vocabulary courses open, and c at its start level with
// every character seen.
func vocabularyProgress(c drill.Course) *store.File {
	f := seenCourses(26, drill.Course{Kind: c.Kind, Material: drill.Characters})
	r := f.Record(c, koch.LCWO)
	for _, ch := range r.Course.Characters() {
		r.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
	}
	return f
}

// startItem starts c's material from the menu key on progress, trying
// seeds until the first item is want, or any item when want is "".
func startItem(t *testing.T, progress func() *store.File, c drill.Course, key, want string) (*harness, *drillScreen) {
	t.Helper()
	for seed := range uint64(20) {
		h := newHarness(t, progress())
		h.cfg.Rand = rand.New(rand.NewPCG(seed, 2)) // #nosec G404 -- tests need a repeatable sequence.
		h.cfg.Settings.Materials.Listen = c.Material
		h.cfg.Settings.Materials.Send = c.Material
		h.cfg.Settings.Keyer = keyer.Straight
		h.cfg.Releases = true
		h.press(key)
		h.advance()
		d := h.drill()
		require.Equal(t, c.Material, d.material)
		require.Equal(t, phasePrompt, d.phase)
		if want == "" || sentText(d) == want {
			h.sound.keys = nil
			return h, d
		}
	}
	require.FailNow(t, "no seed draws "+want)
	return nil, nil
}

// rowColumn returns where the panel line holding label starts its text.
func rowColumn(t *testing.T, box []string, label string) int {
	t.Helper()
	for _, line := range box {
		if i := strings.Index(line, label); i >= 0 {
			return i
		}
	}
	require.FailNow(t, "no line holds "+label)
	return 0
}

func TestMenuLocksQCodesBelowTheirLevel(t *testing.T) {
	h := newHarness(t, seen(25, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.QCodes
	view := ansi.Strip(h.app.View().Content)
	assert.Contains(t, view, "Listen  ‹ Q-codes ›        opens at Listen level 26")
	assert.Contains(t, view, "locked until characters reach level 26 (now 25)")

	h.press("l")

	assert.Contains(t, h.app.View().Content, "Q-codes open when Listen characters reach level 26.")
	assert.Nil(t, h.cfg.Progress.Find(listenQCodes))
}

func TestMenuFitsTheVocabulary(t *testing.T) {
	h := newHarness(t, seen(26, drill.Listen))
	h.cfg.Settings.Materials.Listen = drill.Abbreviations
	h.cfg.Settings.Materials.Send = drill.QCodes
	view := ansi.Strip(h.app.View().Content)

	assert.Contains(t, view, "Listen  ‹ Abbreviations ›  hear an abbreviation, type it")
	assert.Contains(t, view, "Flash     Characters       watch a lamp key a character, press its key")
	assert.Contains(t, view, "Send      Q-codes          opens at Send level 26")
	for line := range strings.SplitSeq(view, "\n") {
		assert.LessOrEqual(t, lipgloss.Width(line), 80, line)
	}
}

func TestListenVocabularyRun(t *testing.T) {
	for _, m := range []drill.Material{drill.QCodes, drill.Abbreviations} {
		c := drill.Course{Kind: drill.Listen, Material: m}
		h, d := startItem(t, func() *store.File { return vocabularyProgress(c) }, c, "l", "")
		item := sentText(d)
		meaning := m.Meaning(item)
		require.NotEmpty(t, meaning, item)
		assert.NotContains(t, ansi.Strip(h.app.View().Content), meaning, "%s: the Listen prompt keeps the meaning back", item)

		h.typeText(item)
		h.ended()
		cmd := h.press("enter")

		require.Equal(t, phaseFeedback, d.phase, m)
		assert.True(t, d.item.Full(), m)
		assert.Equal(t, []bool{true}, h.cfg.Progress.Modes["listen:"+string(m)].Course.Recent, m)
		assert.Nil(t, cmd, "%s: the feedback waits for Enter", m)
		view := ansi.Strip(h.app.View().Content)
		assert.Contains(t, view, "sent  "+strings.Join(strings.Split(item, ""), " ")+"   "+meaning, m)
		assert.Contains(t, view, "Enter next   Esc pause", m)
		box := panelBox(t, h.view())
		assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "typed "), "%s: the rows keep their columns", m)

		h.now = h.now.Add(enterGuard)
		h.press("enter")
		assert.Equal(t, phasePrompt, d.phase, m)
	}
}

func TestSendAbbreviationsRun(t *testing.T) {
	progress := func() *store.File { return vocabularyProgress(sendAbbreviations) }
	h, d := startItem(t, progress, sendAbbreviations, "s", "")
	item := sentText(d)
	meaning := drill.Abbreviations.Meaning(item)
	require.NotEmpty(t, meaning, item)
	panel := strings.Split(ansi.Strip(d.keyingPanel()), "\n")
	require.GreaterOrEqual(t, len(panel), 2)
	assert.Equal(t, strings.Join(strings.Split(item, ""), " "), panel[0])
	assert.Equal(t, meaning, panel[1], "the meaning sits under the item")
	assert.Contains(t, panel, "key the abbreviation shown")

	h.keyItem(item, 60*ms, 3)
	h.endItem()

	require.Equal(t, phaseFeedback, d.phase)
	assert.True(t, d.item.Full())
	assert.Equal(t, []bool{true}, h.cfg.Progress.Modes["send:abbreviations"].Course.Recent)
	box := panelBox(t, h.view())
	assert.Contains(t, strings.Join(box, "\n"), "sent  "+strings.Join(strings.Split(item, ""), " ")+"   "+meaning)
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "), "the rows keep their columns")
}

// meaningUnder checks that a feedback panel keeps its size, that its two
// rows line up, and that meaning stands alone on the line under them.
func meaningUnder(t *testing.T, box []string, answer, meaning string) {
	t.Helper()
	assert.Len(t, box, panelHeight)
	var rows []int
	for i, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
		text := strings.Trim(line, "│ ")
		if strings.HasPrefix(text, "sent  ") || strings.HasPrefix(text, answer+" ") {
			rows = append(rows, i)
		}
	}
	require.Len(t, rows, 2)
	assert.NotContains(t, box[rows[0]], meaning)
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, answer+" "))
	assert.Equal(t, meaning, strings.Trim(box[rows[1]+1], "│ "))
}

func TestListenLongAnswerMovesTheMeaning(t *testing.T) {
	h, d := startItem(t, func() *store.File { return vocabularyProgress(listenQCodes) }, listenQCodes, "l", "QRM")
	h.typeText("TTARM")
	h.ended()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, d.item.Pairs, 5, "QRM against TTARM takes five columns")
	meaningUnder(t, panelBox(t, h.view()), "typed", "interference from stations")
}

func TestSendLongAnswerMovesTheMeaning(t *testing.T) {
	progress := func() *store.File {
		f := vocabularyProgress(sendQCodes)
		f.Modes["send:qcodes"].Course.Recent = slices.Repeat([]bool{true}, koch.Window-1)
		return f
	}
	h, d := startItem(t, progress, sendQCodes, "s", "QRM")
	h.keyItem("TTNRM", 60*ms, 3)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.Len(t, d.item.Pairs, 5)
	require.Len(t, d.item.Unlocked, 1)
	meaningUnder(t, panelBox(t, h.view()), "keyed", "interference from stations")
}

func TestSendItemWithoutMeaning(t *testing.T) {
	h, d := startSendWords(t)
	panel := strings.Split(ansi.Strip(d.keyingPanel()), "\n")
	require.GreaterOrEqual(t, len(panel), 2)
	assert.Empty(t, panel[1], "a word has no meaning line")

	h.keyItem(sentText(d), 60*ms, 3)
	h.endItem()

	box := panelBox(t, h.view())
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "))
}

func TestVocabularyPanelKeepsItsSize(t *testing.T) {
	progress := func() *store.File {
		f := vocabularyProgress(sendQCodes)
		f.Modes["send:qcodes"].Course.Recent = slices.Repeat([]bool{true}, koch.Window-1)
		return f
	}
	h, d := startItem(t, progress, sendQCodes, "s", "QRM")
	h.keyItem("QTN", 60*ms, 3)
	h.endItem()
	h.press("enter")

	require.Equal(t, phaseFeedback, d.phase)
	require.False(t, d.item.Full())
	require.Len(t, d.item.Unlocked, 1, "a full window at 98% unlocks the next character")
	box := panelBox(t, h.view())
	assert.Len(t, box, panelHeight)
	for _, line := range box {
		assert.Equal(t, panelWidth, lipgloss.Width(line), line)
	}
	text := strings.Join(box, "\n")
	assert.Contains(t, text, "sent  Q R M   interference from stations")
	assert.Contains(t, text, "Unlocked H")
	assert.Equal(t, rowColumn(t, box, "sent  "), rowColumn(t, box, "keyed "))
}
