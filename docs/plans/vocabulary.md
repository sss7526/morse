# Vocabulary: course, standing, progress

Status: planned. It runs before milestone 11.

The words course, mode and progress each name more than one thing in the
code. This plan gives each word one meaning and renames the identifiers,
JSON keys and comments that use a word for something else.

| word | means | in code |
|---|---|---|
| mode | Listen, Read, Flash or Send | `drill.Kind`, unchanged |
| course | a mode and a material, which the learner works through by the Koch method | `drill.Course`, unchanged |
| standing | where a course stands in its order: the order, how many of its characters are unlocked, and the answers since the last unlock | `koch.Standing`, now `koch.Progress` |
| record | a course's saved state: its standing and the statistics of its characters | `drill.Record`, unchanged |
| progress | the learner's saved training state, for one course or for all: one course's progress is its record, and all progress is the progress file, which adds the Send keying profile | `drill.Record` for one course; `store.File`, `progress.json` and `-progress` for all; `morse reset` clears either |

## Measured

At df1d964:

- `koch.Progress` holds one course's order, level and recent answers. Its
  doc says "one training mode's place in the course", and `koch`'s package
  comment says "a training mode's progress through it".
- Four fields and methods named `Course` hold a `koch.Progress`, beside
  `drill.Course`, which names the course itself:
  - `drill.Record.Course`, written to the progress file as `"course"`
  - `drill.Summary.Course`
  - `drill.Session.Course()`
  - `store.File.Course(c drill.Course)`, which takes a `drill.Course`
    and returns a `koch.Progress`
- `store.File.Modes`, written as `"modes"`, holds a record per course,
  keyed by `drill.Course.Key`. `File.check` reports a bad entry as `mode
  "flash:groups"`, and `modes` in `cmd/morse/reset_test.go` returns the
  courses a file holds.
- `drill.Record`'s doc says "one mode's saved state", and `CharStats`'s
  says "within one mode". Both hold one course's data.
- `internal/tui` uses progress for two types: `Config.Progress` is the
  `*store.File`, and `courseLine`, `progressLine` and `callsLine` take a
  `koch.Progress`.
- Every user-facing use of progress (the README, `morse reset`, the
  `-progress` flag, the "Reset listen progress" rows) means the saved
  training state of one course or of all of them.
- `store` names the base order once (`const base = koch.Order`,
  `store.go:20`) and passes it to `Material.Opens` and
  `drill.NewCourseRecord`. `drill` reads `koch.Prosigns` itself, since the
  Prosigns order derives from no base.
- A trial of every step below, in a scratch clone with `gopls` v0.25.0,
  passes `go test ./...` after steps V.1 to V.4 and `make ci` at the end.
  It changes 42 files. `gopls` updates the first word of a renamed
  identifier's doc comment. It leaves the alignment of `summary.go` and
  the rest of each comment as they were.

## Decisions

**V1. `koch.Progress` becomes `koch.Standing`,** with `NewStanding` and
`ErrStanding`. Progress stays the user-facing word for saved training
state, and `internal/tui`'s `Config.Progress` keeps its name, since it
holds the progress file. `progress.go` and `progress_test.go` in
`internal/koch` become `standing.go` and `standing_test.go`, in a commit
of their own (PLAN.md, "Inside a package"). Receivers, parameters and
variables named `p`, `c` or `course` for a `koch.Progress` become `s` or
`standing`.

**V2. A field or method that holds a standing is named `Standing`:**
`Record.Standing`, `Summary.Standing`, `Session.Standing()` and
`File.Standing(c)`. `drill.Course` keeps its name.

**V3. `store.File.Modes` becomes `Courses`,** and `File.check` names a bad
entry a course.

**V4. One commit moves the progress file to format 2.** Its JSON keys
`"modes"` and `"course"` become `"courses"` and `"standing"` together, so
no commit writes a format 2 file with another commit's keys. Renamed keys
are a change an older file does not satisfy, so under the rule in PLAN.md's
Settings and progress section the version rises. With format 1 kept, `Load`
would read an old file's `"modes"` as an unknown key, fill an empty map and
save over the learner's progress at the first answer. At format 2, `Load`
refuses the old file, and the trainer names `morse reset all`, as the
README's Upgrades paragraph describes. No build migrates the old file
(before v1).

**V5. `TestLoadLeavesOutKeyingOnACourseRecord` goes.** It loads a file
whose course record holds the keying fields. Only format 1 files hold
them, and `Load` refuses format 1.

**V6. Comments that say mode for a course say course.** The mode keeps
its name where the code means one, as in `drill.Offers` and the menu.

**V7. The base order stays where it is.** `store` picks it once and
passes it to `drill`, whose functions take it as a parameter so their
tests can derive orders from other bases (`material_test.go:66`, `:90`).
The Prosigns exception is documented at both ends (`store.go:18`,
`material.go:149`).

**V8. The progress lines keep their names.** `courseLine`,
`progressLine`, `callsLine` and `internal/tui/progress.go` render a
course's progress on the menu, in the user-facing sense. Their parameter
becomes `s koch.Standing`.

## Noticed, not changed

- The mode has three names: `drill.Kind` in code, mode in comments and in
  `morse reset [MODE...]`, and skill in the README, PLAN.md and the
  package comment of `cmd/morse`. Settling them is a decision of its own.

## Steps

Each step is one commit on `main`. Before each commit run `make fmt`, then
`make ci`. Positions given as `file:line:col` hold at df1d964 and after the
steps before them; if other work lands first, find each again with
`grep -n`. In the `gopls` commands, `$K` is
`github.com/sss7526/morse/internal`. Wrap each new comment at the width of
the comments around it.

### Step V.1: Rename koch's progress files

`git mv internal/koch/progress.go internal/koch/standing.go` and
`git mv internal/koch/progress_test.go internal/koch/standing_test.go`,
with no other change. The commit reads "Rename internal/koch's
progress.go and progress_test.go to standing.go and standing_test.go".

### Step V.2: Rename koch.Progress to koch.Standing

1. Rename the identifiers:
   ```
   gopls rename -w $K/koch.Progress Standing
   gopls rename -w $K/koch.NewProgress NewStanding
   gopls rename -w $K/koch.ErrProgress ErrStanding
   ```
2. Rename the receivers and variables named `p` in `internal/koch`, where
   the name stands only for a `koch.Progress`:
   ```
   sed -i 's/\bp\b/s/g' internal/koch/standing.go internal/koch/standing_test.go \
     internal/koch/koch_test.go internal/koch/kochtest/kochtest.go
   ```
3. Rename the parameters and variables that hold a standing in
   `internal/tui`, each with `gopls rename -w <position> <to>`:

   | position | from | to |
   |---|---|---|
   | `internal/tui/progress.go:24:51` | `c` in `courseLine` | `s` |
   | `internal/tui/progress.go:35:19` | `c` in `progressLine` | `s` |
   | `internal/tui/progress.go:71:39` | `c` in `callsLine` | `s` |
   | `internal/tui/drill.go:441:2` | `course` in `drillScreen.view` | `standing` |
   | `internal/tui/drill.go:564:28` | `course` in `drillScreen.grid` | `standing` |
   | `internal/tui/results_test.go:39:2` | `course` in `TestResultsFollowTheSummarysMode` | `standing` |
   | `internal/tui/progress_test.go:32:2` | `p` in `TestProgressLineShowsAccuracyOnceAnswered` | `s` |
4. Rename `TestNewProgress` to `TestNewStanding` in `standing_test.go`.
5. Change `ErrStanding`'s text from `koch: invalid progress` to
   `koch: invalid standing`, and the test that expects it
   (`store_test.go:173`).
6. Rewrite the comments:

   | where | new text |
   |---|---|
   | `koch.go`, the package comment | `Package koch holds the Koch method: the orders its courses introduce characters in, and a course's standing, with the rule that unlocks its next character.` |
   | `standing.go`, `ErrStanding` | `ErrStanding reports a Standing that Validate rejects.` |
   | `standing.go`, `Standing` | `Standing is where a course stands in its order: how many of the order's characters are unlocked, and the answers given since the last unlock.` |
   | `kochtest.go`, `Fill` | `Fill sets the window of s to n right answers.` |
   | `internal/tui/progress.go`, `courseLine` | `courseLine summarizes course, whose standing is s: the learner's callsigns for My calls, and progressLine for the others.` |
7. `grep -rnE 'koch\.Progress|NewProgress|ErrProgress|invalid progress'
   --include='*.go' .` and `grep -rnw Progress internal/koch` print
   nothing.

The commit reads "Rename koch.Progress to koch.Standing".

### Step V.3: Name a course's standing Standing

This step leaves the progress file as it is: `Record.Standing` keeps the
tag `json:"course"` until step V.4.

1. Rename the fields and methods:
   ```
   gopls rename -w $K/drill.Record.Course Standing
   gopls rename -w $K/drill.Summary.Course Standing
   gopls rename -w $K/drill.Session.Course Standing
   gopls rename -w $K/store.File.Course Standing
   ```
2. Rename `TestCourseAddsNoRecord` to `TestStandingAddsNoRecord` in
   `store_test.go`.
3. Rewrite the comments:

   | where | new text |
   |---|---|
   | `drill.go`, `Session.Standing` | `Standing returns the course's standing now.` |
   | `record.go`, `Record.Validate` | `Validate checks the standing, and that every stats key is a character.` |
   | `store.go`, `File.Standing` | `Standing returns c's standing, or the standing a new course starts with when the file has none, without adding a record.` |
   | `store.go`, `File.Started` | its second sentence reads `Its standing cannot say, since a new level empties the answers Accuracy counts.` |
4. `grep -rnE '\.Course\b' --include='*.go' . | grep -vw 'drill\.Course'`
   prints nothing. No type but the four renamed has a member named
   `Course`.

The commit reads "Name a course's standing Standing wherever a field or
method holds one".

### Step V.4: Key the progress file's records by course, at format 2

1. Rename the field, and the test helper that lists a file's courses:
   ```
   gopls rename -w $K/store.File.Modes Courses
   gopls rename -w cmd/morse/reset_test.go:46:6 courses
   ```
2. In `store.go`:
   - the field's tag becomes `json:"courses"`, and its comment
     `Courses is keyed by drill.Course.Key.`
   - `version` becomes 2
   - `File.check`'s two errors read `course %q has no record` and
     `course %q: %w`
3. In `record.go`, `Record.Standing`'s tag becomes `json:"standing"`.
4. In the progress-file JSON of `internal/store/store_test.go` and
   `cmd/morse/progress_test.go`, `"version": 1` becomes `"version": 2`,
   `"modes"` becomes `"courses"`, `"course":` becomes `"standing":`, and
   the cut-off file's `{"cour` becomes `{"stan`. The settings JSON in
   `settings_test.go`, `play_test.go` and `train_test.go` keeps
   `"version": 1`.
5. In `TestLoadRejectsANewerOrMissingFormat`:
   - `{"version": 2, "modes": {}}` expecting `format version 2, want 1`
     becomes `{"version": 3, "courses": {}}` expecting `format version 3,
     want 2`
   - a new case `{"version": 1, "modes": {}}` expects `format version 1,
     want 2`, the refusal an old file meets
   - `{"modes": {}}` becomes `{"courses": {}}`
   - its name becomes `TestLoadRejectsAnotherOrMissingFormat`
6. The two expectations in `TestLoadNamesTheFilesOwnKey` that name `mode
   "flash:groups"` name `course "flash:groups"`.
7. Delete `TestLoadLeavesOutKeyingOnACourseRecord`.
8. In `docs/plans/milestone-11.md`, D13's opening sentence "The progress
   file stays at format 1." becomes "The progress file keeps its format
   version."
9. Check the test files: `TestLoadRejectsBadFiles` asserts only that
   `Load` fails, so a case left at format 1 passes for the wrong reason.
   - `grep -rnE '"modes"|\.Modes\b|"course"|: mode %q' --include='*.go' .`
     prints one line, the new case of item 5.
   - `grep -rn '"version": 1' internal/store/store_test.go
     cmd/morse/progress_test.go` prints that same line alone.

The commit reads "Key the progress file's records by course and raise its
format to 2".

### Step V.5: Say course where comments say mode for one

| where | new text |
|---|---|
| `record.go`, `Record` | `Record is one course's saved state: its standing and the statistics of its characters.` |
| `record.go`, `CharStats` | `CharStats tracks one character's recent answers within one course.` |
| `internal/tui/harness_test.go`, `seen` | `seen returns progress whose characters courses have stats for their unlocked characters, so drills skip the introductions.` |

The commit reads "Say course where comments said mode for one".

## Verify

After step V.5:

- `make ci` passes.
- `grep -rnE "training mode's|one mode's|within one mode|whose modes"
  --include='*.go' .` prints nothing.
- A format 1 file passed through `-progress`, with a scratch file for
  `-settings`, fails to load with `format version 1, want 2`, and `morse`
  names `morse reset` with `all`.
- PLAN.md's Settings and progress section and the README need no change:
  neither names a renamed identifier or JSON key.

## Done when

Every check under Verify gives its result. A closing commit then marks
Vocabulary done in PLAN.md, moves the table of words there, moves the
item under Noticed to PLAN.md's Open decisions, and deletes this file.

## Do not

- Rename `drill.Course`, `drill.Kind`, `store.File`, `Config.Progress`,
  the progress lines, `progress.json` or the `-progress` flag.
- Change progress in text the learner reads.
- Change `settingsVersion` or the settings file.
- Migrate or convert a format 1 progress file.
- Settle the mode, skill and `Kind` names in these steps.
