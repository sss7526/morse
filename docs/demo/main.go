// Command demo writes the database the README's recordings run on: the
// default settings, a made-up callsign and a learner partway through the
// characters course of each skill. make demo runs it.
package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"time"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

// answers fills the window the menu's score covers. A right answer comes with
// a chance of right in 100, under the 90% that would raise the level.
const (
	answers = 60
	right   = 80
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: demo FILE")
		os.Exit(2)
	}
	if err := write(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "demo:", err)
		os.Exit(1)
	}
}

// write creates the database at path, which must not hold one yet.
func write(path string) (err error) {
	if _, err := os.Stat(path); err == nil { //nolint:gosec // The caller chooses the file.
		return fmt.Errorf("%s exists", path)
	}
	db, err := store.Open(path)
	if err != nil {
		return err
	}
	defer func() {
		if closed := db.Close(); err == nil {
			err = closed
		}
	}()
	settings := store.DefaultSettings()
	settings.Callsign = "W1XYZ"
	if err := db.SaveSettings(settings); err != nil {
		return err
	}
	settings.Session = answers
	progress := store.NewProgress()
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // The same answers on every run.
	levels := map[drill.Skill]int{drill.Listen: 12, drill.Read: 15, drill.Flash: 5, drill.Send: 9}
	for _, skill := range drill.Skills {
		c := drill.Course{Skill: skill, Material: drill.Characters}
		if err := play(db, progress, c, levels[skill], settings, rng); err != nil {
			return fmt.Errorf("%s: %w", c.Name(), err)
		}
	}
	return nil
}

// play answers one session of c at level, saving each answer.
func play(db *store.DB, progress *store.Progress, c drill.Course, level int, settings store.Settings, rng *rand.Rand) error {
	now := time.Now()
	// The first Start adds the record whose level the second one plays at.
	if _, _, err := progress.Start(c, settings, now, rng); err != nil {
		return err
	}
	progress.Courses[c].Standing.Level = level
	session, sitting, err := progress.Start(c, settings, now, rng)
	if err != nil {
		return err
	}
	for {
		prompt, ok := session.Next()
		if !ok {
			return nil
		}
		if prompt.Intro {
			continue
		}
		answer := prompt.Word().Text()
		if rng.IntN(100) >= right {
			answer = "7" // Past every level here.
		}
		session.Expect(now)
		if _, ok := session.Answer(answer, now.Add(600*time.Millisecond)); !ok {
			return fmt.Errorf("the session refused %q", answer)
		}
		if err := db.Save(sitting, session.Answered(), progress.Keying, now); err != nil {
			return err
		}
	}
}
