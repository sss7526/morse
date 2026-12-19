// Package tui is the terminal frontend: a mode menu, the drill screen, a
// results screen, a settings screen and its callsign editor.
package tui

import (
	"math/rand/v2"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sss7526/morse/internal/audio"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/store"
	"github.com/sss7526/morse/internal/timing"
)

// Sounder plays timelines and sidetone. *audio.Synth implements it.
type Sounder interface {
	Play(spans []timing.Span, delay time.Duration) <-chan struct{}
	Stop()
	SetKey(down bool)
	SetKeyer(k audio.Keyer)
	SetTone(frequency, volume float64) error
	// Pending returns how long the sound Play scheduled has left to render,
	// before the output latency.
	Pending() time.Duration
}

// Output is the audio stream the synthesizer fills. output.Stream implements
// it.
type Output interface {
	// Latency returns the delay between the synthesizer rendering a sample
	// and the listener hearing it. An error means the output stopped only
	// when Err reports it.
	Latency() (time.Duration, error)
	// Err returns the error that stopped the output, or nil while it plays.
	Err() error
}

// silent stands in for the output when none opened. Its Play returns nil,
// which after reads as a sound already over.
type silent struct{}

func (silent) Play([]timing.Span, time.Duration) <-chan struct{} { return nil }
func (silent) Stop()                                             {}
func (silent) SetKey(bool)                                       {}
func (silent) SetKeyer(audio.Keyer)                              {}
func (silent) SetTone(float64, float64) error                    { return nil }
func (silent) Pending() time.Duration                            { return 0 }

// Config holds what the screens share.
type Config struct {
	// Sound is nil when no audio output opened; SoundError says why.
	Sound      Sounder
	SoundError error
	// Output is the stream Sound fills, or nil when nothing reports its
	// latency or whether it stopped.
	Output Output
	// delay is the output latency measureLatency last found.
	delay time.Duration
	// Settings are in effect for this run: the saved settings with any
	// command-line flags applied.
	Settings store.Settings
	// Saved holds the settings file's contents. Config.change makes each
	// change to Settings and to Saved, then passes Saved to SaveSettings, so
	// a flag given for one run stays out of the file.
	Saved        store.Settings
	SaveSettings func(store.Settings) error
	// releases reports whether the terminal sends key release events. The
	// app sets it when the terminal confirms them or a release arrives.
	releases bool
	Progress *store.File
	Save     func(*store.File) error
	Rand     *rand.Rand
	Now      func() time.Time
	// NewerRelease returns the version of a release newer than this build,
	// or "". It may wait on the network, so the app calls it from a
	// command at start, and only while Settings.UpdateCheck is on. Nil
	// skips the check.
	NewerRelease func() string
	// ReleasePage is the web page the menu names beside a newer release.
	ReleasePage string
	// newerVersion is the version NewerRelease returned.
	newerVersion string
	// Notice holds warnings from start, one per line, which the first menu
	// shows until another notice replaces them or the learner leaves it.
	Notice string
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

// sound returns the output, or one that plays nothing when none opened.
// What a screen offers still depends on whether Sound is nil.
func (c *Config) sound() Sounder {
	if c.Sound == nil {
		return silent{}
	}
	return c.Sound
}

// checkSound drops the sound once the output has stopped, as when the sound
// server restarts. It detaches the paddle and stops the synthesizer, which
// closes every channel Play returned.
func (c *Config) checkSound() {
	if c.Sound == nil || c.Output == nil {
		return
	}
	if err := c.Output.Err(); err != nil {
		c.Sound.SetKeyer(nil)
		c.Sound.Stop()
		c.Sound = nil
		c.SoundError = err
		c.delay = 0
	}
}

// measureLatency asks the output for its latency. A query that fails keeps
// the last answer: the sound server can be slow to reply and still play.
func (c *Config) measureLatency() {
	if c.Sound == nil || c.Output == nil {
		return
	}
	if d, err := c.Output.Latency(); err == nil {
		c.delay = d
	}
}

// keyer returns the keyer the send drill uses: the chosen one, or the tap
// paddle when the chosen one needs releases the terminal does not send.
func (c *Config) keyer() keyer.Kind {
	if k := c.Settings.Keyer; !k.NeedsReleases() || c.releases {
		return k
	}
	return keyer.Tap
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
	m := newMenu(cfg)
	m.notice = cfg.Notice
	return App{cfg: cfg, current: m}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(a.current.init(), a.checkRelease())
}

// releaseMsg carries NewerRelease's answer.
type releaseMsg string

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	a.cfg.releases = noteReleases(a.cfg.releases, msg)
	a.cfg.checkSound()
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		return a, nil
	case releaseMsg:
		a.cfg.newerVersion = string(msg)
		return a, nil
	case tea.KeyPressMsg:
		if key.Matches(msg, interruptKey) {
			a.cfg.sound().Stop()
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

// answerText returns the printable text of a key press, or "" for repeats,
// for keys carrying ctrl or alt, and for keys with no text.
func answerText(msg tea.KeyPressMsg) string {
	if msg.IsRepeat || msg.Mod&(tea.ModCtrl|tea.ModAlt|tea.ModMeta|tea.ModSuper) != 0 {
		return ""
	}
	return msg.Text
}
