package tui

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/store"
)

// The contacts field's size in columns and lines.
const (
	contactsWidth = 40
	contactLines  = 10
)

// callsScreen edits the learner's own callsign and their contacts'
// callsigns, one contact per line.
type callsScreen struct {
	cfg      *Config
	own      textinput.Model
	contacts textarea.Model
	notice   string
}

// newCalls opens the editor on the callsigns in effect. The fields' own
// paste and copy keys stay off, since they run a clipboard program; the
// terminal's paste arrives as a tea.PasteMsg the fields still take.
func newCalls(cfg *Config) *callsScreen {
	own := textinput.New()
	own.KeyMap.Paste.SetEnabled(false)
	own.SetValue(cfg.Settings.Callsign)
	contacts := textarea.New()
	contacts.KeyMap.Paste.SetEnabled(false)
	contacts.KeyMap.CopySelection.SetEnabled(false)
	contacts.MaxHeight = store.MaxContacts
	// SetWidth sizes the line numbers from MaxHeight, so it comes after it.
	contacts.SetWidth(contactsWidth)
	contacts.SetHeight(contactLines)
	contacts.SetValue(strings.Join(cfg.Settings.Contacts, "\n"))
	return &callsScreen{cfg: cfg, own: own, contacts: contacts}
}

// init focuses the callsign field and asks the terminal for its background
// color, which picks the fields' light or dark styles.
func (c *callsScreen) init() tea.Cmd {
	return tea.Batch(c.own.Focus(), tea.RequestBackgroundColor)
}

func (c *callsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		c.own.SetStyles(textinput.DefaultStyles(msg.IsDark()))
		c.contacts.SetStyles(textarea.DefaultStyles(msg.IsDark()))
		return c, nil
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, callsKeys.other):
			if msg.IsRepeat {
				return c, nil
			}
			if c.own.Focused() {
				c.own.Blur()
				return c, c.contacts.Focus()
			}
			c.contacts.Blur()
			return c, c.own.Focus()
		case key.Matches(msg, callsKeys.save):
			if msg.IsRepeat {
				return c, nil
			}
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
// or shows why they cannot take effect.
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
	notice, applied := c.cfg.change(func(s *store.Settings) { s.Callsign, s.Contacts = own, contacts })
	if !applied {
		c.notice = notice
		return c, nil
	}
	s := newSettings(c.cfg)
	s.selected = slices.IndexFunc(settingRows, func(r settingRow) bool { return r.open != nil })
	s.notice = notice
	return s, nil
}

func (c *callsScreen) view() string {
	status := dimStyle.Render("Letters, digits and /. Esc checks and saves both.")
	if c.notice != "" {
		status = badStyle.Render(c.notice)
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		titleStyle.Render("Callsigns"), "",
		fieldLabel("Your callsign", c.own.Focused()), c.own.View(), "",
		fieldLabel("Contacts, one per line", c.contacts.Focused()), c.contacts.View(), "",
		status, "",
		helpLine(callsKeys.other, callsKeys.save),
	)
}

// fieldLabel draws the focused field's label in bold, which marks the
// field Tab moved to while its cursor blinks off, with or without color.
func fieldLabel(label string, focused bool) string {
	if focused {
		return keyStyle.Render(label)
	}
	return label
}

// callsValue summarizes the callsigns on the settings screen.
func callsValue(c *Config) string { return callsSummary(c.Settings.Calls()) }

// callsSummary names the own callsign and counts the contacts.
func callsSummary(list content.CallList) string {
	own, n := list.Own, len(list.Contacts)
	switch {
	case own == "" && n == 0:
		return "none"
	case n == 0:
		return own
	case own == "":
		return count(n, "contact")
	}
	return own + " and " + count(n, "contact")
}

// callsLine summarizes the learner's callsigns and the My calls course's
// accuracy over its recent answers, or says how to add callsigns.
func callsLine(list content.CallList, c koch.Progress) string {
	if list.Empty() {
		return "add your callsign and contacts in settings (O)"
	}
	right, total := c.Accuracy()
	window := windowText(right, total)
	if total == 0 {
		window = "no answers yet"
	}
	return fmt.Sprintf("%s  (%s)", callsSummary(list), window)
}
