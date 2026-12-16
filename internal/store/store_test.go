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
	"github.com/sss7526/morse/internal/koch"
)

func TestLoadMissingFile(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "none.json"))

	require.NoError(t, err)
	assert.Equal(t, Version, f.Version)
	assert.Empty(t, f.Modes)
}

var (
	listen       = drill.Course{Kind: drill.Listen, Material: drill.Characters}
	listenGroups = drill.Course{Kind: drill.Listen, Material: drill.Groups}
	listenWords  = drill.Course{Kind: drill.Listen, Material: drill.Words}
	read         = drill.Course{Kind: drill.Read, Material: drill.Characters}
	send         = drill.Course{Kind: drill.Send, Material: drill.Characters}
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	f, err := Load(path)
	require.NoError(t, err)
	r := f.Record(listen, koch.LCWO)
	r.Course.Level = 5
	r.Course.Recent = []bool{true, false, true}
	r.Stats["K"] = &drill.CharStats{Results: []bool{true, true}, Response: 420 * time.Millisecond}
	f.Record(listenGroups, koch.LCWO).Course.Level = 3
	f.Record(listenWords, koch.LCWO).Course.Recent = []bool{true}
	f.Record(send, koch.LCWO).StraightDit = 98 * time.Millisecond
	rhythm := keyer.Textbook()
	rhythm.Between[1] = keyer.Spread{Mean: 1.9, Var: 0.04, N: 12}
	f.Record(send, koch.LCWO).Rhythms = map[keyer.Kind]keyer.Rhythm{keyer.Straight: rhythm}

	require.NoError(t, Save(path, f))
	loaded, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, f, loaded)
	assert.Same(t, loaded.Modes["listen"], loaded.Record(listen, koch.LCWO))
	assert.Equal(t, 3, loaded.Modes["listen:groups"].Course.Level)
	assert.Equal(t, 8, loaded.Modes["listen:words"].Course.Level)
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files left behind")
}

func TestRecordCreatesPerCourse(t *testing.T) {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}

	chars := f.Record(listen, koch.LCWO)
	groups := f.Record(listenGroups, koch.LCWO)
	other := f.Record(read, koch.LCWO)

	assert.NotSame(t, chars, groups)
	assert.NotSame(t, chars, other)
	assert.Equal(t, koch.StartLevel, groups.Course.Level)
	assert.ElementsMatch(t, []string{"listen", "listen:groups", "read"}, keys(f))
}

func TestRecordStartsAMaterialAtItsLevel(t *testing.T) {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}

	words := f.Record(listenWords, koch.LCWO)

	assert.Equal(t, koch.Progress{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, words.Course)
	assert.Same(t, words, f.Modes["listen:words"])
}

func TestFindLeavesTheFileAlone(t *testing.T) {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}

	assert.Nil(t, f.Find(listenGroups))
	assert.Empty(t, f.Modes)
	r := f.Record(listenGroups, koch.LCWO)
	assert.Same(t, r, f.Find(listenGroups))
}

func TestLoadReadsAFileWithoutMaterials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	content := `{"version": 1, "modes": {"listen": {"course": {"order": "KMU", "level": 3}}, "send": {"course": {"order": "KMU", "level": 2}}}}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, 3, f.Record(listen, koch.LCWO).Course.Level)
	assert.Nil(t, f.Find(listenGroups))
}

func TestLoadRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":         `{`,
		"no version":       `{"modes": {}}`,
		"null record":      `{"version": 1, "modes": {"listen": null}}`,
		"bad level":        `{"version": 1, "modes": {"listen": {"course": {"order": "KMU", "level": 9}}}}`,
		"bad order":        `{"version": 1, "modes": {"listen": {"course": {"order": "K#", "level": 2}}}}`,
		"bad rhythm":       `{"version": 1, "modes": {"send": {"course": {"order": "KMU", "level": 2}, "rhythms": {"straight": {"dah": 0}}}}}`,
		"unknown mode":     `{"version": 1, "modes": {"copy": {"course": {"order": "KMU", "level": 2}}}}`,
		"unknown material": `{"version": 1, "modes": {"listen:poetry": {"course": {"order": "KMU", "level": 2}}}}`,
		"characters key":   `{"version": 1, "modes": {"listen:characters": {"course": {"order": "KMU", "level": 2}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "progress.json")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

			_, err := Load(path)

			assert.Error(t, err)
		})
	}
}

func TestLoadExtendsTheCharacterOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	content := `{"version": 1, "modes": {
		"listen": {"course": {"order": "` + koch.LCWO + `", "level": 41, "recent": [true, false]}, "stats": {"X": {"results": [true]}}},
		"listen:groups": {"course": {"order": "` + koch.LCWO + `", "level": 41}}}}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, Version, f.Version)
	chars := f.Find(listen)
	assert.Equal(t, koch.Progress{Order: koch.LCWO + koch.Prosigns, Level: 41, Recent: []bool{true, false}}, chars.Course)
	assert.Equal(t, []bool{true}, chars.Stats["X"].Results)
	assert.Equal(t, koch.LCWO, f.Find(listenGroups).Course.Order)

	require.NoError(t, Save(path, f))
	saved, err := os.ReadFile(path) // #nosec G304 -- a path under the test's own temporary directory.
	require.NoError(t, err)
	assert.Contains(t, string(saved), `"version": 2`)
	reloaded, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, f, reloaded)
}

func TestLoadRejectsANewerFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 3, "modes": {}}`), 0o600))

	_, err := Load(path)

	require.ErrorContains(t, err, "format version 3, want 1 to 2")
}

func TestLoadFillsMissingMaps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"version": 1, "modes": {"read": {"course": {"order": "KMU", "level": 2}}}}`), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.NotNil(t, f.Modes["read"].Stats)
}

func everyCourse() *File {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}
	for _, c := range []drill.Course{listen, listenGroups, read, send} {
		f.Record(c, koch.LCWO)
	}
	return f
}

func TestResetClearsEveryCourseOfASkill(t *testing.T) {
	f := everyCourse()

	f.Reset(drill.Send, drill.Listen)

	assert.Equal(t, []string{"read"}, keys(f))
}

func TestResetCourseClearsOneCourse(t *testing.T) {
	f := everyCourse()

	f.ResetCourse(listenGroups)
	assert.ElementsMatch(t, []string{"listen", "read", "send"}, keys(f))

	f.ResetCourse(listen)
	assert.ElementsMatch(t, []string{"read", "send"}, keys(f))
}

func TestResetClearsAll(t *testing.T) {
	f := everyCourse()

	f.Reset()

	assert.Empty(t, f.Modes)
	assert.NotNil(t, f.Modes, "a reset file still takes new records")
}

func keys(f *File) []string {
	var out []string
	for k := range f.Modes {
		out = append(out, k)
	}
	return out
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config-home")
	t.Setenv("HOME", "/tmp/home")

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, "progress.json", filepath.Base(path))
	assert.Equal(t, "morse", filepath.Base(filepath.Dir(path)))
}
