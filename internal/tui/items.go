package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// gapMark fills an empty slot in the typed answer and the empty side of an
// aligned column. It has no Morse pattern, so it never reads as a character.
const gapMark = "·"

// meaningGap separates the sent row from the meaning that ends it.
const meaningGap = "   "

// maxWrongLines caps the wrong characters a missed Send item spells out: two
// fit the panel above the straight key's two timing lines.
const maxWrongLines = 2

func (d *drillScreen) nextItem() (screen, tea.Cmd) {
	p, ok := d.session.NextItem()
	if !ok {
		return d.finish()
	}
	d.typed, d.item, d.result = nil, nil, nil
	d.spans = timing.Timeline([]code.Word{p.Symbols}, d.durations)
	if d.keys != nil {
		d.resetKeys()
	}
	if p.Intro {
		d.prompt = drill.Prompt{Symbol: p.Symbols[0], Intro: true}
		d.sent = nil
		d.phase = phaseIntro
		return d, d.intro()
	}
	d.prompt = drill.Prompt{}
	d.sent = p.Symbols
	d.phase = phasePrompt
	return d, d.presentPrompt()
}

// itemKey edits and submits the typed answer. Enter and Space submit only
// once the item has finished playing, so an early press cannot cut it short.
func (d *drillScreen) itemKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	switch msg.String() {
	case "backspace":
		if n := len(d.typed); n > 0 {
			d.typed = d.typed[:n-1]
		}
		return d, nil
	case "enter", "space":
		if d.played {
			return d.submitItem()
		}
		return d, nil
	}
	text := answerText(msg)
	if utf8.RuneCountInString(text) != 1 || len(d.typed) >= d.session.MaxTyped() {
		return d, nil
	}
	sym, ok := code.Character([]rune(text)[0])
	if !ok {
		return d, nil
	}
	d.typed = append(d.typed, []rune(sym.Text)[0])
	return d, nil
}

func (d *drillScreen) submitItem() (screen, tea.Cmd) {
	g, ok := d.session.AnswerItem(string(d.typed))
	if !ok {
		return d, nil
	}
	return d, d.showItem(g)
}

// showItem shows a scored item and plays a missed one again when there is
// sound. The feedback stays up for a set hold in Flash, until Enter when
// waitsForEnter says so, and otherwise until the sound and the pause end.
func (d *drillScreen) showItem(g drill.ItemResult) tea.Cmd {
	d.item = &g
	d.phase = phaseFeedback
	d.save()
	d.token++
	if d.kind == drill.Flash {
		// A miss also stays up for as long as Listen's replay of the group
		// sounds.
		hold := d.cfg.Settings.Pause()
		if !g.Full() {
			hold += compareGap + timing.Total(d.spans)
		}
		return tick(hold, nextMsg{d.token})
	}
	done := d.sounding
	if !g.Full() && d.cfg.Sound != nil {
		done = d.cfg.Sound.Play(d.spans, compareGap)
	}
	if d.waitsForEnter() {
		d.shown = d.cfg.Now()
		return nil
	}
	return after(done, d.cfg.Latency+d.cfg.Settings.Pause(), nextMsg{d.token})
}

// typingPanel shows the answer typed so far. A group shows a gap mark for
// each character still to type, under the lamp in Flash; a whole item shows
// a cursor, so the screen does not give away the item's length.
func (d *drillScreen) typingPanel() string {
	if noun := d.material.Noun(); noun != "" {
		return keyStyle.Render(string(d.typed)) + dimStyle.Render("_") + "\n\n" +
			dimStyle.Render("type the "+noun+" you hear")
	}
	cells := make([]string, len(d.sent))
	for i := range cells {
		if i < len(d.typed) {
			cells[i] = keyStyle.Render(string(d.typed[i]))
		} else {
			cells[i] = dimStyle.Render(gapMark)
		}
	}
	if d.kind == drill.Flash {
		return lamp(d.lit) + "\n\n" + strings.Join(cells, " ") + "\n\n" + dimStyle.Render("type the group you see")
	}
	return strings.Join(cells, " ") + "\n\n" + dimStyle.Render("type the group you hear")
}

// keyingPanel shows the item to key, spaced out, with its meaning under it
// when it has one, and the marks keyed so far, a space between the
// characters they read as.
func (d *drillScreen) keyingPanel() string {
	text := make([]string, len(d.sent))
	for i, sym := range d.sent {
		text[i] = sym.Text
	}
	noun := d.material.Noun()
	if noun == "" {
		noun = "group"
	}
	shown := keyStyle.Render(strings.Join(text, " "))
	if meaning := d.material.Meaning(symbolText(d.sent)); meaning != "" {
		shown += "\n" + dimStyle.Render(meaning)
	}
	return shown + "\n\n" +
		dimStyle.Render(strings.Join(d.keys.read().Patterns(), " ")) + "\n\n" +
		dimStyle.Render("key the "+noun+" shown")
}

// itemPanel sets the sent item above the answer, column by column. A keyed
// answer shows # for a pattern no character has.
func (d *drillScreen) itemPanel() string {
	g := d.item
	sent := make([]string, len(g.Pairs))
	typed := make([]string, len(g.Pairs))
	for i, p := range g.Pairs {
		sent[i] = dimStyle.Render(gapMark)
		if p.Sent != 0 {
			sent[i] = keyStyle.Render(string(p.Sent))
		}
		style := badStyle
		if p.Match() {
			style = goodStyle
		}
		switch p.Typed {
		case 0:
			typed[i] = style.Render(gapMark)
		case drill.Unreadable:
			typed[i] = style.Render("#")
		default:
			typed[i] = style.Render(string(p.Typed))
		}
	}
	verdict := fmt.Sprintf("%d of %d right", g.Correct(), len(g.Results))
	if d.material.Whole() {
		verdict = "missed"
		if g.Full() {
			verdict = answered(d.kind) + " right"
		}
	}
	row := "typed "
	if d.kind == drill.Send {
		row = "keyed "
	}
	sentRow := dimStyle.Render("sent  ") + strings.Join(sent, " ")
	answerRow := dimStyle.Render(row) + strings.Join(typed, " ")
	// A meaning ends the sent row, and the answer row pads to its width, so
	// the centered rows keep their columns. An answer long enough to push the
	// row past the panel moves the meaning to the line under the rows.
	under := ""
	if m := d.material.Meaning(symbolText(d.sent)); m != "" {
		if w := lipgloss.Width(sentRow) + len(meaningGap) + lipgloss.Width(m); w <= panelInner {
			sentRow += dimStyle.Render(meaningGap + m)
			answerRow += strings.Repeat(" ", w-lipgloss.Width(answerRow))
		} else {
			under = dimStyle.Render(m)
		}
	}
	lines := []string{sentRow, answerRow, under, dimStyle.Render(verdict)}
	if d.kind == drill.Send {
		lines = append(lines, wrongPatterns(g.Pairs, d.keys.keyedItem.Patterns())...)
	}
	if d.kind == drill.Send && d.keys.kind == keyer.Straight {
		for _, l := range itemTiming(d.keys.keyedItem) {
			lines = append(lines, dimStyle.Render(l))
		}
	}
	if len(g.Unlocked) > 0 {
		lines = append(lines, goodStyle.Render("Unlocked "+labels(g.Unlocked)))
	}
	return strings.Join(lines, "\n")
}

func symbolText(syms []code.Symbol) string {
	var b strings.Builder
	for _, sym := range syms {
		b.WriteString(sym.Text)
	}
	return b.String()
}

// wrongPatterns spells out the first maxWrongLines wrong columns of a keyed
// item: the sent character's pattern beside the pattern keyed in its place,
// padded to one width so the panel centers them as a block. keyed holds one
// pattern for each pair with a typed character, in order.
func wrongPatterns(pairs []drill.Pair, keyed []string) []string {
	var sent, read []string
	next := 0
	for _, p := range pairs {
		r := "nothing"
		if p.Typed != 0 {
			r = keyed[next]
			next++
		}
		if p.Match() || len(sent) == maxWrongLines {
			continue
		}
		s := "extra"
		if sym, ok := code.Character(p.Sent); ok {
			s = sym.Text + " " + sym.Pattern
		}
		sent, read = append(sent, s), append(read, r)
	}
	sentWidth, readWidth := widest(sent), widest(read)
	lines := make([]string, len(sent))
	for i := range sent {
		lines[i] = fmt.Sprintf("%-*s   keyed %-*s", sentWidth, sent[i], readWidth, read[i])
	}
	return lines
}

func widest(texts []string) int {
	n := 0
	for _, t := range texts {
		n = max(n, len(t))
	}
	return n
}

// answered names how a skill answers an item: Send keys it, the others copy
// it.
func answered(k drill.Kind) string {
	if k == drill.Send {
		return "keyed"
	}
	return "copied"
}

// itemTiming summarizes a keyed item against its own dit, in the layout of
// keyedTiming: speedLine, then the mean gap inside and between characters,
// leaving out what the item lacks.
func itemTiming(k keyer.Keyed) []string {
	speed := speedLine(k)
	var gaps []string
	if inside, ok := k.Inside(); ok {
		gaps = append(gaps, fmt.Sprintf("inside %.1f", inside))
	}
	if between, ok := k.Between(); ok {
		gaps = append(gaps, fmt.Sprintf("between %.1f", between))
	}
	if len(gaps) == 0 {
		return []string{speed}
	}
	return []string{speed, strings.Join(gaps, "   ") + " dits"}
}

// speedLine gives the speed a keyed item's dit implies and, when the item
// has both elements, its dah to dit ratio.
func speedLine(k keyer.Keyed) string {
	line := fmt.Sprintf("%.0f WPM", timing.WPM(k.Dit))
	if dah, ok := k.Dah(); ok {
		line += fmt.Sprintf("   dah/dit %.1f", dah)
	}
	return line
}
