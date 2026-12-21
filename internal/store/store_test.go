package store

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/configfile"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

func everyCourse() *File {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}
	for _, c := range []drill.Course{listen, listenGroups, read, send} {
		f.Record(c)
	}
	return f
}

func TestProfileStartsOnce(t *testing.T) {
	f := everyCourse()
	require.Nil(t, f.Keying)

	p := f.Profile()

	assert.Equal(t, &keyer.Profile{}, p)
	assert.Same(t, p, f.Keying)
	assert.Same(t, p, f.Profile())
}

func TestRecordCreatesPerCourse(t *testing.T) {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}

	chars := f.Record(listen)
	groups := f.Record(listenGroups)
	other := f.Record(read)

	assert.NotSame(t, chars, groups)
	assert.NotSame(t, chars, other)
	assert.Equal(t, koch.StartLevel, groups.Course.Level)
	assert.ElementsMatch(t, []string{"listen", "listen:groups", "read"}, slices.Collect(maps.Keys(f.Modes)))
}

func TestRecordStartsAMaterialAtItsLevel(t *testing.T) {
	f := &File{Version: Version, Modes: map[string]*drill.Record{}}

	words := f.Record(listenWords)

	assert.Equal(t, koch.Progress{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, words.Course)
	assert.Same(t, words, f.Modes["listen:words"])
}

func TestCourseAddsNoRecord(t *testing.T) {
	f := emptyFile()

	assert.Equal(t, koch.NewProgress(koch.Order), f.Course(listen))
	assert.Equal(t, koch.Progress{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, f.Course(listenWords))
	assert.Empty(t, f.Modes)

	f.Record(listenWords).Course.Level = 9
	assert.Equal(t, 9, f.Course(listenWords).Level)
}

func TestStartedNeedsAnAnswer(t *testing.T) {
	f := emptyFile()
	assert.False(t, f.Started(listen), "a new course")

	s, err := f.Start(listen, DefaultSettings(), testutil.Rand(1, 2))
	require.NoError(t, err)
	assert.False(t, f.Started(listen), "a session with no answer")

	p, ok := s.Next()
	for ok && p.Intro {
		p, ok = s.Next()
	}
	require.True(t, ok)
	_, answered := s.Answer(p.Word[0].Text, testutil.T0)
	require.True(t, answered)
	assert.True(t, f.Started(listen))
	assert.False(t, f.Started(listenWords), "another course")

	f.Record(listen).Course.Level++
	f.Record(listen).Course.Recent = nil
	assert.True(t, f.Started(listen), "a new level with no answer")

	f.Clear(listen)
	assert.False(t, f.Started(listen), "a course reset")
}

func TestClearAModeClearsEveryCourseInIt(t *testing.T) {
	f := everyCourse()

	f.Clear(drill.Course{Kind: drill.Listen})

	assert.ElementsMatch(t, []string{"read", "send"}, slices.Collect(maps.Keys(f.Modes)))
}

func TestClearACourseClearsItAlone(t *testing.T) {
	f := everyCourse()

	f.Clear(listenGroups)
	assert.ElementsMatch(t, []string{"listen", "read", "send"}, slices.Collect(maps.Keys(f.Modes)))

	f.Clear(listen)
	assert.ElementsMatch(t, []string{"read", "send"}, slices.Collect(maps.Keys(f.Modes)))
}

func TestClearKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for c, kept := range map[drill.Course]bool{
		{Kind: drill.Send}:   false,
		send:                 true,
		{Kind: drill.Listen}: true,
		listenGroups:         true,
	} {
		f := everyCourse()
		profile := f.Profile()
		profile.StraightDit = 98 * time.Millisecond

		f.Clear(c)

		if kept {
			assert.Same(t, profile, f.Keying, c.Name())
		} else {
			assert.Nil(t, f.Keying, c.Name())
		}
	}
}

func TestClearAll(t *testing.T) {
	f := everyCourse()
	f.Profile().StraightDit = 98 * time.Millisecond

	f.ClearAll()

	assert.Empty(t, f.Modes)
	assert.NotNil(t, f.Modes, "a cleared file still takes new records")
	assert.Nil(t, f.Keying)
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/config-home")
	t.Setenv("HOME", "/tmp/home")

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, "progress.json", filepath.Base(path))
	assert.Equal(t, "morse", filepath.Base(filepath.Dir(path)))
}

func TestLoadMissingFile(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "none.json"))

	require.NoError(t, err)
	assert.Equal(t, Version, f.Version)
	assert.Empty(t, f.Modes)
}

func TestLoadReadsAFileWithoutMaterials(t *testing.T) {
	content := `{"version": 1, "modes": {"listen": {"course": {"order": "KMU", "level": 3}}, "send": {"course": {"order": "KMU", "level": 2}}}}`
	path := writeFile(t, content)

	f, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, 3, f.Record(listen).Course.Level)
	assert.NotContains(t, f.Modes, listenGroups.Key())
}

func TestLoadRefusesACourseItsModeDoesNotOffer(t *testing.T) {
	for key, want := range map[string]string{
		"read:groups": "drill: read has no groups course; want characters",
		"flash:words": "drill: flash has no words course; want characters or groups",
	} {
		path := writeFile(t, `{"version": 1, "modes": {"`+key+`": {"course": {"order": "KMU", "level": 2}}}}`)

		_, err := Load(path)

		require.EqualError(t, err, "store: "+path+": "+want, key)
	}
}

func TestLoadNamesTheFilesOwnKey(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 1, "modes": {"flash:groups": null}}`:                                     `mode "flash:groups" has no record`,
		`{"version": 1, "modes": {"flash:groups": {"course": {"order": "KMU", "level": 9}}}}`: `mode "flash:groups": koch: invalid progress`,
	} {
		path := writeFile(t, content)

		_, err := Load(path)

		assert.ErrorContains(t, err, want, content)
	}
}

func TestLoadRejectsANewerOrMissingFormat(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 2, "modes": {}}`: "format version 2, want 1",
		`{"modes": {}}`:               "no version field",
	} {
		path := writeFile(t, content)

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
		"bad rhythm":  `{"version": 1, "modes": {}, "keying": {"rhythms": {"straight": {"dah": 0}}}}`,
		"zero dah variance": `{"version": 1, "modes": {}, "keying": {"rhythms": {"straight": {"dah": 3, "dah_var": 0,
			"inside": [{"mean": 0, "var": 0.05}, {"mean": 0, "var": 0.05}], "between": [{"mean": 1.1, "var": 0.09}, {"mean": 1.1, "var": 0.09}]}}}}`,
		"negative dit":     `{"version": 1, "modes": {}, "keying": {"straight_dit": -1}}`,
		"unknown mode":     `{"version": 1, "modes": {"copy": {"course": {"order": "KMU", "level": 2}}}}`,
		"unknown material": `{"version": 1, "modes": {"listen:poetry": {"course": {"order": "KMU", "level": 2}}}}`,
		"characters key":   `{"version": 1, "modes": {"listen:characters": {"course": {"order": "KMU", "level": 2}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			_, err := Load(path)

			assert.Error(t, err)
		})
	}
}

func TestLoadRefusesARhythmWithoutDahVar(t *testing.T) {
	path := writeFile(t, `{"version": 1, "modes": {}, "keying": {"rhythms": {"straight": {"dah": 3,
		"inside": [{"mean": 0, "var": 0.05}, {"mean": 0, "var": 0.05}], "between": [{"mean": 1.1, "var": 0.09}, {"mean": 1.1, "var": 0.09}]}}}}`)

	_, err := Load(path)

	require.ErrorContains(t, err, path+": keying: straight rhythm: ")
	require.ErrorContains(t, err, "rhythm dah variance 0")
}

func TestLoadLeavesOutKeyingOnACourseRecord(t *testing.T) {
	path := writeFile(t, `{"version": 1, "modes": {"send": {"course": {"order": "KMU", "level": 2},
		"straight_dit": 98000000, "rhythms": {"straight": {"dah": 0}}}}}`)

	f, err := Load(path)

	require.NoError(t, err, "the course record has no keying fields to check")
	assert.Nil(t, f.Keying, "the Send drills start over from the set speed and the textbook rhythm")
	require.NoError(t, Save(path, f))
	data, err := os.ReadFile(path) // #nosec G304 -- the path is the test's own temporary file.
	require.NoError(t, err)
	assert.NotContains(t, string(data), "straight_dit", "the next save drops the old fields")
	assert.NotContains(t, string(data), "keying")
}

func TestLoadFillsMissingMaps(t *testing.T) {
	path := writeFile(t, `{"version": 1, "modes": {"read": {"course": {"order": "KMU", "level": 2}}}}`)

	f, err := Load(path)

	require.NoError(t, err)
	assert.NotNil(t, f.Modes["read"].Stats)
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	f, err := Load(path)
	require.NoError(t, err)
	r := f.Record(listen)
	r.Course.Level = 5
	r.Course.Recent = []bool{true, false, true}
	r.Stats["K"] = &drill.CharStats{Results: []bool{true, true}, Response: 420 * time.Millisecond}
	f.Record(listenGroups).Course.Level = 3
	f.Record(listenWords).Course.Recent = []bool{true}
	prosigns := f.Record(listenProsigns)
	prosigns.Course.Level = 4
	prosigns.Stats[string(code.SK)] = &drill.CharStats{Results: []bool{false}}
	f.Profile().StraightDit = 98 * time.Millisecond
	rhythm := keyer.Textbook()
	rhythm.Between[1] = keyer.Spread{Mean: 1.9, Var: 0.04, N: 12}
	f.Profile().Rhythms = map[keyer.Kind]keyer.Rhythm{keyer.Straight: rhythm}

	require.NoError(t, Save(path, f))
	loaded, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, f, loaded)
	assert.Same(t, loaded.Modes["listen"], loaded.Record(listen))
	assert.Equal(t, 3, loaded.Modes["listen:groups"].Course.Level)
	assert.Equal(t, 8, loaded.Modes["listen:words"].Course.Level)
	assert.Equal(t, koch.Prosigns, loaded.Modes["listen:prosigns"].Course.Order)
	assert.Contains(t, loaded.Modes["listen:prosigns"].Stats, string(code.SK))
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files left behind")
}

func TestSaveRefusesWhatLoadRefuses(t *testing.T) {
	for name, f := range map[string]*File{
		"another format": {Version: Version + 1, Modes: map[string]*drill.Record{}},
		"a key that is no course": {Version: Version, Modes: map[string]*drill.Record{
			"copy": {Course: koch.Progress{Order: "KMU", Level: 2}},
		}},
		"no record": {Version: Version, Modes: map[string]*drill.Record{"listen": nil}},
		"a course not offered": {Version: Version, Modes: map[string]*drill.Record{
			"read:groups": {Course: koch.Progress{Order: "KMU", Level: 2}},
		}},
		"an invalid record": {Version: Version, Modes: map[string]*drill.Record{
			"listen": {Course: koch.Progress{Order: "KMU", Level: 9}},
		}},
		"an invalid keying": {Version: Version, Modes: map[string]*drill.Record{}, Keying: &keyer.Profile{StraightDit: -1}},
	} {
		path := filepath.Join(t.TempDir(), "p.json")

		saveErr := Save(path, f)

		require.Error(t, saveErr, name)
		assert.NoFileExists(t, path, name)
		require.NoError(t, configfile.Write(path, f))
		_, loadErr := Load(path)
		require.Error(t, loadErr, name)
		assert.Equal(t, loadErr.Error(), saveErr.Error(), "%s: Save refuses with Load's error", name)
	}
}
