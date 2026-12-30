package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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

// itemKey edits and submits the typed answer. In a phrase Space types a space
// after a word. The submit keys act only once the item has played through, so
// an early press cannot cut it short. A replay after that does not hold the
// answer back.
func (d *drillScreen) itemKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	k := d.bindings()
	switch {
	case key.Matches(msg, k.erase):
		if n := len(d.typed); n > 0 {
			d.sayErased(d.typed[n-1])
			d.typed = d.typed[:n-1]
		}
		return d, nil
	case key.Matches(msg, k.submit):
		if d.played {
			return d.submitItem()
		}
		return d, nil
	}
	r, ok := morseRune(msg)
	if n := len(d.typed); d.course.Material == drill.Phrases && answerText(msg) == " " {
		r, ok = ' ', n > 0 && d.typed[n-1] != ' '
	}
	if ok && len(d.typed) < d.session.MaxTyped() {
		d.typed = append(d.typed, r)
	}
	return d, nil
}

func (d *drillScreen) submitItem() (screen, tea.Cmd) {
	g, ok := d.session.AnswerItem(string(d.typed))
	if !ok {
		return d, nil
	}
	d.cfg.sound().Stop()
	return d, d.showItem(g)
}

// showItem shows a scored item. Flash shows a missed item on the lamp again and
// holds the feedback that long, or until Enter. Elsewhere a missed item plays
// again when there is sound, and the feedback stays up until Enter when
// waitsForEnter says so, or else until the sound and the pause end.
func (d *drillScreen) showItem(item drill.ItemResult) tea.Cmd {
	d.item = &item
	d.phase = phaseFeedback
	d.save()
	d.token++
	if d.cfg.speaks() {
		d.shown = d.cfg.Now()
		return d.spokenFeedback()
	}
	if d.course.Skill == drill.Flash {
		d.shown = d.cfg.Now()
		if d.reflashes() {
			return tea.Batch(d.reflash(), tick(d.reflashHold(), nextMsg{d.token}))
		}
		return tick(d.cfg.Settings.Pause(), nextMsg{d.token})
	}
	done := d.sounding
	if !item.Full() {
		done = d.cfg.sound().Play(d.spans, compareGap)
	}
	if d.waitsForEnter() {
		d.shown = d.cfg.Now()
		return nil
	}
	return d.after(done, d.cfg.delay+d.cfg.Settings.Pause(), nextMsg{d.token})
}

// typingPanel shows the answer typed so far, under the lamp in Flash.
func (d *drillScreen) typingPanel() string {
	above, sense := "", "hear"
	if d.course.Skill == drill.Flash {
		above, sense = d.size().lamp(d.lit)+"\n\n", "see"
	}
	return above + d.typedLine() + "\n\n" +
		dimStyle.Render(fmt.Sprintf("type the %s you %s", d.course.Material.Noun(), sense))
}

// typedLine ends a whole item with a cursor, so the screen does not give away
// the item's length. A group shows a gap mark for each character still to type.
func (d *drillScreen) typedLine() string {
	if d.course.Material.Whole() {
		return keyStyle.Render(string(d.typed)) + dimStyle.Render("_")
	}
	cells := make([]string, len(d.prompt.Word()))
	for i := range cells {
		if i < len(d.typed) {
			cells[i] = keyStyle.Render(string(d.typed[i]))
		} else {
			cells[i] = dimStyle.Render(gapMark)
		}
	}
	return strings.Join(cells, " ")
}

// keyingPanel shows the item to key, spaced out, with its meaning under it
// when it has one, and the marks keyed so far, a space between the
// characters they read as. A phrase shows as words, and in place of its marks,
// which run wider than the panel, the characters they read as, with a space
// where the learner's pause ended a word.
func (d *drillScreen) keyingPanel() string {
	item := d.keys.keying.Item()
	if d.course.Material == drill.Phrases {
		var words []string
		for _, w := range item.Words() {
			words = append(words, keyedLabels(d.session.KeyedText(w)))
		}
		return d.keyingLines(phraseText(d.prompt.Words), tailText(strings.Join(words, " "), d.size().inner))
	}
	word := d.prompt.Word()
	text := make([]string, len(word))
	for i, sym := range word {
		text[i] = sym.Text
	}
	return d.keyingLines(strings.Join(text, " "), strings.Join(item.Patterns(), " "))
}

// keyingLines lays out the panel of an item to key: text, the prompt's
// meaning, what was keyed, and the hint.
func (d *drillScreen) keyingLines(text, keyed string) string {
	shown := keyStyle.Render(text)
	if d.prompt.Meaning != "" {
		shown += "\n" + dimStyle.Render(d.prompt.Meaning)
	}
	return shown + "\n\n" + dimStyle.Render(keyed) + "\n\n" +
		dimStyle.Render("key the "+d.course.Material.Noun()+" shown")
}

// itemPanel sets the sent item above the answer, column by column.
func (d *drillScreen) itemPanel() string {
	g, inner := d.item, d.size().inner
	phrase := d.course.Material == drill.Phrases
	sent, typed := spacedRows(g.Pairs)
	if phrase {
		sent, typed = phraseRows(g.Pairs, d.prompt.Words)
	}
	row := "typed "
	if d.keyingItem() {
		row = "keyed "
	}
	sentRow, answerRow := dimStyle.Render("sent  ")+sent, dimStyle.Render(row)+typed
	if phrase && lipgloss.Width(sentRow) > inner {
		sentRow, answerRow = sent, typed
	}
	sentRow, answerRow = ansi.Truncate(sentRow, inner, "…"), ansi.Truncate(answerRow, inner, "…")
	// A meaning ends the sent row, and the answer row pads to its width, so
	// the centered rows keep their columns. A phrase's, or one that an answer
	// is long enough to push past the panel, takes the line under the rows.
	under := ""
	if m := d.prompt.Meaning; m != "" {
		if w := lipgloss.Width(sentRow) + lipgloss.Width(meaningGap) + lipgloss.Width(m); !phrase && w <= inner {
			sentRow += dimStyle.Render(meaningGap + m)
			answerRow += strings.Repeat(" ", w-lipgloss.Width(answerRow))
		} else {
			under = dimStyle.Render(m)
		}
	}
	lines := []string{sentRow, answerRow, under, dimStyle.Render(d.verdict())}
	if d.keyingItem() {
		lines = append(lines, wrongPatterns(g.Pairs, d.keys.keyedItem.Patterns(), inner)...)
	}
	if d.keyingItem() && d.keys.keying.Kind() == keyer.Straight {
		for _, l := range itemTiming(d.keys.keyedItem, d.prompt.Words) {
			lines = append(lines, dimStyle.Render(l))
		}
	}
	if g.Unlocked != 0 {
		lines = append(lines, unlockedLine([]rune{g.Unlocked}))
	}
	if d.reflashes() {
		lines = append([]string{d.size().lamp(d.lit), ""}, lines...)
	}
	return strings.Join(lines, "\n")
}

// verdict sums up the scored item: a group's characters, a phrase's words,
// or whether any other item came out right.
func (d *drillScreen) verdict() string {
	g := d.item
	if !d.course.Material.Whole() {
		right, asked := g.Score()
		return fmt.Sprintf("%d of %d right", right, asked)
	}
	if g.Full() {
		return answered(d.course.Skill) + " right"
	}
	if d.course.Material != drill.Phrases {
		return "missed"
	}
	right := 0
	for _, ok := range g.Words {
		if ok {
			right++
		}
	}
	return fmt.Sprintf("%d of %d words right", right, len(g.Words))
}

// phraseText returns words by their labels, a space between them.
func phraseText(words []code.Word) string {
	texts := make([]string, len(words))
	for i, w := range words {
		for _, sym := range w {
			texts[i] += sym.Label()
		}
	}
	return strings.Join(texts, " ")
}

// keyedLabels returns the labels of keyed characters, # for an unreadable one.
func keyedLabels(keyed []rune) string {
	var b strings.Builder
	for _, r := range keyed {
		b.WriteString(typedLabel(r))
	}
	return b.String()
}

// tailText returns text, or its end behind a mark for the rest when it is wider
// than width.
func tailText(text string, width int) string {
	if over := lipgloss.Width(text) - width; over > 0 {
		return ansi.TruncateLeft(text, over+1, "…")
	}
	return text
}

// spacedRows draws the characters sent and the answer to them, one column
// for each pair with a space between columns.
func spacedRows(pairs []drill.Pair) (sent, typed string) {
	above, below := make([]string, len(pairs)), make([]string, len(pairs))
	for i, p := range pairs {
		above[i], below[i] = pairLabels(p)
	}
	return strings.Join(above, " "), strings.Join(below, " ")
}

// phraseRows draws the characters sent and the answer to them as words, one
// column for each pair at the wider of its labels, with a space in both rows
// where a word of sent starts. gapMark fills the narrower label's column, since
// a space there would read as the end of a word.
func phraseRows(pairs []drill.Pair, sent []code.Word) (above, below string) {
	var up, down strings.Builder
	words := drill.PairWords(pairs, sent)
	for i, p := range pairs {
		if i > 0 && words[i] != words[i-1] {
			up.WriteByte(' ')
			down.WriteByte(' ')
		}
		s, t := pairLabels(p)
		short := lipgloss.Width(t) - lipgloss.Width(s)
		up.WriteString(s + dimStyle.Render(strings.Repeat(gapMark, max(0, short))))
		down.WriteString(t + dimStyle.Render(strings.Repeat(gapMark, max(0, -short))))
	}
	return up.String(), down.String()
}

// pairLabels draws the two sides of p. A side with no character shows
// gapMark.
func pairLabels(p drill.Pair) (sent, typed string) {
	sent = dimStyle.Render(gapMark)
	if p.Sent != 0 {
		sent = keyStyle.Render(code.Label(string(p.Sent)))
	}
	style := wrongStyle
	if p.Match() {
		style = goodStyle
	}
	if p.Typed == 0 {
		return sent, style.Render(gapMark)
	}
	return sent, style.Render(typedLabel(p.Typed))
}

// typedLabel returns the label of a character answered, # for a keyed pattern
// no character has.
func typedLabel(r rune) string {
	if r == code.Unreadable {
		return "#"
	}
	return code.Label(string(r))
}

// wrongPatterns spells out the first maxWrongLines wrong columns of a keyed
// item: the sent character's pattern beside the pattern keyed in its place,
// padded to one width so the panel centers them as a block. A pattern that would
// pass width, as from characters run together, ends in a mark for the rest.
// keyed holds one pattern for each pair with a typed character, in order.
func wrongPatterns(pairs []drill.Pair, keyed []string, width int) []string {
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
			s = sym.Label() + " " + sym.Pattern
		}
		sent, read = append(sent, s), append(read, r)
	}
	const keyedLabel = "   keyed "
	sentWidth := widest(sent)
	for i := range read {
		read[i] = ansi.Truncate(read[i], width-sentWidth-len(keyedLabel), "…")
	}
	readWidth := widest(read)
	lines := make([]string, len(sent))
	for i := range sent {
		lines[i] = lipgloss.PlaceHorizontal(sentWidth, lipgloss.Left, sent[i]) + keyedLabel +
			lipgloss.PlaceHorizontal(readWidth, lipgloss.Left, read[i])
	}
	return lines
}

func widest(texts []string) int {
	n := 0
	for _, t := range texts {
		n = max(n, lipgloss.Width(t))
	}
	return n
}

// itemTiming summarizes a keyed item against its own dit, in the layout of
// keyedTiming: speedLine, then the mean gap inside and between characters,
// leaving out what the item lacks. A phrase that keys its words, sent, adds the
// mean gap between words. A missed one shows only the gap inside characters,
// since nothing tells its word gaps from the rest.
func itemTiming(k keyer.Keyed, sent []code.Word) []string {
	speed := speedLine(k)
	var gaps []string
	if inside, ok := k.Inside(); ok {
		gaps = append(gaps, "inside "+gapText(inside))
	}
	if between, word, ok := k.WordGaps(sent); ok {
		gaps = append(gaps, "between "+gapText(between), "words "+gapText(word))
	} else if between, ok := k.Between(); ok && len(sent) == 1 {
		gaps = append(gaps, "between "+gapText(between))
	}
	if len(gaps) == 0 {
		return []string{speed}
	}
	return []string{speed, strings.Join(gaps, "   ") + " dits"}
}

// gapText writes a gap in dits, to a tenth below ten, so three gaps fit a line
// of the panel.
func gapText(dits float64) string {
	if dits < 9.95 {
		return fmt.Sprintf("%.1f", dits)
	}
	return fmt.Sprintf("%.0f", dits)
}

// answered names how a skill answers an item: Send keys it, the others copy
// it.
func answered(skill drill.Skill) string {
	if skill == drill.Send {
		return "keyed"
	}
	return "copied"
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
