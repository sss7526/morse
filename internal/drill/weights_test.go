package drill

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/testutil"
)

func TestPickFavorsWeakCharacters(t *testing.T) {
	r := seen(listenCharacters, 3)
	r.Stats['M'] = &CharStats{Results: []CharResult{{}, {}, {}, {}}}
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
	chars := []rune("KMU")
	stats := map[rune]*CharStats{
		'K': {Results: []CharResult{NewCharResult(true, 400*time.Millisecond), {Correct: true}}},
		'M': {Results: []CharResult{NewCharResult(true, 400*time.Millisecond), {}}},
		'U': {Results: []CharResult{NewCharResult(true, 800*time.Millisecond), {Correct: true}}},
	}

	w := weights(chars, stats, 'U', nil)

	assert.InDelta(t, 1.0, w[0], 1e-9, "accurate and at the median")
	assert.InDelta(t, 2.0, w[1], 1e-9, "50% errors add 1")
	assert.InDelta(t, 2.0, w[2], 1e-9, "twice the median response adds 1")
}

func TestWeightsCapASlowResponse(t *testing.T) {
	stats := map[rune]*CharStats{}
	for r, response := range map[rune]time.Duration{'K': 200, 'M': 400, 'U': 1600} {
		stats[r] = &CharStats{Results: []CharResult{NewCharResult(true, response*time.Millisecond)}}
	}

	w := weights([]rune("KMU"), stats, 0, nil)

	assert.InDeltaSlice(t, []float64{1, 1, 2}, w, 1e-9, "against a 400 ms median")
}

func TestWeightsGiveTheNewestItsShare(t *testing.T) {
	share := func(level, right int) float64 {
		r := seen(listenCharacters, level)
		newest := r.Standing.Newest()
		r.Stats[newest] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, right)}
		w := weights(r.Standing.Characters(), r.Stats, newest, nil)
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

func TestWeightsBlockThirdRepeat(t *testing.T) {
	w := weights([]rune("KM"), map[rune]*CharStats{}, 'M', []rune("KK"))

	assert.Zero(t, w[0])
	assert.Positive(t, w[1])
}
