package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestLoadSettingsMissingFile(t *testing.T) {
	s, err := LoadSettings(filepath.Join(t.TempDir(), "none.json"))
	require.NoError(t, err)
	assert.Equal(t, DefaultSettings(), s)
}

func TestSettingsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	s := DefaultSettings()
	s.WPM, s.FWPM, s.Tone, s.Keyer, s.DitKey = 25, 15, 700, keyer.IambicB, "z"
	s.Materials.Listen, s.Materials.Flash = drill.Groups, drill.Characters

	require.NoError(t, SaveSettings(path, s))
	got, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Equal(t, s, got)
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary file left behind")
}

func TestLoadSettingsFillsMissingFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 1, "wpm": 25}`), 0o600))

	s, err := LoadSettings(path)

	require.NoError(t, err)
	want := DefaultSettings()
	want.WPM = 25
	assert.Equal(t, want, s)
}

func TestLoadSettingsReadsMaterials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 1, "materials": {"listen": "groups"}}`), 0o600))

	s, err := LoadSettings(path)

	require.NoError(t, err)
	assert.Equal(t, Materials{Listen: drill.Groups}, s.Materials, "rows the file leaves out stay empty")
}

func TestLoadSettingsRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":      `{`,
		"wrong version": `{"version": 2}`,
		"no version":    `{"wpm": 20}`,
		"bad value":     `{"version": 1, "volume": 2}`,
		"bad material":  `{"version": 1, "materials": {"read": "poetry"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
			_, err := LoadSettings(path)
			require.Error(t, err)
			assert.Contains(t, err.Error(), path)
		})
	}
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
		assert.Error(t, s.Validate(), name)
	}
}

func TestDefaultSettingsPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/config")
	path, err := DefaultSettingsPath()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/config", "morse", "settings.json"), path)
}
