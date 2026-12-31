package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/enum"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

// The bounds the settings screen steps within. Validate holds the tone,
// the volume and the noise within theirs too, but lets a flag set the speeds,
// the session and the pause past theirs, where a drill still runs: -session
// 1000 plays a thousand answers.
const (
	// MinTone and MaxTone bound the tone, in hertz.
	MinTone = 100
	MaxTone = 3000
	// MaxVolume bounds the volume, a share of full scale from none up.
	MaxVolume = 1
	// MaxNoise bounds the noise level, a share of the tone's level from none
	// up.
	MaxNoise = 2
	// MinWPM and MaxWPM bound the character speed and the Send speed, in words
	// per minute, and MinWPM the Farnsworth speed when it is on.
	MinWPM = 5
	MaxWPM = 60
	// MinFlashWPM and MaxFlashWPM bound the Flash speed. Deck officers read
	// lamps at 4 WPM, and signal lamps reach about 15.
	MinFlashWPM = 4
	MaxFlashWPM = 15
	// MinSession and MaxSession bound the answers per session.
	MinSession = 5
	MaxSession = 500
	// MaxPause bounds the pause after a correct answer, which may be none.
	MaxPause = 3 * time.Second
)

// MinAnswerTime is the shortest time to answer that Validate takes.
const MinAnswerTime = 500 * time.Millisecond

// AnswerTimes lists the times to answer in the order the settings step through
// them, from none, which sets no limit, to the shortest.
var AnswerTimes = []time.Duration{0, 5 * time.Second, 3 * time.Second, 2 * time.Second, 1500 * time.Millisecond, time.Second}

// MaxContacts is the most contacts the settings hold.
const MaxContacts = 100

// The color modes. RedGreenColors and BlueYellowColors keep right, wrong,
// headings and hints apart for learners with that color blindness, and
// TerminalColors takes the colors of the terminal's theme.
const (
	StandardColors   Colors = "standard"
	RedGreenColors   Colors = "red-green"
	BlueYellowColors Colors = "blue-yellow"
	TerminalColors   Colors = "terminal"
)

// ColorModes lists every color mode in the order the settings step through
// them.
var ColorModes = []Colors{StandardColors, RedGreenColors, BlueYellowColors, TerminalColors}

// reservedKeys control the drills, so no binding may use them.
var reservedKeys = map[string]bool{"esc": true, "tab": true, "enter": true, "ctrl+c": true}

// ErrSettings reports saved settings that hold a value this build refuses.
var ErrSettings = errors.New("invalid settings")

// Settings are the learner's choices. Bindings are key names as Bubble Tea's
// tea.Key.String gives them, such as "space" or "[".
type Settings struct {
	WPM  float64
	FWPM float64
	// SendWPM is the character speed in Send, or 0 for WPM.
	SendWPM float64
	// FlashWPM is the character speed in Flash.
	FlashWPM float64
	Tone     float64
	Volume   float64
	// Noise is the RMS level of the hiss in Listen over that of the held
	// tone, or 0 for no hiss.
	Noise   float64
	Session int
	PauseMS int
	// AnswerMS is the time to answer a character in Listen, after which it
	// counts as a miss, or 0 for no limit.
	AnswerMS    int
	Colors      Colors
	Keyer       keyer.Kind
	StraightKey string
	DitKey      string
	DahKey      string
	Materials   Materials
	// FreeKeying has the menu's Send row open free keying in place of the
	// material it holds.
	FreeKeying bool
	// Callsign is the learner's own callsign, or "" for none.
	Callsign string
	// Contacts holds the callsigns of stations the learner works often.
	Contacts []string
	// ScreenReader has the trainer write lines for a screen reader in place of
	// the screens.
	ScreenReader bool
	// UpdateCheck lets the trainer ask GitHub at start whether a newer
	// release is available.
	UpdateCheck bool
}

// DefaultSettings returns the settings a new learner starts with.
func DefaultSettings() Settings {
	return Settings{
		WPM:         20,
		FlashWPM:    8,
		Tone:        600,
		Volume:      0.4,
		Session:     50,
		PauseMS:     500,
		Colors:      StandardColors,
		Keyer:       keyer.Tap,
		StraightKey: "space",
		DitKey:      "[",
		DahKey:      "]",
		Materials: Materials{
			Listen: drill.Characters, Read: drill.Characters, Flash: drill.Characters, Send: drill.Characters,
		},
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

// SpeedFor returns the character and Farnsworth speeds in skill. Send and
// Flash leave out a Farnsworth speed that is not slower than their own
// character speed.
func (s Settings) SpeedFor(skill drill.Skill) timing.Speed {
	speed := s.Speed()
	switch {
	case skill == drill.Flash:
		speed.WPM = s.FlashWPM
	case skill == drill.Send && s.SendWPM != 0:
		speed.WPM = s.SendWPM
	default:
		return speed
	}
	if speed.FWPM >= speed.WPM {
		speed.FWPM = 0
	}
	return speed
}

// Pause returns the gap after a correct answer.
func (s Settings) Pause() time.Duration {
	return time.Duration(s.PauseMS) * time.Millisecond
}

// AnswerTime returns the time to answer a character in Listen, or 0 for no limit.
func (s Settings) AnswerTime() time.Duration {
	return time.Duration(s.AnswerMS) * time.Millisecond
}

// Validate checks every setting. Its errors name settings by their
// command-line flags, and the callsigns, which have none, as callsign and
// contact.
func (s Settings) Validate() error {
	if _, err := s.Speed().Durations(); err != nil {
		return err
	}
	if _, err := s.SpeedFor(drill.Send).Durations(); err != nil {
		return fmt.Errorf("send-wpm: %w", err)
	}
	if !(s.FlashWPM >= MinFlashWPM && s.FlashWPM <= MaxFlashWPM) {
		return fmt.Errorf("flash-wpm %v, want %d to %d", s.FlashWPM, MinFlashWPM, MaxFlashWPM)
	}
	if !(s.Tone >= MinTone && s.Tone <= MaxTone) {
		return fmt.Errorf("tone %v Hz, want %d to %d", s.Tone, MinTone, MaxTone)
	}
	if !(s.Volume >= 0 && s.Volume <= MaxVolume) {
		return fmt.Errorf("volume %v, want 0 to %d", s.Volume, MaxVolume)
	}
	if !(s.Noise >= 0 && s.Noise <= MaxNoise) {
		return fmt.Errorf("noise %v, want 0 to %d", s.Noise, MaxNoise)
	}
	if s.Session < 1 {
		return fmt.Errorf("session %d, want at least 1", s.Session)
	}
	if s.PauseMS < 0 {
		return fmt.Errorf("pause %v is negative", s.Pause())
	}
	if s.AnswerMS != 0 && s.AnswerTime() < MinAnswerTime {
		return fmt.Errorf("answer-time %v, want 0 for no limit, or at least %v", s.AnswerTime(), MinAnswerTime)
	}
	if _, err := enum.Parse("colors", string(s.Colors), ColorModes); err != nil {
		return err
	}
	if _, err := keyer.ParseKind(string(s.Keyer)); err != nil {
		return err
	}
	for _, b := range []struct{ flag, name string }{{"straight-key", s.StraightKey}, {"dit-key", s.DitKey}, {"dah-key", s.DahKey}} {
		if b.name == "" || reservedKeys[b.name] {
			return &BindingError{flag: b.flag, key: b.name, Reserved: b.name != ""}
		}
	}
	if strings.EqualFold(s.DitKey, s.DahKey) {
		return &BindingError{flag: "dah-key", key: s.DahKey}
	}
	for _, skill := range drill.Skills {
		if _, err := drill.ParseCourse(string(skill), string(*s.Materials.For(skill))); err != nil {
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

// fields returns where s holds each setting but the contacts, under the
// setting's name in the database.
func (s *Settings) fields() map[string]any {
	fields := map[string]any{
		"wpm":           &s.WPM,
		"fwpm":          &s.FWPM,
		"send_wpm":      &s.SendWPM,
		"flash_wpm":     &s.FlashWPM,
		"tone_hz":       &s.Tone,
		"volume":        &s.Volume,
		"noise":         &s.Noise,
		"session":       &s.Session,
		"pause_ms":      &s.PauseMS,
		"answer_ms":     &s.AnswerMS,
		"colors":        &s.Colors,
		"keyer":         &s.Keyer,
		"straight_key":  &s.StraightKey,
		"dit_key":       &s.DitKey,
		"dah_key":       &s.DahKey,
		"free_keying":   &s.FreeKeying,
		"callsign":      &s.Callsign,
		"screen_reader": &s.ScreenReader,
		"update_check":  &s.UpdateCheck,
	}
	for _, skill := range drill.Skills {
		fields["material."+string(skill)] = s.Materials.For(skill)
	}
	return fields
}

// Settings reads the saved settings. A setting with no row takes its default,
// and a name this build does not know stays unread. For a value this build
// refuses it returns ErrSettings with the defaults, but keeps the saved
// callsigns when those are valid, and the screen reader mode, without which a blind
// learner could not hear what went wrong.
func (db *DB) Settings() (Settings, error) {
	s := DefaultSettings()
	fields := s.fields()
	var refused error
	err := db.each("SELECT name, value FROM setting", nil, func(rows *sql.Rows) error {
		var name string
		var value any
		if err := rows.Scan(&name, &value); err != nil {
			return err
		}
		field, ok := fields[name]
		if !ok {
			return nil
		}
		if err := rows.Scan(&name, field); err != nil {
			refused = fmt.Errorf("%s cannot be %v", name, value)
		}
		return nil
	})
	if err == nil {
		err = db.each("SELECT callsign FROM contact ORDER BY position", nil, func(rows *sql.Rows) error {
			var call string
			err := rows.Scan(&call)
			s.Contacts = append(s.Contacts, call)
			return err
		})
	}
	if err != nil {
		return DefaultSettings(), db.fail(err)
	}
	if refused == nil {
		refused = s.Validate()
	}
	if refused == nil {
		return s, nil
	}
	kept := DefaultSettings()
	kept.ScreenReader = s.ScreenReader
	withCalls := kept
	withCalls.Callsign, withCalls.Contacts = s.Callsign, s.Contacts
	if withCalls.Validate() == nil {
		kept = withCalls
	}
	return kept, db.fail(fmt.Errorf("%w: %w", ErrSettings, refused))
}

// SaveSettings saves every setting and the contacts, all of them or none. It
// refuses settings Validate refuses.
func (db *DB) SaveSettings(s Settings) error {
	if err := s.Validate(); err != nil {
		return db.fail(err)
	}
	return db.change(func(tx *sql.Tx) error {
		for name, field := range s.fields() {
			if _, err := tx.Exec("INSERT INTO setting (name, value) VALUES (?, ?) ON CONFLICT DO UPDATE SET value = excluded.value",
				name, field); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("DELETE FROM contact"); err != nil {
			return err
		}
		for i, call := range s.Contacts {
			if _, err := tx.Exec("INSERT INTO contact (position, callsign) VALUES (?, ?)", i+1, call); err != nil {
				return err
			}
		}
		return nil
	})
}

// Materials holds the material each menu row plays.
type Materials struct {
	Listen drill.Material
	Read   drill.Material
	Flash  drill.Material
	Send   drill.Material
}

// For returns the field that holds skill's material, or nil for a skill the
// program lacks.
func (m *Materials) For(skill drill.Skill) *drill.Material {
	switch skill {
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

// Colors names a color mode, one of ColorModes.
type Colors string

// Label returns the mode as the screen shows it.
func (c Colors) Label() string {
	switch c {
	case RedGreenColors:
		return "protanopia and deuteranopia"
	case BlueYellowColors:
		return "tritanopia"
	case TerminalColors:
		return "terminal default"
	}
	return string(c)
}

// BindingError reports a key binding that Validate refuses: one with no
// key, one on a key the drills use (Reserved), or the dah paddle on the dit
// paddle's key, in either case.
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
