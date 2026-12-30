package tui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
)

var resetRows = []resetRow{
	{"Listen", drill.Listen},
	{"Read", drill.Read},
	{"Flash", drill.Flash},
	{"Send", drill.Send},
	{"All skills", ""},
}

// resetsScreen clears progress, by skill or all of it, after a confirmation.
type resetsScreen struct {
	cfg      *Config
	settings *settingsScreen // the screen to return to
	selected int
	confirm  bool // the next key press confirms or cancels the selected reset
	scope    int  // an index into the selected row's scopes
	notice   string
}

func newResets(s *settingsScreen) *resetsScreen {
	return &resetsScreen{cfg: s.cfg, settings: s}
}

func (s *resetsScreen) init() tea.Cmd {
	s.cfg.say("Reset progress", s.spokenRow())
	return nil
}

func (s *resetsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	press, ok := msg.(tea.KeyPressMsg)
	if !ok || repeats(press, upKey, downKey, resetsKeys.previous, resetsKeys.next) {
		return s, nil
	}
	if s.confirm {
		if press.IsRepeat {
			return s, nil
		}
		s.confirm = false
		if key.Matches(press, resetsKeys.confirm) {
			s.reset()
		} else {
			s.notice = "Reset canceled."
		}
		s.cfg.say(s.notice)
		return s, nil
	}

	s.notice = ""
	switch {
	case key.Matches(press, resetsKeys.back):
		return s.settings, nil
	case key.Matches(press, upKey):
		s.selected = (s.selected + len(resetRows) - 1) % len(resetRows)
		s.scope = 0
		s.cfg.say(s.spokenRow())
	case key.Matches(press, downKey):
		s.selected = (s.selected + 1) % len(resetRows)
		s.scope = 0
		s.cfg.say(s.spokenRow())
	case key.Matches(press, resetsKeys.previous):
		s.stepScope(-1)
	case key.Matches(press, resetsKeys.next):
		s.stepScope(1)
	case key.Matches(press, resetsKeys.choose):
		s.confirm = true
		s.cfg.say(s.status())
	}
	return s, nil
}

// spokenRow says the selected row, with its scope where it has more than one.
func (s *resetsScreen) spokenRow() string {
	row := resetRows[s.selected]
	scopes := row.scopes()
	if scopes == nil {
		return row.label
	}
	return row.label + ", " + spokenScope(scopes[s.scope])
}

func (s *resetsScreen) stepScope(dir int) {
	scopes := resetRows[s.selected].scopes()
	if n := len(scopes); n > 0 {
		s.scope = (s.scope + n + dir) % n
		s.cfg.say(spokenScope(scopes[s.scope]))
	}
}

// reset clears what the selected row names in its current scope.
func (s *resetsScreen) reset() {
	forget, forgetSaved := s.cfg.Progress.ClearAll, Store.ClearAll
	if c, ok := s.course(); ok {
		forget = func() { s.cfg.Progress.Clear(c) }
		forgetSaved = func(st Store) error { return st.Clear(c) }
	}
	// The next answer saves its course over the rows the store holds, so a
	// failed reset has to leave the progress in memory too.
	if s.notice = s.cfg.keep("progress not reset", forgetSaved); s.notice != "" {
		return
	}
	forget()
	what := s.what()
	s.notice = strings.ToUpper(what[:1]) + what[1:] + " reset."
}

// what names what the selected row clears in its current scope, as in
// "listen groups progress".
func (s *resetsScreen) what() string {
	if c, ok := s.course(); ok {
		return c.Name() + " progress"
	}
	return "all progress"
}

// course returns the course the selected row clears in its current scope,
// where a course without a material stands for the whole skill, and false on
// the row that clears all progress.
func (s *resetsScreen) course() (drill.Course, bool) {
	row := resetRows[s.selected]
	if row.skill == "" {
		return drill.Course{}, false
	}
	c := drill.Course{Skill: row.skill}
	if scopes := row.scopes(); scopes != nil {
		c.Material = scopes[s.scope]
	}
	return c, true
}

func (s *resetsScreen) view() (string, *tea.Cursor) {
	heading, help := titleStyle.Render("Reset progress"), helpLine(s.cfg.columns(), s.help()...)
	var list []string
	for i, r := range resetRows {
		line := "  " + r.label
		if i == s.selected {
			line = titleStyle.Render("> ") + r.label
			if scopes := r.scopes(); scopes != nil {
				line += "  " + titleStyle.Render("‹") + " " + scopeLabel(scopes[s.scope]) + " " + titleStyle.Render("›")
			}
		}
		list = append(list, line)
	}
	if s.cfg.compact() {
		return s.cfg.compactList(heading, list, s.selected, s.status(), help)
	}
	rows := []string{heading, ""}
	at := len(rows) + s.selected
	rows = append(rows, list...)
	rows = append(rows, "", statusBlock(s.status()), help)
	return lipgloss.JoinVertical(lipgloss.Left, rows...), cursorAt(at)
}

// status is the text under the list: the question while an answer is
// awaited, or the last notice.
func (s *resetsScreen) status() string {
	if s.confirm {
		return badStyle.Render("Reset " + s.what() + "? Y resets, any other key cancels.")
	}
	return keyStyle.Render(s.notice)
}

// help returns the bindings the selected row takes, or none while the
// question waits, which names its own keys.
func (s *resetsScreen) help() []key.Binding {
	if s.confirm {
		return nil
	}
	material := resetsKeys.previous
	material.SetEnabled(resetRows[s.selected].scopes() != nil)
	return []key.Binding{upKey, material, resetsKeys.choose, resetsKeys.back}
}

// resetRow is one line of the reset screen.
type resetRow struct {
	label string
	skill drill.Skill // the skill whose courses the row clears; "" clears every skill
}

// scopes returns what left and right choose among on a row whose skill
// offers more than one material: "" for every course of the skill, then each
// material. It returns nil for any other row.
func (r resetRow) scopes() []drill.Material {
	materials := drill.Offers(r.skill)
	if len(materials) < 2 {
		return nil
	}
	return append([]drill.Material{""}, materials...)
}

// scopeLabel names one of a row's scopes.
func scopeLabel(m drill.Material) string {
	if m == "" {
		return "All"
	}
	return m.Label()
}

// spokenScope says one of a row's scopes.
func spokenScope(m drill.Material) string {
	if m == "" {
		return "all materials"
	}
	return strings.ToLower(m.Label())
}
