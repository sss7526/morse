package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/testutil"
)

var (
	listenMyCalls = drill.Course{Kind: drill.Listen, Material: drill.MyCalls}
	sendGroups    = drill.Course{Kind: drill.Send, Material: drill.Groups}
)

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
			t.Run(c.Name(), func(t *testing.T) {
				f := NewProgress()
				want := f.Standing(c)

				s, err := f.Start(c, shortSessions(), testutil.Rand(1, 2))

				require.NoError(t, err)
				assert.Equal(t, want, s.Standing(), "a new course starts where its material starts")
				assert.Equal(t, 7, s.Length())
				require.Contains(t, f.Courses, c)
				f.Courses[c].Standing.Level++
				assert.Equal(t, f.Courses[c].Standing, s.Standing(), "the session counts its answers into the file's record")
			})
		}
	}
}

func TestStartResumesARecord(t *testing.T) {
	f := NewProgress()
	recordOf(f, listenGroups).Standing.Level = 5

	s, err := f.Start(listenGroups, DefaultSettings(), testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 5, s.Standing().Level)
}

func TestStartIntroducesWhatTheModesCharacterCourseHasNotMet(t *testing.T) {
	for met, first := range map[drill.Course]string{
		send:   "R",
		listen: "K",
	} {
		f := NewProgress()
		chars := recordOf(f, met)
		chars.Standing.Level = 3
		for _, ch := range "KMU" {
			chars.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
		}
		recordOf(f, sendGroups).Standing.Level = 4

		s, err := f.Start(sendGroups, DefaultSettings(), testutil.Rand(1, 2))

		require.NoError(t, err)
		p, ok := s.Next()
		require.True(t, ok)
		assert.True(t, p.Intro, met.Name())
		assert.Equal(t, first, p.Word.Text(), "%s met K, M and U", met.Name())
	}
}

func TestStartPlaysTheCallsignsOfTheSettings(t *testing.T) {
	f := NewProgress()
	settings := shortSessions()
	settings.Callsign = "W1XYZ"

	s, err := f.Start(listenMyCalls, settings, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 7, s.Length())
	assert.ElementsMatch(t, []rune("W1XYZ"), []rune(s.Standing().Order))
	assert.Equal(t, []rune(s.Standing().Order), s.Standing().Characters(), "every character of the list is open")
	assert.Contains(t, f.Courses, listenMyCalls)
}

func TestStartIntroducesTheCallsignCharactersTheModeHasNotMet(t *testing.T) {
	for met, intro := range map[string]bool{"": true, "W1XYZ": false} {
		f := NewProgress()
		chars := recordOf(f, listen)
		for _, ch := range met {
			chars.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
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
	f := NewProgress()

	_, err := f.Start(listenMyCalls, DefaultSettings(), testutil.Rand(1, 2))

	require.ErrorContains(t, err, "the callsigns use 0 characters")
	assert.Empty(t, f.Courses, "a refused start adds no record")
}
