package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
)

// The drill's lines for a screen reader. morse cannot tell when the speech ends,
// so after a line it starts no Morse until the learner presses a key.

// sayStart says what the session asks for and which keys it takes.
func (d *drillScreen) sayStart() {
	d.held = true
	d.cfg.say(d.course.Skill.Label()+", "+strings.ToLower(d.course.Material.Label()),
		count(d.session.Length(), d.course.Material.Counts()))
	if d.keys != nil {
		k := d.keys.bindings
		d.cfg.say(strings.Join(spokenHelp(k.straight, k.dit, k.dah), ", "))
	}
	d.cfg.say("Escape pauses", "Enter starts")
}

// sayIntro announces a new character.
func (d *drillScreen) sayIntro() {
	sym := d.prompt.Word()[0]
	d.cfg.say("New character: "+d.spokenPrompt(), code.SpokenPattern(sym.Pattern), "Enter plays it")
}

func (d *drillScreen) sayPause() {
	right, answered := d.session.Score()
	score := fmt.Sprintf("%d of %s", answered, count(d.session.Length(), d.course.Material.Counts()))
	if answered > 0 {
		score += ", " + percent(right, answered)
	}
	d.cfg.say("Paused", score, "Enter resumes, Escape ends")
}

// spokenPrompt says the prompt's one character.
func (d *drillScreen) spokenPrompt() string { return code.Spoken(d.prompt.Word()[0].Text) }

// spokenFeedback says what a wrong answer or an unlock calls for, and leaves
// the drill waiting for Enter. A right answer says nothing, and the command it
// returns moves on.
func (d *drillScreen) spokenFeedback(res drill.Result) tea.Cmd {
	if !d.waitsForEnter() {
		next := nextMsg{d.token}
		if d.course.Skill == drill.Listen {
			return d.after(d.sounding, d.cfg.delay+d.cfg.Settings.Pause(), next)
		}
		return tick(d.cfg.Settings.Pause(), next)
	}
	// An answer can come while the prompt still sounds.
	d.cfg.sound().Stop()
	if !res.Correct {
		d.sayWrong(res)
	}
	if res.Unlocked != 0 {
		d.cfg.say("Unlocked " + spokenChars([]rune{res.Unlocked}))
	}
	if !res.Correct {
		d.cfg.say("Tab compares, Enter goes on")
	} else {
		d.cfg.say("Enter goes on")
	}
	return nil
}

// sayWrong says the prompt and the answer given in its place, with their
// patterns in Send.
func (d *drillScreen) sayWrong(res drill.Result) {
	prompt, answer := d.spokenPrompt(), spokenAnswer(res.Answer)
	if d.course.Skill != drill.Send {
		verb := "pressed"
		if d.course.Material == drill.Prosigns {
			verb = "typed"
		}
		d.cfg.say("Wrong", "It was "+prompt, fmt.Sprintf("You %s %s", verb, answer))
		return
	}
	d.cfg.say("Wrong", prompt+", is "+code.SpokenPattern(res.Prompt.Pattern),
		"You sent "+answer+", "+code.SpokenPattern(res.Answer.Pattern))
}

// spokenAnswer says an answer: a character, letters that name no prosign, or a
// pattern no character has.
func spokenAnswer(answer code.Symbol) string {
	switch utf8.RuneCountInString(answer.Text) {
	case 0:
		return "no character"
	case 1:
		return code.Spoken(answer.Text)
	}
	return spell(answer.Text)
}

func spokenChars(chars []rune) string {
	names := make([]string, len(chars))
	for i, r := range chars {
		names[i] = code.Spoken(string(r))
	}
	return strings.Join(names, "; ")
}
