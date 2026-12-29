package store

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"modernc.org/sqlite"

	"github.com/sss7526/morse/internal/code"
	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/keyer"
	"github.com/sss7526/morse/internal/koch"
	"github.com/sss7526/morse/internal/timing"
)

// base is the order the courses take their characters from, all but
// Prosigns, whose material has an order of its own.
const base = koch.Order

// ErrProgress reports a database whose progress this build cannot use, as one
// that holds a course it lacks.
var ErrProgress = errors.New("holds progress this version cannot use")

// Sitting is one run of a course, whose answers DB.Save records together.
type Sitting struct {
	Course  drill.Course
	Started time.Time
	Speed   timing.Speed
	// Noise is the level of the hiss, 0 outside the Listen skill.
	Noise float64
	// Keyer is empty outside the Send skill.
	Keyer keyer.Kind

	// id is the sitting's row, or 0 before the first save.
	id int64
}

// Progress is a learner's progress in memory, which the drills read and
// change.
type Progress struct {
	Courses map[drill.Course]*drill.Record
	// Keying is what the Send drills learned of the learner's keying, for
	// every Send material, or nil until a Send drill starts.
	Keying keyer.Profile
}

// NewProgress returns the progress of a learner who has answered nothing.
func NewProgress() *Progress {
	return &Progress{Courses: map[drill.Course]*drill.Record{}}
}

// Profile returns the keying profile, starting an empty one when there is
// none.
func (p *Progress) Profile() keyer.Profile {
	if p.Keying == nil {
		p.Keying = keyer.Profile{}
	}
	return p.Keying
}

// Standing returns c's standing, or the standing a new course starts with
// when c has no record, without adding one.
func (p *Progress) Standing(c drill.Course) koch.Standing { return p.record(c).Standing }

// Started reports whether course c holds an answer. Its standing cannot
// say, since a new level empties the answers Accuracy counts.
func (p *Progress) Started(c drill.Course) bool { return len(p.record(c).Stats) > 0 }

// Held returns how many recent answers to c's newest character are right,
// and whether they alone keep the next character locked.
func (p *Progress) Held(c drill.Course) (right int, held bool) { return p.record(c).Held() }

// Clear deletes the progress of course c, or of every course of c's skill
// when c has no material. Clearing all of Send clears the keying profile
// too; clearing one Send course keeps it.
func (p *Progress) Clear(c drill.Course) {
	courses, keying := cleared(c)
	for _, c := range courses {
		delete(p.Courses, c)
	}
	if keying {
		p.Keying = nil
	}
}

// ClearAll deletes all progress, the keying profile included.
func (p *Progress) ClearAll() {
	clear(p.Courses)
	p.Keying = nil
}

// record returns the record for c, or a new one it does not add:
// drill.NewCourseRecord gives the order c's material takes from base and the
// level its course starts at.
func (p *Progress) record(c drill.Course) *drill.Record {
	if r, ok := p.Courses[c]; ok {
		return r
	}
	return drill.NewCourseRecord(c, base)
}

// Load reads all progress. It fits each course to the order and levels its
// material has now. It returns ErrProgress for a value this build refuses.
func (db *DB) Load() (*Progress, error) {
	p := NewProgress()
	if err := db.load(p); err != nil {
		if _, ok := errors.AsType[*sqlite.Error](err); !ok {
			err = fmt.Errorf("%w: %w", ErrProgress, err)
		}
		return nil, db.fail(err)
	}
	return p, nil
}

// Save records one prompt of s answered at at, the course's level after it,
// and p's keying on s's keyer, all of them or none.
func (db *DB) Save(s *Sitting, a drill.Answered, p keyer.Profile, at time.Time) error {
	id := s.id
	err := db.change(func(tx *sql.Tx) error {
		var course int64
		if err := tx.QueryRow(`INSERT INTO course (skill, material, level) VALUES (?, ?, ?)
			ON CONFLICT DO UPDATE SET level = excluded.level RETURNING id`,
			string(s.Course.Skill), string(s.Course.Material), a.Next).Scan(&course); err != nil {
			return err
		}
		if id == 0 {
			var err error
			if id, err = insertSitting(tx, course, s); err != nil {
				return err
			}
		}
		if err := insertItem(tx, course, id, a, at.Sub(s.Started)); err != nil {
			return err
		}
		if h := p[s.Keyer]; h != nil {
			return saveHand(tx, s.Keyer, h)
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.id = id
	return nil
}

// Clear deletes what Progress.Clear deletes for each of targets, all of them
// or none.
func (db *DB) Clear(targets ...drill.Course) error {
	return db.change(func(tx *sql.Tx) error {
		for _, target := range targets {
			courses, keying := cleared(target)
			for _, c := range courses {
				if _, err := tx.Exec("DELETE FROM course WHERE skill = ? AND material = ?", string(c.Skill), string(c.Material)); err != nil {
					return err
				}
			}
			if keying {
				if _, err := tx.Exec("DELETE FROM keyer"); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// ClearAll deletes all progress, the keying included, and keeps the settings.
func (db *DB) ClearAll() error {
	return db.change(func(tx *sql.Tx) error {
		_, err := tx.Exec("DELETE FROM course; DELETE FROM keyer")
		return err
	})
}

// load reads all progress into p, which is empty.
func (db *DB) load(p *Progress) error {
	ids, err := db.loadCourses(p)
	if err != nil {
		return err
	}
	for c, id := range ids {
		if err := db.loadAnswers(id, p.Courses[c]); err != nil {
			return err
		}
	}
	return db.loadKeying(p)
}

// loadCourses adds the record of every course to p, with its order and
// level alone, and returns the courses' rows.
func (db *DB) loadCourses(p *Progress) (map[drill.Course]int64, error) {
	ids := map[drill.Course]int64{}
	return ids, db.each("SELECT id, skill, material, level FROM course", nil, func(rows *sql.Rows) error {
		var id int64
		var skill, material string
		var level int
		if err := rows.Scan(&id, &skill, &material, &level); err != nil {
			return err
		}
		c, err := drill.ParseCourse(skill, material)
		if err != nil {
			return err
		}
		r := &drill.Record{Standing: koch.Standing{Level: level}, Stats: map[rune]*drill.CharStats{}}
		r.Fit(c, base)
		p.Courses[c], ids[c] = r, id
		return nil
	})
}

// loadAnswers fills r with the answers of the course in row id: the window at
// its level, the latest results of each character in its order, and what the
// results at its level say of the characters that sound alike.
func (db *DB) loadAnswers(id int64, r *drill.Record) error {
	err := db.each("SELECT correct FROM answer WHERE course = ? AND level = ? ORDER BY id DESC LIMIT ?",
		[]any{id, r.Standing.Level, koch.Window}, func(rows *sql.Rows) error {
			var correct bool
			err := rows.Scan(&correct)
			r.Standing.Recent = append(r.Standing.Recent, correct)
			return err
		})
	if err != nil {
		return err
	}
	slices.Reverse(r.Standing.Recent)
	for _, char := range r.Standing.Order {
		stats := &drill.CharStats{}
		err := db.each("SELECT correct, response_ms FROM result WHERE course = ? AND character = ? ORDER BY id DESC LIMIT ?",
			[]any{id, code.Label(string(char)), drill.HistoryLength}, func(rows *sql.Rows) error {
				var res drill.CharResult
				var ms sql.NullInt64
				err := rows.Scan(&res.Correct, &ms)
				res.Response = time.Duration(ms.Int64) * time.Millisecond
				stats.Results = append(stats.Results, res)
				return err
			})
		if err != nil {
			return err
		}
		if len(stats.Results) > 0 {
			slices.Reverse(stats.Results)
			r.Stats[char] = stats
		}
	}
	return db.loadLevel(id, r)
}

// loadLevel notes in r every result at its level of the course in row id. A
// character outside the course's order counts as unreadable.
func (db *DB) loadLevel(id int64, r *drill.Record) error {
	chars := map[string]rune{}
	for _, char := range r.Standing.Order {
		chars[code.Label(string(char))] = char
	}
	return db.each(`SELECT character, correct, mistaken FROM result WHERE course = ?
		AND item IN (SELECT item FROM answer WHERE course = ? AND level = ?) ORDER BY id`,
		[]any{id, id, r.Standing.Level}, func(rows *sql.Rows) error {
			var char string
			var mistaken sql.NullString
			var sent drill.Sent
			if err := rows.Scan(&char, &sent.Correct, &mistaken); err != nil {
				return err
			}
			sent.Char = chars[char]
			if mistaken.Valid {
				sent.Mistaken = cmp.Or(chars[mistaken.String], code.Unreadable)
			}
			r.Note(sent)
			return nil
		})
}

func (db *DB) loadKeying(p *Progress) error {
	err := db.each("SELECT name, dit_ms FROM keyer", nil, func(rows *sql.Rows) error {
		var name string
		var ms sql.NullFloat64
		err := rows.Scan(&name, &ms)
		p.Profile()[keyer.Kind(name)] = &keyer.Hand{Dit: time.Duration(math.Round(ms.Float64 * float64(time.Millisecond)))}
		return err
	})
	if err != nil {
		return err
	}
	err = db.each("SELECT name, part, dits, spread FROM rhythm JOIN keyer ON keyer = name", nil, func(rows *sql.Rows) error {
		var name, part string
		var s keyer.Spread
		if err := rows.Scan(&name, &part, &s.Dits, &s.Spread); err != nil {
			return err
		}
		h := p.Keying[keyer.Kind(name)]
		if h.Rhythm == nil {
			h.Rhythm = keyer.Rhythm{}
		}
		h.Rhythm[keyer.Part(part)] = s
		return nil
	})
	if err != nil {
		return err
	}
	return p.Keying.Validate()
}

// cleared returns the courses that a reset of c clears, every course of its
// skill when c has no material, and whether it clears the keying too.
func cleared(c drill.Course) (courses []drill.Course, keying bool) {
	if c.Material != "" {
		return []drill.Course{c}, false
	}
	for _, m := range drill.Offers(c.Skill) {
		courses = append(courses, drill.Course{Skill: c.Skill, Material: m})
	}
	return courses, c.Skill == drill.Send
}

func insertSitting(tx *sql.Tx, course int64, s *Sitting) (int64, error) {
	fwpm := s.Speed.WPM
	if s.Speed.Farnsworth() {
		fwpm = s.Speed.FWPM
	}
	res, err := tx.Exec("INSERT INTO sitting (course, started, wpm, fwpm, noise, keyer) VALUES (?, ?, ?, ?, ?, ?)",
		course, s.Started.UTC().Format(time.RFC3339), s.Speed.WPM, fwpm, s.Noise, null(string(s.Keyer)))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func insertItem(tx *sql.Tx, course, sitting int64, a drill.Answered, elapsed time.Duration) error {
	// A clock set back during the sitting can put the answer before its start.
	res, err := tx.Exec("INSERT INTO item (sitting, sent, answered, elapsed_ms) VALUES (?, ?, ?, ?)",
		sitting, a.Sent, a.Text, max(elapsed.Milliseconds(), 0))
	if err != nil {
		return err
	}
	item, err := res.LastInsertId()
	if err != nil {
		return err
	}
	for _, correct := range a.Answers {
		if _, err := tx.Exec("INSERT INTO answer (item, course, level, correct) VALUES (?, ?, ?, ?)",
			item, course, a.Level, correct); err != nil {
			return err
		}
	}
	for _, r := range a.Results {
		if _, err := tx.Exec("INSERT INTO result (item, course, character, correct, mistaken, response_ms) VALUES (?, ?, ?, ?, ?, ?)",
			item, course, code.Label(string(r.Char)), r.Correct, null(mistaken(r.Mistaken)), null(r.Response.Milliseconds())); err != nil {
			return err
		}
	}
	return nil
}

func saveHand(tx *sql.Tx, k keyer.Kind, h *keyer.Hand) error {
	if _, err := tx.Exec("INSERT INTO keyer (name, dit_ms) VALUES (?, ?) ON CONFLICT DO UPDATE SET dit_ms = excluded.dit_ms",
		string(k), null(float64(h.Dit)/float64(time.Millisecond))); err != nil {
		return err
	}
	for part, s := range h.Rhythm {
		if _, err := tx.Exec(`INSERT INTO rhythm (keyer, part, dits, spread) VALUES (?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET dits = excluded.dits, spread = excluded.spread`,
			string(k), string(part), s.Dits, s.Spread); err != nil {
			return err
		}
	}
	return nil
}

// mistaken names r as the mistaken column holds it, "" for none.
func mistaken(r rune) string {
	switch r {
	case 0:
		return ""
	case code.Unreadable:
		return "#"
	}
	return code.Label(string(r))
}

// null stores the zero value as NULL.
func null[T comparable](v T) sql.Null[T] {
	var zero T
	return sql.Null[T]{V: v, Valid: v != zero}
}
