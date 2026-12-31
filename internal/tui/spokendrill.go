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
		d.cfg.say(d.keys.keying.Kind().Label() + ": " + strings.Join(spokenHelp(k.straight, k.dit, k.dah), ", "))
	}
	switch noun := d.course.Material.Noun(); {
	case d.keys != nil && noun != "":
		d.cfg.say("Enter ends a " + noun + " you missed")
	case d.keys != nil:
	case d.course.Material == drill.Phrases:
		d.cfg.say("Type the phrase you hear with a space between words, then Enter")
	case noun != "":
		d.cfg.say("Type the " + noun + " you hear, then Enter")
	case d.course.Material == drill.Prosigns:
		d.cfg.say("Type the letters of the prosign you hear")
	default:
		d.cfg.say("Press the character you hear")
	}
	if limit := d.cfg.answerTime(d.course); limit > 0 {
		d.cfg.say("Answer within "+spokenSeconds(limit), "Tab gives up")
	} else if d.course.Skill == drill.Listen {
		d.cfg.say("Tab plays it again")
	}
	d.cfg.say("Escape pauses", "Enter starts")
}

// quiet ends the sound of a prompt, a comparison or the keying, for a line that
// the learner asks for. What they have keyed of an answer goes with it.
func (d *drillScreen) quiet() {
	d.cfg.sound().Stop()
	d.setNoise(0)
	if d.keys != nil {
		d.keys.reset(d.cfg.sound())
	}
}

// sayIntro announces a new character.
func (d *drillScreen) sayIntro() {
	sym := d.prompt.Word()[0]
	goesOn := "Enter plays it"
	if d.cfg.Sound == nil {
		goesOn = "Enter goes on"
	}
	d.cfg.say("New character: "+d.spokenPrompt(), code.SpokenPattern(sym.Pattern), goesOn)
}

// sayStatus says an error once, such as a save that failed.
func (d *drillScreen) sayStatus() {
	if d.status != d.told {
		d.told = d.status
		d.cfg.say(d.status)
	}
}

func (d *drillScreen) sayPause() {
	right, answered := d.session.Score()
	score := fmt.Sprintf("%d of %s", answered, count(d.session.Length(), d.course.Material.Counts()))
	if answered > 0 {
		score += ", " + percent(right, answered)
	}
	d.cfg.say("Paused", score)
	d.sayStatus()
	d.cfg.say("Enter resumes, Escape ends")
}

// sayPrompt says what to key.
func (d *drillScreen) sayPrompt() {
	if d.course.Material.Sequence() {
		d.cfg.say(d.spokenItem(), d.prompt.Meaning)
		return
	}
	d.cfg.say(d.spokenPrompt())
}

// spokenPrompt says the prompt's one character.
func (d *drillScreen) spokenPrompt() string { return code.Spoken(d.prompt.Word()[0].Text) }

// spokenFeedback says what a wrong answer or an unlock calls for, or the meaning
// of an item copied right, and leaves the drill waiting for Enter. Any other
// right answer says nothing, and the command it returns moves on.
func (d *drillScreen) spokenFeedback() tea.Cmd {
	if !d.waitsForEnter() {
		next := nextMsg{d.token}
		if d.course.Skill == drill.Listen {
			return d.after(d.sounding, d.cfg.delay+d.cfg.Settings.Pause(), next)
		}
		return tick(d.cfg.Settings.Pause(), next)
	}
	// An answer can come while the prompt still sounds.
	d.cfg.sound().Stop()
	d.setNoise(0)
	right, unlocked := d.outcome()
	goesOn := "Enter goes on"
	switch {
	case !right && d.item != nil:
		d.sayWrongItem()
		goesOn = "Tab plays it again, " + goesOn
	case d.missed != "":
		d.cfg.say(d.missed, "It was "+d.spokenPrompt())
		goesOn = "Tab plays it again, " + goesOn
	case !right:
		d.sayWrong(*d.result)
		goesOn = "Tab compares, " + goesOn
	case d.explains():
		d.cfg.say("Right", d.prompt.Meaning)
	}
	if d.cfg.Sound == nil {
		goesOn = "Enter goes on"
	}
	if unlocked != 0 {
		d.cfg.say("Unlocked " + spokenChars([]rune{unlocked}))
	}
	d.sayStatus()
	d.cfg.say(goesOn)
	return nil
}

// explains reports whether the item was heard and has a meaning, which only its
// feedback gives.
func (d *drillScreen) explains() bool {
	return d.item != nil && d.course.Skill == drill.Listen && d.prompt.Meaning != ""
}

// outcome returns whether the last answer is right, and the character it
// unlocked or zero.
func (d *drillScreen) outcome() (right bool, unlocked rune) {
	if d.item != nil {
		return d.item.Full(), d.item.Unlocked
	}
	return d.result.Correct, d.result.Unlocked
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
