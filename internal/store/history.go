package store

import (
	"database/sql"
	"time"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
)

// idleAfter is the most time before an answer that counts as practice. A
// longer wait is a pause, or a learner who walked away.
const idleAfter = time.Minute

// SittingTotal is a sitting and what its answers add up to.
type SittingTotal struct {
	Sitting
	Answers, Right int
	// Level and Last are the course's level at the sitting's first and last
	// answers, and Next its level at the course's next sitting, or now for its
	// latest.
	Level, Last, Next int
	// Practiced adds the time before each answer, idleAfter at most.
	Practiced time.Duration
}

// CharAnswer is one answer to a character sent.
type CharAnswer struct {
	// Started is when its sitting began.
	Started time.Time
	// Char and Mistaken are labels, as code.Label writes them. Mistaken is ""
	// for a right answer and a missed character, and # for an answer that is no
	// character.
	Char, Mistaken string
	drill.CharResult
}

// Sittings returns every sitting, oldest first.
func (db *DB) Sittings() ([]SittingTotal, error) {
	var out []SittingTotal
	// latest holds the index in out of each course's latest sitting so far.
	latest := map[drill.Course]int{}
	err := db.each(`SELECT sitting.id, skill, material, course.level, started, wpm, fwpm, noise, keyer, answers, right_answers, first_level, last_level, practiced
		FROM sitting
		JOIN course ON course.id = sitting.course
		JOIN (SELECT sitting, count(*) AS answers, sum(correct) AS right_answers, min(level) AS first_level, max(level) AS last_level
			FROM answer JOIN item ON item.id = item GROUP BY sitting) AS scored ON scored.sitting = sitting.id
		JOIN (SELECT sitting, sum(max(min(gap, ?), 0)) AS practiced
			FROM (SELECT sitting, elapsed_ms - lag(elapsed_ms, 1, 0) OVER (PARTITION BY sitting ORDER BY id) AS gap FROM item)
			GROUP BY sitting) AS timed ON timed.sitting = sitting.id
		ORDER BY sitting.id`, []any{idleAfter.Milliseconds()}, func(rows *sql.Rows) error {
		var s SittingTotal
		var skill, material, started string
		var k sql.NullString
		var ms int64
		if err := rows.Scan(&s.id, &skill, &material, &s.Next, &started, &s.Speed.WPM, &s.Speed.FWPM, &s.Noise, &k,
			&s.Answers, &s.Right, &s.Level, &s.Last, &ms); err != nil {
			return err
		}
		var err error
		if s.Course, err = drill.ParseCourse(skill, material); err != nil {
			return err
		}
		if s.Started, err = time.Parse(time.RFC3339, started); err != nil {
			return err
		}
		if !s.Speed.Farnsworth() {
			s.Speed.FWPM = 0
		}
		s.Keyer, s.Practiced = keyer.Kind(k.String), time.Duration(ms)*time.Millisecond
		if i, ok := latest[s.Course]; ok {
			out[i].Next = s.Level
		}
		latest[s.Course] = len(out)
		out = append(out, s)
		return nil
	})
	if err != nil {
		return nil, db.fail(err)
	}
	return out, nil
}

// CharAnswers returns every answer to a character in course c, oldest first.
func (db *DB) CharAnswers(c drill.Course) ([]CharAnswer, error) {
	var out []CharAnswer
	err := db.each(`SELECT started, character, correct, mistaken, response_ms
		FROM result JOIN item ON item.id = item JOIN sitting ON sitting.id = sitting JOIN course ON course.id = result.course
		WHERE skill = ? AND material = ? ORDER BY result.id`,
		[]any{string(c.Skill), string(c.Material)}, func(rows *sql.Rows) error {
			var a CharAnswer
			var started string
			var instead sql.NullString
			var ms sql.NullInt64
			if err := rows.Scan(&started, &a.Char, &a.Correct, &instead, &ms); err != nil {
				return err
			}
			a.Mistaken, a.Response = instead.String, time.Duration(ms.Int64)*time.Millisecond
			var err error
			a.Started, err = time.Parse(time.RFC3339, started)
			out = append(out, a)
			return err
		})
	if err != nil {
		return nil, db.fail(err)
	}
	return out, nil
}
