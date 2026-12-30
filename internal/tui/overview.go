package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/stats"
	"github.com/sss7526/morse/internal/store"
)

// pageWidth and pageHeight size the text of a progress page, so the centered
// screen stays in place from one page to the next. With its title and help
// line a page fits a 24-line terminal. The text starts on line pageTop.
const (
	pageWidth  = 80
	pageHeight = 19
	pageTop    = 2
)

// readingNotice stands in for a page until the store answers.
const readingNotice = "Reading your answers…"

// overviewPages names the pages in the order left and right reach them.
var overviewPages = []string{"Activity", "Courses"}

// coursesPage is the index of the Courses page.
const coursesPage = 1

// sittingsMsg carries every sitting from the store.
type sittingsMsg struct {
	sittings []store.SittingTotal
	err      error
}

// overview shows the learner's practice over all courses.
type overview struct {
	cfg *Config
	// from is the skill whose menu row was selected, which the menu selects
	// again.
	from drill.Skill
	page int
	// notice stands in for the pages until the sittings arrive, and when
	// there are none to show.
	notice   string
	sittings []store.SittingTotal
	activity stats.Activity
	courses  courseList
}

func newOverview(cfg *Config, from drill.Skill) *overview {
	o := &overview{cfg: cfg, from: from, notice: readingNotice}
	if cfg.speaks() {
		// The Activity page is a calendar, and one line sums it up.
		o.page = coursesPage
	}
	return o
}

// init reads the sittings off the update loop, since years of them take a
// slow computer a while. A return from a course finds them read.
func (o *overview) init() tea.Cmd {
	if o.notice == "" {
		o.cfg.say("Progress", o.spokenRow())
		return nil
	}
	s := o.cfg.Store
	if s == nil {
		return func() tea.Msg { return sittingsMsg{} }
	}
	return func() tea.Msg {
		sittings, err := s.Sittings()
		return sittingsMsg{sittings, err}
	}
}

func (o *overview) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case sittingsMsg:
		o.take(msg, o.cfg.Now())
		o.cfg.say("Progress")
		if o.notice != "" {
			o.cfg.say(o.notice)
		} else {
			o.cfg.say(streakLine(o.activity), spokenWeek(o.activity.ThisWeek), o.spokenRow())
		}
	case tea.KeyPressMsg:
		if repeats(msg, upKey, downKey) {
			return o, nil
		}
		switch {
		case key.Matches(msg, overviewKeys.back):
			return newMenu(o.cfg, o.from), nil
		case o.cfg.speaks() && key.Matches(msg, overviewKeys.previous, overviewKeys.next):
		case key.Matches(msg, overviewKeys.previous):
			o.page = (o.page + len(overviewPages) - 1) % len(overviewPages)
		case key.Matches(msg, overviewKeys.next):
			o.page = (o.page + 1) % len(overviewPages)
		case o.page == coursesPage && key.Matches(msg, upKey):
			o.courses.move(-1)
			o.cfg.say(o.spokenRow())
		case o.page == coursesPage && key.Matches(msg, downKey):
			o.courses.move(1)
			o.cfg.say(o.spokenRow())
		case o.page == coursesPage && o.notice == "" && key.Matches(msg, overviewKeys.open):
			return newCourseScreen(o, o.courses.courses[o.courses.selected].Course), nil
		}
	}
	return o, nil
}

// take fills the pages from msg.
func (o *overview) take(msg sittingsMsg, now time.Time) {
	switch {
	case msg.err != nil:
		o.notice = readFailure(msg.err)
	case len(msg.sittings) == 0:
		o.notice = "Nothing here yet. Your first session fills this page."
	default:
		o.notice = ""
		o.sittings = msg.sittings
		o.activity = stats.NewActivity(msg.sittings, now)
		o.courses.courses = stats.Courses(msg.sittings, now)
	}
}

func (o *overview) view() (string, *tea.Cursor) {
	body := o.notice
	var cursor *tea.Cursor
	switch {
	case o.notice != "":
	case o.page == 0:
		body = activityPage(o.activity)
	default:
		body = o.courses.view(o.cfg)
		cursor = cursorAt(pageTop + o.courses.line())
	}
	if o.cfg.compact() {
		return smallPage(o.cfg, "Progress · "+overviewPages[o.page], o.summary(), o.help()...), nil
	}
	return page(tabs("Progress", overviewPages, o.page), body, o.help()...), cursor
}

func (o *overview) help() []key.Binding {
	var bindings []key.Binding
	if !o.cfg.speaks() {
		bindings = append(bindings, overviewKeys.previous)
	}
	if o.notice == "" && o.page == coursesPage {
		bindings = append(bindings, upKey, overviewKeys.open)
	}
	return append(bindings, overviewKeys.back)
}

// spokenRow says the selected course, or "" while there is none.
func (o *overview) spokenRow() string {
	if len(o.courses.courses) == 0 {
		return ""
	}
	c := o.courses.courses[o.courses.selected]
	return fmt.Sprintf("%s, %s, %s, practiced %s, last %s", c.Skill.Label(), c.Material.Name(),
		spokenCourse(o.cfg, c.Course), spokenTime(c.Practiced), daysAgo(c.DaysAgo))
}

// spokenWeek sums up a week of practice.
func spokenWeek(week stats.Totals) string {
	if week.Sessions == 0 {
		return "No practice this week"
	}
	return fmt.Sprintf("This week, %s on %s, %s", count(week.Sessions, "session"), count(week.Days, "day"), spokenTime(week.Practiced))
}

// summary stands in for the page in a small window: the streak, or the selected
// course and where it stands.
func (o *overview) summary() string {
	switch {
	case o.notice != "":
		return o.notice
	case o.page == 0:
		return streakLine(o.activity)
	}
	c := o.courses.courses[o.courses.selected].Course
	return keyStyle.Render(c.Skill.Label()+" "+c.Material.Label()) + "\n" + courseLine(o.cfg, c, o.cfg.Progress.Standing(c))
}

// page draws a progress page: its title line, its body at the size kept for
// it, and the help of bindings.
func page(title, body string, bindings ...key.Binding) string {
	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		lipgloss.NewStyle().Width(pageWidth).Height(pageHeight).Render(body),
		"",
		helpLine(fullWidth, bindings...))
}

// smallPage stands in for a progress page in a window too small for it: a
// summary of the page, and the size the page needs.
func smallPage(cfg *Config, title, summary string, bindings ...key.Binding) string {
	width := cfg.columns()
	help := helpLine(width, bindings...)
	text := summary + "\n\n" + dimStyle.Render(cfg.sizeNotice("The whole page needs", fullWidth, fullHeight))
	// The title and the blank lines around the text take three.
	text = clip(text, width, cfg.height-3-lipgloss.Height(help))
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render(title),
		"",
		lipgloss.NewStyle().Width(width).Render(text),
		"",
		help)
}

// tabs draws name and the pages beside it, the one at selected underlined.
func tabs(name string, pages []string, selected int) string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(name))
	for i, p := range pages {
		style := dimStyle
		if i == selected {
			style = tabStyle
		}
		b.WriteString("   " + style.Render(p))
	}
	return b.String()
}

// rowsShown tells which rows of n a list shows, from top on.
func rowsShown(top, rows, n int) string {
	return dimStyle.Render(fmt.Sprintf("  %d to %d of %d", top+1, top+rows, n))
}

func readFailure(err error) string { return "The answers could not be read: " + err.Error() }
