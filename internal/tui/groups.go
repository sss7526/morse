package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/timing"
)

// gapMark fills an empty slot in the typed answer and the empty side of an
// aligned column. It has no Morse pattern, so it never reads as a character.
const gapMark = "·"

func (d *drillScreen) nextGroup() (screen, tea.Cmd) {
	p, ok := d.session.NextGroup()
	if !ok {
		return d.finish()
	}
	d.typed, d.group, d.result = nil, nil, nil
	d.spans = timing.Timeline([]code.Word{p.Symbols}, d.durations)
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

// groupKey edits and submits the typed answer. Enter and Space submit only
// once the group has finished playing, so an early press cannot cut it short.
func (d *drillScreen) groupKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	switch msg.String() {
	case "backspace":
		if n := len(d.typed); n > 0 {
			d.typed = d.typed[:n-1]
		}
		return d, nil
	case "enter", "space":
		if d.played {
			return d.submitGroup()
		}
		return d, nil
	}
	text := answerText(msg)
	if utf8.RuneCountInString(text) != 1 || len(d.typed) >= len(d.sent) {
		return d, nil
	}
	sym, ok := code.Character([]rune(text)[0])
	if !ok {
		return d, nil
	}
	d.typed = append(d.typed, []rune(sym.Text)[0])
	return d, nil
}

func (d *drillScreen) submitGroup() (screen, tea.Cmd) {
	g, ok := d.session.AnswerGroup(string(d.typed))
	if !ok {
		return d, nil
	}
	d.group = &g
	d.phase = phaseFeedback
	d.save()
	d.token++
	done := d.sounding
	if !g.Full() {
		done = d.cfg.Sound.Play(d.spans, compareGap)
	}
	return d, after(done, d.cfg.Latency+d.cfg.Settings.Pause(), nextMsg{d.token})
}

// typingPanel shows the answer typed so far, with a gap mark for each
// character still to type.
func (d *drillScreen) typingPanel() string {
	cells := make([]string, len(d.sent))
	for i := range cells {
		if i < len(d.typed) {
			cells[i] = keyStyle.Render(string(d.typed[i]))
		} else {
			cells[i] = dimStyle.Render(gapMark)
		}
	}
	return strings.Join(cells, " ") + "\n\n" + dimStyle.Render("type the group you hear")
}

// groupPanel sets the sent group above the answer, column by column.
func (d *drillScreen) groupPanel() string {
	g := d.group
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
		typed[i] = style.Render(gapMark)
		if p.Typed != 0 {
			typed[i] = style.Render(string(p.Typed))
		}
	}
	lines := []string{
		dimStyle.Render("sent  ") + strings.Join(sent, " "),
		dimStyle.Render("typed ") + strings.Join(typed, " "),
		"",
		dimStyle.Render(fmt.Sprintf("%d of %d right", g.Correct(), len(g.Results))),
	}
	for _, res := range g.Results {
		if res.Unlocked != 0 {
			lines = append(lines, "", goodStyle.Render(fmt.Sprintf("Unlocked %c", res.Unlocked)))
		}
	}
	return strings.Join(lines, "\n")
}
