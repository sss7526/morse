package store

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/configfile"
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

func TestSettingsValidateReturnsABindingError(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*Settings)
		want   BindingError
	}{
		"empty":    {func(s *Settings) { s.StraightKey = "" }, BindingError{flag: "straight-key"}},
		"reserved": {func(s *Settings) { s.DitKey = "tab" }, BindingError{flag: "dit-key", key: "tab", Reserved: true}},
		"clash":    {func(s *Settings) { s.DahKey = s.DitKey }, BindingError{flag: "dah-key", key: DefaultSettings().DitKey}},
	} {
		t.Run(name, func(t *testing.T) {
			s := DefaultSettings()
			tc.change(&s)
			var got *BindingError
			require.ErrorAs(t, s.Validate(), &got)
			assert.Equal(t, tc.want, *got)
			assert.Equal(t, name == "clash", got.Clash())
		})
	}
}

func TestSettingsValidateRefusesAMaterialTheModeLacks(t *testing.T) {
	s := DefaultSettings()
	s.Materials.Read = drill.Groups
	require.EqualError(t, s.Validate(), "drill: read has no groups course; want characters")

	s = DefaultSettings()
	s.Materials.Flash = drill.Words
	require.EqualError(t, s.Validate(), "drill: flash has no words course; want characters or groups")

	s = DefaultSettings()
	s.Materials = Materials{Listen: drill.Abbreviations, Read: drill.Characters, Flash: drill.Groups, Send: drill.MyCalls}
	require.NoError(t, s.Validate())
}

func TestSettingsValidate(t *testing.T) {
	for name, change := range map[string]func(*Settings){
		"zero wpm":            func(s *Settings) { s.WPM = 0 },
		"farnsworth too fast": func(s *Settings) { s.FWPM = 25 },
		"tone too low":        func(s *Settings) { s.Tone = MinTone - 1 },
		"tone too high":       func(s *Settings) { s.Tone = MaxTone + 1 },
		"volume above 1":      func(s *Settings) { s.Volume = 1.1 },
		"zero session":        func(s *Settings) { s.Session = 0 },
		"negative pause":      func(s *Settings) { s.PauseMS = -1 },
		"unknown keyer":       func(s *Settings) { s.Keyer = "bug" },
		"empty binding":       func(s *Settings) { s.StraightKey = "" },
		"reserved binding":    func(s *Settings) { s.DitKey = "esc" },
		"same paddles":        func(s *Settings) { s.DahKey = s.DitKey },
		"unknown material":    func(s *Settings) { s.Materials.Send = "phrases" },
	} {
		s := DefaultSettings()
		change(&s)
		require.Error(t, s.Validate(), name)
	}
	for _, k := range drill.Kinds {
		s := DefaultSettings()
		*s.Materials.For(k) = "poetry"
		assert.EqualError(t, s.Validate(), `drill: unknown material "poetry", want characters, groups, prosigns, words, callsigns, mycalls, qcodes or abbreviations`, k)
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

func TestMaterialsFor(t *testing.T) {
	var m Materials
	for i, k := range drill.Kinds {
		*m.For(k) = drill.Material(fmt.Sprint(i))
	}
	assert.Equal(t, Materials{Listen: "0", Read: "1", Flash: "2", Send: "3"}, m)
	assert.Nil(t, m.For("copy"))
}

func TestBindingErrorText(t *testing.T) {
	require.EqualError(t, &BindingError{flag: "straight-key"}, "-straight-key is empty")
	require.EqualError(t, &BindingError{flag: "dit-key", key: "tab", Reserved: true}, `-dit-key "tab": the drills use tab`)
	require.EqualError(t, &BindingError{flag: "dah-key", key: "x"}, `-dit-key and -dah-key are both "x"`)
}

func TestDefaultSettingsPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	require.NoError(t, err)

	path, err := DefaultSettingsPath()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config, "morse", "settings.json"), path)
}

func TestLoadSettingsMissingFile(t *testing.T) {
	s, warnings, err := LoadSettings(filepath.Join(t.TempDir(), "none.json"))
	require.NoError(t, err)
	assert.Equal(t, DefaultSettings(), s)
	assert.Empty(t, warnings)
}

func TestLoadSettingsFillsMissingFields(t *testing.T) {
	path := writeFile(t, `{"version": 1, "wpm": 25}`)

	s, warnings, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Empty(t, warnings)
	want := DefaultSettings()
	want.WPM = 25
	assert.Equal(t, want, s)
	assert.True(t, s.UpdateCheck, "a file from before the update check loads with it on")
}

// FuzzUnknownAgreesWithRead checks configfile.Unknown against
// encoding/json's own refusal of the members Read leaves out of Settings.
func FuzzUnknownAgreesWithRead(f *testing.F) {
	for _, seed := range []string{
		`{"version": 1, "wpm": 25}`,
		`{"version": 1, "updatecheck": false}`,
		`{"Update_Check": false, "update-check": true}`,
		`{"materials": {"Listen": "groups", "lisen": "words"}}`,
		`{"WPM": 20, "wpm": 25, "contacts": ["K2ABC"], "x": null}`,
		`{"": 1}`,
		`{"a.b": {"c": 1}}`,
		`null`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if json.Unmarshal(data, new(Settings)) != nil {
			return
		}
		path := filepath.Join(t.TempDir(), "s.json")
		require.NoError(t, os.WriteFile(path, data, 0o600))
		strict := json.NewDecoder(bytes.NewReader(data))
		strict.DisallowUnknownFields()

		name, found := configfile.Unknown[Settings](path)
		strictErr := strict.Decode(new(Settings))

		if !found {
			require.NoError(t, strictErr)
			return
		}
		require.Error(t, strictErr)
		quoted, ok := strings.CutPrefix(strictErr.Error(), "json: unknown field ")
		require.True(t, ok, strictErr.Error())
		member, err := strconv.Unquote(quoted)
		require.NoError(t, err)
		assert.Regexp(t, `(^|\.)`+regexp.QuoteMeta(member)+`$`, name)
	})
}

func TestLoadSettingsReadsMaterials(t *testing.T) {
	path := writeFile(t, `{"version": 1, "materials": {"listen": "groups"}}`)

	s, _, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Equal(t, Materials{Listen: drill.Groups}, s.Materials, "rows the file leaves out stay empty")
}

func TestLoadSettingsWarnsOfAnUnknownSetting(t *testing.T) {
	path := writeFile(t, `{"version": 1, "WPM": 25, "updatecheck": false}`)

	s, warnings, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Equal(t, []string{path + `: unknown setting "updatecheck", ignored`}, warnings)
	assert.True(t, s.UpdateCheck, "the unknown setting changes nothing")
	assert.InDelta(t, 25, s.WPM, 0, "a name differing only by case is known")
}

func TestLoadSettingsWarnsAlongsideAnError(t *testing.T) {
	for name, content := range map[string]string{
		"misspelled version": `{"versoin": 1}`,
		"invalid speed":      `{"version": 1, "wmp": 30, "fwpm": 25}`,
	} {
		path := writeFile(t, content)

		_, warnings, err := LoadSettings(path)

		require.Error(t, err, name)
		assert.Len(t, warnings, 1, name)
	}
}

func TestLoadSettingsRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":      `{`,
		"wrong version": `{"version": 2}`,
		"no version":    `{"wpm": 20}`,
		"bad value":     `{"version": 1, "volume": 2}`,
		"bad material":  `{"version": 1, "materials": {"read": "poetry"}}`,
		"unoffered":     `{"version": 1, "materials": {"read": "groups"}}`,
		"bad contact":   `{"version": 1, "contacts": ["k2abc"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)
			_, warnings, err := LoadSettings(path)
			require.Error(t, err)
			assert.Empty(t, warnings)
			assert.Contains(t, err.Error(), path)
		})
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	s := DefaultSettings()
	s.WPM, s.FWPM, s.Tone, s.Keyer, s.DitKey = 25, 15, 700, keyer.IambicB, "z"
	s.Materials.Listen, s.Materials.Flash = drill.Groups, drill.Characters
	s.Callsign, s.Contacts = "W1XYZ", []string{"K2ABC", "VE3/N3DEF/P"}
	s.UpdateCheck = false

	require.NoError(t, SaveSettings(path, s))
	got, warnings, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Equal(t, s, got)
	assert.Empty(t, warnings, "a saved file holds no setting the build does not know")
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary file left behind")
}

func TestSaveSettingsRefusesWhatLoadSettingsRefuses(t *testing.T) {
	for name, edit := range map[string]func(*Settings){
		"another format":  func(s *Settings) { s.Version = SettingsVersion + 1 },
		"no version":      func(s *Settings) { s.Version = 0 },
		"a tone too high": func(s *Settings) { s.Tone = MaxTone + 1 },
		"a reserved key":  func(s *Settings) { s.DitKey = "tab" },
		"one key twice":   func(s *Settings) { s.DahKey = s.DitKey },
		"a contact twice": func(s *Settings) { s.Contacts = []string{"K2ABC", "K2ABC"} },
	} {
		s := DefaultSettings()
		edit(&s)
		path := filepath.Join(t.TempDir(), "settings.json")

		saveErr := SaveSettings(path, s)

		require.Error(t, saveErr, name)
		assert.NoFileExists(t, path, name)
		require.NoError(t, configfile.Write(path, s))
		_, _, loadErr := LoadSettings(path)
		require.Error(t, loadErr, name)
		assert.Equal(t, loadErr.Error(), saveErr.Error(), "%s: SaveSettings refuses with LoadSettings' error", name)
	}
}
