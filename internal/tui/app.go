// Package tui is the terminal frontend: a mode menu, the drill screen and a
// results screen.
package tui

import (
	"math/rand/v2"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// Sounder plays timelines. *audio.Synth implements it.
type Sounder interface {
	Play(spans []timing.Span, delay time.Duration) <-chan struct{}
	Stop()
}

// Config holds what the screens share.
type Config struct {
	// Sound is nil when no audio output opened; SoundError says why.
	Sound      Sounder
	SoundError error
	// Latency is the output delay between the synthesizer finishing a
	// timeline and the listener hearing its end.
	Latency time.Duration
	Speed   timing.Speed
	// Session is the number of answers per session.
	Session int
	// Pause is the gap after a correct answer before the next prompt.
	Pause    time.Duration
	Progress *store.File
	Save     func(*store.File) error
	Rand     *rand.Rand
	Now      func() time.Time
}

// screen is one view of the app. update returns the screen to show next,
// which may be a different one.
type screen interface {
	init() tea.Cmd
	update(tea.Msg) (screen, tea.Cmd)
	view() string
}

// App is the Bubble Tea model. It routes messages to the current screen and
// handles ctrl+c everywhere.
type App struct {
	cfg     *Config
	current screen
	width   int
	height  int
}

// New returns the app on its menu screen.
func New(cfg *Config) App {
	return App{cfg: cfg, current: newMenu(cfg)}
}

func (a App) Init() tea.Cmd {
	return a.current.init()
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		return a, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			if a.cfg.Sound != nil {
				a.cfg.Sound.Stop()
			}
			return a, tea.Quit
		}
	}
	next, cmd := a.current.update(msg)
	if next != a.current {
		a.current = next
		cmd = tea.Batch(cmd, next.init())
	}
	return a, cmd
}

func (a App) View() tea.View {
	content := a.current.view()
	if a.width > 0 && a.height > 0 {
		content = lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, content)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "morse"
	return v
}

// answerText returns the printable text of a key press, or "" for keys
// carrying ctrl or alt and for keys with no text.
func answerText(msg tea.KeyPressMsg) string {
	if msg.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModMeta|tea.ModSuper) != 0 {
		return ""
	}
	return msg.Text
}
