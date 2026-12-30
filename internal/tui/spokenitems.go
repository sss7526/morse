package tui

import (
	"fmt"
	"strings"

	"github.com/dustin/go-humanize"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
)

// spokenItem says the item: its text where that reads as words or as an
// abbreviation, then its characters by their spelling words.
func (d *drillScreen) spokenItem() string {
	spelled := phonetics(d.prompt.Words)
	switch d.course.Material {
	case drill.Groups, drill.Callsigns, drill.MyCalls:
		return spelled
	}
	return d.itemText() + ": " + spelled
}

// itemText returns the item's words, a prosign as separate letters. Words come
// in lower case, since a screen reader may spell a word in capitals.
func (d *drillScreen) itemText() string {
	texts := make([]string, len(d.prompt.Words))
	for i, w := range d.prompt.Words {
		for _, sym := range w {
			if sym.Prosign() {
				texts[i] += spell(sym.Label())
			} else {
				texts[i] += sym.Text
			}
		}
	}
	text := strings.Join(texts, " ")
	if d.course.Material == drill.Words {
		return strings.ToLower(text)
	}
	return text
}

// sayWrongItem says how many characters or words of the item are wrong, what a
// learner who copied it should have heard, and each mistake.
func (d *drillScreen) sayWrongItem() {
	phrase := d.course.Material == drill.Phrases
	d.cfg.say(d.spokenCount())
	if d.course.Skill != drill.Send {
		switch {
		case phrase:
			d.cfg.say("It was "+d.itemText(), d.prompt.Meaning)
		case d.course.Material.Whole() || len(d.typed) == 0:
			d.cfg.say("It was "+d.spokenItem(), d.prompt.Meaning)
		}
		if len(d.typed) == 0 {
			d.cfg.say("You typed nothing")
			return
		}
	}
	if phrase {
		d.cfg.say(d.wrongWords()...)
	} else {
		d.cfg.say(d.wrongCharacters()...)
	}
}

// spokenCount says how many characters of a group, or words of a phrase, are
// wrong.
func (d *drillScreen) spokenCount() string {
	right, asked := d.item.Score()
	what := ""
	if d.course.Material == drill.Phrases {
		right, asked, what = 0, len(d.item.Words), "words "
		for _, ok := range d.item.Words {
			if ok {
				right++
			}
		}
	} else if d.course.Material.Whole() || right == asked {
		return "Wrong"
	}
	return fmt.Sprintf("%d of %d %swrong", asked-right, asked, what)
}

// wrongCharacters says each missed, added and replaced character, by its place
// in the item. A keyed pattern that no character has comes with its marks.
func (d *drillScreen) wrongCharacters() []string {
	var keyed []string
	if d.keyingItem() {
		keyed = d.keys.keyedItem.Patterns()
	}
	var out []string
	place, next := 0, 0
	for _, p := range d.item.Pairs {
		if p.Sent != 0 {
			place++
		}
		answer := ""
		if p.Typed != 0 {
			answer = spokenRune(p.Typed)
			if p.Typed == code.Unreadable {
				answer += ", " + code.SpokenPattern(keyed[next])
			}
			next++
		}
		at := humanize.Ordinal(place) + ": " + spokenRune(p.Sent)
		switch {
		case p.Match():
		case p.Sent == 0:
			out = append(out, "Extra: "+answer)
		case p.Typed == 0:
			out = append(out, at+", missed")
		default:
			out = append(out, fmt.Sprintf("%s, you %s %s", at, d.verb(), answer))
		}
	}
	return out
}

// wrongWords says each wrong word of a phrase and the answer to it.
func (d *drillScreen) wrongWords() []string {
	answers := make([][]string, len(d.prompt.Words))
	for i, at := range drill.PairWords(d.item.Pairs, d.prompt.Words) {
		if r := d.item.Pairs[i].Typed; r != 0 {
			answers[at] = append(answers[at], phonetic(r))
		}
	}
	var out []string
	for i, ok := range d.item.Words {
		if ok {
			continue
		}
		answer := "missed"
		if len(answers[i]) > 0 {
			answer = fmt.Sprintf("you %s %s", d.verb(), strings.Join(answers[i], ", "))
		}
		out = append(out, fmt.Sprintf("%s word: %s; %s", humanize.Ordinal(i+1), phonetics(d.prompt.Words[i:i+1]), answer))
	}
	return out
}

// verb names how the learner answers an item.
func (d *drillScreen) verb() string {
	if d.course.Skill == drill.Send {
		return "sent"
	}
	return "typed"
}

// sayErased says the character that Backspace removed. It says nothing until the
// prompt has sounded, nor while Tab plays it again.
func (d *drillScreen) sayErased(r rune) {
	if !d.played || d.cfg.sound().Pending() > 0 {
		return
	}
	if r == ' ' {
		d.cfg.say("Deleted space")
		return
	}
	d.cfg.say("Deleted " + spokenRune(r))
}

// phonetics says words by the spelling words of their characters.
func phonetics(words []code.Word) string {
	texts := make([]string, len(words))
	for i, w := range words {
		names := make([]string, len(w))
		for j, r := range w.Runes() {
			names[j] = phonetic(r)
		}
		texts[i] = strings.Join(names, ", ")
	}
	return strings.Join(texts, "; ")
}

func phonetic(r rune) string {
	if r == code.Unreadable {
		return "no character"
	}
	return code.Phonetic(string(r))
}

func spokenRune(r rune) string {
	if r == code.Unreadable {
		return "no character"
	}
	return code.Spoken(string(r))
}
