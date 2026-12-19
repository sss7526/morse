package tui

import (
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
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

// upKey and downKey move through the menu's and the settings' rows.
var (
	upKey   = key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("up/down", "select"))
	downKey = key.NewBinding(key.WithKeys("down", "j"))
)

var menuKeys = struct {
	start, previous, next, choose, settings, quit key.Binding
}{
	start:    startKey(),
	previous: key.NewBinding(key.WithKeys("left"), key.WithHelp("left/right", "material")),
	next:     key.NewBinding(key.WithKeys("right")),
	choose:   key.NewBinding(key.WithKeys("enter", "space")),
	settings: key.NewBinding(key.WithKeys("o"), key.WithHelp("O", "settings")),
	quit:     key.NewBinding(key.WithKeys("q", "esc"), key.WithHelp("Q", "quit")),
}

var settingsKeys = struct {
	previous, next, choose, back, cancel, confirm key.Binding
}{
	previous: key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("left/right", "change")),
	next:     key.NewBinding(key.WithKeys("right", "l")),
	choose:   key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("Enter", "rebind, edit or reset")),
	back:     key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("Esc", "menu")),
	// cancel leaves a rebinding; confirm accepts a reset.
	cancel:  key.NewBinding(key.WithKeys("esc")),
	confirm: key.NewBinding(key.WithKeys("y")),
}

var callsKeys = struct{ other, save key.Binding }{
	other: key.NewBinding(key.WithKeys("tab", "shift+tab"), key.WithHelp("Tab", "other field")),
	save:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "save and return")),
}

var resultsKeys = struct{ menu, quit key.Binding }{
	menu: key.NewBinding(key.WithKeys("enter", "esc", "space"), key.WithHelp("Enter", "menu")),
	quit: key.NewBinding(key.WithKeys("q"), key.WithHelp("Q", "quit")),
}

var drillKeys = drillKeyMap{
	resume: key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("Enter", "resume")),
	next:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "next")),
	done:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("Enter", "done")),
	submit: key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("Enter", "submit")),
	erase:  key.NewBinding(key.WithKeys("backspace"), key.WithHelp("Backspace", "delete")),
	replay: key.NewBinding(key.WithKeys("tab"), key.WithHelp("Tab", "replay")),
	end:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "end session")),
	pause:  key.NewBinding(key.WithKeys("esc"), key.WithHelp("Esc", "pause")),
}

// helpModel draws help lines with three spaces between entries and no style
// of its own, since helpLine dims the whole line.
var helpModel = func() help.Model {
	h := help.New()
	h.ShortSeparator = "   "
	plain := lipgloss.NewStyle()
	h.Styles = help.Styles{ShortKey: plain, ShortDesc: plain, ShortSeparator: plain}
	return h
}()

// drillKeyMap holds the drill's bindings. The learner's keyer keys come from
// the settings, and drillScreen.bindings enables each binding in the phases
// that take it.
type drillKeyMap struct {
	keyer                                                 keyerKeys
	resume, next, done, submit, erase, replay, end, pause key.Binding
}

func (k drillKeyMap) help() []key.Binding {
	return []key.Binding{k.keyer.straight, k.keyer.dit, k.keyer.dah,
		k.resume, k.next, k.done, k.submit, k.erase, k.replay, k.end, k.pause}
}

// keyerKeys are the learner's keys for one keyer: the straight key, or a
// paddle's dit and dah. The other keyer's stay zero, and a zero binding
// matches nothing and draws no help.
type keyerKeys struct{ straight, dit, dah key.Binding }

func newKeyerKeys(s store.Settings, k keyer.Kind) keyerKeys {
	if k == keyer.Straight {
		return keyerKeys{straight: key.NewBinding(key.WithKeys(s.StraightKey), key.WithHelp(keyName(s.StraightKey), "key"))}
	}
	return keyerKeys{
		dit: key.NewBinding(key.WithKeys(s.DitKey), key.WithHelp(keyName(s.DitKey), "dit")),
		dah: key.NewBinding(key.WithKeys(s.DahKey), key.WithHelp(keyName(s.DahKey), "dah")),
	}
}

// startKey returns the binding that starts a menu row's drill, with every
// row's key.
func startKey() key.Binding {
	keys := make([]string, len(menuItems))
	for i, item := range menuItems {
		keys[i] = item.key
	}
	return key.NewBinding(key.WithKeys(keys...), key.WithHelp(strings.ToUpper(strings.Join(keys, " ")), "start"))
}

// keyName returns a binding as the screen shows it.
func keyName(name string) string {
	if name == "space" {
		return "Space"
	}
	return name
}

// helpLine draws the help of the enabled bindings among bindings.
func helpLine(bindings ...key.Binding) string {
	return dimStyle.Render(helpModel.ShortHelpView(bindings))
}
