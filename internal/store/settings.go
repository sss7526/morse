package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// SettingsVersion is the settings file format that LoadSettings accepts and
// SaveSettings writes.
const SettingsVersion = 1

// Tone limits, in hertz.
const (
	MinTone = 100
	MaxTone = 3000
)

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
}

// Materials holds the material each menu row plays. An empty field means
// characters.
type Materials struct {
	Listen drill.Material `json:"listen,omitempty"`
	Read   drill.Material `json:"read,omitempty"`
	Flash  drill.Material `json:"flash,omitempty"`
	Send   drill.Material `json:"send,omitempty"`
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
	}
}

// Speed returns the character and Farnsworth speeds.
func (s Settings) Speed() timing.Speed {
	return timing.Speed{WPM: s.WPM, FWPM: s.FWPM}
}

// Pause returns the gap after a correct answer.
func (s Settings) Pause() time.Duration {
	return time.Duration(s.PauseMS) * time.Millisecond
}

// ReservedKeys control the drills, so no binding may use them.
var ReservedKeys = map[string]bool{"esc": true, "tab": true, "enter": true, "ctrl+c": true}

// Validate checks every setting. Its errors name settings by their
// command-line flags.
func (s Settings) Validate() error {
	if _, err := s.Speed().Durations(); err != nil {
		return err
	}
	if !(s.Tone >= MinTone && s.Tone <= MaxTone) {
		return fmt.Errorf("tone %v Hz, want %d to %d", s.Tone, MinTone, MaxTone)
	}
	if !(s.Volume >= 0 && s.Volume <= 1) {
		return fmt.Errorf("volume %v, want 0 to 1", s.Volume)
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
		if b.name == "" {
			return fmt.Errorf("-%s is empty", b.flag)
		}
		if ReservedKeys[b.name] {
			return fmt.Errorf("-%s %q: the drills use %s", b.flag, b.name, b.name)
		}
	}
	if s.DitKey == s.DahKey {
		return fmt.Errorf("-dit-key and -dah-key are both %q", s.DitKey)
	}
	for _, m := range []drill.Material{s.Materials.Listen, s.Materials.Read, s.Materials.Flash, s.Materials.Send} {
		if m == "" {
			continue
		}
		if _, err := drill.ParseMaterial(string(m)); err != nil {
			return err
		}
	}
	return nil
}

// DefaultSettingsPath returns morse/settings.json under os.UserConfigDir.
func DefaultSettingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return filepath.Join(dir, "morse", "settings.json"), nil
}

// LoadSettings reads the settings file at path. A missing file loads as the
// defaults, and so does each setting the file leaves out.
func LoadSettings(path string) (Settings, error) {
	s := DefaultSettings()
	data, err := os.ReadFile(path) // #nosec G304 -- the path is the user's own settings file.
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("store: %w", err)
	}
	s.Version = 0
	if err := json.Unmarshal(data, &s); err != nil {
		return s, fmt.Errorf("store: %s: %w", path, err)
	}
	if s.Version == 0 {
		return s, fmt.Errorf("store: %s: no version field", path)
	}
	if s.Version != SettingsVersion {
		return s, fmt.Errorf("store: %s: format version %d, want %d", path, s.Version, SettingsVersion)
	}
	if err := s.Validate(); err != nil {
		return s, fmt.Errorf("store: %s: %w", path, err)
	}
	return s, nil
}

// SaveSettings writes s to path the way Save writes progress.
func SaveSettings(path string, s Settings) error {
	return writeJSON(path, s)
}
