# Milestone 17: Start at your level

Status: planned. A prototype of steps 1 to 3 passed the existing tests, lint and
a run of the program in a terminal, and the code below comes from it.

**Goal:** a learner who knows some Morse starts each skill at the level they
have reached, after a check of about two minutes.

**Why:** a level takes at least 50 answers, and nothing skips one. Medians from
the drill engine, with one second an answer:

| a learner who knows every character | answers | sessions | time |
|---|---|---|---|
| until Phrases opens (level 32) | 1,538 | 31 | |
| to finish Characters | 2,008 | 41 | 70 min |
| to finish the other leveled materials, Prosigns aside | 6,334 | | |

Listen and Send each ask for all of it.

| step | adds | checked by |
|---|---|---|
| 1 | the check in the engine | `koch` and `drill` tests |
| 2 | saving, carrying and clearing the level | `store` tests |
| 3 | the menu key, the check's screen, its result and its log | `tui` tests |
| 4 | the README, PLAN.md, a review and its fixes | `make ci`, then the run by hand |

Each step is one commit on `main`. Before each, run `make fmt` and `make ci`, and
apply the layout rules in PLAN.md.

## What the learner sees

The menu offers the check on the selected row, while its course of Characters has
no answers:

```
> L  Listen  ‹ Characters ›     hear a character, press its key
      level 2 of 41  K M  (not started)   C checks what you know
...
L R F S start   arrows choose   C check   P progress   O settings   Q quit
```

The check, and what it says about a first miss:

```
Listen check   12 of 41 checked   level 11
```
```
Not that one

it comes back later
```

Its result:

```
Listen check

You start at level 41 of 41.
Your next session introduces . = ,

Also moved up: Groups, Words, Callsigns, Q-codes, Abbreviations and Phrases

Enter menu   Q quit
```

A beginner who presses L sees the drill they see without this milestone.

## Decisions

**D1. The check is a `drill.Session` with a `check` in it.** The sound, the lamp,
the keying and the answer rules serve both. Each answer saves, so Esc or a crash
keeps the level reached.

**D2. The check asks five characters at a time, in random order within the
five.** Learners who used another Koch trainer may have the order by heart, and
could name the next character without hearing it.

**D3. Characters missed in a five come once more after it.** The first miss shows
no answer and plays nothing, since a second try after the answer proves nothing.
The second miss shows and plays the answer, as a drill does.

**D4. The check ends after a five with three characters missed twice,** or after
the last character.

**D5. The level becomes the position of the furthest character answered right,**
and never goes down.

**D6. A character missed twice leaves no result.** The next session introduces it
as new, as `NewSession` does for every unlocked character with no results. D4
allows two such characters in each five passed.

**D7. The check counts nothing toward the 90%.** It writes no `answer` rows, so
the unlock window starts empty, and the Activity, Courses and Trend pages leave
the check out. Its right answers write `result` rows, which weigh the draw and
show on the Characters page.

**D8. The level carries to the skill's other open materials that hold no
answers.** Each takes the run of unlocked characters at the front of its own
order:

| check ends at | Groups | Words (of 26) | Callsigns (37) | Q-codes (18) | Abbreviations (28) | Phrases (42) |
|---|---|---|---|---|---|---|
| 13 | 13 | 13 | locked | locked | 12 | locked |
| 26 | 26 | 21 | 23 | 15 | 19 | locked |
| 41 | 41 | 26 | 37 | 18 | 28 | 30 |

- Without it, a learner placed at 41 opens Groups to K and M, and Words to the
  words that eight letters spell.
- PLAN.md keeps the courses apart, since copying a stream tests more than one
  character at a time. That protects a learner who is still learning the
  characters, and the check finds the ones who know them.
- Phrases stops at 30, before AR. Prosigns and My calls stay as they are.
- `Carry` and `Place` stand apart from the check, so removing the carry touches
  nothing else.

**D9. Resetting a skill's Characters also clears its courses that have a level
and no answers.** Otherwise a learner who starts over finds Groups at 41
characters.

**D10. The check stays available until the course of Characters is complete.** On
a course with answers it asks only the characters past its level. A learner it
stopped too early can press C again.

**D11. A sitting raises its course by one level at most past its last answer.**
`Sittings` reads a sitting's `Next` from the course's level at the next one. With
a check in between, Activity would credit the earlier sitting with every
character the check unlocked.

**D12. The check hides the grid of unlocked characters.** The character asked for
is never among them on a first try, so the grid would narrow the guess.

**D13. Each skill has its own check.** Copying by ear says nothing about reading a
lamp or sending.

## What the simulations say

### The stopping rule

Means of 8,000 simulated learners each: unknown characters below the level, known
ones above it, and prompts. "First n" knows the first 2 to 41 characters, and
"recites" also knows the order by heart.

| learner | 3 missed of the last 6, in order | 3 of the last 6, shuffled in fives | **fives, 3 missed** |
|---|---|---|---|
| knows nothing | 2.1, 0, 7 | 2.2, 0, 7 | **2.3, 0, 10** |
| first n | 0.4, 0, 29 | 0.5, 0, 29 | **0.7, 0, 31** |
| first n, recites | 19.5, 0, 41 | 4.8, 0, 31 | **6.8, 0, 34** |
| all but punctuation | 5.0, 0.1, 47 | 4.4, 5.7, 40 | **5.0, 0, 47** |
| letters only | 5.1, 5.0, 33 | 3.7, 5.9, 30 | **3.6, 5.7, 32** |
| a random 80% | 5.0, 11.3, 33 | 4.9, 10.8, 33 | **6.3, 5.6, 42** |
| all, right 85% of the time | 0, 0.1, 47 | 0, 0.1, 47 | **0, 0, 47** |

Fives with three missed also needs the least code: no window of results and no
count of prompts between tries.

### The drills after it

Medians of 60 learners. A missed character's accuracy closes 10% of its distance
to 97% with each answer. "Done" means level 41 with every character at 80% or
better.

| learner | placed at | new characters | first session right | answers to done | without the check |
|---|---|---|---|---|---|
| knows nothing | 2 | 2 | 60% | 3,950 | 3,950 |
| first 10 | 10 | 0 | 96% | 3,200 | 3,650 |
| first 25 | 25 | 0 | 98% | 1,700 | 2,900 |
| letters only | 23 | 3 | 76% | 1,650 | 2,850 |
| all but punctuation | 41 | 5 | 76% | 500 | 2,300 |
| a random 80% | 41 | 6 | 66% | 600 | 2,400 |
| a random 60% | 9 | 4 | 60% | 2,550 | 2,800 |
| E T A O I N S H R D L U | 13 | 4 | 60% | 2,900 | 3,450 |
| all | 41 | 0 | 98% | 50 | 2,050 |

- With slower learning (4%), every learner but the one who knows nothing still
  finishes sooner, by 4% to 98%. That one needs 7,550 answers against 7,450,
  within the scatter of 60 runs.
- The check helps least where knowledge has gaps near the start of the order, and
  the first session is harder there.
- Under the 3 of 6 rule, a lower level that weighs misses against right answers
  finished later for most learners, so D5 keeps the simple rule.

### A straight key that has learned nothing

400 checks at each speed, over the first 12 characters. The second try is enough
from 8 WPM up, so the Send check needs no warm-up. In this run the second try came
after three other characters.

| sender | missed once | missed twice |
|---|---|---|
| 5 WPM | 30% | 7% |
| 8 WPM | 8% | 0.1% or less |
| 10 WPM | 2% to 4% | 0% |
| 12 WPM and up | under 3% | 0% |

### The time

The 41 characters sound for 26 seconds at 20 WPM. With one second to answer and
the half second pause, 41 to 48 prompts take a minute and a half to two minutes.

## Step 1: the engine

`internal/koch/standing.go`, after `Complete`:

```go
// Raise moves the course up to level and clears Recent. It changes nothing in
// a course at or above level.
func (s *Standing) Raise(level int) {
	if s.Level >= level {
		return
	}
	s.Level = level
	s.Recent = nil
}
```

`internal/drill/check.go`:

```go
package drill

import (
	"math/rand/v2"
	"slices"
)

const (
	// checkBlock is how many characters a check asks at a time, shuffled, so a
	// learner who has the order by heart cannot tell which comes next.
	checkBlock = 5
	// checkMisses characters missed twice in one block end the check.
	checkMisses = 3
)

// check finds the learner's level. It asks each character of a block once, then
// those missed a second time, and goes on to the next block.
type check struct {
	total, settled int
	// queue holds the characters of the blocks to come, and block those of this
	// one still to ask.
	queue, block []rune
	// again holds the characters of the block missed once, second reports whether
	// block holds their second try, and missed counts those missed twice.
	again  []rune
	second bool
	missed int
}

// NewCheck starts a session that finds the learner's level in c, a course of
// Characters. It asks for the characters past the record's level, or for every
// one when the record has no answers, and raises the level to each it gets right.
// Its answers join no window, so they count nothing toward the next character.
func NewCheck(c Course, record *Record, rng *rand.Rand) *Session {
	queue := []rune(record.Standing.Order)
	if len(record.Stats) > 0 {
		queue = queue[record.Standing.Level:]
	}
	for block := range slices.Chunk(queue, checkBlock) {
		rng.Shuffle(len(block), func(i, j int) { block[i], block[j] = block[j], block[i] })
	}
	return &Session{course: c, record: record, rng: rng, check: &check{total: len(queue), queue: queue}}
}

// Checked returns how many characters a check has settled, of how many it may
// ask, and zeros for a drill.
func (s *Session) Checked() (settled, total int) {
	if s.check == nil {
		return 0, 0
	}
	return s.check.settled, s.check.total
}

// settle scores a check's answer, and reports whether its character comes back.
// A right answer raises the level to the character. A miss leaves no result, so
// a drill introduces the character as new.
func (s *Session) settle(sent Sent) (again bool) {
	if again = s.check.settle(sent.Char, sent.Correct); !sent.Correct {
		return again
	}
	s.record.Standing.Raise(slices.Index([]rune(s.record.Standing.Order), sent.Char) + 1)
	s.scored.Next = s.record.Standing.Level
	s.add(sent)
	return false
}

// unanswered returns the unlocked characters the record has no answers for.
func (s *Session) unanswered() []rune {
	return slices.DeleteFunc(slices.Clone(s.record.Standing.Characters()), func(r rune) bool {
		_, answered := s.record.Stats[r]
		return answered
	})
}

// next returns the character to ask for. The check is not done.
func (k *check) next() rune {
	if len(k.block) == 0 {
		k.second = len(k.again) > 0
		if k.second {
			k.block, k.again = k.again, nil
		} else {
			n := min(checkBlock, len(k.queue))
			k.block, k.queue, k.missed = k.queue[:n], k.queue[n:], 0
		}
	}
	r := k.block[0]
	k.block = k.block[1:]
	return r
}

// settle notes the answer to r, the character asked for, and reports whether r
// comes back.
func (k *check) settle(r rune, right bool) (again bool) {
	if !right && !k.second {
		k.again = append(k.again, r)
		return true
	}
	k.settled++
	if !right {
		k.missed++
	}
	return false
}

func (k *check) done() bool {
	return len(k.block)+len(k.again) == 0 && (len(k.queue) == 0 || k.missed >= checkMisses)
}
```

`internal/drill/material.go`, after `Opens`:

```go
// LevelFrom returns the level m's course starts at for a learner who knows the
// characters known: the length of the run of them at the front of m's order over
// base, and at least the level a new course starts at.
func (m Material) LevelFrom(base string, known []rune) int {
	order := []rune(m.order(base))
	run := slices.IndexFunc(order, func(r rune) bool { return !slices.Contains(known, r) })
	if run < 0 {
		run = len(order)
	}
	return max(run, m.startLevel(base))
}
```

Edits:

| file | change |
|---|---|
| `drill.go`, `Session` | `check *check`, nil in a drill |
| `drill.go`, `Result` | `Again bool`: a check's first miss, which comes back later |
| `drill.go`, `Next` | after `done`: `case s.check != nil: return s.ask(s.check.next()), true` |
| `drill.go`, `ask(r rune) Prompt` | new, from the last two lines of `Next`, which calls it with `s.pick()` |
| `drill.go`, `done` | returns `s.check.done()` in a check |
| `drill.go`, `score` | before the wrong answer's `Mistaken`: in a check, set `res.Again = s.settle(sent)` and return `res` |
| `summary.go`, `Summary` | `Check bool`, and `Missed []rune` from `unanswered` |

Tests in `check_test.go`, over a helper `runCheck(t, record, known)` that answers
right for the characters in `known`:

- `TestCheckAsksEachCharacterOnce`
- `TestCheckShufflesNeighbors`: each five holds the order's five, and the whole
  differs from the order
- `TestCheckRaisesTheLevelToEachRightAnswer`, in `Standing` and `Answered().Next`
- `TestCheckAsksAMissedCharacterAgainAfterItsBlock`
- `TestCheckEndsAfterABlockWithThreeMissed`: S, N and A unknown ends at level 10;
  S and N, or S, N, L and W, goes on to 41
- `TestCheckOfABeginnerAsksOneBlock`: ten prompts, level 2, no results
- `TestCheckLeavesAMissedCharacterToTheNextSession`
- `TestCheckCountsNothingTowardTheNextCharacter`
- `TestCheckOfAStartedCourseAsksPastItsLevel`, and keeps the window when it raises
  nothing
- `material_test.go`: `TestLevelFrom` over D8's table, with each locked material
  at its first level
- `standing_test.go`: `TestRaise`, up, level and down

## Step 2: the store

`internal/store/session.go`. `newSitting(c, s, now)` holds the end of `Start`,
which both now call:

```go
// Check makes a session that finds the learner's level in skill's character
// course, and the sitting its answers save under, as Start does.
func (p *Progress) Check(skill drill.Skill, s Settings, now time.Time, rng *rand.Rand) (*drill.Session, *Sitting) {
	c := drill.Course{Skill: skill, Material: drill.Characters}
	record := p.record(c)
	p.Courses[c] = record
	return drill.NewCheck(c, record, rng), newSitting(c, s, now)
}

// Carry raises skill's other open materials that hold no answers to the level
// that the characters its character course has unlocked give them. It returns
// the levels it changed.
func (p *Progress) Carry(skill drill.Skill) map[drill.Course]int {
	known := p.Standing(drill.Course{Skill: skill, Material: drill.Characters}).Characters()
	levels := map[drill.Course]int{}
	for _, m := range drill.Offers(skill) {
		c := drill.Course{Skill: skill, Material: m}
		if m == drill.Characters || m == drill.MyCalls || p.Started(c) || !p.Opens(c).Open() {
			continue
		}
		record := p.record(c)
		if level := m.LevelFrom(base, known); level > record.Standing.Level {
			record.Standing.Raise(level)
			p.Courses[c], levels[c] = record, level
		}
	}
	return levels
}
```

`internal/store/progress.go`. `saveLevel(tx, c, level) (id, error)` holds the
upsert at the top of `Save`, which both now call:

```go
// Place saves the levels Progress.Carry returned, all of them or none.
func (db *DB) Place(levels map[drill.Course]int) error {
	return db.change(func(tx *sql.Tx) error {
		for c, level := range levels {
			if _, err := saveLevel(tx, c, level); err != nil {
				return err
			}
		}
		return nil
	})
}
```

Edits:

| where | change |
|---|---|
| `Progress.Clear` | for Characters, also delete each of the skill's courses that is not `Started` |
| `DB.Clear` | for Characters, also run the statement below |
| `history.go`, `Sittings` | both places that set `Next` cap it at `Last+1` (D11) |
| comments | `Next` is the level after the sitting; `Sittings` leaves out the checks |

```sql
DELETE FROM course WHERE skill = ?
  AND NOT EXISTS (SELECT 1 FROM sitting WHERE sitting.course = course.id)
```

The schema and its format stay: a `course` row can hold a level with no sitting,
and an `item` row needs no `answer` row.

Tests in `session_test.go`, `progress_test.go` and `history_test.go`:

- `TestCheckSavesAndLoads`: the level, the results, an empty window, and the
  carried levels
- `TestCarryLeavesStartedAndLockedCourses`
- `TestCarryChangesNothingAtTheFirstLevel`
- `TestClearingCharactersClearsTheCarriedLevels`, in memory and in the file, and
  keeps a carried course that has answers
- `TestSittingsLeaveOutACheck`, with the sitting before it capped at `Last+1`

## Step 3: the screens

`internal/tui/check.go` holds `newCheck`, `checking`, `finishCheck`, the check's
view, its results and the panel of a first miss:

```go
// finishCheck gives the skill's other materials the level the check found, and
// returns the check's results.
func (d *drillScreen) finishCheck(status string) *results {
	levels := d.cfg.Progress.Carry(d.course.Skill)
	if len(levels) > 0 {
		notice := d.cfg.keep("levels not saved", func(s Store) error { return s.Place(levels) })
		status = strings.TrimSpace(status + "\n" + notice)
	}
	r := newResults(d.cfg, d.session.Summary(), status)
	for _, m := range drill.Offers(d.course.Skill) {
		if _, ok := levels[drill.Course{Skill: d.course.Skill, Material: m}]; ok {
			r.carried = append(r.carried, m)
		}
	}
	return r
}
```

`internal/tui/menu.go`:

```go
// checkKey returns the binding of the check, enabled while the selected row
// shows a course of Characters with characters left to unlock.
func (m *menu) checkKey() key.Binding {
	k := menuKeys.check
	item := menuItems[m.selected]
	course := drill.Course{Skill: item.skill, Material: item.materials[m.choice(item)].material}
	k.SetEnabled(!m.free(item) && course.Material == drill.Characters && !m.cfg.Progress.Standing(course).Complete())
	return k
}
```

| file | change |
|---|---|
| `keys.go` | `menuKeys.check` on `c`, with the help "check" |
| `menu.go`, `update` | `m.checkKey()` calls `startCheck`, which asks `soundNotice` first, as `start` does |
| `menu.go`, `view` | the offer on the selected row's progress line until the course has an answer, and `m.checkKey()` in the help line after the arrows |
| `config.go`, `Store` | `Place(levels map[drill.Course]int) error` |
| `config.go` | `sessionSettings()`: the settings with `keyer()` as the keyer |
| `drill.go`, `newDrill` | the part after `Progress.Start` moves to `newDrillScreen(cfg, course, session, sitting)`, which `newCheck` calls too |
| `drill.go`, `feedback` | a first miss outside Listen moves on after `wrongHold` |
| `drill.go`, `compare` | a first miss plays nothing new; in Listen it waits for the prompt's own sound |
| `drill.go`, `waitsForEnter` | false in a check, where `=` would wait for its meaning |
| `drill.go`, `panel` | a first miss shows `againPanel()`, before the Send panel can show the code |
| `drill.go`, `view` | a check draws `checkView()`: no grid, no score |
| `drill.go`, `finish` | a check returns `finishCheck(status)` |
| `results.go` | a check's summary draws `checkView()` |
| `log.go`, `noteAnswer` | `right` comes from `d.result` when there is one, since a check has no `Answers` |
| `log.go`, `noteSession` | `check=true` in a check, and nothing in a drill |

Tests in `check_test.go`, with `TestHelpLines` and the store fake updated:

- `TestCheckEverySkill`: right on 0, 26 and 41 characters in each skill. Every
  screen fits 80 by 24, a first miss shows neither the character nor its code, and
  the result names the level, the new characters and the materials
- `TestCheckAgainPlaysNothing`, and the second miss plays the comparison
- `TestCheckDoesNotWaitAtAMeaning`, on `=`
- `TestCheckOnThePaddles`: tap and iambic
- `TestLeavingACheckKeepsTheLevel`: Esc twice, with the carry saved
- `TestCheckShowsAFailedSave`, from `Place`
- `TestCheckIsLogged`: `check=true`, and `right=false` on a miss
- `TestMenuOffersTheCheck`: on a new course, on a started one only in the help
  line, and not on a finished course, another material or free keying

## Step 4: the documents and the review

README, a section after the menu's tables:

> ### Already know some Morse?
>
> Select a skill's Characters row and press **C**. The check asks for each
> character once, five at a time, and gives a missed one a second try. It stops
> after a five with three misses.
>
> You start at the furthest character you got right. The next session introduces
> any you missed on the way, and the skill's other materials move up too, unless
> you have started them. Each skill has its own check.
>
> Press **C** again later to check the characters past your level.

| document | change |
|---|---|
| README, the menu's keys | **C**: check which characters you know |
| README, Resetting progress | resetting Characters also returns the skill's materials you have not started to their first level |
| PLAN.md, Training | the check: fives in random order, a second try, the end after three misses in a five, and no part in the 90%; why the level carries (D8) |
| PLAN.md, What comes next | the item goes; Open questions takes what the table below still holds |
| `docs/menu.gif` | `make demo-menu`, since the help line gains C |

Then the review, its fixes, and the layout checks. Delete this file once the run
by hand passes.

## Run by hand

1. A new database, C on Listen, all answered: level 41 within about two minutes.
2. A few characters missed twice: the result lists them, and the next session
   introduces them.
3. Esc twice midway: the menu shows the level reached. C again asks only the rest.
4. C on Send with the straight key, and with a paddle.
5. After a check to 41: Words starts with longer words, and Groups with all 41
   characters. Judge whether Groups is a fair start.
6. Reset Listen Characters: Groups is back at K and M.
7. A beginner's path: L on a new database, unchanged but for the offer.

## Open until learners run it

| question | settled by |
|---|---|
| Groups at the carried level is a fair start | run 5, then learners; if it is too hard, Groups leaves the carry |
| Two unknown characters in each five is a bearable start | the first session's accuracy after a check; the simulation says 50% to 76% |
| One right answer places a character well enough | how often a placed character falls below 80% in its next 10 answers |

## Do not

- Add a schema change, a setting or a flag.
- Write `answer` rows from a check, or a result for a miss.
- Show or play the answer on a first miss.
- Change the unlock rule, or how a drill draws and introduces characters.

## Left out

| what | why |
|---|---|
| choosing a level by hand | learners misjudge theirs, and the check takes two minutes |
| lowering a level | a reset does it |
| unlocking faster after good drills | at 15 answers a level, the 39 unlocks would still take 585 |
| a time limit on answers | slow answers already raise a character's weight in the draw |
| checks in the progress pages | they would mix a test with practice |
