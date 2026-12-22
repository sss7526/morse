package stats

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

var (
	listen = drill.Course{Skill: drill.Listen, Material: drill.Characters}
	send   = drill.Course{Skill: drill.Send, Material: drill.Characters}
)

// berlin has clock changes on 2026-03-29 and 2026-10-25, and runs an hour
// ahead of UTC in winter.
func berlin(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Berlin")
	require.NoError(t, err)
	return loc
}

// sitting returns a five-minute sitting of 50 answers in c, 40 of them right,
// at level 2.
func sitting(c drill.Course, started time.Time) store.SittingTotal {
	return store.SittingTotal{Course: c, Started: started.UTC(),
		Answers: 50, Right: 40, Level: 2, Last: 2, Next: 2, Practiced: 5 * time.Minute}
}
