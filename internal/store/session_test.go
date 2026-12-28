package store

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
	"github.com/sss7526/morse/internal/timing"
)

var (
	listenMyCalls = drill.Course{Skill: drill.Listen, Material: drill.MyCalls}
	sendGroups    = drill.Course{Skill: drill.Send, Material: drill.Groups}
)

func shortSessions() Settings {
	s := DefaultSettings()
	s.Session = 7
	return s
}

func TestStartMakesEachCourse(t *testing.T) {
	for _, skill := range drill.Skills {
		for _, m := range drill.Offers(skill) {
			if m == drill.MyCalls {
				continue
			}
			c := drill.Course{Skill: skill, Material: m}
			t.Run(c.Name(), func(t *testing.T) {
				p := NewProgress()
				want := p.Standing(c)

				s, _, err := p.Start(c, shortSessions(), testutil.T0, testutil.Rand(1, 2))

				require.NoError(t, err)
				assert.Equal(t, want, s.Standing(), "a new course starts where its material starts")
				assert.Equal(t, 7, s.Length())
				require.Contains(t, p.Courses, c)
				p.Courses[c].Standing.Level++
				assert.Equal(t, p.Courses[c].Standing, s.Standing(), "the session counts its answers into the progress's record")
			})
		}
	}
}

func TestStartOpensASitting(t *testing.T) {
	settings := DefaultSettings()
	settings.WPM, settings.FWPM, settings.Noise, settings.Keyer = 25, 12, 0.5, keyer.IambicB
	settings.SendWPM, settings.FlashWPM = 15, 10
	speed := timing.Speed{WPM: 25, FWPM: 12}
	for _, want := range []Sitting{
		{Course: listenGroups, Started: testutil.T0, Speed: speed, Noise: 0.5},
		{Course: sendGroups, Started: testutil.T0, Speed: timing.Speed{WPM: 15, FWPM: 12}, Keyer: keyer.IambicB},
		{Course: drill.Course{Skill: drill.Flash, Material: drill.Groups}, Started: testutil.T0, Speed: timing.Speed{WPM: 10}},
	} {
		_, sitting, err := NewProgress().Start(want.Course, settings, testutil.T0, testutil.Rand(1, 2))
		require.NoError(t, err)
		assert.Equal(t, &want, sitting, "only Listen has noise, and only Send keys")
	}
}

func TestStartResumesARecord(t *testing.T) {
	p := NewProgress()
	recordOf(p, listenGroups).Standing.Level = 5

	s, _, err := p.Start(listenGroups, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 5, s.Standing().Level)
}

func TestStartIntroducesWhatTheSkillsCharacterCourseHasNotMet(t *testing.T) {
	for met, first := range map[drill.Course]string{
		send:   "R",
		listen: "K",
	} {
		p := NewProgress()
		chars := recordOf(p, met)
		chars.Standing.Level = 3
		for _, ch := range "KMU" {
			chars.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
		}
		recordOf(p, sendGroups).Standing.Level = 4

		s, _, err := p.Start(sendGroups, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))

		require.NoError(t, err)
		prompt, ok := s.Next()
		require.True(t, ok)
		assert.True(t, prompt.Intro, met.Name())
		assert.Equal(t, first, prompt.Word().Text(), "%s met K, M and U", met.Name())
	}
}

func TestStartPlaysTheCallsignsOfTheSettings(t *testing.T) {
	p := NewProgress()
	settings := shortSessions()
	settings.Callsign = "W1XYZ"

	s, _, err := p.Start(listenMyCalls, settings, testutil.T0, testutil.Rand(1, 2))

	require.NoError(t, err)
	assert.Equal(t, 7, s.Length())
	assert.ElementsMatch(t, []rune("W1XYZ"), []rune(s.Standing().Order))
	assert.Equal(t, []rune(s.Standing().Order), s.Standing().Characters(), "every character of the list is open")
	assert.Contains(t, p.Courses, listenMyCalls)
}

func TestStartIntroducesTheCallsignCharactersTheSkillHasNotMet(t *testing.T) {
	for met, intro := range map[string]bool{"": true, "W1XYZ": false} {
		p := NewProgress()
		chars := recordOf(p, listen)
		for _, ch := range met {
			chars.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
		}
		settings := DefaultSettings()
		settings.Callsign = "W1XYZ"

		s, _, err := p.Start(listenMyCalls, settings, testutil.T0, testutil.Rand(1, 2))

		require.NoError(t, err)
		prompt, ok := s.Next()
		require.True(t, ok)
		assert.Equal(t, intro, prompt.Intro, "Listen characters met %q", met)
	}
}

func TestStartPhrasesKnowsTheCharactersAndTheProsigns(t *testing.T) {
	phrases := drill.Course{Skill: drill.Listen, Material: drill.Phrases}
	answered := []drill.CharResult{{Correct: true}}
	p := NewProgress()
	level := recordOf(p, phrases)
	level.Standing.Level = 31
	require.Equal(t, code.AR, level.Standing.Newest())

	s, _, err := p.Start(phrases, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))
	require.NoError(t, err)
	prompt, ok := s.Next()
	require.True(t, ok)
	assert.True(t, prompt.Intro, "with neither course started, the session introduces its characters")

	chars := recordOf(p, listen)
	for _, ch := range koch.Order {
		chars.Stats[ch] = &drill.CharStats{Results: answered}
	}
	s, _, err = p.Start(phrases, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))
	require.NoError(t, err)
	prompt, ok = s.Next()
	require.True(t, ok)
	assert.True(t, prompt.Intro)
	assert.Equal(t, string(code.AR), prompt.Word().Text(), "only the prosigns course can have met AR")

	recordOf(p, listenProsigns).Stats[code.AR] = &drill.CharStats{Results: answered}
	s, _, err = p.Start(phrases, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))
	require.NoError(t, err)
	prompt, ok = s.Next()
	require.True(t, ok)
	assert.False(t, prompt.Intro)
}

func TestStartPhrasesSignsWithTheCallsignOfTheSettings(t *testing.T) {
	phrases := drill.Course{Skill: drill.Listen, Material: drill.Phrases}
	p := NewProgress()
	r := recordOf(p, phrases)
	r.Standing.Level = 42
	for _, ch := range r.Standing.Characters() {
		r.Stats[ch] = &drill.CharStats{Results: []drill.CharResult{{Correct: true}}}
	}
	settings := DefaultSettings()
	settings.Callsign = "W1XYZ"
	s, _, err := p.Start(phrases, settings, testutil.T0, testutil.Rand(1, 2))
	require.NoError(t, err)

	signed := false
	for range 200 {
		prompt, ok := s.Next()
		require.True(t, ok)
		signed = signed || strings.Contains(prompt.Word().Text(), "DEW1XYZ")
	}
	assert.True(t, signed)
}

func TestStartRefusesMyCallsWithNoCallsigns(t *testing.T) {
	p := NewProgress()

	_, _, err := p.Start(listenMyCalls, DefaultSettings(), testutil.T0, testutil.Rand(1, 2))

	require.ErrorContains(t, err, "the callsigns use 0 characters")
	assert.Empty(t, p.Courses, "a refused start adds no record")
}
