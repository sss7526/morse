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

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/store"
)

// The contacts field's size in columns and lines.
const (
	contactsWidth = 40
	// ownWidth leaves room for the prompt and the cursor in the narrowest window.
	ownWidth     = minWidth - 3
	contactLines = 10
)

// callsScreen edits the learner's own callsign and their contacts'
// callsigns, one contact per line.
type callsScreen struct {
	cfg      *Config
	settings *settingsScreen // the screen to return to
	own      textinput.Model
	contacts textarea.Model
	notice   string
}

// newCalls opens the editor on the callsigns in effect, from s. The fields' own
// paste and copy keys stay off, since they run a clipboard program; the
// terminal's paste arrives as a tea.PasteMsg the fields still take.
func newCalls(s *settingsScreen) *callsScreen {
	cfg := s.cfg
	own := textinput.New()
	own.KeyMap.Paste.SetEnabled(false)
	own.SetVirtualCursor(false)
	own.SetWidth(ownWidth)
	own.SetValue(cfg.Settings.Callsign)
	contacts := textarea.New()
	contacts.KeyMap.Paste.SetEnabled(false)
	contacts.SetVirtualCursor(false)
	contacts.KeyMap.CopySelection.SetEnabled(false)
	contacts.MaxHeight = store.MaxContacts
	// SetWidth sizes the line numbers from MaxHeight, so it comes after it.
	contacts.SetWidth(contactsWidth)
	contacts.SetValue(strings.Join(cfg.Settings.Contacts, "\n"))
	c := &callsScreen{cfg: cfg, settings: s, own: own, contacts: contacts}
	c.restyle()
	c.resize()
	return c
}

func (c *callsScreen) init() tea.Cmd {
	cmd := c.own.Focus()
	c.cfg.say("Callsigns", c.spokenField(), "Tab moves to the contacts", "Escape saves")
	return cmd
}

func (c *callsScreen) update(msg tea.Msg) (screen, tea.Cmd) {
	defer c.resize()
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		c.restyle()
		return c, nil
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, callsKeys.other):
			if msg.IsRepeat {
				return c, nil
			}
			cmd := c.otherField()
			c.cfg.say(c.spokenField())
			return c, cmd
		case key.Matches(msg, callsKeys.save):
			if msg.IsRepeat {
				return c, nil
			}
			next := c.save()
			if next == screen(c) {
				c.cfg.say(c.notice)
			}
			return next, nil
		}
	}
	before := c.edited()
	var cmd tea.Cmd
	if c.own.Focused() {
		c.own, cmd = c.own.Update(msg)
	} else {
		c.contacts, cmd = c.contacts.Update(msg)
	}
	c.cfg.say(spokenEdit(before, c.edited()))
	return c, cmd
}

// otherField moves the focus to the field without it.
func (c *callsScreen) otherField() tea.Cmd {
	if c.own.Focused() {
		c.own.Blur()
		return c.contacts.Focus()
	}
	c.contacts.Blur()
	return c.own.Focus()
}

// spokenField says the focused field and the line its cursor is on.
func (c *callsScreen) spokenField() string {
	if c.own.Focused() {
		return "Your callsign, " + c.edited().spokenRow()
	}
	return "Contacts, one per line. " + c.edited().spokenLine()
}

// save checks both fields and saves them, returning to the settings screen,
// or shows why they cannot take effect.
func (c *callsScreen) save() screen {
	var own string
	if strings.TrimSpace(c.own.Value()) != "" {
		call, err := content.ParseCallsign(c.own.Value())
		if err != nil {
			c.notice = err.Error()
			return c
		}
		own = call
	}
	var contacts []string
	for _, f := range strings.FieldsFunc(c.contacts.Value(), func(r rune) bool { return unicode.IsSpace(r) || r == ',' }) {
		call, err := content.ParseCallsign(f)
		if err != nil {
			c.notice = err.Error()
			return c
		}
		contacts = append(contacts, call)
	}
	notice, applied := c.cfg.change(func(s *store.Settings) { s.Callsign, s.Contacts = own, contacts })
	if !applied {
		c.notice = notice
		return c
	}
	c.settings.notice = notice
	return c.settings
}

// edited returns the focused field's text and cursor.
func (c *callsScreen) edited() fieldText {
	if c.own.Focused() {
		return fieldText{text: c.own.Value(), column: c.own.Position()}
	}
	return fieldText{text: c.contacts.Value(), row: c.contacts.Line(), column: c.contacts.Column()}
}

// restyle gives the fields, which hold copies of their styles, the ones of the
// palette in use.
func (c *callsScreen) restyle() {
	c.own.SetStyles(fieldStyle)
	c.contacts.SetStyles(areaStyle)
}

// resize gives the contacts field contactLines lines, or in the compact layout
// the lines the rest of the screen leaves it.
func (c *callsScreen) resize() {
	lines := contactLines
	if c.cfg.compact() {
		// The title, the own callsign's field and both labels take a line each.
		const others = 4
		lines = min(lines, c.cfg.height-others-lipgloss.Height(c.status())-lipgloss.Height(helpLine(c.cfg.columns(), c.help()...)))
	}
	c.contacts.SetHeight(lines)
}

func (c *callsScreen) view() (string, *tea.Cursor) {
	own, contacts := c.own.View(), c.contacts.View()
	rows := []string{
		titleStyle.Render("Callsigns"), "",
		fieldLabel("Your callsign", c.own.Focused()), own, "",
		fieldLabel("Contacts, one per line", c.contacts.Focused()), contacts, "",
		c.status(), "",
		helpLine(c.cfg.columns(), c.help()...),
	}
	if c.cfg.compact() {
		rows = slices.DeleteFunc(rows, func(row string) bool { return row == "" })
	}
	cursor, field := c.own.Cursor(), own
	if c.contacts.Focused() {
		cursor, field = c.contacts.Cursor(), contacts
	}
	if cursor != nil {
		cursor.Y += lipgloss.Height(strings.Join(rows[:slices.Index(rows, field)], "\n"))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...), cursor
}

// status is the text under the fields: why they could not be saved, or what they
// take.
func (c *callsScreen) status() string {
	status := dimStyle.Render("Letters, digits and /. Esc checks and saves both.")
	if c.notice != "" {
		status = badStyle.Render(c.notice)
	}
	if !c.cfg.compact() {
		return clip(status, c.cfg.columns(), statusLines)
	}
	return clip(status, c.cfg.columns(), c.cfg.height/3)
}

func (c *callsScreen) help() []key.Binding {
	return []key.Binding{callsKeys.other, callsKeys.save}
}

// fieldText is a field's text and where its cursor is in it.
type fieldText struct {
	text        string
	row, column int
}

// line returns the characters of the cursor's line.
func (f fieldText) line() []rune { return []rune(strings.Split(f.text, "\n")[f.row]) }

// spokenRow spells the cursor's line.
func (f fieldText) spokenRow() string {
	if line := f.line(); len(line) > 0 {
		return spell(string(line))
	}
	return "empty"
}

// spokenLine is spokenRow after the line's number.
func (f fieldText) spokenLine() string { return fmt.Sprintf("Line %d, %s", f.row+1, f.spokenRow()) }

// spokenEdit says how a key changed a field: the character it typed, removed or
// moved to, or the line it moved to. It returns "" for no change.
func spokenEdit(before, after fieldText) string {
	was, is := []rune(before.text), []rune(after.text)
	switch line := after.line(); {
	case before == after:
		return ""
	case before.row != after.row:
		return after.spokenLine()
	case len(is) == len(was)+1:
		return spokenChar(line[after.column-1])
	case len(is) == len(was)-1:
		at := 0
		for at < len(is) && was[at] == is[at] {
			at++
		}
		if was[at] == '\n' {
			return after.spokenLine()
		}
		return spokenChar(was[at]) + ", deleted"
	case len(is) != len(was):
		return after.spokenRow()
	case after.column < len(line):
		return spokenChar(line[after.column])
	}
	return "end"
}

func spokenChar(r rune) string {
	if unicode.IsSpace(r) {
		return "space"
	}
	return code.Spoken(string(unicode.ToUpper(r)))
}

// fieldLabel draws the focused field's label in bold, which marks the
// field Tab moved to while its cursor blinks off, with or without color.
func fieldLabel(label string, focused bool) string {
	if focused {
		return keyStyle.Render(label)
	}
	return label
}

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
