# Progress in a database, and the unlock rule

Status: planned, before milestone 11.

The trainer moves its progress from `progress.json` to a SQLite database,
`progress.db`, which also keeps every answer. The levels are stored. The
recent answers, each character's results and its response time are read from
the answers, so the state and the history cannot disagree. The plan also
changes when a course unlocks its next character.

| step | changes | a learner sees |
|---|---|---|
| 1 | one unlock check per item | nothing |
| 2 | the newest character must pass | the newest asked more often, and what holds a course back |
| 3 | a started course stays open | nothing, unless they reset a character course |
| 4 | results keep their times; keying is held in dits | nothing |
| 5 | the database package | nothing |
| 6 | the trainer and `morse reset` use it | progress starts over once |
| 7 | links, and the version check, for the settings | a clear message for settings of another format |

Each step is one commit on `main`, with `make fmt` and `make ci` before it.
Steps 4 to 6 go out in one release.

## What progress holds

| need | where it comes from |
|---|---|
| Which characters a course asks | the course's level, stored; the order comes from the code |
| When the next one unlocks | the last 50 answers given at that level |
| Whether the newest character is learned, and which ones need practice | each character's last 10 results in the course |
| Which characters come slowly | the times of the right answers among those 10 |
| Which characters need no introduction | whether the course has a result for the character |
| Where a keyed character ends | the learner's dit, dah and gaps on each keyer, stored |
| How a learner improved, for milestone 12, and whether this plan's numbers suit learners | every item presented, with what was sent and answered |

## Decisions

### Unlocking

**D1. A course unlocks its next character when both hold:**

- The last 50 answers at this level are at least 90% right.
- The newest character's last 10 results are all there, and at least 8 are
  right.

The first condition alone lets known characters carry an unknown one. At
level 40 the newest character fills about 5 of 50 prompts, the number of
misses the condition allows (M1).

**D2. Until the newest character passes, a draw picks it at least one time
in five.** 50 answers then ask it about 10 times, the number D1 looks at.
Without this, D1 holds a good learner at level 40 for about 340 answers
(M2). This share replaces the doubled weight the newest character has while
its accuracy trails the others'. No character still comes up three times in
a row.

**D3. The check runs once an item's results are all recorded.** A group
answers five characters. Checked after each, a perfect group can unlock on
its second character and count the other three toward the new level, which
did not play them.

**D4. A course that has answers stays open,** whatever the level of its
mode's character course. Otherwise `morse reset listen:characters` locks a
Words course in progress.

**D5. My calls has no level.** Every character its callsigns use is open, so
it unlocks nothing. Its last 50 answers feed the accuracy on the menu.

### Storage

**D6. Progress lives in SQLite, through `modernc.org/sqlite`.** The driver
needs no cgo, and its Linux build is static. The choice rests on keeping
history and state together:

| | SQLite | bbolt | JSON and a log |
|---|---|---|---|
| state and history saved in one step | yes | yes | no, two files can disagree |
| recent answers and results | a query each | loops and hand-kept indexes | stored twice, or replayed from the log |
| statistics for milestone 12 | queries | loops | loops |
| refuses a wrong value | types and checks in the schema | code | code |
| one trainer at a time | built in | built in | `.lock` files |
| read it without morse | any SQLite tool | no | any editor |
| added to the program (M3) | 3.4 to 3.7 MB, 6 modules | 0.2 to 0.3 MB, 1 module | nothing |

The cost is a program about a third larger, and a file that no text editor
opens.

`github.com/ncruces/go-sqlite3` saves as fast and adds about 5 MB, and it has
made no version 1 release.

**D7. An answer is saved once.** The level is stored. The window, a
character's results and its times are queries over the answers, so no summary
of them is stored. `item.level` holds the level an item was played at, which
D3 makes one number, so the window is the last 50 answers at the course's
level, and an unlock empties it without a marker.

**D8. The database holds no order.** `Material.order` gives a course's order
from the code, and the settings' callsigns give My calls its own. A saved
order goes stale when a list changes: a completed Words course would never
teach a letter added to it. A level outside its course moves to the nearest
one the course has when progress loads, and the drill introduces a character
with no results, as it does now.

**D9. An item records what was sent and what was answered,** as text: words
with single spaces, prosigns as `<AR>`, and an unreadable pattern as `#`. A
session records its start time, speeds and keyer, since results at 12 and 25
words a minute are different evidence.

**D10. A response time is whole milliseconds, at least 1.** An answer given
before its prompt ends counts as 1. The value is NULL for a wrong answer, and
in courses that do not time characters. The mean of the times among the last
10 results replaces the moving average.

**D11. Keying is stored as lengths in dits with a spread,** one row for each
part of a keyer's rhythm: the dah, and the gaps inside and between characters
after a dit and after a dah. The straight key also has a dit in milliseconds.
A paddle's keyer makes every dah 3 dits, so a paddle has no dah row. A part
the learner's keying has not taught has no row, and the textbook value stands
in.

**D12. A save runs on the update loop, after each answer.** The database uses
a write-ahead log (`journal_mode=WAL`, `synchronous=NORMAL`), where a save
takes under 1 ms (M4). A crash of morse loses no saved answer. A power failure
can lose the newest ones and leaves the file whole.

**D13. One trainer at a time.** The trainer and `morse reset` open the
database with `locking_mode=EXCLUSIVE`, which refuses a second morse, through
a link as well. On a filesystem without locks SQLite cannot open the file, and
morse names `-progress`, which takes a path elsewhere.

**D14. The learner alone can read the file.** SQLite creates files with mode
0644, so `Open` creates the file with 0600 first. The log beside it takes the
same mode. The folder keeps 0700.

**D15. A reset deletes.** Resetting a course deletes its row, and its
sessions and answers go with it. Resetting everything renames the file to
`progress.db.bak`, and its `-wal` file with it: after a crash that file holds
the newest answers.

**D16. The file names its format.** `PRAGMA application_id` marks it as
morse's, and `PRAGMA user_version` holds the format, 1. `Open` checks both
before it reads a table. Before v1 a change of format starts progress over.
`progress.json` stays where it is, and nothing reads it.

**D17. Settings stay in JSON.** They are one small record that a person may
edit, with no history.

### Kept, with the need each meets

- **A record per course.** An answer is a character in one course and a whole
  word in another, so the 50 answers cannot be shared. Character results stay
  per course as well: knowing `K` alone and copying it inside a word are
  different skills.
- **The window empties at an unlock.** Kept, it would still stand at 90% and
  unlock again at once.
- **The engine works in memory.** `drill` and `tui` read records that load
  when the trainer opens. Only `store` knows SQL.

## The schema

```sql
CREATE TABLE course (
  id INTEGER PRIMARY KEY, mode TEXT NOT NULL, material TEXT NOT NULL,
  level INTEGER NOT NULL CHECK (level >= 0), UNIQUE (mode, material)) STRICT;
CREATE TABLE session (
  id INTEGER PRIMARY KEY, course INTEGER NOT NULL REFERENCES course ON DELETE CASCADE,
  started TEXT NOT NULL, wpm REAL NOT NULL, fwpm REAL NOT NULL, keyer TEXT) STRICT;
CREATE TABLE item (
  id INTEGER PRIMARY KEY, session INTEGER NOT NULL REFERENCES session ON DELETE CASCADE,
  course INTEGER NOT NULL, level INTEGER NOT NULL, sent TEXT NOT NULL, answered TEXT NOT NULL) STRICT;
CREATE TABLE answer (
  id INTEGER PRIMARY KEY, item INTEGER NOT NULL REFERENCES item ON DELETE CASCADE,
  course INTEGER NOT NULL, level INTEGER NOT NULL, correct INTEGER NOT NULL CHECK (correct IN (0, 1))) STRICT;
CREATE TABLE result (
  id INTEGER PRIMARY KEY, item INTEGER NOT NULL REFERENCES item ON DELETE CASCADE,
  course INTEGER NOT NULL, character TEXT NOT NULL, correct INTEGER NOT NULL CHECK (correct IN (0, 1)),
  response_ms INTEGER CHECK (response_ms > 0)) STRICT;
CREATE INDEX session_course ON session (course);
CREATE INDEX item_session ON item (session);
CREATE INDEX answer_item ON answer (item);
CREATE INDEX result_item ON result (item);
CREATE INDEX answer_window ON answer (course, level, id, correct);
CREATE INDEX result_character ON result (course, character, id, correct, response_ms);
CREATE TABLE keyer (
  name TEXT PRIMARY KEY, dit_ms REAL CHECK (dit_ms > 0)) STRICT;
CREATE TABLE rhythm (
  keyer TEXT NOT NULL REFERENCES keyer ON DELETE CASCADE,
  part TEXT NOT NULL CHECK (part IN ('dah', 'inside_dit', 'inside_dah', 'between_dit', 'between_dah')),
  dits REAL NOT NULL CHECK (dits > 0), spread REAL NOT NULL CHECK (spread > 0),
  PRIMARY KEY (keyer, part)) STRICT;
```

- `answer` holds what the unlock rule counts, and `result` one row for each
  character sent. A word gives one answer and five results; a group of five
  gives five of each; a phrase of four words gives four answers.
- `answer` and `result` repeat the item's course, and `answer` its level, so
  one index serves each query. One function writes all three.
- `item.level` is 0 in My calls.
- `result.character` is the character as the screens show it, `K` or `AR`. A
  prosign has two or more letters, so no two collide.
- `dits` is the geometric mean, and `spread` the standard deviation of the
  natural logarithm.

The queries for one course:

```sql
-- The window, newest first.
SELECT correct FROM answer WHERE course = ? AND level = ? ORDER BY id DESC LIMIT 50;
-- One character's results, newest first.
SELECT correct, response_ms FROM result WHERE course = ? AND character = ? ORDER BY id DESC LIMIT 10;
```

## Measured

At a3a6c99, on the development machine (ext4, NVMe). M1 and M2 use simulated
learners. They show what the rule allows, and not how often a learner meets
it.

- **M1. The current rule.** Learners who never got the newest character right
  and every other character right 99% of the time, 100 runs of up to 1,000
  answers:

  | course | level | runs that unlocked |
  |---|---|---|
  | characters | 21 | 71 |
  | characters | 40 | 100 |
  | groups | 40 | 100 |
  | callsigns | 36 | 61 |
  | abbreviations | 27 | 100 |
  | words | 25 | 0 |
- **M2. The new rule,** in the drill engine with the same settings. Each cell
  is the median number of answers to unlock, and `never` means no run did.

  | course, level | newest right | current rule | D1 alone | D1 and D2 |
  |---|---|---|---|---|
  | characters, 40 | 97% | 50 | 344 | 50 |
  | characters, 40 | 80% | 50 | 212 | 57 |
  | characters, 40 | 50% | 50 | 600 | 244 |
  | characters, 40 | 0% | 77 | never | never |
  | groups, 40 | 97% | 50 | 335 | 50 |
  | callsigns, 36 | 97% | 50 | 86 | 50 |
  | abbreviations, 27 | 97% | 50 | 244 | 56 |

  Over seven materials at three levels each, a learner at 97% unlocked in a
  median of 50 to 56 answers with D1 and D2.
- **M3. Size of the program,** `morse` stripped, with each library linked in:

  | target | now | bbolt | modernc.org/sqlite |
  |---|---|---|---|
  | Linux, amd64 | 10.3 MB | 10.5 MB | 14.0 MB |
  | macOS, arm64 | 9.8 MB | 10.1 MB | 13.4 MB |
  | Windows, amd64 | 10.6 MB | 10.9 MB | 14.1 MB |

  All six release targets build with `CGO_ENABLED=0`, and `govulncheck` finds
  nothing with SQLite linked in.
- **M4. Speed,** with the schema's course, session, item, answer and result
  tables:

  | | 23,000 items | 230,000 items |
  |---|---|---|
  | open | 28 ms | 21 ms |
  | level and window of 19 courses | 0.3 ms | 0.4 ms |
  | one course's results | 0.3 ms | 0.5 ms |
  | save one word, median | 0.06 ms | 0.05 ms |
  | file | 6 MB | 59 MB |

  With `journal_mode=DELETE` and `synchronous=FULL` a save takes 24 to 27 ms.
- **M5. Crashes.** Killed 40 times while saving, the database was whole each
  time, held no half-written item and had lost no saved one. After a kill, the
  database moved without its `-wal` file lacked the newest 71 items, and moved
  with it kept them all.

## Predictions

- **P1.** 8 of 10 and one time in five suit learners as they suit the
  simulated ones: the newest character is known by the time the next arrives,
  and levels do not stall. The saved answers settle it, with 50, 90% and 10.
- **P2.** The mean of the times among 10 results picks out the same slow
  characters as the moving average. Step 4 compares the two on the simulated
  learner.

## Steps

### Step 1: Check for an unlock once per item

1. `koch.Standing.Record` splits into `Add(correct bool)`, which records an
   answer, and `Unlock() bool`, which unlocks when the window passes.
2. `Session.count` calls `Add`. `Session.unlock` calls `Unlock` and queues the
   introduction, from `score` and at the end of `answerRunes`.
   `ItemResult.Unlocked` becomes one rune, since an item unlocks at most one
   character.
3. Tests: `TestGroupUnlocksAfterItsLastCharacter`: from 48 right answers, a
   perfect group unlocks once and leaves the new level's window empty.

The commit reads "Check for an unlock once an item is scored".

### Step 2: Ask the newest character to pass

1. `internal/drill/record.go`: `passResults` is 8. `CharStats.passes()`
   reports a full `historyLength` of results with at least `passResults`
   right. `Record.newestPasses()` asks it of the course's newest character.
2. `koch.Standing.Unlock(newest bool) bool` takes that answer.
3. `internal/drill/weights.go`: `newestShare` is 0.2. While the newest
   character has not passed, its weight rises to at least that share of the
   total. Drop the doubling.
4. `internal/tui/progress.go`: when the window passes and the newest
   character does not, the note reads `last 50: 94%, X 6 of 10`. Both the menu
   and the results screen show it, within 80 columns.
5. Tests:
   - `record_test.go`: `TestNewestPasses` at 9 results, at 7 of 10 and at 8 of
     10.
   - `drill_test.go`: `TestUnlockWaitsForTheNewest`: 50 right answers with no
     result for the newest character unlock nothing, and the answer that
     passes it unlocks.
   - `weights_test.go`: `TestWeightsGiveTheNewestItsShare` at levels 2, 20 and
     41, before and after it passes.
   - `progress_test.go`: the note, and its width.
   - The fixtures that fill a window to one answer short of an unlock also
     pass the newest character. 9 tests in `tui` and 6 in `drill` need it, and
     `TestWeightsDoubleTrailingNewest` goes.

The commit reads "Unlock the next character once the newest one passes".

### Step 3: Keep a started course open

1. `store.File.Opens` returns `Level` 0 for a course with answers.
2. Tests: `TestStartedCourseStaysOpen` in `opening_test.go`, and a menu test
   that enters such a course.

The commit reads "Keep a started course open".

### Step 4: Hold results with their times, and keying in dits

1. `internal/drill`:
   - `CharStats` becomes `Results []CharResult`, each `{Correct bool;
     ResponseMS int}`, 0 for none. `accuracy()` and `response()` compute from
     it (D10). `responseWeight` goes.
   - `type Char rune` keys `Record.Stats`, with `code.Label` as its text.
   - `Record.fit(c Course, base string)` sets the order from the code and
     moves the level into the course's range (D8).
   - `koch.Standing` at level 0 has every character open: `Characters` returns
     the whole order, `Newest` returns 0 and `Complete` is true.
     `NewCallsSession` leaves the level at 0, and `Session.newest` loses its
     case for My calls.
2. `internal/keyer`:
   - `Spread` holds `Dits` and `Spread`, and `add` works in logarithms, as it
     does for the dah ratio now.
   - `Rhythm` holds `Dah`, `Inside` and `Between` as pointers, the gaps by the
     mark they follow. A nil part reads as the textbook's, and `charEnd` asks
     whether the between gap is nil where it asked for a count of 0.
   - `Profile` becomes `map[Kind]*Hand`, where `Hand` holds `DitMS` and the
     `Rhythm`. A paddle learns no dah and no dit.
3. `progress.json` keeps working until step 6, at version 3, with whatever
   JSON these types give.
4. Tests: `TestEarlyAnswerCounts` (1 ms, and in the median),
   `TestResponseIsTheMeanOfRecentRightAnswers`, `TestFitMovesTheLevel`,
   `TestCompletedCourseTakesANewCharacter`, `TestPaddleLearnsNoDah` and
   `TestUnlearnedGapsReadAsTextbook`. The tests over `rhythmGens` keep their
   expected readings, within 1e-9.

The commit reads "Hold results with their times and keying in dits".

### Step 5: The database

1. `go get modernc.org/sqlite`. `modernc.org/libc` stays at the version that
   release's `go.mod` names, since the driver is generated against it. A
   comment in `go.mod` says so.
2. `internal/drill`: `Session.Answered() Answered` returns the last item
   scored: its level, sent and answered text, `Answers []bool`, its results
   and the level after it.
3. `internal/store`:
   - `progress.go` holds `Progress`, the in-memory courses and keying, with
     the methods `File` has now: `Start`, `Standing`, `Started`, `Opens`,
     `Clear`, `ClearAll` and `Profile`.
   - `db.go` holds the database, with `schema.sql` embedded:

     ```go
     func Open(path string) (*DB, error)
     func (db *DB) Load() (*Progress, error)
     func (db *DB) Save(s Sitting, a drill.Answered, p *keyer.Profile) error
     func (db *DB) Clear(c drill.Course) error
     func (db *DB) Close() error
     ```

   - `Sitting` holds a session's course, start time, speeds and keyer. The
     first `Save` of a sitting adds its row, so a session without an answer
     leaves none.
   - `Save` writes the item, its answers and results, the level and the keying
     in one transaction.
   - `Open` returns `ErrLocked` for a database another morse holds,
     `ErrFormat` for a file that is no database, not morse's or of another
     format, and the system's error for a file it cannot open.
4. Tests, in `db_test.go`, each on a file in `t.TempDir()`:
   - `TestSaveThenLoad`: for every course, a session played through the engine
     loads with the same level, window, results, times and keying as the
     engine holds in memory.
   - `TestSaveIsOneStep`: a save that fails on its last statement leaves
     nothing.
   - `TestLoadFitsLevels`, `TestLoadRefusesUnknownCourses`.
   - `TestClear`: a course takes its answers with it and leaves the others;
     all of Send takes the keying too.
   - `TestOpenRefuses`: a text file, another program's database, format 9, and
     a second `Open`, by path and through a link.
   - `TestOpenKeepsTheFilePrivate`: 0600 for the file and its log, where the
     platform has modes.

The commit reads "Add a database for progress and every answer".

### Step 6: Use the database

1. `internal/tui`: `Config.Save` takes the sitting, the answer and the
   profile, and `Config.Clear` a course. `drillScreen.save` runs after each
   answer. The save when a session ends goes, since every answer is saved.
2. `cmd/morse`:
   - `train` opens the database for its whole run and closes it on the way
     out. `ErrLocked` and `ErrFormat` name the file and what to do.
   - `reset all` opens the database first, to learn whether a trainer holds
     it, closes it, then renames the file and any `-wal` file beside it. A
     file `Open` refuses with `ErrFormat` renames as it is.
   - `-progress` names a database.
3. Delete `store.File`, `Load`, `Save` and the JSON tags of the types
   `progress.json` held. `jsonfile` keeps serving `settings.json` and
   `update.json`.
4. Tests: the `tui` tests run on a `Progress` in memory with a recording
   `Save`. `TestLevelSurvivesRestart` runs on a database. `reset_test.go`
   covers a trainer that holds the file, a file of another format, a link, and
   a `-wal` file left by a crash.
5. Run the simulated learner over all 19 courses into a database, look at the
   rows, and check M4's figures on it.

The commit reads "Keep progress in a database".

### Step 7: Follow links to the settings, and check their version first

1. `internal/jsonfile`: `Resolve(path) string` follows links to the file they
   name, and returns path unchanged when the file is missing. `Lock` and
   `Write` call it. A write through a link then keeps the link.
2. `store.LoadSettings` decodes the version alone, checks it, then decodes the
   rest.
3. Tests: `TestWriteFollowsALink`, `TestLockFollowsALink`, and
   `TestLoadSettingsNamesTheVersionFirst`.

The commit reads "Follow links to the settings and check their version
first".

### Documentation

Each step updates the text it makes wrong:

| place | step |
|---|---|
| `PLAN.md`, "Koch progression": the rule, the newest character's share, and the stored order | 2, 4 |
| `PLAN.md`, "Settings and progress", "Layout" and "Words" | 5, 6, 7 |
| `PLAN.md`, "Keying input": where the straight key's dit is kept | 4, 6 |
| `README.md`: when a character unlocks, and what the menu's note means | 2 |
| `README.md`, "Your files": `progress.db`, what it records and that it stays on the learner's machine, how to copy it (quit morse first), and the backup's name | 6 |
| the comment on the prosign runes in `internal/code/code.go` | 5 |

Step 7 also moves P1 to `PLAN.md` as an open claim and deletes this file.

## Done when

`make ci` passes at each commit, and `make dist` passes `static-check` on all
six targets after step 5. By hand, after step 6:

- A short Listen drill, quit and reopened, shows the same level and accuracy.
- A second `morse` refuses to start and names the file.
- A Send drill on the straight key ends characters as it did before.
- `morse reset all` leaves `progress.db.bak`, and the trainer starts fresh.

## Weighed and left out

- **Skipping introductions for a character met in any course.** A learner who
  resets the character course to start over would then get none.
- **Levels worked out from the answers.** A change to the rule would then move
  every learner's level.
- **The raw key times of Send answers.** They would let a later version learn
  the rhythm again, at many times the size. No plan needs them.
- **One rhythm for both iambic keyers, and gaps kept per speed.** No
  measurement says learners need either.
- **Other numbers than 50, 90% and 10.** The saved answers can argue for them
  later.
