package tui

import (
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
)

// Each screen matches keys through its bindings. Its help line passes
// helpLine the bindings that carry help text, in the order the line reads,
// and helpLine draws the enabled ones; a binding without help text would
// draw as stray spaces. Where two bindings share an entry, as up and down
// share "up/down select", the first carries the help.

// interruptKey quits from any screen, and from the key test.
var interruptKey = key.NewBinding(key.WithKeys("ctrl+c"))

// upKey and downKey move through the rows of the menu, the settings, the
// resets and the progress pages.
var (
	upKey   = key.NewBinding(withKeys("up", "k"), key.WithHelp("up/down", "select"))
	downKey = key.NewBinding(withKeys("down", "j"))
)

// speechKeys work on every screen while the app writes for a screen reader,
// except where a screen takes any key as an answer.
var speechKeys = struct{ keys, again key.Binding }{
	keys:  key.NewBinding(withKeys("?")),
	again: key.NewBinding(withKeys("."), key.WithHelp("Period", "says the last line again")),
}

var menuKeys = struct {
	start, arrows, previous, next, choose, progress, settings, quit key.Binding
}{
	start: startKey(menuItems),
	// arrows is the help for the keys that choose a row and its material.
	arrows:   key.NewBinding(withKeys("up", "down", "left", "right"), key.WithHelp("arrows", "choose")),
	previous: key.NewBinding(withKeys("left")),
	next:     key.NewBinding(withKeys("right")),
	choose:   key.NewBinding(withKeys("enter", "space")),
	progress: key.NewBinding(withKeys("p"), key.WithHelp("P", "progress")),
	settings: key.NewBinding(withKeys("o"), key.WithHelp("O", "settings")),
	quit:     key.NewBinding(withKeys("q", "esc"), key.WithHelp("Q", "quit")),
}

var settingsKeys = struct {
	previous, next, choose, back, cancel key.Binding
}{
	previous: key.NewBinding(withKeys("left", "h"), key.WithHelp("left/right", "change")),
	next:     key.NewBinding(withKeys("right", "l")),
	// Each row names what choose does there.
	choose: key.NewBinding(withKeys("enter", "space")),
	back:   key.NewBinding(withKeys("esc", "q"), key.WithHelp("Esc", "menu")),
	// cancel leaves a rebinding.
	cancel: key.NewBinding(withKeys("esc")),
}

var callsKeys = struct{ other, save key.Binding }{
	other: key.NewBinding(withKeys("tab", "shift+tab"), key.WithHelp("Tab", "other field")),
	save:  key.NewBinding(withKeys("esc"), key.WithHelp("Esc", "save and return")),
}

var resetsKeys = struct {
	previous, next, choose, confirm, back key.Binding
}{
	previous: key.NewBinding(withKeys("left", "h"), key.WithHelp("left/right", "material")),
	next:     key.NewBinding(withKeys("right", "l")),
	choose:   key.NewBinding(withKeys("enter", "space"), key.WithHelp("Enter", "reset")),
	confirm:  key.NewBinding(withKeys("y")),
	back:     key.NewBinding(withKeys("esc", "q"), key.WithHelp("Esc", "settings")),
}

var overviewKeys = struct{ previous, next, open, back key.Binding }{
	previous: key.NewBinding(withKeys("left", "h"), key.WithHelp("left/right", "page")),
	next:     key.NewBinding(withKeys("right", "l")),
	open:     key.NewBinding(withKeys("enter", "space"), key.WithHelp("Enter", "open")),
	back:     key.NewBinding(withKeys("esc", "q"), key.WithHelp("Esc", "menu")),
}

var courseKeys = struct{ previous, next, spans, scroll, back key.Binding }{
	previous: overviewKeys.previous,
	next:     overviewKeys.next,
	// spans and scroll are the help for upKey and downKey on each page.
	spans:  key.NewBinding(withKeys("up", "down"), key.WithHelp("up/down", "days, weeks, months")),
	scroll: key.NewBinding(withKeys("up", "down"), key.WithHelp("up/down", "scroll")),
	back:   key.NewBinding(withKeys("esc", "q"), key.WithHelp("Esc", "courses")),
}

var freeKeys = struct{ read, clear, back key.Binding }{
	// read serves the screen reader mode.
	read:  key.NewBinding(withKeys("enter"), key.WithHelp("Enter", "says what you keyed")),
	clear: key.NewBinding(withKeys("tab"), key.WithHelp("Tab", "clear")),
	back:  key.NewBinding(withKeys("esc"), key.WithHelp("Esc", "menu")),
}

var resultsKeys = struct{ scroll, menu, quit key.Binding }{
	// scroll is the help for upKey and downKey in the compact layout.
	scroll: key.NewBinding(withKeys("up", "down"), key.WithHelp("up/down", "scroll")),
	menu:   key.NewBinding(withKeys("enter", "esc", "space"), key.WithHelp("Enter", "menu")),
	quit:   key.NewBinding(withKeys("q"), key.WithHelp("Q", "quit")),
}

var drillKeys = drillKeyMap{
	start:  key.NewBinding(withKeys("enter"), key.WithHelp("Enter", "start")),
	resume: key.NewBinding(withKeys("enter", "space"), key.WithHelp("Enter", "resume")),
	next:   key.NewBinding(withKeys("enter"), key.WithHelp("Enter", "next")),
	done:   key.NewBinding(withKeys("enter"), key.WithHelp("Enter", "done")),
	submit: key.NewBinding(withKeys("enter", "space"), key.WithHelp("Enter", "submit")),
	erase:  key.NewBinding(withKeys("backspace"), key.WithHelp("Backspace", "delete")),
	replay: key.NewBinding(withKeys("tab"), key.WithHelp("Tab", "replay")),
	giveUp: key.NewBinding(withKeys("tab"), key.WithHelp("Tab", "give up")),
	end:    key.NewBinding(withKeys("esc"), key.WithHelp("Esc", "end session")),
	pause:  key.NewBinding(withKeys("esc"), key.WithHelp("Esc", "pause")),
}

// helpGap separates the entries of a help line.
const helpGap = "   "

// helpModel draws an entry of a help line with no style of its own, since
// helpLine dims the whole line.
var helpModel = func() help.Model {
	h := help.New()
	plain := lipgloss.NewStyle()
	h.Styles = help.Styles{ShortKey: plain, ShortDesc: plain}
	return h
}()

// drillKeyMap holds the drill's bindings. The learner's keyer keys come from
// the settings, and drillScreen.bindings enables each binding in the phases
// that take it.
type drillKeyMap struct {
	keyer keyerKeys
	// start plays the sound that a spoken line announced.
	start                                                         key.Binding
	resume, next, done, submit, erase, replay, giveUp, end, pause key.Binding
}

func (k drillKeyMap) help() []key.Binding {
	return []key.Binding{k.keyer.straight, k.keyer.dit, k.keyer.dah,
		k.start, k.resume, k.next, k.done, k.submit, k.erase, k.replay, k.giveUp, k.end, k.pause}
}

// keyerKeys are the learner's keys for one keyer: the straight key, or a
// paddle's dit and dah. The other keyer's stay zero, and a zero binding
// matches nothing and draws no help.
type keyerKeys struct{ straight, dit, dah key.Binding }

// newKeyerKeys returns the keys of s's keyer.
func newKeyerKeys(s store.Settings) keyerKeys {
	if s.Keyer == keyer.Straight {
		return keyerKeys{straight: key.NewBinding(withKeys(s.StraightKey), key.WithHelp(keyName(s.StraightKey), "key"))}
	}
	return keyerKeys{
		dit: key.NewBinding(withKeys(s.DitKey), key.WithHelp(keyName(s.DitKey), "dit")),
		dah: key.NewBinding(withKeys(s.DahKey), key.WithHelp(keyName(s.DahKey), "dah")),
	}
}

// startKey returns the binding that starts the drill of a menu row, with the key
// of each of items.
func startKey(items []menuItem) key.Binding {
	keys := make([]string, len(items))
	for i, item := range items {
		keys[i] = item.key
	}
	return key.NewBinding(withKeys(keys...), key.WithHelp(strings.ToUpper(strings.Join(keys, " ")), "start"))
}

// withKeys binds names, and a letter among them in either case, so Shift or
// Caps Lock does not keep its key from matching.
func withKeys(names ...string) key.BindingOpt {
	var keys []string
	for _, name := range names {
		if utf8.RuneCountInString(name) == 1 {
			keys = append(keys, strings.ToLower(name), strings.ToUpper(name))
		} else {
			keys = append(keys, name)
		}
	}
	return key.WithKeys(keys...)
}

// repeats reports whether press repeats a held key that is none of moves. A
// key held down as a screen closes arrives at the next one, which would act
// on it.
func repeats(press tea.KeyPressMsg, moves ...key.Binding) bool {
	return press.IsRepeat && !key.Matches(press, moves...)
}

// keyName returns a binding as the screen shows it.
func keyName(name string) string {
	if name == "space" {
		return "Space"
	}
	return name
}

// helpLine draws the help of the enabled bindings among bindings in lines of up
// to width columns. An entry never breaks across two.
func helpLine(width int, bindings ...key.Binding) string {
	var entries []string
	for _, b := range bindings {
		if entry := helpModel.ShortHelpView([]key.Binding{b}); entry != "" {
			entries = append(entries, entry)
		}
	}
	return dimStyle.Render(flow(entries, helpGap, width))
}
