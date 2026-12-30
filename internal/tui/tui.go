// Package tui is the terminal frontend: a skill menu, the drill screen, a
// results screen, free keying, progress pages, a settings screen and its
// callsign editor.
package tui

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/drill"
)

// screen is one view of the app. update returns the screen to show next,
// which may be a different one.
type screen interface {
	init() tea.Cmd
	update(tea.Msg) (screen, tea.Cmd)
	// view returns the screen's text and where the terminal's cursor goes in it,
	// or nil to hide the cursor. Screen magnifiers follow the cursor.
	view() (string, *tea.Cursor)
}

// releaseMsg carries NewerRelease's answer.
type releaseMsg string

// App is the Bubble Tea model. It routes messages to the current screen and
// handles ctrl+c everywhere.
type App struct {
	cfg     *Config
	current screen
}

// New returns the app on its menu screen.
func New(cfg *Config) App {
	m := newMenu(cfg, drill.Skills[0])
	m.notice = cfg.Notice
	cfg.background = "unknown"
	cfg.useColors()
	cfg.Log.Record("terminal", append(terminalValues(os.Getenv), "speaks", cfg.speaks(), "releases", cfg.releases, "background", cfg.background)...)
	cfg.Log.Record("settings", settingValues(cfg.Settings)...)
	cfg.say("morse, for screen readers", "Question mark says the keys", "Period says the last line again")
	if !cfg.Saved.ScreenReader && !cfg.SayAlways {
		cfg.say("To keep this mode, press O and turn on Screen reader")
	}
	return App{cfg: cfg, current: m}
}

func (a App) Init() tea.Cmd {
	defer a.cfg.writeLine()
	return tea.Batch(a.current.init(), a.checkRelease(), a.cfg.watchSound())
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	defer noteCrash(a.cfg.Log)
	defer a.cfg.noteSlow("update", a.current, msg, a.cfg.Now())
	defer a.cfg.writeLine()
	releases := noteReleases(a.cfg.releases, msg)
	if releases != a.cfg.releases {
		a.cfg.Log.Record("terminal", "releases", releases)
	}
	a.cfg.releases = releases
	sounded := a.cfg.Sound != nil
	a.cfg.checkSound()
	menu, onMenu := a.current.(*menu)
	if onMenu && sounded && a.cfg.Sound == nil {
		a.cfg.say(a.cfg.noAudio())
	}
	switch msg := msg.(type) {
	case tea.ColorProfileMsg:
		a.cfg.Log.Record("terminal", "colors", msg.Profile)
	case tea.BackgroundColorMsg:
		a.cfg.noteBackground(msg)
		a.cfg.useColors()
	case tea.WindowSizeMsg:
		a.cfg.Log.Record("terminal", "size", fmt.Sprintf("%dx%d", msg.Width, msg.Height))
		if !a.cfg.speaks() {
			a.cfg.width, a.cfg.height = msg.Width, msg.Height
		}
	case releaseMsg:
		a.cfg.newerVersion = string(msg)
		if onMenu {
			a.cfg.say(menu.release())
		}
		return a, nil
	case tea.KeyPressMsg:
		if key.Matches(msg, interruptKey) {
			if d, ok := a.current.(*drillScreen); ok {
				d.noteEnd()
			}
			a.cfg.sound().Stop()
			return a, tea.Quit
		}
		a.cfg.noteNamed(msg)
		if a.cfg.speechKey(a.current, msg) {
			return a, nil
		}
	}
	next, cmd := a.current.update(msg)
	if next != a.current {
		a.current = next
		cmd = tea.Batch(cmd, next.init())
	}
	// Nobody can read a prompt in a window too small to show it.
	if d, ok := a.current.(*drillScreen); ok && a.cfg.tooSmall() && d.phase != phasePaused {
		d.pause()
	}
	// The screen has seen msg by now, so a drill that lost its sound ends before
	// the sound can return.
	switch msg := msg.(type) {
	case soundCheckMsg:
		cmd = tea.Batch(cmd, a.cfg.reopenSound())
	case soundOpenMsg:
		cmd = tea.Batch(cmd, a.cfg.soundOpened(msg))
		if onMenu && a.cfg.Sound != nil {
			a.cfg.say("The audio is back")
		}
	}
	return a, cmd
}

func (a App) View() tea.View {
	defer noteCrash(a.cfg.Log)
	defer a.cfg.noteSlow("view", a.current, nil, a.cfg.Now())
	content, cursor := a.current.view()
	width, height := a.cfg.width, a.cfg.height
	if a.cfg.tooSmall() {
		cursor = nil
		content = lipgloss.NewStyle().Width(width).Align(lipgloss.Center).
			Render(a.cfg.sizeNotice("morse needs", minWidth, minHeight))
	}
	if width > 0 && height > 0 {
		if cursor != nil {
			w, h := lipgloss.Size(content)
			cursor.X += max(0, width-w) / 2
			cursor.Y += max(0, height-h) / 2
		}
		content = lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, content)
	}
	v := tea.NewView(content)
	v.Cursor = cursor
	v.AltScreen = true
	v.WindowTitle = "morse"
	v.KeyboardEnhancements.ReportEventTypes = true
	return v
}

func (a App) checkRelease() tea.Cmd {
	newer := a.cfg.NewerRelease
	if newer == nil || !a.cfg.Settings.UpdateCheck {
		return nil
	}
	return func() tea.Msg { return releaseMsg(newer()) }
}

// noteReleases returns true once msg or an earlier message, its result in
// seen, shows that the terminal sends key release events: a release itself,
// or a reply to the keyboard enhancement request that reports them.
func noteReleases(seen bool, msg tea.Msg) bool {
	switch msg := msg.(type) {
	case tea.KeyboardEnhancementsMsg:
		return seen || msg.SupportsEventTypes()
	case tea.KeyReleaseMsg:
		return true
	}
	return seen
}
