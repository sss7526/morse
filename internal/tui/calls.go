package tui

import (
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/store"
)

// contactLines is the height of the contacts field.
const contactLines = 10

// callsScreen edits the learner's own callsign and their contacts'
// callsigns, one contact per line.
type callsScreen struct {
	cfg      *Config
	own      textinput.Model
	contacts textarea.Model
	notice   string
}

func newCalls(cfg *Config) *callsScreen {
	own := textinput.New()
	own.CharLimit = content.MaxCallsign
	own.SetValue(cfg.Settings.Callsign)
	contacts := textarea.New()
	contacts.MaxHeight = store.MaxContacts
	contacts.SetHeight(contactLines)
	contacts.SetValue(strings.Join(cfg.Settings.Contacts, "\n"))
	return &callsScreen{cfg: cfg, own: own, contacts: contacts}
}

func (c *callsScreen) init() tea.Cmd { return c.own.Focus() }

func (c *callsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "tab", "shift+tab":
			if c.own.Focused() {
				c.own.Blur()
				return c, c.contacts.Focus()
			}
			c.contacts.Blur()
			return c, c.own.Focus()
		case "esc":
			return c.save()
		}
	}
	var cmd tea.Cmd
	if c.own.Focused() {
		c.own, cmd = c.own.Update(msg)
	} else {
		c.contacts, cmd = c.contacts.Update(msg)
	}
	return c, cmd
}

// save checks both fields and saves them, returning to the settings screen,
// or shows why it cannot.
func (c *callsScreen) save() (screen, tea.Cmd) {
	var own string
	if strings.TrimSpace(c.own.Value()) != "" {
		call, err := content.ParseCallsign(c.own.Value())
		if err != nil {
			c.notice = err.Error()
			return c, nil
		}
		own = call
	}
	var contacts []string
	for _, f := range strings.FieldsFunc(c.contacts.Value(), func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
		call, err := content.ParseCallsign(f)
		if err != nil {
			c.notice = err.Error()
			return c, nil
		}
		contacts = append(contacts, call)
	}
	if c.notice = c.cfg.change(func(s *store.Settings) { s.Callsign, s.Contacts = own, contacts }); c.notice != "" {
		return c, nil
	}
	s := newSettings(c.cfg)
	s.selected = slices.IndexFunc(settingRows, func(r settingRow) bool { return r.open != nil })
	return s, nil
}

func (c *callsScreen) view() string {
	status := dimStyle.Render("Letters, digits and /. Esc checks and saves both.")
	if c.notice != "" {
		status = badStyle.Render(c.notice)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Callsigns"), "",
		"Your callsign", c.own.View(), "",
		"Contacts, one per line", c.contacts.View(), "",
		status, "",
		dimStyle.Render("Tab other field   Esc save and return"),
	)
}

// callsValue summarizes the callsigns on the settings screen.
func callsValue(c *Config) string {
	own, n := c.Settings.Callsign, len(c.Settings.Contacts)
	switch {
	case own == "" && n == 0:
		return "none"
	case n == 0:
		return own
	case own == "":
		return plural(n, "contact")
	}
	return own + " and " + plural(n, "contact")
}
