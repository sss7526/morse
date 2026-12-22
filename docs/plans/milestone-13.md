# Milestone 13: Progress statistics

Status: planned.

Milestone 13 shows learners what their practice adds up to: how often and how
long they practice, how each course is moving, which characters are weak, and
what they answer in place of each one. **P** on the menu opens it.

| slice | adds | ends with |
|---|---|---|
| 13.1 | the time and the mistaken character of each answer in the database, and the queries | `make ci` |
| 13.2 | the Activity and Courses pages | a run by hand |
| 13.3 | the Trend and Characters pages of one course | a run by hand |
| 13.4 | a recording in the README | a look at the README |

Each step below is one commit on `main`. Before each commit run `make fmt`,
then `make ci`. A new file follows PLAN.md's "Inside a package", and a new
test sits in the test file of the code it tests.

## The screens

Four pages, each at most 80 columns by 24 lines. The numbers are examples.

### Activity

```
Progress   Activity   Courses

       Jul     Aug       Sep     Oct     Nov       Dec
Mon  · · ░ ▒ · ▒ ▒ · ░ ▒ ▓ · ▒ ▒ ░ ▒ ▓ ▒ · ▒ ▒ ▓ · ▒ ▒ ▒
Tue  · ░ ░ ▒ ▒ · ▒ · ░ ▒ ▒ ▒ · ▒ ░ ▒ ▓ ▒ ▒ · ▒ █ · ▒ ▓ ▒
Wed  · · · ▒ · ▒ ▒ · · ▒ ▒ ▓ · ▒ ▒ ▒ · ▓ ▒ ▒ ▒ ▒ ▓ · ▒
Thu  · · ░ ░ ▒ · ▒ ░ · ▒ · ▓ ▒ ▒ · ▒ ▒ ▒ · ▒ ▒ ▓ ▒ · ▒
Fri  · · ░ · ▒ ▒ ░ · · · ▒ ▒ ▒ ▒ ▒ · ▒ ▓ ▒ ▒ ▒ ▒ · · ▒
Sat  · · · ░ · ▒ ▒ · · ░ ▒ · ▒ ▒ ▓ ▒ ▒ · ▒ ▓ ▒ █ ▓ · ▓
Sun  · · ░ · · ▒ · · · ▒ ▒ ▒ · ▓ ▒ ▒ ▒ ▒ ▓ · ▒ ▒ · · ·
     · none   ░ under 5 min   ▒ under 15   ▓ under 30   █ 30 or more

                 this week   last week    all time
days practiced           2           6         131
time                30 min    1 h 42 m   29 h 10 m
sessions                 6          19         402
answers                300         950       20100
levels gained            1           2          58

2 days in a row, longest 19

left/right page   Esc menu
```

### Courses

```
Progress   Activity   Courses

  course              level     last 12 sessions  score       time  last
> Listen Characters   12 of 41  ▃▄▅▄▆▇▅▆▆▇▇█        89%  12 h 40 m  today
  Listen Groups        6 of 41  ▂▃▃▅▄▅▆             84%   3 h 05 m  yesterday
  Read Characters     15 of 41  ▅▆▆▇▆▇█▇            92%   1 h 20 m  9 days ago
  Send Characters      9 of 41  ▂▂▄▃▅▅▆▅▆           86%   5 h 31 m  2 days ago

left/right page   up/down select   Enter open   Esc menu
```

### Trend

```
Listen Characters   Trend   Characters                             by week

   100% │
        │
    90% │⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⢒⣒⣒⠶⠶⠖⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⠒⣒⠶⠒⠒
        │                 ⣀⡠⠤⠤⣀⣀⣀⡀  ⣀⣀⠤⠔⠒⠊⠉⠁                          ⢀⡠⠔⠊⠉
    80% │           ⢀⣀⠤⠔⠒⠉       ⠈⠉⠉                              ⢀⡠⠔⠊⠁
        │       ⣀⠤⠔⠊⠁                                          ⠠⠔⠊⠁
    70% │     ⠒⠉
        │
    60% │
        │
    50% │
week of   19 Oct 26 Oct  2 Nov  9 Nov 16 Nov 23 Nov 30 Nov  7 Dec 14 Dec 21 Dec
answers      200    250    150    200    250    200      ·    150    200    100
response   1.4 s  1.2 s  1.1 s  1.1 s  1.0 s  0.9 s      ·  1.2 s  1.0 s  0.8 s
speed         20     20     20     20     20     20      ·     20     20     20
noise        off    off    off    off    off    off      ·    50%    50%    50%
level          5      6      7      8      9     10      ·     10     11     12

Sessions for each of the last 5 characters: 4 3 5 3 4

left/right page   up/down days, weeks, months   Esc courses
```

The dip in December lines up with the first weeks of noise at 50%.

### Characters

```
Listen Characters   Trend   Characters                       weakest first

               right                      of  response  change  answered instead
B    -...      █████████████░░░░░░░  68% 100     1.4 s     -21  6 (14)  D (9)
6    -....     ██████████████░░░░░░  72%  61     1.3 s          B (11)
P    .--.      ████████████████░░░░  81% 100     1.1 s     +18  W (8)  J (5)
K    -.-       ███████████████████░  97% 100     0.6 s

left/right page   up/down scroll   Esc courses
```

## Decisions

### What the database keeps

**D1. Each prompt keeps when it was answered,** as `item.elapsed_ms`, the
milliseconds from its sitting's start. The database now knows when a sitting
starts and nothing about how long it ran.

**D2. Each wrong character keeps what the learner answered in its place,** as
`result.mistaken`. It is NULL for a right answer and for a missed character,
and `#` for a keyed pattern no character has or letters that spell none. In an
item, the alignment that scores it also says which character stood in for
which. Extra characters belong to no sent one and stay out.

**D3. The format becomes 6,** one step for each column. An older file needs
`morse reset all`. No other table changes: every number on the pages is
computed from the answers.

**D4. A reset deletes its courses' history too,** since the answers go with
the course. Days practiced and streaks count what is left. The README says so.

### What the numbers mean

**D5. Practice time adds the gaps between answers, each at most one minute.**
The first gap runs from the sitting's start. A pause, or a learner who walks
away, adds a minute at most.

**D6. Days, weeks and months are the learner's local ones.** Weeks start on
Monday. A sitting counts on the day it starts. A streak runs through
yesterday, so a day does not break it until it is over.

**D7. A level is gained in the sitting that unlocked it:** the difference
between the level its first answer had and the level the course had next.

**D8. The trend shows 10 days, weeks or months,** the newest last. It opens
on days when the course is at most 10 days old, on weeks up to 10 weeks, and
on months past that. Up and down change it.

**D9. The chart runs from 50% to 100%,** or from 0% when a point falls below
50%. A line marks 90%, the score that unlocks a character. A span with no
answers breaks the line.

**D10. Response is the median of the right answers' times.** A mean moves with
one long pause. Items time no characters, so their courses leave the row and
the column out.

**D11. Speed and noise show the value most answers in the span had.**
Farnsworth speeds show both, as `20/12`. The noise row appears in Listen
alone.

**D12. A character's score covers its last 100 answers in the course,**
weakest first. The order uses (right + 1) / (answers + 2), so one wrong
answer to a new character does not put it above one missed 30 times in 100.

**D13. Change compares the last 100 answers with the 100 before,** in
points. It shows only when both hundreds are full and the difference passes
2.5 standard errors of a pooled proportion, so a change on the page is seldom
chance (M3).

**D14. "Answered instead" lists the two most frequent mistaken characters**
among those last 100 answers, each at least twice. Send says "keyed instead".

**D15. The sessions row counts the sittings that hold an answer at each of
the last five finished levels.** It tests the unlock rule against the
learner's real sessions.

### The program

**D16. The pages take P, for progress.** The word already names what the
reset clears. The menu's help line becomes
`L R F S start   arrows choose   P progress   O settings   Q quit`, 64
columns; naming up/down and left/right apart would pass 80.

**D17. The pages read the database when they open, in a command off the
update loop,** and show "Reading your answers" until it returns. Two years of
heavy practice take 0.17 s here (M1), and a small computer needs more.

**D18. `internal/store` queries, a new package `internal/stats` computes, and
`internal/tui` draws.** `stats` takes the current time as an argument and
never reads the clock, as `drill` does.

**D19. `github.com/NimbleMarkets/ntcharts/v2` draws the chart's lines** in
braille. morse writes the axis labels, since the library's labels sit up to a
row away from the values they name (M2). Its bars, heat map and mouse support
stay unused: the calendar needs shades that differ without color.

## Measured

From prototypes at 921932c, on the development machine.

- **M1. Reading two years of history.** 200 answers a day for 730 days:
  2,920 sittings, 146,000 answers, an 18 MB file.

  | query | rows | time |
  |---|---|---|
  | answers and levels by sitting | 2,920 | 51 ms |
  | practice time by sitting | 2,920 | 114 ms |
  | every character's answers in the largest course | 109,500 | 121 ms |

  Loading progress when morse starts stays at 2 ms.
- **M2. The chart.** At 11 rows and a range of 50 to 100, each row is 5
  points, and values of 50, 70, 90 and 100 land on the rows our labels name.
  The library labels the 90% row 86%. Linking it adds 98 KB to a 14.5 MB
  binary and no purego.
- **M3. The change column.** 40,000 simulated comparisons for each row:

  | answers on each side | standard errors | false change at 85% | finds 75% to 90% | finds 70% to 90% |
  |---|---|---|---|---|
  | 50 | 2 | 4.2% | 49% | 70% |
  | 50 | 2.5 | 1.1% | 29% | 50% |
  | 100 | 2 | 4.4% | 81% | 95% |
  | 100 | 2.5 | 1.1% | 63% | 87% |
  | 100 | 3 | 0.3% | 43% | 73% |

  At 100 and 2.5, a page of 41 characters shows about one false change in two
  visits.

## Predictions

- **P1.** The mistaken characters name real confusions. Learners' sessions
  settle it: a pair keeps appearing across weeks.
- **P2.** One minute covers the gap between answers in ordinary practice. The
  longest phrase plays for 23 s. A query for the share of gaps over a minute
  settles it.

## Slice 13.1: What the database keeps

**Goal:** every new answer carries its time and its mistaken character, and
the store returns them. No screen changes.

### Step 13.1.1: The mistaken character

1. `drill.Sent` gains
   `Mistaken rune`, "the character answered in Char's place: 0 for a right
   answer and for a missed character, code.Unreadable for an answer that is
   no character".
2. `Session.add` takes it as an argument. `score` passes the answer's rune, or
   `code.Unreadable` when its `Text` is not one known character, and
   `answerRunes` passes `Pair.Typed`; both pass 0 for a right answer.
3. `schema.sql`, table `result`, after `correct`:

   ```sql
   -- The character answered in its place, as character is written, or # for
   -- an answer that is none. NULL when it was right or missed.
   mistaken TEXT,
   ```
   `format` becomes 5. `insertItem` writes the column through
   `code.Label`, and `#` for `code.Unreadable`.
4. Tests:
   - `drill`: a wrong key, a wrong prosign's letters, letters that name none,
     an unreadable pattern, and for a group a wrong, a missed and an extra
     character. A right answer given as `+` for AR has none.
   - `store`: the column holds each case, read back with SQL.

The commit reads "Save what each wrong character was mistaken for".

### Step 13.1.2: The time of each answer

1. `schema.sql`, table `item`, after `answered`:

   ```sql
   -- From the sitting's start to the answer.
   elapsed_ms INTEGER NOT NULL CHECK (elapsed_ms >= 0)
   ```
2. `DB.Save` and `tui.Store.Save` gain a last argument `at time.Time`.
   `insertItem` stores `at.Sub(s.Started)`, at least 0, since a clock can be
   set back. `drillScreen.save` passes `d.cfg.Now()`. `docs/demo/main.go`
   passes a time of its own.
3. Tests: the elapsed time of a second answer, and 0 for a time before the
   start.

`format` becomes 6. The commit reads "Save when each prompt was answered".

### Step 13.1.3: The queries

1. `internal/store/history.go`:

   ```go
   // SittingTotal is a sitting and what its answers add up to.
   type SittingTotal struct {
       Sitting
       Answers, Right int
       // Level is the course's level at the sitting's first answer, and Next
       // its level after the last.
       Level, Next int
       // Practiced adds the time before each answer, idleAfter at most.
       Practiced time.Duration
   }

   // CharAnswer is one answer to a character sent.
   type CharAnswer struct {
       // Started is when its sitting began.
       Started time.Time
       // Char and Mistaken are labels, as code.Label writes them. Mistaken is
       // "" for a right answer and a missed character.
       Char, Mistaken string
       drill.CharResult
   }

   // Sittings returns every sitting, oldest first.
   func (db *DB) Sittings() ([]SittingTotal, error)

   // CharAnswers returns every character answered in course c, oldest first.
   func (db *DB) CharAnswers(c drill.Course) ([]CharAnswer, error)
   ```
2. `Sittings` runs two queries and joins them by sitting: the counts, with
   `min(a.level)` and `course.level`, and the practice time.

   ```sql
   SELECT sitting, sum(min(gap, ?)) FROM (
     SELECT sitting, elapsed_ms - lag(elapsed_ms, 1, 0)
       OVER (PARTITION BY sitting ORDER BY id) AS gap FROM item)
   GROUP BY sitting
   ```
   `Next` is the `Level` of the course's next sitting, or the course's level
   for its last. A negative gap, from a clock set back, counts 0. The query
   passes `idleAfter`, one minute.
3. `CharAnswers` orders by `result.id`.
4. Tests in `history_test.go`: totals over two courses with a level gained in
   the middle; a gap over a minute; a clock set back; My calls at level 0; a
   Farnsworth sitting; an empty database; a cleared course that leaves
   nothing. `storetest` gains `Sitting(c, started, answers, right)`, which
   builds a `SittingTotal` for the packages above.

The commit reads "Query the history of sittings and answers".

### Done when

`make ci` passes at each commit, and a session by hand writes both columns.

## Slice 13.2: Activity and Courses

**Goal:** P opens the two pages that cover all courses.

### Step 13.2.1: The arithmetic

`internal/stats` imports `store` and `drill`. Every function takes `now` and
works in its location.

```go
// Totals adds up some sittings.
type Totals struct {
    Days, Sessions, Answers, Levels int
    Practiced time.Duration
}

// Day is a local day's practice.
type Day struct {
    Date      time.Time // its midnight
    Practiced time.Duration
}

// Course sums up one course.
type Course struct {
    Course    drill.Course
    Practiced time.Duration
    Last      time.Time
    // Scores holds the share right of each of the last n sittings, newest last.
    Scores []float64
}

func Sum(sittings []store.SittingTotal, from, to time.Time) Totals
func Calendar(sittings []store.SittingTotal, weeks int, now time.Time) []Day
func Streak(sittings []store.SittingTotal, now time.Time) (current, longest int)
func Courses(sittings []store.SittingTotal, n int) []Course
func Week(now time.Time) time.Time // Monday's midnight
```

- `activity.go` holds all but `Courses`, which sits in `courses.go`.
- `Calendar` starts on a Monday and ends with today.
- Days step with `AddDate`, so a day with a clock change counts once.
- Tests use a location with daylight saving: a sitting at 23:30 local that is
  the next day in UTC, a week over the clock change, a streak that ends
  yesterday, one that ended two days ago, and no sittings.

The commit reads "Compute practice totals, streaks and course summaries".

### Step 13.2.2: The pages

1. `tui.Store` gains `Sittings` and `CharAnswers`. `fakeStore` returns what a
   test gives it.
2. `internal/tui/overview.go` holds `overview`, the screen with both pages:
   its `init` returns the command that reads the sittings, and `update` takes
   the `sittingsMsg`. A failed read shows its error in the page's place. With
   no sittings the page says
   "Nothing here yet. Your first session fills this page."
3. `activity.go` draws the calendar and the table, `courses.go` the list.
   - The calendar shows 26 weeks. A month's name stands over the first week
     that starts in it. A name with no room before the next is left out.
   - Times read `30 min` under an hour and `1 h 42 m` from there.
   - Courses go in menu order. The score is the course's window, as on the
     menu, and `-` before an answer at the level. My calls shows `-` for its
     level.
   - The scores draw as `▁▂▃▄▅▆▇█`, `▁` for 50% and less and `█` for 100%.
   - 16 rows fit; the list scrolls with the selection past that.
   - `last` reads today, yesterday, or N days ago.
4. `menuKeys` gains `progress`, and D16's help line. Leaving returns to the
   menu row it was opened from. Enter does nothing until slice 13.3.
5. Tests: each page's text from fixed sittings, 80 by 24 with 21 courses
   started, scrolling, the empty page, the failed read, a key press before
   the answers arrive, and the menu's help line under 80 columns.

The commit reads "Show practice activity and courses on a progress screen".

### Check by hand

- Two sessions, then P: today is shaded and the time looks right.
- The page reads well in the terminal's light theme and with `NO_COLOR=1`.

## Slice 13.3: One course

**Goal:** Enter on a course opens its trend and its characters.

### Step 13.3.1: The arithmetic

```go
// Span is the length of a trend's points.
type Span int // Days, Weeks, Months

// Point is a trend's values over one span. Answers is 0 when it holds none.
type Point struct {
    From           time.Time
    Answers, Right int
    Response       time.Duration // the median, 0 when nothing is timed
    Speed          timing.Speed
    Noise          float64
    Level          int
}

// Character is one character's recent record in a course.
type Character struct {
    Label          string
    Answers, Right int           // among the last Recent
    Response       time.Duration // the median, 0 when nothing is timed
    // Change is the difference in points from the Recent answers before, or 0
    // when it may be chance.
    Change   int
    Mistaken []Mistake // at most two, the most frequent first
}

type Mistake struct {
    Label string
    Count int
}

// Recent is how many answers a character's score covers.
const Recent = 100

func Trend(sittings []store.SittingTotal, answers []store.CharAnswer, span Span, n int, now time.Time) []Point
func DefaultSpan(sittings []store.SittingTotal, n int, now time.Time) Span
func SessionsPerLevel(sittings []store.SittingTotal, n int) []int
func Characters(answers []store.CharAnswer) []Character
```

- `Trend`, `DefaultSpan` and `SessionsPerLevel` sit in `trend.go`,
  `Characters` in `characters.go`. The first three take one course's
  sittings.
- A sitting that unlocks a character counts for the level it began at and for
  each it passed. The level in progress stays out.
- Ties go to the later value for speed and noise, and to course order for
  characters. `Characters` receives answers whose order it cannot know, so
  the screen passes them in course order and the sort is stable.
- Tests: month lengths, a span with no answers, a Farnsworth speed, the
  median of an even count, a change at 2.4 and at 2.6 standard errors, 199
  answers with no change shown, a new character with one wrong answer, and a
  mistake made once.

The commit reads "Compute a course's trend and its characters' records".

### Step 13.3.2: The pages

1. `go get github.com/NimbleMarkets/ntcharts/v2`, at the latest version.
2. `internal/tui/course.go` holds `courseScreen`, which reads its
   `CharAnswers` in `init` and returns to `overview`, on the same row.
   `trend.go` and `characters.go` draw the pages.
3. The chart takes 10 columns of 7 cells, 11 rows, and labels of our own:

   ```go
   m := linechart.New(width, chartRows, 0, float64(width-1), low, 100, linechart.WithXYSteps(0, 0))
   m.DrawBrailleLine(canvas.Float64Point{X: 0, Y: goal}, canvas.Float64Point{X: float64(width - 1), Y: goal})
   ```
   A point sits at cell `7*i + 5`, over its column's figures. A point with an
   empty span on both sides draws alone. `low` is 0 when a point falls below
   50, and each second row's label follows from it.
4. Dates read `19 Oct`, and months `Oct`. The page's right corner names the
   span.
5. The characters page shows 15 rows and scrolls. Its bar has 20 cells.
6. Tests: the text of each page; a value of 50, 70, 90 and 100 on the row its
   label names; a range from 0; a course that times nothing; no noise row
   outside Listen; `keyed instead` in Send; 80 by 24 with 42 characters.

The commits read "Add ntcharts" and "Show a course's trend and its
characters".

### Check by hand

- Answer K for M a few times: the characters page lists it.
- Change the noise between two sessions: the trend's row shows it.

## Slice 13.4: The README

1. `docs/demo/main.go` writes 14 weeks of practice in four courses, with
   progress, two weeks off and a stretch under noise, from a fixed seed. Its
   dates count back from the day of the recording.
2. `docs/demo/progress.tape` records the four pages, and `make demo` picks it
   up. Record the menu again for its help line.
3. The README gains a Progress section after Sending, with the recording and
   what each page shows, how practice time is counted (D5), and that a reset
   deletes the history (D4). The feature list names it.
4. PLAN.md: the screens and the two columns in its current-state sections,
   `internal/stats` in the layout, milestone 13 done with its open
   predictions, and this file deleted.

The commit reads "Show the progress pages in the README".

## Do not

- Add a setting, a daily goal or a reminder.
- Change the unlock rule or how prompts are drawn. The pages only read.
- Store a total that a query over the answers gives.
- Judge the learner in words. The pages show figures.
- Put the learner's callsign or contacts in the recording.

## Later, if learners ask

- The straight key's speed and rhythm over time. The database keeps the
  latest rhythm alone, so this needs new columns.
- One character's record across all of a skill's courses.
- The figures as a file, for a spreadsheet.
