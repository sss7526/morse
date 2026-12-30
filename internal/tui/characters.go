package tui

import (
	"fmt"
	"strings"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
)

const (
	// characterRows is how many characters the list shows at once.
	characterRows = 17
	// barCells is the width of a bar for 100%.
	barCells = 20
)

// characterList is a course's characters, the weakest first.
type characterList struct {
	characters []stats.Character
	// patterns holds each character's dits and dahs by its label.
	patterns map[string]string
	// timed is set when a character has response times.
	timed bool
	// instead heads the column of mistaken characters.
	instead string
	top     int
	// selected is the character a screen reader says.
	selected int
}

// newCharacterList returns the characters of order with an answer among
// answers.
func newCharacterList(skill drill.Skill, order string, answers []store.CharAnswer) characterList {
	l := characterList{patterns: map[string]string{}, instead: "answered instead"}
	if skill == drill.Send {
		l.instead = "keyed instead"
	}
	var labels []string
	for _, r := range order {
		if s, ok := code.Character(r); ok {
			labels = append(labels, s.Label())
			l.patterns[s.Label()] = s.Pattern
		}
	}
	l.characters = stats.Characters(answers, labels)
	for _, c := range l.characters {
		l.timed = l.timed || c.Response > 0
	}
	return l
}

func (l *characterList) scrolls() bool { return len(l.characters) > characterRows }

// scroll moves the list by rows, as far as its ends.
func (l *characterList) scroll(by int) {
	l.top = max(0, min(l.top+by, len(l.characters)-characterRows))
}

// move selects the character by steps away, and reports whether there is one.
func (l *characterList) move(by int) bool {
	next := l.selected + by
	if next < 0 || next >= len(l.characters) {
		return false
	}
	l.selected = next
	return true
}

// spokenRow says the selected character: its score, its change, and what the
// learner answered in its place.
func (l *characterList) spokenRow() string {
	c := l.characters[l.selected]
	text := fmt.Sprintf("%s, %s of %s", spokenLabel(c.Label), percent(c.Right, c.Answers), count(c.Answers, "answer"))
	switch {
	case c.Change > 0:
		text += fmt.Sprintf(", up %s", count(c.Change, "point"))
	case c.Change < 0:
		text += fmt.Sprintf(", down %s", count(-c.Change, "point"))
	}
	if len(c.Mistaken) == 0 {
		return text
	}
	mistakes := make([]string, len(c.Mistaken))
	for i, m := range c.Mistaken {
		mistakes[i] = fmt.Sprintf("%s, %s", spokenLabel(m.Label), count(m.Count, "time"))
	}
	return text + ". " + strings.ToUpper(l.instead[:1]) + l.instead[1:] + ": " + strings.Join(mistakes, "; ")
}

func (l *characterList) view() string {
	const left, right = "%-5s%-10s", "%5s%4s%s%8s  %s"
	response := func(text string) string {
		if !l.timed {
			return ""
		}
		return fmt.Sprintf("%10s", text)
	}
	rows := []string{dimStyle.Render(fmt.Sprintf(left+"%-*s"+right, "", "", barCells, "right", "", "of", response("response"), "change", l.instead))}
	for _, c := range l.characters[l.top:min(l.top+characterRows, len(l.characters))] {
		change := ""
		if c.Change != 0 {
			change = fmt.Sprintf("%+d", c.Change)
		}
		filled := c.Right * barCells / c.Answers
		rows = append(rows, fmt.Sprintf(left, c.Label, l.patterns[c.Label])+
			goodStyle.Render(strings.Repeat("━", filled))+dimStyle.Render(strings.Repeat("─", barCells-filled))+
			fmt.Sprintf(right, percent(c.Right, c.Answers), fmt.Sprint(c.Answers), response(responseTime(c.Response)), change, mistakenText(c.Mistaken)))
	}
	if l.scrolls() {
		rows = append(rows, rowsShown(l.top, characterRows, len(l.characters)))
	}
	return strings.Join(rows, "\n")
}

func mistakenText(mistakes []stats.Mistake) string {
	texts := make([]string, len(mistakes))
	for i, m := range mistakes {
		texts[i] = fmt.Sprintf("%s (%d)", m.Label, m.Count)
	}
	return strings.Join(texts, "  ")
}
