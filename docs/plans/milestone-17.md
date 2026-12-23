# Milestone 17: Start at your level

Status: planned.

**Goal:** a learner who knows some Morse starts each skill at the level they
have reached, after a check of about two minutes.

**Why:** a level takes at least 50 answers, and nothing skips one. In simulation
a learner who makes no mistake gives about 1,540 answers before Phrases opens and
2,000 to finish Characters, in Listen and again in Send. The other materials keep
levels of their own: finishing Groups, Words, Callsigns, Q-codes and
Abbreviations takes 94 more unlocks, at 50 answers or more each.

| step | adds | checked by |
|---|---|---|
| 1 | the check in the engine | `koch` and `drill` tests |
| 2 | starting, saving and carrying the level | `store` and `stats` tests |
| 3 | the menu key, the check's screen and its result | `tui` tests |
| 4 | the README, PLAN.md, a review and its fixes | `make ci`, then the run by hand |

Each step is one commit on `main`. Before each, run `make fmt` and `make ci`.

## What the learner sees

The selected row of a Characters course with no answers offers the check:

```
> L  Listen  ‹ Characters ›     hear a character, press its key
      level 2 of 41  K M  (not started)   C checks what you know
```

C starts it. The check asks each character once, in course order, with no
introductions:

```
        Listen check   character 12 of 41   level 11
```

Its result says where the course starts:

```
Listen check

You start at level 26 of 41.
New to you: . = ,

Groups, Words, Callsigns and Abbreviations start from here too.

Enter menu   Q quit
```

A beginner who presses L sees what they see today.

## Decisions

**D1. The check is a drill session that moves the level with each right
answer.** `drill.Session` gains a mode, so the screen, the keying and the answer
rules stay as they are, and each answer saves as it does now. A crash or Esc
midway keeps the level reached.

**D2. Each character comes once, in course order.** An answer is typed or keyed,
so a guess has about one chance in 41. The level becomes the position of the
furthest character answered right, and never goes down.

**D3. A missed character comes back once, after three others.** One slip should
not end the check. The first miss shows "again later" and no answer, since a
character shown and asked again proves nothing. The second miss shows the answer
as a drill does.

**D4. The check ends when 3 of the last 6 characters were missed twice,** or
after the last character. The figures are below.

**D5. A character missed twice leaves no result.** The course unlocks it when
the level passes it, and the next session introduces it as new, as
`drill.NewSession` does for every unlocked character with no results. In a trial
at level 26 with `.`, `=` and `,` missed, the next session introduced those
three, asked each of them 3 or 4 times in 50 answers, and unlocked the next
character.

**D6. The check counts nothing toward the 90%.** Its prompts save with no
`answer` rows, so the unlock window starts empty and the check stays out of the
Activity, Courses and Trend pages. A right answer saves its result and response
time, which weigh the draw.

**D7. The level carries to the skill's other materials that have no answers.**
Each starts at the end of the run of characters, from the front of
its own order, that the Characters course has unlocked, and never below its own
first level:

| check ends at | Groups | Words (of 26) | Callsigns (37) | Q-codes (18) | Abbreviations (28) | Phrases (42) |
|---|---|---|---|---|---|---|
| 13 | 13 | 13 | locked | locked | 12 | locked |
| 26 | 26 | 21 | 23 | 15 | 19 | locked |
| 41 | 41 | 26 | 37 | 18 | 28 | 30 |

- For it: without it a learner placed at 41 opens Words to the 41 words that
  eight letters spell, and Groups to K and M.
- Against it: PLAN.md keeps the courses apart, since copying a stream tests more
  than one character at a time. A learner can find Groups at 41 characters too
  hard, and the way down is a reset, which starts Groups at K and M.
- It carries because the separate courses protect a learner who is still learning
  the characters, and the check finds the ones who know them.
- `Carry` and `Place` stand apart from the check, so taking the carry out again
  touches nothing else.
- Phrases stops at 30, before AR. Prosigns and My calls stay as they are. A
  course reached by drilling carries nothing, as today.

**D8. The check stays available until the Characters course is complete.** On a
course with answers it asks only the characters past its level. The row offers
it before the first answer, and the README names the key for later.

**D9. Each skill has its own check.** Copying by ear says nothing about reading a
lamp or sending.

## The stopping rule

4,000 simulated learners of each kind. "Unknown" counts the characters below the
level that the learner does not know.

| learner | first miss ends it | 3 misses in all | **3 of the last 6** |
|---|---|---|---|
| knows nothing | level 2, 1 answer | 2, 7 answers | **2, 7 answers** |
| the first 10 | 10 | 10 | **10, 18 answers** |
| the first 25 | 16 | 25 | **25, 33 answers** |
| all but punctuation | 13 | 24 | **41, 47 answers, 5 unknown** |
| letters only | 13 | 23 | **26, 33 answers, 5 unknown** |
| all, right 85% of the time | 4 | 41 | **41, 47 answers** |
| all, right 97% of the time | 22 | 41 | **41, 42 answers** |

Levels are medians, and every column but the first asks a missed character
twice. Three misses in a row also ends well for most, and puts "letters only" at
41 with 15 characters unknown.

## Step 1: the engine

`internal/koch/standing.go`:

```go
// Raise moves the course up to level and clears Recent. It changes nothing at
// or above level.
func (s *Standing) Raise(level int)
```

`internal/drill/check.go`, with `check_test.go`:

```go
const (
	checkWait   = 3 // characters between a miss and its second try
	checkMisses = 3 // characters missed twice that end the check,
	checkSpan   = 6 // among the latest settled
)

// NewCheck starts a session that finds the learner's level in course c.
func NewCheck(c Course, record *Record) *Session

// check is a session's place in the check: the characters to ask, those due a
// second try, and how the latest settled.
type check struct{ ... }

func (k *check) next() (rune, bool)
func (k *check) settle(r rune, right bool) (final bool)
```

- `Session` gains `check *check`, nil in a drill. `Next`, `done` and `score`
  branch on it. The draw, the introductions, `count` and `unlock` stay out of a
  check.
- `Result` gains `Again bool`, set on a first miss.
- `Answered` holds `Level`, `Next`, `Sent` and `Text`. `Answers` stays nil, and
  `Results` holds a right answer alone.
- `Summary` gains `Check bool` and `Missed []rune`, the unlocked characters
  without a result.
- `NewCheck` asks the whole order when the record has no results, and otherwise
  the characters past its level.

Tests:

- `TestCheckAsksEachCharacterOnceInOrder`
- `TestCheckRaisesTheLevelWithEachRightAnswer`, and level 2 after K alone
- `TestCheckAsksAMissedCharacterAgainAfterThreeOthers`, and at once when fewer
  are left
- `TestCheckEndsAtThreeMissesInSix`, and goes on with the third miss seventh
- `TestCheckGivesAMissedCharacterNoResult`, then `NewSession` introduces it
- `TestCheckCountsNothingTowardTheWindow`
- `TestCheckOfAStartedCourseAsksPastItsLevel`, and never lowers it
- `TestCheckTakesAKeyedPattern`
- `koch`: `TestRaise`

## Step 2: the store

`internal/drill/material.go`:

```go
// LevelFrom returns the level m's course starts at once the character course
// over base has unlocked known: the length of the run of known characters at
// the front of m's order, and at least m's first level.
func (m Material) LevelFrom(base string, known []rune) int
```

`internal/store`:

```go
// Check makes a session that finds the learner's level in skill's character
// course, and the sitting its answers save under.
func (p *Progress) Check(skill drill.Skill, s Settings, now time.Time) (*drill.Session, *Sitting)

// Carry raises skill's other materials that hold no answers to the level the
// character course gives them, and returns the levels it set.
func (p *Progress) Carry(skill drill.Skill) map[drill.Course]int

// Place saves the levels Carry returned, all of them or none.
func (db *DB) Place(levels map[drill.Course]int) error
```

- `Start` and `Check` share the code that makes a `Sitting`.
- The schema stays at its format: `course` rows already hold a level without
  answers, and `item` rows need no `answer` rows.
- `Carry` leaves out Characters, Prosigns, My calls, and any material still
  locked.

Tests:

- `TestCheckSavesAndLoads`: the level, the results, no window, and the missed
  characters without statistics
- `TestSittingsLeaveOutACheck`: `Sittings` returns the drills around it, and the
  one before it has the raised level as its `Next`
- `TestCarry` over the table in D7, a started material left alone, and
  `TestPlaceThenLoad`
- `TestResetAfterCarry`: a material starts at its first level again
- `stats`: `TestSessionsPerLevelAcrossARaise`. `SessionsPerLevel` leaves out the
  levels no sitting holds, so a raise adds none; the test keeps it so

## Step 3: the screens

- `keys.go`: `menuKeys.check` on `c`, with the help "check". It shows while the
  selected row holds an incomplete Characters course.
- `menu.go`: C starts the check through the same sound check as the row. The
  offer sits on the progress line of the selected row, so the menu grows no line.
- `check.go`: `newCheck(cfg, skill)` builds a `drillScreen` on `Progress.Check`,
  and holds the header, the "again later" panel and `checkResults`.
- `drill.go`: `newDrill` and `newCheck` share a constructor that takes the
  session and the sitting. `feedback` and `compare` play nothing for
  `Result.Again` and move on after the pause.
- `finish` calls `Carry` and `Place` through `cfg.keep`, so a failed save shows
  as it does in a drill.
- Read and Flash keep their feedback times. Listen keeps its noise setting.

Tests: the offer on a new course, on a started one and on a complete one; C on a
row with another material does nothing; a first miss shows no answer and plays
nothing; the second plays the comparison; Esc twice keeps the level; the result
names the level, the new characters and the materials; the screen fits 80 by 24
with every material listed; a check in Send on the tap paddle and the straight
key.

## Step 4: the documents and the review

- README, under "Getting started": "Already know some Morse?" with the key, what
  it asks and what it sets. The menu table gains C.
- PLAN.md: "Training" gains the check's rules and the reason for D4 and D7. The
  item under "What comes next" goes.
- `docs/demo`: record the menu again if the offer shows in it.
- The review, its fixes, and the zen checks.

## Run by hand

1. A new database, `C` on Listen, all answered: level 41, and about two minutes.
2. A few characters missed on purpose: "again later", then the result lists them
   and the next session introduces them.
3. Esc twice midway: the menu shows the level reached.
4. `C` on Send with the straight key, and with a paddle.
5. Words after the check: longer words from the first prompt. Groups after it:
   whether 41 characters at once is a fair start.
6. A beginner's path: L on a new database, unchanged but for the offer.

## Open until learners run it

| question | settled by |
|---|---|
| A placed learner reaches 90% within a session or two | the first sessions of real operators |
| On the straight key the first answers read against a saved or default dit, so a slow sender can miss K twice | step 3's run by hand; if so, the Send check first asks for a few characters it does not score |
| Groups at the carried level is a fair start | the run by hand, then learners; if it is too hard, Groups leaves the carry |
| One right answer places a character well enough | how often a placed character falls below 80% in the next 10 answers |

## Left out

| what | why |
|---|---|
| choosing a level by hand | learners misjudge theirs, and the check takes two minutes |
| lowering a level | a reset does it, and D7 is the only case that may need more |
| a time limit on answers | slow answers already raise a character's weight in the draw |
| faster unlocking for drills that go well | it changes the course for every learner; the check serves those who know Morse |
