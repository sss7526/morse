package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/store"
)

// Keytest prints each key event the terminal delivers, one line per event,
// with its time since the first event. It shows whether release events
// arrive, which the straight key and iambic keyers need.
type Keytest struct {
	now      func() time.Time
	start    time.Time
	pressed  map[string]time.Time
	flags    int
	answered bool
	releases bool
}

// NewKeytest returns the key event viewer.
func NewKeytest(now func() time.Time) *Keytest {
	return &Keytest{now: now, pressed: map[string]time.Time{}}
}

func (k *Keytest) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (k *Keytest) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	k.releases = noteReleases(k.releases, msg)
	switch msg := msg.(type) {
	case tea.BackgroundColorMsg:
		choosePalette(store.StandardColors, msg.IsDark())
	case tea.KeyboardEnhancementsMsg:
		k.answered = true
		k.flags = msg.Flags
	case tea.KeyPressMsg:
		if key.Matches(msg, interruptKey) {
			return k, tea.Quit
		}
		event := "press"
		if msg.IsRepeat {
			event = "repeat"
		} else {
			k.pressed[msg.String()] = k.now()
		}
		return k, tea.Println(k.line(event, msg.String(), ""))
	case tea.KeyReleaseMsg:
		held := ""
		if at, ok := k.pressed[msg.String()]; ok {
			held = fmt.Sprintf("  held %d ms", k.now().Sub(at).Milliseconds())
			delete(k.pressed, msg.String())
		}
		return k, tea.Println(k.line("release", msg.String(), held))
	}
	return k, nil
}

func (k *Keytest) View() tea.View {
	protocol := "kitty keyboard protocol: no reply"
	if k.answered {
		protocol = fmt.Sprintf("kitty keyboard protocol: on, flags %d", k.flags)
	}
	releases := "key releases: none yet; press and release a key"
	if k.releases {
		releases = "key releases: reported, so every keyer is available"
	}
	v := tea.NewView(strings.Join([]string{
		"",
		titleStyle.Render("morse keytest"),
		protocol,
		releases,
		dimStyle.Render("Each event prints above. ctrl+c quits."),
	}, "\n"))
	v.KeyboardEnhancements.ReportEventTypes = true
	return v
}

func (k *Keytest) line(event, key, extra string) string {
	now := k.now()
	if k.start.IsZero() {
		k.start = now
	}
	return fmt.Sprintf("%8.3f  %s  %s%s", now.Sub(k.start).Seconds(), lipgloss.PlaceHorizontal(7, lipgloss.Left, event), key, extra)
}
