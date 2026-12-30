package tui

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

func TestOverviewReturnsToItsMenuRow(t *testing.T) {
	h := newHarness(t, nil)
	h.press("down")
	h.press("p")
	h.press("esc")

	assert.Equal(t, drill.Read, menuItems[current[*menu](h).selected].skill)
}

func TestOverviewTurnsItsPages(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	h.openOverview()
	assert.Contains(t, h.view(), "days practiced")

	h.press("right")
	assert.Contains(t, h.view(), "last 12 sessions")
	h.press("right")
	assert.Contains(t, h.view(), "days practiced", "the pages go around")
	h.press("left")
	assert.Contains(t, h.view(), "last 12 sessions")
}

func TestOverviewIgnoresKeysThatDoNothingThere(t *testing.T) {
	h := newHarness(t, nil)
	h.store.sittings = everyCourse(h)
	o := h.openOverview()

	h.press("down")
	assert.Zero(t, o.courses.selected, "the activity page has no rows")

	h.send(held("right"))
	assert.Zero(t, o.page, "a held key turns no page")
	h.press("right")
	h.send(held("down"))
	assert.Equal(t, 1, o.courses.selected, "and moves through the rows")
}

func TestOverviewSaysWhyItHasNoPages(t *testing.T) {
	h := newHarness(t, nil)
	h.press("p")
	assert.Contains(t, h.view(), "Reading your answers…")
	h.press("right")
	h.press("down")
	assert.Contains(t, h.view(), "Reading your answers…", "before the answers arrive")
	h.press("esc")

	h.openOverview()
	assert.Contains(t, h.view(), "Nothing here yet. Your first session fills this page.")
	h.press("right")
	h.press("down")
	h.press("enter")
	assert.Contains(t, h.view(), "Nothing here yet.")
	h.press("esc")

	h.store.err = assert.AnError
	h.openOverview()
	assert.Contains(t, h.view(), "The answers could not be read: "+assert.AnError.Error())
	h.press("esc")

	h.cfg.Store = nil
	h.openOverview()
	assert.Contains(t, h.view(), "Nothing here yet.")
}

func TestOverviewLeftBeforeTheAnswersArrive(t *testing.T) {
	h := newHarness(t, nil)
	h.press("p")
	read := current[*overview](h).init()
	h.press("esc")

	h.send(read())

	current[*menu](h)
}

func TestOverviewKeepsItsSize(t *testing.T) {
	h := newHarness(t, nil)
	o := newOverview(h.cfg, drill.Listen)
	empty := drawn(o)
	o.take(sittingsMsg{sittings: everyCourse(h)}, h.now)
	pages := []string{empty, drawn(o)}
	o.page = 1
	for range len(o.courses.courses) {
		pages = append(pages, drawn(o))
		o.courses.move(1)
	}
	for _, p := range pages {
		assert.Equal(t, 80, lipgloss.Width(p))
		assert.Equal(t, 23, lipgloss.Height(p))
	}
}

func TestASmallWindowSumsUpTheOverview(t *testing.T) {
	for _, size := range smallWindows {
		h := newHarness(t, seen(10, drill.Listen))
		h.resize(size[0], size[1])
		h.openOverview()
		h.fits("empty")
		assert.Contains(t, strings.Join(strings.Fields(h.view()), " "), "Your first session fills this page.")
		h.press("esc")

		h.store.sittings = everyCourse(h)
		o := h.openOverview()
		h.fits("activity")
		text := strings.Join(strings.Fields(h.view()), " ")
		assert.Contains(t, text, "Longest run: 1 day in a row")
		assert.Contains(t, text, fmt.Sprintf("The whole page needs a window of 80 by 24. This one is %d by %d.", size[0], size[1]))

		h.press("right")
		for range o.courses.courses {
			c := o.courses.courses[o.courses.selected].Course
			h.fits(c.Name())
			assert.Contains(t, h.view(), c.Skill.Label()+" "+c.Material.Label())
			assert.Contains(t, h.view(), "Esc menu")
			h.press("down")
		}
	}
}

func TestSpokenOverview(t *testing.T) {
	h := newSpokenHarness(t)
	h.cfg.Progress = seen(3, drill.Listen)
	h.store.sittings = []store.SittingTotal{sitting(listenCharacters, h.now), sitting(sendCharacters, h.now.AddDate(0, 0, -1))}
	assert.Empty(t, h.saidFor("p"))
	line := h.said(current[*overview](h).init()())
	assert.Regexp(t, `^Progress\. 2 days in a row, longest 2\. This week, \d sessions? on \d days?, .*\. Listen, characters, level 3 of 41, practiced .*, last today\.$`, line)
	assert.Contains(t, h.saidFor("down"), "Send, characters, level 2 of 41, not started, practiced ")
	assert.Empty(t, h.saidFor("right"), "one list holds it all")
	assert.Equal(t, "Up or down select. Enter open. Escape menu. Period says the last line again.", h.saidFor("?"))
	assert.Contains(t, h.saidFor("esc"), "Menu. Listen, ")
}

func TestTheSpokenOverviewSaysWhyItIsEmpty(t *testing.T) {
	h := newSpokenHarness(t)
	h.press("p")
	assert.Equal(t, "Progress. Nothing here yet. Your first session fills this page.", h.said(sittingsMsg{}))
	assert.Empty(t, h.saidFor("down"))
	assert.Empty(t, h.saidFor("enter"))
	assert.Equal(t, "Escape menu. Period says the last line again.", h.saidFor("?"))
}
