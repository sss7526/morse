# The progress file and the unlock rule

Status: planned, before milestone 11.

The progress file holds what the trainer must remember between sessions:
where each course stands, how each character is going, and how the learner
keys. This plan drops what the code can derive, gives each remaining value
one meaning, and writes it so a person can read it. It also changes when a
course unlocks its next character, since that rule decides which answers the
file has to hold.

| step | changes | a learner sees |
|---|---|---|
| 1 | links, and the version check | a clear message for a file of another format |
| 2 | one unlock check per item | nothing |
| 3 | the newest character must pass | the newest asked more often, and what holds a course back |
| 4 | a started course stays open | nothing, unless they reset a character course |
| 5 | format 3: courses | one reset |
| 6 | format 3: keying | nothing |

Each step is one commit on `main`, with `make fmt` and `make ci` before it.
Steps 5 and 6 share format 3, so no release goes out between them.

## What the file needs to hold

| need | value | kept as |
|---|---|---|
| Which characters a course asks | the level | a number; the order comes from the code |
| When the next one unlocks | the last 50 answers since the last unlock, in order, since each new answer drops the oldest | a string of `1` and `0` |
| Whether the newest character is learned, and which ones need practice | each character's last 10 results | a string of `1` and `0` |
| Which characters come slowly | each character's average response time, in courses that time single characters | whole milliseconds, absent until there is one |
| Which characters need no introduction | whether the character has results | the character's entry |
| Where a keyed character ends | the learner's dit, dah and gaps on each keyer | dits, absent until learned |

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

### The file

**D6. The file holds no order.** `Material.order` gives a course's order from
the code, and the settings' callsigns give My calls its own. A saved order
goes stale when a list changes: a completed Words course would never teach a
letter added to it, while the menu worked out its opening level from the new
order. If the program ever offers a choice of order, the choice is one
setting.

**D7. A level outside its course moves to the nearest level the course
has.** A change to a word list can move a course's start level or its
length, and the learner keeps the rest of the course. A changed order can
swap which characters a level covers. The drill introduces a character with
no results, as it does now.

**D8. Answers are strings of `1` (right) and `0` (wrong), newest last.** The
rule needs their order, so a count of right answers cannot replace them. A
string longer than its limit loses its oldest answers on load, so a lower
limit in the code refuses no file.

**D9. Characters are written as the screens show them,** prosigns by name:
`"K"`, `"AR"`. Every other key is one character, so no two collide. Angle
brackets would reach the file as `\u003c`, since Go's encoder escapes them.

**D10. A response time is whole milliseconds, at least 1.** An answer given
before its prompt ends counts as 1. The field is absent until a character
has a timed right answer, and always absent in courses that do not time
characters.

**D11. A course's key names its mode and material in full,**
`listen:characters` included. `morse reset listen` clears every Listen
course, so `listen` as the key of one course reads as something else.

**D12. The keying profile has one entry per keyer.** Each holds its gaps in
dits with a spread, and the straight key's also holds its dit and dah, since
a paddle's keyer makes every dah 3 dits. A value the learner's keying has not
taught is absent, and the textbook value stands in. The counts go: the
program reads them only to ask whether a gap has been learned.

**D13. The trainer writes the whole file after every answer.** A full save
takes 5 to 12 ms on the development machine, nearly all of it the sync to
disk, so a smaller or split file saves no time, and a crash costs at most
one answer.

**D14. Links are followed once.** The program resolves the file's path
before it locks, writes or renames it.

### Kept, with the need each meets

- **A record per course.** An answer is a character in one course and a whole
  word in another, so the 50 answers cannot be shared. Character results stay
  per course as well: knowing `K` alone and copying it inside a word are
  different skills.
- **The window empties at an unlock.** Kept, it would still stand at 90% and
  unlock again at once.
- **One set of Go types for memory and file.** The two differ only in the
  order, which JSON skips, and in how three small types write themselves.
- **The keyer as the profile's key.** A straight key and a paddle time
  characters differently.

## The file

```json
{
  "version": 3,
  "courses": {
    "listen:characters": {
      "level": 12,
      "recent": "11101111011",
      "characters": {
        "K": { "results": "1111111011", "response_ms": 412 },
        "M": { "results": "0" }
      }
    },
    "listen:mycalls": {
      "recent": "1110111",
      "characters": {
        "W": { "results": "1111111111" }
      }
    },
    "listen:prosigns": {
      "level": 4,
      "recent": "1101",
      "characters": {
        "AR": { "results": "1111", "response_ms": 650 }
      }
    }
  },
  "keying": {
    "straight": {
      "dit_ms": 91.01,
      "dah": { "dits": 3.16, "spread": 0.1 },
      "inside": {
        "after_dit": { "dits": 1.12, "spread": 0.112 },
        "after_dah": { "dits": 1.05, "spread": 0.106 }
      },
      "between": {
        "after_dit": { "dits": 4.18, "spread": 0.127 },
        "after_dah": { "dits": 4.09, "spread": 0.115 }
      }
    }
  }
}
```

`dits` is the geometric mean, and `spread` the standard deviation of the
natural logarithm.

## Measured

At 17ee656, with simulated learners. They show what the rule allows, and not
how often a learner meets it.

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
- **M3. Size.** A file with all 19 courses, written by the drill engine from
  23,150 answers, takes 150 KB in 8,484 lines. 326 of its 512 response times
  are 0, all from courses that time no characters.

## Predictions

- **P1.** 8 of 10 and one time in five suit learners as they suit the
  simulated ones: sessions grow no more frustrating, and the newest character
  is known by the time the next arrives. Learners' sessions settle it.
- **P2.** The mock learner's file takes under 45 KB in format 3. Step 5
  checks it.

## Steps

### Step 1: Follow links, and check the version first

1. `internal/jsonfile`: `Resolve(path) string` follows links to the file they
   name, and returns path unchanged when the file is missing. `Lock` and
   `Write` call it, and so does `morse reset` before its rename.
2. `internal/store`: `Load` decodes the version alone, checks it, then decodes
   the rest. `LoadSettings` does the same through one shared function.
3. Tests:
   - `TestWriteFollowsALink`: the link stays a link, and its target changes.
   - `TestLockFollowsALink`: a lock through the link meets the lock on the
     file.
   - `TestLoadNamesTheVersionFirst`: a file of version 9 whose fields have
     other types reports its version, for both files.
   - `TestResetAllFollowsALink`.

The commit reads "Follow links to the saved files and check versions first".

### Step 2: Check for an unlock once per item

1. `koch.Standing.Record` splits into `Add(correct bool)`, which records an
   answer, and `Unlock() bool`, which unlocks when the window passes.
2. `Session.count` calls `Add`. `Session.unlock` calls `Unlock` and queues the
   introduction, from `score` and at the end of `answerRunes`.
   `ItemResult.Unlocked` becomes one rune, since an item unlocks at most one
   character.
3. Tests: `TestGroupUnlocksAfterItsLastCharacter`: from 48 right answers, a
   perfect group unlocks once and leaves the new level's window empty.

The commit reads "Check for an unlock once an item is scored".

### Step 3: Ask the newest character to pass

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

### Step 4: Keep a started course open

1. `store.File.Opens` returns `Level` 0 for a course with answers.
2. Tests: `TestStartedCourseStaysOpen` in `opening_test.go`, and a menu test
   that enters such a course.

The commit reads "Keep a started course open".

### Step 5: Format 3, the courses

1. `internal/running`: `type Answers []bool` takes over `Count` as a method,
   and `Add(correct bool, n int)`. `MarshalText` and `UnmarshalText` write and
   read `1` and `0`, and refuse any other character.
2. `internal/koch`: `Standing.Order` leaves the JSON (`json:"-"`), and `level`
   and `recent` take `omitempty`. A level of 0 means every character is open:
   `Characters` returns the whole order, `Newest` returns 0 and `Complete` is
   true. `Validate` checks the level against 0 alone, and leaves the order to
   the tests of the lists.
3. `internal/drill`:
   - `Record` embeds `koch.Standing`, so its fields sit beside `characters`.
   - `type Char rune` keys `Record.Stats`. Its text form is `code.Label`'s,
     read back as a prosign's name or as one uppercase character with a Morse
     pattern.
   - `CharStats.Response` becomes `ResponseMS int`, `response_ms` with
     `omitempty` (D10).
   - `Course.Key` always joins mode and material, and `ParseCourse` wants
     both.
   - `Record.fit(c Course, base string)` sets the order from the code, moves
     the level into the course's range and trims long answers.
   - `NewCallsSession` sets the order and leaves the level at 0, and
     `Session.newest` loses its case for My calls.
4. `internal/store`: `version` is 3, and `Load` fits each record.
5. Tests:
   - `TestProgressFileText` compares a small file of three courses with the
     text above, so a change of format shows in a diff.
   - `TestLoadFitsRecords`: a level above the order's length, one below the
     start level, and 60 recent answers.
   - `TestLoadRefuses`: a `2` in an answer string, a key `k`, a key `☃`, the
     key `listen`, and a negative response.
   - `TestSaveThenLoad` over a record for every course.
   - `TestCompletedCourseTakesANewCharacter`: a level at the end of a shorter
     order leaves one character to unlock.
   - `TestEarlyAnswerCounts`: an early answer averages as 1 ms and joins the
     median.
6. Run the mock learner on the new format and compare its size with P2.

The commit reads "Store courses without their order and answers as text".

### Step 6: Format 3, the keying

1. `internal/keyer`:
   - `Spread` holds `Dits` and `Spread`. `add` works in logarithms, as it does
     for the dah ratio now.
   - `Rhythm` holds `Dah *Spread`, and `Inside` and `Between` with an
     `AfterDit` and an `AfterDah *Spread`. A nil value reads as the
     textbook's, and `charEnd` asks whether the between gap is nil where it
     asked for a count of 0.
   - `Profile` becomes `map[Kind]*Hand`, where `Hand` holds `DitMS` and the
     `Rhythm`. A paddle learns no dah and no dit.
2. Tests:
   - `TestProgressFileText` gains the keying section.
   - `TestPaddleLearnsNoDah`.
   - `TestUnlearnedGapsReadAsTextbook`.
   - The tests over `rhythmGens` keep their expected readings, within 1e-9.

The commit reads "Store keying in dits, one entry per keyer".

### Documentation

Each step updates the text it makes wrong:

| place | step |
|---|---|
| `PLAN.md`, "Koch progression": the rule, the newest character's share, and the stored order | 3, 5 |
| `PLAN.md`, "Settings and progress": links, the version check, the format | 1, 5, 6 |
| `PLAN.md`, "Words": standing and record | 5 |
| `PLAN.md`, "Keying input": where the straight key's dit is kept | 6 |
| `README.md`: when a character unlocks, and what the menu's note means | 3 |
| the comment on the prosign runes in `internal/code/code.go` | 5 |

Step 6 also moves P1 to `PLAN.md` as an open claim and deletes this file.

## Done when

`make ci` passes at each commit. By hand, after `morse reset all`:

- A short Listen drill, quit and reopened, shows the same level and accuracy.
- `progress.json` reads as "The file" shows.
- A Send drill on the straight key ends characters as it did before.

## Weighed and left out

- **Skipping introductions for a character met in any course.** A learner who
  resets the character course to start over would then get none.
- **A count, a bit mask or run lengths for the answers.** A count cannot drop
  its oldest answer, a mask needs a length and hides the answers, and runs
  read worse than 50 digits.
- **A log of answers as the only record.** Reading it back to rebuild a level
  costs more code than the level does. A log beside this file suits history,
  which milestone 12 plans.
- **One rhythm for both iambic keyers, and gaps kept per speed.** No
  measurement says learners need either.
- **Other numbers than 50, 90% and 10.** No learner's data argues for another
  value yet.
