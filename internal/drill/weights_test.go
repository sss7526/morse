package drill

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/sss7526/morse/internal/content"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/testutil"
)

func TestPickFavorsWeakCharacters(t *testing.T) {
	r := seen(listenCharacters, 3)
	r.Stats["M"] = &CharStats{Results: []bool{false, false, false, false}}
	s := NewSession(Course{Kind: Listen}, r, 1, testutil.Rand(1, 2))

	counts := map[rune]int{}
	for range 3000 {
		counts[s.pick()]++
	}

	// Weights K 1, M 3, U 1.
	assert.InDelta(t, 600, counts['K'], 90)
	assert.InDelta(t, 1800, counts['M'], 90)
	assert.InDelta(t, 600, counts['U'], 90)
}

func TestSessionNewest(t *testing.T) {
	calls, _ := callsSession(t, content.CallList{Own: "W1XYZ"}, nil, 50)
	chars := NewSession(Course{Kind: Listen}, newRecord(koch.Order), 50, testutil.Rand(1, 2))

	assert.Zero(t, calls.newest())
	assert.Equal(t, 'M', chars.newest())
}

func TestWeights(t *testing.T) {
	chars := []rune("KMU")
	stats := map[string]*CharStats{
		"K": {Results: []bool{true, true}, Response: 400 * time.Millisecond},
		"M": {Results: []bool{true, false}, Response: 400 * time.Millisecond},
		"U": {Results: []bool{true, true}, Response: 800 * time.Millisecond},
	}

	w := weights(chars, stats, 'U', nil)

	assert.InDelta(t, 1.0, w[0], 1e-9, "accurate and at the median")
	assert.InDelta(t, 2.0, w[1], 1e-9, "50% errors add 1")
	assert.InDelta(t, 2.0, w[2], 1e-9, "twice the median response adds 1")
}

func TestWeightsDoubleTrailingNewest(t *testing.T) {
	chars := []rune("KMU")
	stats := map[string]*CharStats{
		"K": {Results: []bool{true}},
		"M": {Results: []bool{true}},
	}

	w := weights(chars, stats, 'U', nil)

	assert.InDelta(t, 6.0, w[2], 1e-9, "unseen newest: 1 + 2 for no accuracy, doubled")
}

func TestWeightsBlockThirdRepeat(t *testing.T) {
	w := weights([]rune("KM"), map[string]*CharStats{}, 'M', []rune("KK"))

	assert.Zero(t, w[0])
	assert.Positive(t, w[1])
}
