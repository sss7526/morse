package store

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/timing"
)

func TestDefaultSettingsAreValid(t *testing.T) {
	s := DefaultSettings()
	require.NoError(t, s.Validate())
	assert.Equal(t, timing.Speed{WPM: 20}, s.Speed())
	assert.Equal(t, 500*time.Millisecond, s.Pause())
}

func TestSettingsCalls(t *testing.T) {
	s := DefaultSettings()
	s.Callsign, s.Contacts = "W1XYZ", []string{"K2ABC"}
	assert.Equal(t, content.CallList{Own: "W1XYZ", Contacts: []string{"K2ABC"}}, s.Calls())
}

func TestSpeedFor(t *testing.T) {
	for _, tc := range []struct {
		name            string
		wpm, fwpm, send float64
		inSend          timing.Speed
	}{
		{"follows the character speed", 25, 12, 0, timing.Speed{WPM: 25, FWPM: 12}},
		{"has its own", 25, 0, 15, timing.Speed{WPM: 15}},
		{"keeps a slower Farnsworth", 25, 12, 15, timing.Speed{WPM: 15, FWPM: 12}},
		{"drops an equal Farnsworth", 25, 15, 15, timing.Speed{WPM: 15}},
		{"drops a faster Farnsworth", 25, 18, 15, timing.Speed{WPM: 15}},
		{"can be the faster", 15, 0, 20, timing.Speed{WPM: 20}},
	} {
		s := DefaultSettings()
		s.WPM, s.FWPM, s.SendWPM = tc.wpm, tc.fwpm, tc.send

		require.NoError(t, s.Validate(), tc.name)
		assert.Equal(t, tc.inSend, s.SpeedFor(drill.Send), tc.name)
		for _, skill := range []drill.Skill{drill.Listen, drill.Read} {
			assert.Equal(t, s.Speed(), s.SpeedFor(skill), "%s: %s", tc.name, skill)
		}
	}
}

func TestSpeedForFlash(t *testing.T) {
	s := DefaultSettings()
	assert.Equal(t, timing.Speed{WPM: 8}, s.SpeedFor(drill.Flash), "Flash leaves the character speed to the ear")

	s.WPM, s.FWPM, s.SendWPM, s.FlashWPM = 25, 6, 15, 10
	assert.Equal(t, timing.Speed{WPM: 10, FWPM: 6}, s.SpeedFor(drill.Flash))
	s.FWPM = 10
	assert.Equal(t, timing.Speed{WPM: 10}, s.SpeedFor(drill.Flash), "a Farnsworth speed no slower has no effect")
	s.WPM, s.FWPM = 5, 0
	assert.Equal(t, timing.Speed{WPM: 10}, s.SpeedFor(drill.Flash), "Flash can be the faster")
}

func TestSettingsValidateBoundsTheFlashSpeed(t *testing.T) {
	s := DefaultSettings()
	for wpm, want := range map[float64]string{
		MinFlashWPM: "", MaxFlashWPM: "",
		3.9: "flash-wpm 3.9, want 4 to 15", 16: "flash-wpm 16, want 4 to 15", 0: "flash-wpm 0, want 4 to 15",
	} {
		s.FlashWPM = wpm
		if want == "" {
			require.NoError(t, s.Validate(), "%v", wpm)
		} else {
			require.EqualError(t, s.Validate(), want)
		}
	}
	s.FlashWPM = math.NaN()
	require.Error(t, s.Validate())
}

func TestSettingsValidateNamesTheColorModes(t *testing.T) {
	s := DefaultSettings()
	for _, mode := range ColorModes {
		s.Colors = mode
		require.NoError(t, s.Validate(), mode)
	}
	s.Colors = "pink"
	require.EqualError(t, s.Validate(), `unknown colors "pink", want standard, red-green, blue-yellow or terminal`)
}

func TestSettingsValidateReturnsABindingError(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Settings)
		want   BindingError
	}{
		"empty":             {func(s *Settings) { s.StraightKey = "" }, BindingError{flag: "straight-key"}},
		"reserved":          {func(s *Settings) { s.DitKey = "tab" }, BindingError{flag: "dit-key", key: "tab", Reserved: true}},
		"clash":             {func(s *Settings) { s.DahKey = s.DitKey }, BindingError{flag: "dah-key", key: DefaultSettings().DitKey}},
		"clash in capitals": {func(s *Settings) { s.DitKey, s.DahKey = "z", "Z" }, BindingError{flag: "dah-key", key: "Z"}},
	} {
		t.Run(name, func(t *testing.T) {
			s := DefaultSettings()
			tc.change(&s)
			var got *BindingError
			require.ErrorAs(t, s.Validate(), &got)
			assert.Equal(t, tc.want, *got)
			assert.Equal(t, strings.HasPrefix(name, "clash"), got.Clash())
		})
	}
}

func TestSettingsValidateRefusesAMaterialTheSkillLacks(t *testing.T) {
	s := DefaultSettings()
	s.Materials.Read = drill.Groups
	require.EqualError(t, s.Validate(), "drill: read has no groups course; want characters")

	s = DefaultSettings()
	s.Materials.Flash = drill.Phrases
	require.EqualError(t, s.Validate(), "drill: flash has no phrases course; want characters, groups, prosigns, words or callsigns")

	s = DefaultSettings()
	s.Materials = Materials{Listen: drill.Abbreviations, Read: drill.Characters, Flash: drill.Groups, Send: drill.MyCalls}
	require.NoError(t, s.Validate())
}

func TestSettingsValidate(t *testing.T) {
	for name, change := range map[string]func(*Settings){
		"zero wpm":            func(s *Settings) { s.WPM = 0 },
		"negative send wpm":   func(s *Settings) { s.SendWPM = -1 },
		"farnsworth too fast": func(s *Settings) { s.FWPM = 25 },
		"tone too low":        func(s *Settings) { s.Tone = MinTone - 1 },
		"tone too high":       func(s *Settings) { s.Tone = MaxTone + 1 },
		"volume above 1":      func(s *Settings) { s.Volume = 1.1 },
		"negative noise":      func(s *Settings) { s.Noise = -0.1 },
		"noise above 2":       func(s *Settings) { s.Noise = 2.1 },
		"noise no number":     func(s *Settings) { s.Noise = math.NaN() },
		"zero session":        func(s *Settings) { s.Session = 0 },
		"negative pause":      func(s *Settings) { s.PauseMS = -1 },
		"negative answer":     func(s *Settings) { s.AnswerMS = -1 },
		"answer too short":    func(s *Settings) { s.AnswerMS = 499 },
		"unknown colors":      func(s *Settings) { s.Colors = "pink" },
		"unknown keyer":       func(s *Settings) { s.Keyer = "bug" },
		"empty binding":       func(s *Settings) { s.StraightKey = "" },
		"reserved binding":    func(s *Settings) { s.DitKey = "esc" },
		"same paddles":        func(s *Settings) { s.DahKey = s.DitKey },
		"unknown material":    func(s *Settings) { s.Materials.Send = "poems" },
	} {
		s := DefaultSettings()
		change(&s)
		require.Error(t, s.Validate(), name)
	}
	for _, skill := range drill.Skills {
		s := DefaultSettings()
		*s.Materials.For(skill) = "poetry"
		assert.EqualError(t, s.Validate(), `drill: unknown material "poetry", want characters, groups, prosigns, words, callsigns, mycalls, qcodes, abbreviations or phrases`, skill)
	}
}

func TestSettingsValidateTakesEveryAnswerTimeOffered(t *testing.T) {
	for _, d := range append([]time.Duration{MinAnswerTime, time.Minute}, AnswerTimes...) {
		s := DefaultSettings()
		s.AnswerMS = int(d.Milliseconds())
		require.NoError(t, s.Validate(), d)
		assert.Equal(t, d, s.AnswerTime())
	}
}

func TestSettingsValidateCallsigns(t *testing.T) {
	tooMany := make([]string, MaxContacts+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("K%dA", i)
	}
	for want, change := range map[string]func(*Settings){
		"callsign: W1/: a / needs a letter or digit on each side": func(s *Settings) { s.Callsign = "W1/" },
		`callsign "w1xyz": write it as W1XYZ`:                     func(s *Settings) { s.Callsign = "w1xyz" },
		`contact "k2abc": write it as K2ABC`:                      func(s *Settings) { s.Contacts = []string{"k2abc"} },
		"contact: callsign is empty":                              func(s *Settings) { s.Contacts = []string{""} },
		"101 contacts, want at most 100":                          func(s *Settings) { s.Contacts = tooMany },
		"contact K2ABC appears twice":                             func(s *Settings) { s.Contacts = []string{"K2ABC", "N3DEF", "K2ABC"} },
		"contact W1XYZ is your own callsign":                      func(s *Settings) { s.Callsign, s.Contacts = "W1XYZ", []string{"W1XYZ"} },
	} {
		s := DefaultSettings()
		change(&s)
		assert.EqualError(t, s.Validate(), want)
	}
}

func TestSettingsValidateAcceptsCallsigns(t *testing.T) {
	s := DefaultSettings()
	s.Callsign = "W1XYZ"
	s.Contacts = make([]string, MaxContacts)
	for i := range s.Contacts {
		s.Contacts[i] = fmt.Sprintf("K%dA", i)
	}
	assert.NoError(t, s.Validate())
}

func TestSaveThenLoadSettings(t *testing.T) {
	db := newDB(t)
	first := DefaultSettings()
	first.Contacts = []string{"N3DEF", "K2ABC", "W1XYZ"}
	require.NoError(t, db.SaveSettings(first))
	want := Settings{
		WPM: 25.5, FWPM: 15, SendWPM: 12.5, FlashWPM: 6.5, Tone: 700, Volume: 0.25, Noise: 0.75, Session: 30, PauseMS: 250, AnswerMS: 1500,
		Colors: BlueYellowColors, Keyer: keyer.IambicB, StraightKey: "x", DitKey: "z", DahKey: "c",
		Materials:  Materials{Listen: drill.Groups, Read: drill.Characters, Flash: drill.Groups, Send: drill.QCodes},
		FreeKeying: true,
		Callsign:   "W1XYZ", Contacts: []string{"VE3/N3DEF/P", "K2ABC"},
	}

	require.NoError(t, db.SaveSettings(want))
	got, err := db.Settings()

	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestSettingsNameEveryField(t *testing.T) {
	var s Settings
	named := map[any]bool{}
	for _, field := range s.fields() {
		named[field] = true
	}
	var walk func(v reflect.Value, name string)
	walk = func(v reflect.Value, name string) {
		for i := range v.NumField() {
			field, name := v.Field(i), name+v.Type().Field(i).Name
			switch {
			case name == "Contacts": // The contacts have a table of their own.
			case field.Kind() == reflect.Struct:
				walk(field, name+".")
			default:
				assert.True(t, named[field.Addr().Interface()], "%s has no name in the database", name)
			}
		}
	}
	walk(reflect.ValueOf(&s).Elem(), "")
}

func TestSettingsTakeDefaults(t *testing.T) {
	db := newDB(t)
	s, err := db.Settings()
	require.NoError(t, err)
	assert.Equal(t, DefaultSettings(), s, "a new database")

	exec(t, db, "INSERT INTO setting (name, value) VALUES ('wpm', 25), ('color', 'red')")
	s, err = db.Settings()

	require.NoError(t, err)
	want := DefaultSettings()
	want.WPM = 25
	assert.Equal(t, want, s)
	require.NoError(t, db.SaveSettings(s))
	assert.Equal(t, 1, count(t, db, "setting WHERE name = 'color'"), "a name another build knows stays")
}

func TestSettingsRefuseBadValues(t *testing.T) {
	for statement, want := range map[string]string{
		"INSERT INTO setting VALUES ('wpm', 'fast')":             "wpm",
		"INSERT INTO setting VALUES ('session', 7.5)":            "session",
		"INSERT INTO setting VALUES ('volume', 2)":               "volume 2, want 0 to 1",
		"INSERT INTO setting VALUES ('material.read', 'groups')": "read has no groups course",
		"INSERT INTO contact VALUES (1, 'k2abc')":                "write it as K2ABC",
	} {
		db := newDB(t)
		exec(t, db, statement)

		s, err := db.Settings()

		require.ErrorIs(t, err, ErrSettings, statement)
		require.ErrorContains(t, err, want, statement)
		assert.Equal(t, DefaultSettings(), s, statement)
	}
}

func TestRefusedSettingsKeepTheCallsigns(t *testing.T) {
	db := newDB(t)
	saved := DefaultSettings()
	saved.WPM, saved.Callsign, saved.Contacts = 25, "W1XYZ", []string{"N3DEF", "K2ABC"}
	require.NoError(t, db.SaveSettings(saved))
	want := saved
	want.WPM = DefaultSettings().WPM

	for _, value := range []string{"'fast'", "-1"} {
		exec(t, db, "UPDATE setting SET value = "+value+" WHERE name = 'wpm'")

		s, err := db.Settings()

		require.ErrorIs(t, err, ErrSettings, value)
		assert.Equal(t, want, s, value)
	}
}

func TestRefusedSettingsKeepTheScreenReaderMode(t *testing.T) {
	db := newDB(t)
	saved := DefaultSettings()
	saved.ScreenReader, saved.Callsign = true, "W1XYZ"
	require.NoError(t, db.SaveSettings(saved))
	exec(t, db, "UPDATE setting SET value = 'pink' WHERE name = 'colors'")

	s, err := db.Settings()
	require.ErrorIs(t, err, ErrSettings)
	assert.Equal(t, saved, s)

	exec(t, db, "UPDATE setting SET value = '?' WHERE name = 'callsign'")
	s, err = db.Settings()
	require.ErrorIs(t, err, ErrSettings)
	assert.True(t, s.ScreenReader)
	assert.Empty(t, s.Callsign)
}

func TestSaveSettingsRefusesWhatValidateRefuses(t *testing.T) {
	db := newDB(t)
	s := DefaultSettings()
	s.Tone = MaxTone + 1

	require.ErrorContains(t, db.SaveSettings(s), "tone 3001 Hz")

	assert.Zero(t, count(t, db, "setting"))
}

func TestMaterialsFor(t *testing.T) {
	var m Materials
	for i, skill := range drill.Skills {
		*m.For(skill) = drill.Material(fmt.Sprint(i))
	}
	assert.Equal(t, Materials{Listen: "0", Read: "1", Flash: "2", Send: "3"}, m)
	assert.Nil(t, m.For("copy"))
}

func TestBindingErrorText(t *testing.T) {
	require.EqualError(t, &BindingError{flag: "straight-key"}, "-straight-key is empty")
	require.EqualError(t, &BindingError{flag: "dit-key", key: "tab", Reserved: true}, `-dit-key "tab": the drills use tab`)
	require.EqualError(t, &BindingError{flag: "dah-key", key: "x"}, `-dit-key and -dah-key are both "x"`)
}
