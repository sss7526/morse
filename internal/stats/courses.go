package stats

import (
	"time"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

// RecentSessions is how many of its latest sessions a Course scores.
const RecentSessions = 12

// Course sums up the sittings of one course.
type Course struct {
	drill.Course
	Practiced time.Duration
	// DaysAgo is how many days before today the course was last practiced.
	DaysAgo int
	// Scores holds the share of answers right in each of the last
	// RecentSessions sittings, newest last.
	Scores []float64
}

// Courses sums up each course that has a sitting, in menu order, as of now.
// sittings holds the oldest first.
func Courses(sittings []store.SittingTotal, now time.Time) []Course {
	byCourse := map[drill.Course][]store.SittingTotal{}
	for _, s := range sittings {
		byCourse[s.Course] = append(byCourse[s.Course], s)
	}
	today := dateOf(now, now.Location())
	var out []Course
	for _, skill := range drill.Skills {
		for _, m := range drill.Offers(skill) {
			c := Course{Skill: skill, Material: m}
			own := byCourse[c.Course]
			if len(own) == 0 {
				continue
			}
			for _, s := range own {
				c.Practiced += s.Practiced
			}
			for _, s := range own[max(0, len(own)-RecentSessions):] {
				c.Scores = append(c.Scores, float64(s.Right)/float64(s.Answers))
			}
			// A clock set back can leave a sitting in the future.
			c.DaysAgo = max(daysBetween(dateOf(own[len(own)-1].Started, now.Location()), today), 0)
			out = append(out, c)
		}
	}
	return out
}
