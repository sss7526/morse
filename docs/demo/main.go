// Command demo writes the database the README's recordings run on: the
// default settings, a made-up callsign and 14 weeks of practice in the
// characters course of each skill, up to the time it runs. make demo runs it.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/sss7526/morse/internal/drill"
	"github.com/sss7526/morse/internal/store"
)

// The learner practices for days days, rests on the days from breakStart
// until breakEnd, and listens through noise from noiseStart until noiseEnd.
const (
	days       = 14 * 7
	breakStart = 40
	breakEnd   = 54
	noiseStart = 77
	noiseEnd   = 91
)

// habits holds the chance of practice in each skill on a day.
var habits = map[drill.Skill]float64{drill.Listen: 0.6, drill.Read: 0.3, drill.Flash: 0.12, drill.Send: 0.35}

// confused holds the character the learner takes some others for, once both
// have come up.
var confused = map[string]string{"U": "S", "N": "A", "A": "N", "P": "W", "L": "R", "W": "P", "S": "E"}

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
	return practice(db, settings, rand.New(rand.NewPCG(1, 2))) //nolint:gosec // The same answers on every run.
}

// practice plays the learner's sessions in the order of their days.
func practice(db *store.DB, settings store.Settings, rng *rand.Rand) error {
	progress := store.NewProgress()
	met := map[drill.Course]map[string]int{}
	today := time.Now()
	for day := range days {
		if day >= breakStart && day < breakEnd {
			continue
		}
		settings.Noise = 0
		if day >= noiseStart && day < noiseEnd {
			settings.Noise = 0.5
		}
		// The day's sessions end before the time the recording starts.
		at := today.AddDate(0, 0, day+1-days).Add(-time.Hour)
		for _, skill := range drill.Skills {
			c := drill.Course{Skill: skill, Material: drill.Characters}
			if met[c] == nil {
				met[c] = map[string]int{}
			}
			// Today's Listen session puts a point at the end of its trend.
			if rng.Float64() >= habits[skill] && (skill != drill.Listen || day < days-1) {
				continue
			}
			for range 1 + rng.IntN(2) {
				var err error
				if at, err = play(db, progress, c, settings, at, met[c], rng); err != nil {
					return fmt.Errorf("%s: %w", c.Name(), err)
				}
			}
		}
	}
	return nil
}

// play answers one session of c from start on, saves each answer, and returns
// the time the session ends. The learner gets a character right more often and
// faster with each time met, which play counts.
func play(db *store.DB, progress *store.Progress, c drill.Course, settings store.Settings, start time.Time, met map[string]int, rng *rand.Rand) (time.Time, error) {
	session, sitting, err := progress.Start(c, settings, start, rng)
	if err != nil {
		return start, err
	}
	now := start
	for {
		prompt, ok := session.Next()
		if !ok {
			return now, nil
		}
		if prompt.Intro {
			continue
		}
		sent := prompt.Word().Text()
		practiced := float64(met[sent])
		met[sent]++
		chance := 0.92 - 0.35*math.Exp(-practiced/25)
		if met[confused[sent]] > 0 {
			chance -= 0.08
		}
		if c.Skill == drill.Listen && settings.Noise > 0 {
			chance -= 0.12
		}
		answer := sent
		if rng.Float64() >= chance {
			if answer = confused[sent]; met[answer] == 0 || rng.IntN(4) == 0 {
				known := progress.Standing(c).Characters()
				at := rng.IntN(len(known))
				if string(known[at]) == sent {
					at = (at + 1) % len(known)
				}
				answer = string(known[at])
			}
		}
		now = now.Add(time.Duration(2+rng.IntN(5)) * time.Second)
		session.Expect(now)
		response := time.Duration((500 + 1100*math.Exp(-practiced/60)) * (0.8 + 0.4*rng.Float64()) * float64(time.Millisecond))
		now = now.Add(response)
		if _, ok := session.Answer(answer, now); !ok {
			return now, fmt.Errorf("the session refused %q", answer)
		}
		if err := db.Save(sitting, session.Answered(), progress.Keying, now); err != nil {
			return now, err
		}
	}
}
