package drill

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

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

	w := weights(r, nil)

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

	w := weights(r, nil)

	assert.InDeltaSlice(t, []float64{1, 1, 2}, w, 1e-9, "against a 400 ms median")
}

func TestWeightsGiveTheNewestItsShare(t *testing.T) {
	share := func(level, right int) float64 {
		r := seen(listenCharacters, level)
		settle(r)
		newest := r.Standing.Newest()
		r.Stats[newest] = &CharStats{Results: slices.Repeat([]CharResult{{Correct: true}}, right)}
		w := weights(r, nil)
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
		w := weights(r, nil)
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

func TestWeightsBlockThirdRepeat(t *testing.T) {
	w := weights(NewCourseRecord(listenCharacters, koch.Order), []rune("KK"))

	assert.Zero(t, w[0])
	assert.Positive(t, w[1])
}
