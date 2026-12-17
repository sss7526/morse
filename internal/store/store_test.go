package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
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
	listen         = drill.Course{Kind: drill.Listen, Material: drill.Characters}
	listenGroups   = drill.Course{Kind: drill.Listen, Material: drill.Groups}
	listenWords    = drill.Course{Kind: drill.Listen, Material: drill.Words}
	listenProsigns = drill.Course{Kind: drill.Listen, Material: drill.Prosigns}
	read           = drill.Course{Kind: drill.Read, Material: drill.Characters}
	send           = drill.Course{Kind: drill.Send, Material: drill.Characters}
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
	prosigns := f.Record(listenProsigns, koch.LCWO)
	prosigns.Course.Level = 4
	prosigns.Stats[string(code.SK)] = &drill.CharStats{Results: []bool{false}}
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
	assert.Equal(t, koch.Prosigns, loaded.Modes["listen:prosigns"].Course.Order)
	assert.Contains(t, loaded.Modes["listen:prosigns"].Stats, string(code.SK))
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

func TestLoadMovesReadGroupsToFlash(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	content := `{"version": 1, "modes": {
		"read": {"course": {"order": "KMU", "level": 3}},
		"read:groups": {"course": {"order": "KMU", "level": 2, "recent": [true, false]}, "stats": {"K": {"results": [true], "response": 0}}}}}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.NotContains(t, f.Modes, "read:groups")
	moved := f.Find(drill.Course{Kind: drill.Flash, Material: drill.Groups})
	require.NotNil(t, moved)
	assert.Equal(t, koch.Progress{Order: "KMU", Level: 2, Recent: []bool{true, false}}, moved.Course)
	assert.Equal(t, map[string]*drill.CharStats{"K": {Results: []bool{true}}}, moved.Stats)
	assert.Equal(t, 3, f.Find(read).Course.Level, "Read keeps its characters")
	assert.Nil(t, f.Find(drill.Course{Kind: drill.Flash, Material: drill.Characters}), "Flash characters start fresh")

	require.NoError(t, Save(path, f))
	saved, err := os.ReadFile(path) // #nosec G304 -- the path is the test's own temporary file.
	require.NoError(t, err)
	assert.Contains(t, string(saved), `"flash:groups"`)
	assert.NotContains(t, string(saved), `"read:groups"`)
}

func TestLoadNamesTheFilesOwnKey(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 1, "modes": {"read:groups": null}}`:                                     `mode "read:groups" has no record`,
		`{"version": 1, "modes": {"read:groups": {"course": {"order": "KMU", "level": 9}}}}`: `mode "read:groups": koch: invalid progress`,
	} {
		path := filepath.Join(t.TempDir(), "progress.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		_, err := Load(path)

		assert.ErrorContains(t, err, want, content)
	}
}

func TestLoadKeepsBothGroupCourses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	content := `{"version": 1, "modes": {
		"read:groups": {"course": {"order": "KMU", "level": 2}},
		"flash:groups": {"course": {"order": "KMU", "level": 3}}}}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, 2, f.Modes["read:groups"].Course.Level)
	assert.Equal(t, 3, f.Modes["flash:groups"].Course.Level)
}

func TestLoadRejectsANewerOrMissingFormat(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 2, "modes": {}}`: "format version 2, want 1",
		`{"modes": {}}`:               "format version 0, want 1",
	} {
		path := filepath.Join(t.TempDir(), "progress.json")
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

		_, err := Load(path)

		assert.ErrorContains(t, err, want, content)
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":    `{`,
		"null record": `{"version": 1, "modes": {"listen": null}}`,
		"bad level":   `{"version": 1, "modes": {"listen": {"course": {"order": "KMU", "level": 9}}}}`,
		"bad order":   `{"version": 1, "modes": {"listen": {"course": {"order": "K#", "level": 2}}}}`,
		"bad rhythm":  `{"version": 1, "modes": {"send": {"course": {"order": "KMU", "level": 2}, "rhythms": {"straight": {"dah": 0}}}}}`,
		"zero dah variance": `{"version": 1, "modes": {"send": {"course": {"order": "KMU", "level": 2}, "rhythms": {"straight": {"dah": 3, "dah_var": 0,
			"inside": [{"mean": 0, "var": 0.05}, {"mean": 0, "var": 0.05}], "between": [{"mean": 1.1, "var": 0.09}, {"mean": 1.1, "var": 0.09}]}}}}}`,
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

func TestLoadReadsARhythmWithoutDahVar(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.json")
	content := `{"version": 1, "modes": {"send": {"course": {"order": "KMU", "level": 2}, "rhythms": {"straight": {"dah": 3.14,
		"inside": [{"mean": 0, "var": 0.05, "n": 9}, {"mean": 0, "var": 0.05, "n": 7}],
		"between": [{"mean": 1.1, "var": 0.09, "n": 0}, {"mean": 1.1, "var": 0.09, "n": 0}]}}}}}`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	f, err := Load(path)

	require.NoError(t, err)
	rhythm := f.Modes["send"].Rhythms[keyer.Straight]
	assert.InDelta(t, 3.14, rhythm.Dah, 0)
	assert.InDelta(t, keyer.Textbook().DahVar, rhythm.DahVar, 0)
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
