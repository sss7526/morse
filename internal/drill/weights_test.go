package drill

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

// allAsked marks each unlocked character of r as asked.
func allAsked(r *Record) map[rune]bool {
	out := map[rune]bool{}
	for _, c := range r.Standing.Characters() {
		out[c] = true
	}
	return out
}

func TestPickFavorsWeakCharacters(t *testing.T) {
	r := seen(listenCharacters, 3)
	r.Stats['M'] = &CharStats{Results: []CharResult{{}, {}, {}, {}}}
	settle(r)
	s := NewSession(listenCharacters, r, 1, testutil.Rand(1, 2))

	counts := map[rune]int{}
	for range 3000 {
		counts[s.pick()]++
	}

	// Weights K 1, M 3, U 1.
	assert.InDelta(t, 600, counts['K'], 90)
	assert.InDelta(t, 1800, counts['M'], 90)
	assert.InDelta(t, 600, counts['U'], 90)
}

func TestWeights(t *testing.T) {
	r := seen(listenCharacters, 3)
	settle(r)
	r.Stats = map[rune]*CharStats{
		'K': {Results: []CharResult{NewCharResult(true, 400*time.Millisecond), {Correct: true}}},
		'M': {Results: []CharResult{NewCharResult(true, 400*time.Millisecond), {}}},
		'U': {Results: []CharResult{NewCharResult(true, 800*time.Millisecond), {Correct: true}}},
	}

	w := weights(r, nil, allAsked(r))

	assert.InDelta(t, 1.0, w[0], 1e-9, "accurate and at the median")
	assert.InDelta(t, 2.0, w[1], 1e-9, "50% errors add 1")
	assert.InDelta(t, 2.0, w[2], 1e-9, "twice the median response adds 1")
}

func TestWeightsCapASlowResponse(t *testing.T) {
	r := seen(listenCharacters, 3)
	learn(r, 0)
	for c, response := range map[rune]time.Duration{'K': 200, 'M': 400, 'U': 1600} {
		r.Stats[c] = &CharStats{Results: slices.Repeat([]CharResult{NewCharResult(true, response*time.Millisecond)}, NewestNeeds)}
	}

	w := weights(r, nil, allAsked(r))

	assert.InDeltaSlice(t, []float64{1, 1, 2}, w, 1e-9, "against a 400 ms median")
}

func TestWeightsGiveTheNewestItsShare(t *testing.T) {
	share := func(level, right int) float64 {
		r := seen(listenCharacters, level)
		settle(r)
		newest := r.Standing.Newest()
		r.Stats[newest] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, right)}
		w := weights(r, nil, allAsked(r))
		total := 0.0
		for _, v := range w {
			total += v
		}
		return w[level-1] / total
	}
	for _, level := range []int{10, 20, 41} {
		assert.InDelta(t, newestShare, share(level, NewestNeeds-1), 1e-9, "level %d, one right answer short", level)
		assert.InDelta(t, 1/float64(level), share(level, NewestNeeds), 1e-9, "level %d, enough right answers", level)
	}
	assert.InDelta(t, 0.5, share(2, 1), 1e-9, "a level that already gives it more keeps it")
}

func TestWeightsGiveUnsettledLookalikesTheirShare(t *testing.T) {
	const level = 38 // D, which sounds like K, S, N, Z, G and B
	r := seen(listenCharacters, level)
	shares := func() map[rune]float64 {
		w := weights(r, nil, allAsked(r))
		total := 0.0
		for _, v := range w {
			total += v
		}
		out := map[rune]float64{}
		for i, c := range r.Standing.Characters() {
			out[c] = w[i] / total
		}
		return out
	}

	got := shares()
	assert.InDelta(t, newestShare, got['D'], 1e-9, "the newest keeps its share")
	for _, c := range "KSNZGB" {
		assert.InDelta(t, lookalikeShare/6, got[c], 1e-9, "%c", c)
	}

	r.Streaks = map[rune]int{'S': 2, 'N': 2, 'Z': 2, 'G': 2, 'B': 1}
	got = shares()
	assert.InDelta(t, lookalikeShare/2, got['K'], 1e-9, "two lookalikes left split the share")
	assert.InDelta(t, lookalikeShare/2, got['B'], 1e-9)
	assert.InDelta(t, got['M'], got['S'], 1e-9, "a settled lookalike draws as any other")

	settle(r)
	got = shares()
	assert.InDelta(t, got['M'], got['K'], 1e-9, "all settled")
	assert.InDelta(t, newestShare, got['D'], 1e-9)
}

func TestLookalikesKeepTheirShareOnTheLastLevel(t *testing.T) {
	r := seen(listenCharacters, len(koch.Order))
	learn(r, 0)
	r.Streaks['B'] = 0 // X is the newest

	w := weights(r, nil, allAsked(r))

	total := 0.0
	for _, v := range w {
		total += v
	}
	assert.InDelta(t, lookalikeShare, w[strings.IndexRune(koch.Order, 'B')]/total, 1e-9)
}

func TestWeightsFavorCharactersTheSessionHasNotAsked(t *testing.T) {
	r := seen(listenCharacters, 3)
	learn(r, 0)

	w := weights(r, nil, map[rune]bool{'K': true, 'U': true})

	assert.InDeltaSlice(t, []float64{1, unaskedFactor, 1}, w, 1e-9)
}

func TestFewCharactersStayOutOfALongCoursesSession(t *testing.T) {
	const sessions, length = 200, 50
	missing := 0
	for seed := range uint64(sessions) {
		r := seen(listenCharacters, len(koch.Order))
		learn(r, 0)
		s := NewSession(listenCharacters, r, length, testutil.Rand(seed, 2))
		for range length {
			_, ok := s.Answer(next(t, s).Word().Text(), testutil.T0)
			require.True(t, ok)
		}
		missing += len(koch.Order) - len(s.asked)
	}
	assert.Less(t, float64(missing)/float64(sessions*len(koch.Order)), 0.2)
}

func TestWeightsBlockThirdRepeat(t *testing.T) {
	w := weights(NewCourseRecord(listenCharacters, koch.Order), []rune("KK"), nil)

	assert.Zero(t, w[0])
	assert.Positive(t, w[1])
}
