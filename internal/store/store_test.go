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

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/jsonfile"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

func everyCourse() *File {
	f := NewFile()
	for _, c := range []drill.Course{listen, listenGroups, read, send} {
		recordOf(f, c)
	}
	return f
}

func TestProfileStartsOnce(t *testing.T) {
	f := everyCourse()
	require.Nil(t, f.Keying)

	p := f.Profile()

	require.NotNil(t, p)
	assert.Empty(t, p)
	p[keyer.Straight] = &keyer.Hand{}
	assert.Equal(t, p, f.Keying)
	assert.Equal(t, p, f.Profile())
}

func TestStandingAddsNoRecord(t *testing.T) {
	f := NewFile()

	assert.Equal(t, koch.NewStanding(koch.Order), f.Standing(listen))
	assert.Equal(t, koch.Standing{Order: "KMURESNAPTLWIJZFOYVGQHBCDX", Level: 8}, f.Standing(listenWords))
	assert.Empty(t, f.Courses)

	recordOf(f, listenWords).Standing.Level = 9
	assert.Equal(t, 9, f.Standing(listenWords).Level)
}

func TestStartedNeedsAnAnswer(t *testing.T) {
	f := NewFile()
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

	recordOf(f, listen).Standing.Level++
	recordOf(f, listen).Standing.Recent = nil
	assert.True(t, f.Started(listen), "a new level with no answer")

	f.Clear(listen)
	assert.False(t, f.Started(listen), "a course reset")
}

func TestClearAModeClearsEveryCourseInIt(t *testing.T) {
	f := everyCourse()

	f.Clear(drill.Course{Kind: drill.Listen})

	assert.ElementsMatch(t, []string{"read", "send"}, slices.Collect(maps.Keys(f.Courses)))
}

func TestClearACourseClearsItAlone(t *testing.T) {
	f := everyCourse()

	f.Clear(listenGroups)
	assert.ElementsMatch(t, []string{"listen", "read", "send"}, slices.Collect(maps.Keys(f.Courses)))

	f.Clear(listen)
	assert.ElementsMatch(t, []string{"read", "send"}, slices.Collect(maps.Keys(f.Courses)))
}

func TestClearKeepsTheKeyingUnlessItClearsAllOfSend(t *testing.T) {
	for c, kept := range map[drill.Course]bool{
		{Kind: drill.Send}:   false,
		send:                 true,
		{Kind: drill.Listen}: true,
		listenGroups:         true,
	} {
		f := everyCourse()
		hand := &keyer.Hand{Dit: 98 * time.Millisecond}
		f.Profile()[keyer.Straight] = hand

		f.Clear(c)

		if kept {
			assert.Same(t, hand, f.Keying[keyer.Straight], c.Name())
		} else {
			assert.Nil(t, f.Keying, c.Name())
		}
	}
}

func TestClearAll(t *testing.T) {
	f := everyCourse()
	f.Profile()[keyer.Straight] = &keyer.Hand{Dit: 98 * time.Millisecond}

	f.ClearAll()

	assert.Empty(t, f.Courses)
	assert.NotNil(t, f.Courses, "a cleared file still takes new records")
	assert.Nil(t, f.Keying)
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	config, err := os.UserConfigDir()
	require.NoError(t, err)

	path, err := DefaultPath()

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config, "morse", "progress.json"), path)
}

func TestLoadMissingFile(t *testing.T) {
	f, err := Load(filepath.Join(t.TempDir(), "none.json"))

	require.NoError(t, err)
	assert.Equal(t, version, f.Version)
	assert.Empty(t, f.Courses)
}

func TestLoadReadsAFileWithoutMaterials(t *testing.T) {
	content := `{"version": 3, "courses": {"listen": {"standing": {"order": "KMU", "level": 3}}, "send": {"standing": {"order": "KMU", "level": 2}}}}`
	path := writeFile(t, content)

	f, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, 3, recordOf(f, listen).Standing.Level)
	assert.NotContains(t, f.Courses, listenGroups.Key())
}

func TestLoadRefusesACourseItsModeDoesNotOffer(t *testing.T) {
	for key, want := range map[string]string{
		"read:groups": "drill: read has no groups course; want characters",
		"flash:words": "drill: flash has no words course; want characters or groups",
	} {
		path := writeFile(t, `{"version": 3, "courses": {"`+key+`": {"standing": {"order": "KMU", "level": 2}}}}`)

		_, err := Load(path)

		require.EqualError(t, err, "store: "+path+": "+want, key)
	}
}

func TestLoadNamesTheFilesOwnKey(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 3, "courses": {"flash:groups": null}}`:                    `course "flash:groups" has no record`,
		`{"version": 3, "courses": {"flash:groups": {"stats": {"75": null}}}}`: `course "flash:groups": `,
	} {
		path := writeFile(t, content)

		_, err := Load(path)

		assert.ErrorContains(t, err, want, content)
	}
}

func TestLoadRejectsAnotherOrMissingFormat(t *testing.T) {
	for content, want := range map[string]string{
		`{"version": 2, "courses": {}}`: "format version 2, want 3",
		`{"version": 1, "modes": {}}`:   "format version 1, want 3",
		`{"courses": {}}`:               "no version field",
	} {
		path := writeFile(t, content)

		_, err := Load(path)

		assert.ErrorContains(t, err, want, content)
	}
}

func TestLoadRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":         `{`,
		"null record":      `{"version": 3, "courses": {"listen": null}}`,
		"null stats":       `{"version": 3, "courses": {"listen": {"stats": {"75": null}}}}`,
		"bad rhythm":       `{"version": 3, "courses": {}, "keying": {"straight": {"Rhythm": {"dah": {"Dits": 1, "Spread": 0.3}}}}}`,
		"negative dit":     `{"version": 3, "courses": {}, "keying": {"straight": {"Dit": -1}}}`,
		"unknown mode":     `{"version": 3, "courses": {"copy": {"standing": {"order": "KMU", "level": 2}}}}`,
		"unknown material": `{"version": 3, "courses": {"listen:poetry": {"standing": {"order": "KMU", "level": 2}}}}`,
		"characters key":   `{"version": 3, "courses": {"listen:characters": {"standing": {"order": "KMU", "level": 2}}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := writeFile(t, content)

			_, err := Load(path)

			assert.Error(t, err)
		})
	}
}

func TestLoadFillsMissingMaps(t *testing.T) {
	path := writeFile(t, `{"version": 3, "courses": {"read": {"standing": {"order": "KMU", "level": 2}}}}`)

	f, err := Load(path)

	require.NoError(t, err)
	assert.NotNil(t, f.Courses["read"].Stats)
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "progress.json")
	f, err := Load(path)
	require.NoError(t, err)
	r := recordOf(f, listen)
	r.Standing.Level = 5
	r.Standing.Recent = []bool{true, false, true}
	r.Stats['K'] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}, {Correct: true, Response: 420 * time.Millisecond}}}
	recordOf(f, listenGroups).Standing.Level = 3
	recordOf(f, listenWords).Standing.Recent = []bool{true}
	prosigns := recordOf(f, listenProsigns)
	prosigns.Standing.Level = 4
	sign := prosigns.Standing.Characters()[0]
	prosigns.Stats[sign] = &drill.CharStats{Results: []drill.CharResult{{}}}
	f.Profile()[keyer.Straight] = &keyer.Hand{
		Dit:    98 * time.Millisecond,
		Rhythm: keyer.Rhythm{keyer.BetweenDah: {Dits: 6.7, Spread: 0.2}},
	}

	require.NoError(t, Save(path, f))
	loaded, err := Load(path)

	require.NoError(t, err)
	assert.Equal(t, f, loaded)
	assert.Same(t, loaded.Courses["listen"], recordOf(loaded, listen))
	assert.Equal(t, 3, loaded.Courses["listen:groups"].Standing.Level)
	assert.Equal(t, 8, loaded.Courses["listen:words"].Standing.Level)
	assert.Equal(t, koch.Prosigns, loaded.Courses["listen:prosigns"].Standing.Order)
	assert.Contains(t, loaded.Courses["listen:prosigns"].Stats, sign)
	entries, err := os.ReadDir(filepath.Dir(path))
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files left behind")
}

func TestSaveRefusesWhatLoadRefuses(t *testing.T) {
	for name, f := range map[string]*File{
		"another format": {Version: version + 1, Progress: Progress{Courses: map[string]*drill.Record{}}},
		"a key that is no course": {Version: version, Progress: Progress{Courses: map[string]*drill.Record{
			"copy": {Standing: koch.Standing{Order: "KMU", Level: 2}},
		}}},
		"no record": {Version: version, Progress: Progress{Courses: map[string]*drill.Record{"listen": nil}}},
		"a course not offered": {Version: version, Progress: Progress{Courses: map[string]*drill.Record{
			"read:groups": {Standing: koch.Standing{Order: "KMU", Level: 2}},
		}}},
		"an invalid record": {Version: version, Progress: Progress{Courses: map[string]*drill.Record{
			"listen": {Standing: koch.NewStanding(koch.Order), Stats: map[rune]*drill.CharStats{'K': nil}},
		}}},
		"an invalid keying": {Version: version, Progress: Progress{Courses: map[string]*drill.Record{}, Keying: keyer.Profile{keyer.Straight: {Dit: -1}}}},
	} {
		path := filepath.Join(t.TempDir(), "p.json")

		saveErr := Save(path, f)

		require.Error(t, saveErr, name)
		assert.NoFileExists(t, path, name)
		require.NoError(t, jsonfile.Write(path, f))
		_, loadErr := Load(path)
		require.Error(t, loadErr, name)
		assert.Equal(t, loadErr.Error(), saveErr.Error(), "%s: Save refuses with Load's error", name)
	}
}
