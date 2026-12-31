package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/testutil"
)

// startSpokenItem starts c in the screen reader mode with level unlocked and met,
// at the first seed whose first item has the text want, or any item when want is
// "". It returns the line that the item said.
func startSpokenItem(t *testing.T, level int, c drill.Course, want string) (*harness, *drillScreen, string) {
	t.Helper()
	for seed := range uint64(1000) {
		h := newSpokenHarness(t)
		h.cfg.Rand = testutil.Rand(seed, 2)
		h.cfg.Progress = seenCourses(level, drill.Course{Skill: c.Skill, Material: drill.Characters}, c)
		*h.cfg.Settings.Materials.For(c.Skill) = c.Material
		h.press(rowKey(t, c.Skill))
		line := h.saidFor("enter")
		d := current[*drillScreen](h)
		require.Equal(t, phasePrompt, d.phase)
		if want == "" || phraseRunes(d.prompt.Words) == want {
			return h, d, line
		}
	}
	require.FailNow(t, "no seed draws "+want)
	return nil, nil, ""
}

// copied types text once the item has sounded and returns the line that its
// submission said.
func (h *harness) copied(text string) string {
	h.t.Helper()
	h.ended()
	h.typeText(text)
	return h.saidFor("enter")
}

// sent keys patterns on the tap paddle, submits them, and returns the line said.
func (h *harness) sent(patterns ...string) string {
	h.t.Helper()
	for i, p := range patterns {
		if i > 0 {
			h.now = h.now.Add(2 * 60 * ms)
		}
		for _, e := range p {
			h.press(map[rune]string{code.Dit: "[", code.Dah: "]"}[e])
		}
		h.runPaddle(current[*drillScreen](h).keys.keying.Paddle())
	}
	return h.saidFor("enter")
}

func TestSpokenGroups(t *testing.T) {
	h, d, line := startSpokenItem(t, 8, listenGroups, "")
	assert.Empty(t, line, "the group plays")
	assert.Contains(t, h.lines[len(h.lines)-1], "Type the group you hear, then Enter. Tab plays it again. Escape pauses. Enter starts.")

	assert.Empty(t, h.copied(d.prompt.Word().Text()))
	h.now = h.now.Add(500 * time.Millisecond)
	assert.Empty(t, h.said(nextMsg{d.token}), "a right copy goes on to the next group")
	assert.Equal(t, nameLead-500*time.Millisecond, h.sound.plays[len(h.sound.plays)-1].delay, "the name of the Enter that ended the copy")

	word := d.prompt.Word()
	other := h.other(word[2].Text)
	assert.Equal(t, "1 of 5 wrong. 3rd: "+code.Spoken(word[2].Text)+", you typed "+code.Spoken(other)+
		". Tab plays it again, Enter goes on.", h.copied(word[:2].Text()+other+word[3:].Text()))
	plays := len(h.sound.plays)
	h.press("enter")
	assert.Equal(t, phaseFeedback, d.phase, "a second Enter right after the first leaves the feedback up")
	assert.Empty(t, h.saidFor("tab"))
	require.Len(t, h.sound.plays, plays+1)
	assert.Equal(t, nameLead, h.sound.plays[plays].delay)

	h.nextItem()
	assert.Equal(t, "5 of 5 wrong. It was "+phonetics(d.prompt.Words)+". You typed nothing. Tab plays it again, Enter goes on.", h.copied(""))
}

func TestASpokenGroupCountsASurplusCharacter(t *testing.T) {
	h, d, _ := startSpokenItem(t, 2, sendGroups, "")
	group := d.prompt.Word().Runes()
	d.item = &drill.ItemResult{Pairs: []drill.Pair{{Typed: 'E'}}}
	for _, r := range group {
		d.item.Pairs = append(d.item.Pairs, drill.Pair{Sent: r, Typed: r})
	}
	d.sayWrongItem()
	h.cfg.writeLine()

	assert.Equal(t, "1 of 6 wrong. Extra: E, echo.", h.lines[len(h.lines)-1])
}

func TestSpokenWords(t *testing.T) {
	h, _, _ := startSpokenItem(t, 12, listenWords, "TAKE")
	assert.Equal(t, "Wrong. It was take: tango, alfa, kilo, echo. 2nd: A, alfa, missed. Extra: S, sierra. Tab plays it again, Enter goes on.",
		h.copied("TKES"))

	_, _, line := startSpokenItem(t, 12, sendWords, "TAKE")
	assert.Equal(t, "Take: tango, alfa, kilo, echo.", line)
}

func TestSpokenSendWordsNamesTheMistakes(t *testing.T) {
	h, d, line := startSpokenItem(t, 12, sendWords, "TAKE")
	assert.Equal(t, line, h.saidFor("."))
	assert.Equal(t, "Wrong. 2nd: A, alfa, you sent no character, dit dit dit dit dit dit dit. 4th: E, echo, missed. "+
		"Tab plays it again, Enter goes on.", h.sent("-", ".......", "-.-"))
	h.nextItem()
	assert.Equal(t, d.spokenItem()+".", strings.ToLower(h.lines[len(h.lines)-1]))
}

func TestSpokenCallsignsAreSpelled(t *testing.T) {
	h, d, line := startSpokenItem(t, 41, sendCallsigns, "")
	assert.Equal(t, sentence(phonetics(d.prompt.Words)), line)
	assert.Contains(t, h.sent("."), "Wrong. ")

	h, d, _ = startSpokenItem(t, 41, listenCallsigns, "")
	assert.Empty(t, h.copied(d.prompt.Word().Text()))
	assert.False(t, d.waitsForEnter(), "a right copy says nothing to wait for")
}

func TestAMeaningIsSpokenAfterTheCopy(t *testing.T) {
	h, d, _ := startSpokenItem(t, 41, listenQCodes, "")
	require.NotEmpty(t, d.prompt.Meaning)
	assert.Equal(t, "Right. "+sentence(d.prompt.Meaning)+" Enter goes on.", h.copied(d.prompt.Word().Text()))
	assert.Equal(t, "Enter next. Escape pause. Period says the last line again.", h.saidFor("?"))
}

func TestSpokenPhrases(t *testing.T) {
	h, _, line := startSpokenItem(t, 52, listenPhrases, "TU 73 "+string(code.SK))
	assert.Empty(t, line)
	assert.Equal(t, "2 of 3 words wrong. It was TU 73 S K. Thank you, best regards, end. 2nd word: 7, 3; you typed 7, sierra. "+
		"3rd word: prosign S K; missed. Tab plays it again, Enter goes on.", h.copied("TU 7S"))

	h, _, line = startSpokenItem(t, 52, sendPhrases, "TU 73 "+string(code.SK))
	assert.Equal(t, "TU 73 S K: tango, uniform; 7, 3; prosign S K. Thank you, best regards, end.", line)
	assert.Equal(t, "2 of 3 words wrong. 2nd word: 7, 3; missed. 3rd word: prosign S K; missed. Tab plays it again, Enter goes on.",
		h.sent("-", "..-"))
}

func TestBackspaceSaysWhatItRemoves(t *testing.T) {
	h, _, _ := startSpokenItem(t, 52, listenPhrases, "")
	h.typeText("K ")
	assert.Empty(t, h.saidFor("backspace"), "the phrase still plays")
	h.ended()
	h.typeText(" ")
	assert.Equal(t, "Deleted space.", h.saidFor("backspace"))
	assert.Equal(t, "Deleted K, kilo.", h.saidFor("backspace"))
	assert.Empty(t, h.saidFor("backspace"))
	h.typeText("M")
	h.press("tab")
	h.sound.pending = ms
	assert.Empty(t, h.saidFor("backspace"), "the replay plays")
}

func TestEveryMaterialSpeaks(t *testing.T) {
	for _, item := range spokenItems {
		for _, m := range item.materials {
			c := drill.Course{Skill: item.skill, Material: m.material}
			t.Run(title(c), func(t *testing.T) {
				h := newSpokenHarness(t)
				h.cfg.Settings.Callsign = "W1AW"
				level := 41
				if m.material == drill.Prosigns {
					level = 11
				}
				h.cfg.Progress = seenCourses(level, drill.Course{Skill: c.Skill, Material: drill.Characters}, c)
				*h.cfg.Settings.Materials.For(c.Skill) = c.Material
				assert.Contains(t, h.saidFor(rowKey(t, c.Skill)), "Enter starts.")
				d := current[*drillScreen](h)
				h.press("enter")
				for h.app.current == screen(d) {
					for d.phase == phaseIntro {
						h.press("enter")
						h.advance()
					}
					require.Equal(t, phasePrompt, d.phase)
					switch {
					case d.keyingItem():
						assert.NotEmpty(t, h.sent(".......", "."))
					case d.keys != nil:
						assert.NotEmpty(t, h.sendPattern("......."))
					case m.material.Sequence():
						assert.NotEmpty(t, h.copied("0"))
					case d.prompt.Word().Text() == "0":
						assert.NotEmpty(t, h.saidFor("1"))
					default:
						assert.NotEmpty(t, h.saidFor("0"))
					}
					require.True(t, d.waitsForEnter())
					h.nextItem()
				}
				assert.Contains(t, h.lines[len(h.lines)-1], "Session over. ")
			})
		}
	}
}
