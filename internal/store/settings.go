package store

import (
	"fmt"
	"time"

	"github.com/sss7526/morse/internal/configfile"
	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// SettingsVersion is the settings file format that LoadSettings accepts and
// SaveSettings writes.
const SettingsVersion = 1

// The bounds the settings screen steps within. Validate holds the tone and
// the volume within theirs too, but lets a flag set the speeds, the session and the
// pause past theirs, where a drill still runs: -session 1000 plays a
// thousand answers.
const (
	// MinTone and MaxTone bound the tone, in hertz.
	MinTone = 100
	MaxTone = 3000
	// MaxVolume bounds the volume, a share of full scale from none up.
	MaxVolume = 1
	// MinWPM and MaxWPM bound the character speed, in words per minute, and
	// MinWPM the Farnsworth speed when it is on.
	MinWPM = 5
	MaxWPM = 60
	// MinSession and MaxSession bound the answers per session.
	MinSession = 5
	MaxSession = 500
	// MaxPause bounds the pause after a correct answer, which may be none.
	MaxPause = 3 * time.Second
)

// MaxContacts is the most contacts the settings hold.
const MaxContacts = 100

// reservedKeys control the drills, so no binding may use them.
var reservedKeys = map[string]bool{"esc": true, "tab": true, "enter": true, "ctrl+c": true}

// Settings are the learner's choices. Bindings are key names as Bubble Tea's
// tea.Key.String gives them, such as "space" or "[".
type Settings struct {
	Version     int        `json:"version"`
	WPM         float64    `json:"wpm"`
	FWPM        float64    `json:"fwpm"`
	Tone        float64    `json:"tone_hz"`
	Volume      float64    `json:"volume"`
	Session     int        `json:"session"`
	PauseMS     int        `json:"pause_ms"`
	Keyer       keyer.Kind `json:"keyer"`
	StraightKey string     `json:"straight_key"`
	DitKey      string     `json:"dit_key"`
	DahKey      string     `json:"dah_key"`
	Materials   Materials  `json:"materials"`
	// Callsign is the learner's own callsign, or "" for none.
	Callsign string `json:"callsign,omitempty"`
	// Contacts holds the callsigns of stations the learner works often.
	Contacts []string `json:"contacts,omitempty"`
	// UpdateCheck lets the trainer ask GitHub at start whether a newer
	// release is out.
	UpdateCheck bool `json:"update_check"`
}

// DefaultSettings returns the settings a new learner starts with.
func DefaultSettings() Settings {
	return Settings{
		Version:     SettingsVersion,
		WPM:         20,
		Tone:        600,
		Volume:      0.4,
		Session:     50,
		PauseMS:     500,
		Keyer:       keyer.Straight,
		StraightKey: "space",
		DitKey:      "[",
		DahKey:      "]",
		UpdateCheck: true,
	}
}

// Calls returns the own callsign and the contacts as a list to draw from.
func (s Settings) Calls() content.CallList {
	return content.CallList{Own: s.Callsign, Contacts: s.Contacts}
}

// Speed returns the character and Farnsworth speeds.
func (s Settings) Speed() timing.Speed {
	return timing.Speed{WPM: s.WPM, FWPM: s.FWPM}
}

// Pause returns the gap after a correct answer.
func (s Settings) Pause() time.Duration {
	return time.Duration(s.PauseMS) * time.Millisecond
}

// Validate checks every setting. Its errors name settings by their
// command-line flags, and the callsigns, which have none, as callsign and
// contact.
func (s Settings) Validate() error {
	if _, err := s.Speed().Durations(); err != nil {
		return err
	}
	if !(s.Tone >= MinTone && s.Tone <= MaxTone) {
		return fmt.Errorf("tone %v Hz, want %d to %d", s.Tone, MinTone, MaxTone)
	}
	if !(s.Volume >= 0 && s.Volume <= MaxVolume) {
		return fmt.Errorf("volume %v, want 0 to %d", s.Volume, MaxVolume)
	}
	if s.Session < 1 {
		return fmt.Errorf("session %d, want at least 1", s.Session)
	}
	if s.PauseMS < 0 {
		return fmt.Errorf("pause %v is negative", s.Pause())
	}
	if _, err := keyer.ParseKind(string(s.Keyer)); err != nil {
		return err
	}
	for _, b := range []struct{ flag, name string }{{"straight-key", s.StraightKey}, {"dit-key", s.DitKey}, {"dah-key", s.DahKey}} {
		if b.name == "" || reservedKeys[b.name] {
			return &BindingError{flag: b.flag, key: b.name, Reserved: b.name != ""}
		}
	}
	if s.DitKey == s.DahKey {
		return &BindingError{flag: "dah-key", key: s.DahKey}
	}
	for _, k := range drill.Kinds {
		m := *s.Materials.For(k)
		if m == "" {
			continue
		}
		if _, err := drill.ParseMaterial(string(m)); err != nil {
			return err
		}
		if err := drill.CheckOffered(k, m, func(o drill.Material) string { return string(o) }); err != nil {
			return err
		}
	}
	return s.validateCallsigns()
}

// validateCallsigns checks the own callsign and the contacts: each written
// as content.ParseCallsign writes it, no contact twice or equal to the own
// callsign, and at most MaxContacts of them.
func (s Settings) validateCallsigns() error {
	if s.Callsign != "" {
		if err := canonical("callsign", s.Callsign); err != nil {
			return err
		}
	}
	if len(s.Contacts) > MaxContacts {
		return fmt.Errorf("%d contacts, want at most %d", len(s.Contacts), MaxContacts)
	}
	seen := map[string]bool{}
	for _, c := range s.Contacts {
		if err := canonical("contact", c); err != nil {
			return err
		}
		if c == s.Callsign {
			return fmt.Errorf("contact %s is your own callsign", c)
		}
		if seen[c] {
			return fmt.Errorf("contact %s appears twice", c)
		}
		seen[c] = true
	}
	return nil
}

// check refuses settings that are not this build's format: another format
// version, or settings Validate refuses. LoadSettings reads, and
// SaveSettings writes, only settings check passes.
func (s Settings) check(path string) error {
	if err := checkVersion(path, s.Version, SettingsVersion); err != nil {
		return err
	}
	if err := s.Validate(); err != nil {
		return fmt.Errorf("store: %s: %w", path, err)
	}
	return nil
}

// Materials holds the material each menu row plays. An empty field means
// characters.
type Materials struct {
	Listen drill.Material `json:"listen,omitempty"`
	Read   drill.Material `json:"read,omitempty"`
	Flash  drill.Material `json:"flash,omitempty"`
	Send   drill.Material `json:"send,omitempty"`
}

// For returns the field that holds mode k's material, or nil for a mode the
// program lacks.
func (m *Materials) For(k drill.Kind) *drill.Material {
	switch k {
	case drill.Listen:
		return &m.Listen
	case drill.Read:
		return &m.Read
	case drill.Flash:
		return &m.Flash
	case drill.Send:
		return &m.Send
	}
	return nil
}

// BindingError reports a key binding that Validate refuses: one with no
// key, one on a key the drills use (Reserved), or the dah paddle on the dit
// paddle's key.
type BindingError struct {
	// flag names the binding's flag without its dash, as in "dit-key".
	flag     string
	key      string
	Reserved bool
}

// Clash reports whether e refuses the dah paddle on the dit paddle's key.
func (e *BindingError) Clash() bool { return e.key != "" && !e.Reserved }

func (e *BindingError) Error() string {
	switch {
	case e.key == "":
		return fmt.Sprintf("-%s is empty", e.flag)
	case e.Reserved:
		return fmt.Sprintf("-%s %q: the drills use %s", e.flag, e.key, e.key)
	}
	return fmt.Sprintf("-dit-key and -dah-key are both %q", e.key)
}

// DefaultSettingsPath returns morse/settings.json under os.UserConfigDir.
func DefaultSettingsPath() (string, error) {
	path, err := configfile.Path("settings.json")
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return path, nil
}

// LoadSettings reads the settings file at path. A missing file loads as the
// defaults, and so does each setting the file leaves out. The warnings name
// a setting in the file that this build does not know and ignores, and
// come with an error from a later check, which a misspelled name can
// explain.
func LoadSettings(path string) (s Settings, warnings []string, err error) {
	s = DefaultSettings()
	s.Version = 0
	found, err := configfile.Read(path, &s)
	if err != nil {
		return s, nil, fmt.Errorf("store: %w", err)
	}
	if !found {
		return DefaultSettings(), nil, nil
	}
	if name, ok := configfile.Unknown[Settings](path); ok {
		warnings = append(warnings, fmt.Sprintf("%s: unknown setting %q, ignored", path, name))
	}
	if err := s.check(path); err != nil {
		return s, warnings, err
	}
	return s, warnings, nil
}

// SaveSettings writes s to path through configfile.Write, so a crash
// mid-write leaves the previous file intact. It refuses settings
// LoadSettings would refuse.
func SaveSettings(path string, s Settings) error {
	if err := s.check(path); err != nil {
		return err
	}
	if err := configfile.Write(path, s); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}

// canonical checks that call is a callsign written as content.ParseCallsign
// writes it. Its errors begin with name.
func canonical(name, call string) error {
	parsed, err := content.ParseCallsign(call)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if parsed != call {
		return fmt.Errorf("%s %q: write it as %s", name, call, parsed)
	}
	return nil
}
