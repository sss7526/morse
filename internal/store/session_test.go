package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

var (
	listenMyCalls = drill.Course{Kind: drill.Listen, Material: drill.MyCalls}
	sendGroups    = drill.Course{Kind: drill.Send, Material: drill.Groups}
)

func emptyFile() *File {
	return &File{Version: Version, Modes: map[string]*drill.Record{}}
}

func shortSessions() Settings {
	s := DefaultSettings()
	s.Session = 7
	return s
}

func TestStartMakesEachCourseFromTheFile(t *testing.T) {
	for _, k := range drill.Kinds {
		for _, m := range drill.Offers(k) {
			if m == drill.MyCalls {
				continue
			}
			c := drill.Course{Kind: k, Material: m}
			t.Run(c.Key(), func(t *testing.T) {
				f := emptyFile()
				want := f.Course(c)

				s, err := f.Start(c, shortSessions(), testutil.Rand(1, 2))

				require.NoError(t, err)
				assert.Equal(t, want, s.Course(), "a new course starts where its material starts")
				assert.Equal(t, 7, s.Length())
				require.Contains(t, f.Modes, c.Key())
				f.Modes[c.Key()].Course.Level++
				assert.Equal(t, f.Modes[c.Key()].Course, s.Course(), "the session counts its answers into the file's record")
			})
		}
	}
}

func TestStartResumesARecord(t *testing.T) {
	f := emptyFile()
	f.Record(listenGroups).Course.Level = 5

	s, err := f.Start(listenGroups, DefaultSettings(), testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 5, s.Course().Level)
}

func TestStartIntroducesWhatTheModesCharacterCourseHasNotMet(t *testing.T) {
	for met, first := range map[drill.Course]string{
		send:   "R",
		listen: "K",
	} {
		f := emptyFile()
		chars := f.Record(met)
		chars.Course.Level = 3
		for _, ch := range "KMU" {
			chars.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
		f.Record(sendGroups).Course.Level = 4

		s, err := f.Start(sendGroups, DefaultSettings(), testutil.Rand(1, 2))

		require.NoError(t, err)
		p, ok := s.Next()
		require.True(t, ok)
		assert.True(t, p.Intro, met.Name())
		assert.Equal(t, first, p.Word.Text(), "%s met K, M and U", met.Name())
	}
}

func TestStartPlaysTheCallsignsOfTheSettings(t *testing.T) {
	f := emptyFile()
	settings := shortSessions()
	settings.Callsign = "W1XYZ"

	s, err := f.Start(listenMyCalls, settings, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 7, s.Length())
	assert.ElementsMatch(t, []rune("W1XYZ"), []rune(s.Course().Order))
	assert.Equal(t, 5, s.Course().Level, "every character of the list unlocked")
	assert.Contains(t, f.Modes, listenMyCalls.Key())
}

func TestStartIntroducesTheCallsignCharactersTheModeHasNotMet(t *testing.T) {
	for met, intro := range map[string]bool{"": true, "W1XYZ": false} {
		f := emptyFile()
		chars := f.Record(listen)
		for _, ch := range met {
			chars.Stats[string(ch)] = &drill.CharStats{Results: []bool{true}}
		}
		settings := DefaultSettings()
		settings.Callsign = "W1XYZ"

		s, err := f.Start(listenMyCalls, settings, testutil.Rand(1, 2))

		require.NoError(t, err)
		p, ok := s.Next()
		require.True(t, ok)
		assert.Equal(t, intro, p.Intro, "Listen characters met %q", met)
	}
}

func TestStartRefusesMyCallsWithNoCallsigns(t *testing.T) {
	f := emptyFile()

	_, err := f.Start(listenMyCalls, DefaultSettings(), testutil.Rand(1, 2))

	require.ErrorContains(t, err, "the callsigns use 0 characters")
	assert.Empty(t, f.Modes, "a refused start adds no record")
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

func TestOpensFollowsTheModesCharacterCourse(t *testing.T) {
	levels := map[drill.Material]int{
		drill.Words:         8,
		drill.Abbreviations: 10,
		drill.Callsigns:     24,
		drill.QCodes:        26,
	}
	for _, k := range drill.Kinds {
		chars := drill.Course{Kind: k, Material: drill.Characters}
		for _, m := range drill.Offers(k) {
			c := drill.Course{Kind: k, Material: m}
			f := emptyFile()

			o := f.Opens(c)

			assert.Equal(t, Opening{Level: levels[m], Now: koch.StartLevel}, o, c.Key())
			if o.Level == 0 {
				assert.True(t, o.Open(), "%s opens with the course", c.Key())
				continue
			}
			assert.False(t, o.Open(), "%s is locked on a new character course", c.Key())
			f.Record(chars).Course.Level = o.Level - 1
			assert.False(t, f.Opens(c).Open(), c.Key())
			f.Record(chars).Course.Level = o.Level
			assert.True(t, f.Opens(c).Open(), c.Key())
		}
	}
}

func TestOpensReadsTheCourseOfItsOwnMode(t *testing.T) {
	f := emptyFile()
	f.Record(send).Course.Level = 40
	f.Record(listen).Course.Level = 5

	o := f.Opens(listenWords)

	assert.Equal(t, Opening{Level: 8, Now: 5}, o)
	assert.False(t, o.Open(), "Send characters open no Listen material")
}
