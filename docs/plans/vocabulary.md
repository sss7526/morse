# Vocabulary: course, standing, progress

Status: planned. It runs after the package layout slices and before
milestone 11.

The words course, mode and progress each name more than one thing in the
code. This plan gives each word one meaning and renames the identifiers,
JSON keys and comments that use a word for something else.

| word | means | in code |
|---|---|---|
| mode | Listen, Read, Flash or Send | `drill.Kind`, unchanged |
| course | a mode and a material, which the learner works through by the Koch method | `drill.Course`, unchanged |
| standing | where a course stands in its order: the order, how many of its characters are unlocked, and the answers since the last unlock | `koch.Standing`, now `koch.Progress` |
| record | a course's saved state: its standing and the statistics of its characters | `drill.Record`, unchanged |
| progress | everything saved about the learner's training: a record per course and the Send keying profile | `store.File`, `progress.json`, `-progress`, `morse reset` |

## Measured

At e09415f:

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
  "flash:groups"`.
- `drill.Record`'s doc says "one mode's saved state", and `CharStats`'s
  says "within one mode". Both hold one course's data.
- `internal/tui` uses progress for two types: `Config.Progress` is the
  `*store.File`, and `courseLine`, `progressLine` and `callsLine` take a
  `koch.Progress`.
- Every user-facing use of progress (the README, `morse reset`, the
  `-progress` flag, the "Reset listen progress" rows) means the saved
  training state of one course or of all of them.
- `store` names the base order once (`const base = koch.Order`,
  `store.go:20`) and passes it to the three `drill` functions that derive
  a course's order from it. `drill` reads `koch.Prosigns` itself, since
  the Prosigns order derives from no base.
- `gopls` v0.25.0 resolves every rename below by symbol name: a dry run
  with `-l` lists 18 files for `koch.Progress`, 24 for
  `drill.Record.Course` and 13 for `store.File.Modes`.

## Decisions

**V1. `koch.Progress` becomes `koch.Standing`,** with `NewStanding` and
`ErrStanding`. Progress stays the user-facing word for saved training
state, and `internal/tui`'s `Config.Progress` keeps its name, since it
holds the progress file. `progress.go` and `progress_test.go` in
`internal/koch` become `standing.go` and `standing_test.go`, in a commit
of their own (D6 of the package layout plan).

**V2. A field or method that holds a standing is named `Standing`:**
`Record.Standing`, `Summary.Standing`, `Session.Standing()` and
`File.Standing(c)`. `drill.Course` keeps its name. The record's JSON key
`"course"` becomes `"standing"`.

**V3. `store.File.Modes` becomes `Courses`,** and its JSON key `"modes"`
becomes `"courses"`. `File.check` names a bad entry a course.

**V4. The progress file moves to format 2.** Renamed keys are a change an
older file does not satisfy, so under the rule in PLAN.md's Settings and
progress section the version rises. With format 1 kept, `Load` would read
an old file's `"modes"` as an unknown key, fill an empty map and save
over the learner's progress at the first answer. At format 2, `Load`
refuses the old file, and the trainer names `morse reset all`, as the
README's Upgrades paragraph describes. No build migrates the old file
(before v1). V2 and V3 change the format in the same release; should a
release land between steps V.3 and V.4, step V.4 raises the format to 3.

**V5. Comments that say mode for a course say course.** The mode keeps
its name where the code means one, as in `drill.Offers` and the menu.

**V6. The base order stays where it is.** `store` picks it once and
passes it to `drill`, whose functions take it as a parameter so their
tests can derive orders from other bases (`material_test.go:74`, `:90`).
The Prosigns exception is documented at both ends (`store.go:18`,
`material.go:149`).

**V7. The progress lines keep their names.** `courseLine`,
`progressLine`, `callsLine` and `internal/tui/progress.go` render a
course's progress on the menu, in the user-facing sense. Their parameter
becomes `s koch.Standing`.

## Noticed, not changed

- The mode has three names: `drill.Kind` in code, mode in comments and in
  `morse reset [MODE...]`, and skill in the README, PLAN.md and the
  package comment of `cmd/morse`. Settling them is a decision of its own.

## Steps

Each step is one commit on `main` that passes `make ci`. Read the code
again before each step: the layout slices for the small packages land
first and can move what a step names. Positions given as `file:line:col`
hold at e09415f; find each again with `grep -n` before running `gopls`.

### Step V.1: Rename koch's progress files

`git mv internal/koch/progress.go internal/koch/standing.go` and
`git mv internal/koch/progress_test.go internal/koch/standing_test.go`,
with no other change. The commit reads "Rename internal/koch's
progress.go and progress_test.go to standing.go and standing_test.go".

### Step V.2: Rename koch.Progress to koch.Standing

1. Rename the identifiers:
   ```
   gopls rename -w github.com/sss7526/morse/internal/koch.Progress Standing
   gopls rename -w github.com/sss7526/morse/internal/koch.NewProgress NewStanding
   gopls rename -w github.com/sss7526/morse/internal/koch.ErrProgress ErrStanding
   ```
2. Rename the parameters and variables that hold a standing:

   | position | from | to |
   |---|---|---|
   | `internal/tui/progress.go:24:51` | `c` in `courseLine` | `s` |
   | `internal/tui/progress.go:35:19` | `c` in `progressLine` | `s` |
   | `internal/tui/progress.go:71:39` | `c` in `callsLine` | `s` |
   | `internal/tui/drill.go:441:2` | `course` in `drillScreen.view` | `standing` |
   | `internal/tui/drill.go:564:28` | `course` in `drillScreen.grid` | `standing` |

   Each with `gopls rename -w <position> <to>`.
3. Rename `TestNewProgress` to `TestNewStanding` in `standing_test.go`.
4. Change `ErrStanding`'s text from `koch: invalid progress` to
   `koch: invalid standing`, and the test that expects it
   (`store_test.go:196`).
5. Rewrite the comments:

   | where | new text |
   |---|---|
   | `koch.go`, the package comment | `Package koch holds the Koch method: the orders its courses introduce characters in, and a course's standing, with the rule that unlocks its next character.` |
   | `standing.go`, `ErrStanding` | `ErrStanding reports a Standing that Validate rejects.` |
   | `standing.go`, `Standing` | `Standing is where a course stands in its order: how many of the order's characters are unlocked, and the answers given since the last unlock.` |
   | `standing.go`, `NewStanding` | `NewStanding starts a course in order at StartLevel.` |
   | `internal/tui/progress.go`, `courseLine` | `courseLine summarizes course, whose standing is s: the learner's callsigns for My calls, and progressLine for the others.` |

   Wrap each at the width of the comments around it.
6. `grep -rnE 'koch\.Progress|NewProgress|ErrProgress|invalid progress'
   --include='*.go' .` and `grep -rnw Progress internal/koch` print
   nothing.

The commit reads "Rename koch.Progress to koch.Standing".

### Step V.3: Key the progress file's records by course, at format 2

1. `gopls rename -w github.com/sss7526/morse/internal/store.File.Modes Courses`
2. In `store.go`:
   - the field's tag becomes `json:"courses"`, and its comment
     `Courses is keyed by drill.Course.Key.`
   - `Version` becomes 2
   - `File.check`'s two errors read `course %q has no record` and
     `course %q: %w`
3. In the progress-file JSON of `internal/store/store_test.go` and
   `cmd/morse/progress_test.go`, `"version": 1` becomes `"version": 2` and
   `"modes"` becomes `"courses"`. The settings JSON in
   `settings_test.go` keeps `"version": 1`.
4. In `TestLoadRejectsANewerOrMissingFormat`:
   - `{"version": 2, "modes": {}}` expecting `format version 2, want 1`
     becomes `{"version": 3, "courses": {}}` expecting `format version 3,
     want 2`
   - a new case `{"version": 1, "modes": {}}` expects `format version 1,
     want 2`, the refusal an old file meets
   - `{"modes": {}}` becomes `{"courses": {}}`
5. The two expectations in `TestLoadNamesTheFilesOwnKey` that name `mode
   "flash:groups"` name `course "flash:groups"`.
6. In `docs/plans/milestone-11.md`, D13's opening sentence "The progress
   file stays at format 1." becomes "The progress file keeps its format
   version."
7. `grep -rn '"modes"\|\.Modes\b\|mode %q' --include='*.go' .` prints
   nothing.

The commit reads "Key the progress file's records by course and raise its
format to 2".

### Step V.4: Name a course's standing Standing

1. Rename the fields and methods:
   ```
   gopls rename -w github.com/sss7526/morse/internal/drill.Record.Course Standing
   gopls rename -w github.com/sss7526/morse/internal/drill.Summary.Course Standing
   gopls rename -w github.com/sss7526/morse/internal/drill.Session.Course Standing
   gopls rename -w github.com/sss7526/morse/internal/store.File.Course Standing
   ```
2. `Record.Standing`'s tag becomes `json:"standing"`. In the progress-file
   JSON of `store_test.go` and `cmd/morse/progress_test.go`, `"course":`
   becomes `"standing":`, and the cut-off file's `"cour` becomes
   `"stan`.
3. Rewrite the comments:

   | where | new text |
   |---|---|
   | `drill.go`, `Session.Standing` | `Standing returns the course's standing now.` |
   | `store.go`, `File.Standing` | `Standing returns c's standing, or the standing a new course starts with when the file has none, without adding a record.` |
   | `store.go`, `File.Record` | its second sentence reads `A frontend starts a session with Start and reads a course's standing with Standing, which adds nothing.` |
   | `store.go`, `File.Started` | its second sentence reads `Its standing cannot say, since a new level empties the answers Accuracy counts.` |

4. `grep -rnE '\.Course\b' --include='*.go' . | grep -vw 'drill\.Course'`
   and `grep -rn '"course"' --include='*.go' .` print nothing. No type
   but the four renamed has a member named `Course`.

The commit reads "Name a course's standing Standing wherever a field or
method holds one".

### Step V.5: Say course where drill's record comments say mode

| where | new text |
|---|---|
| `record.go`, `Record` | `Record is one course's saved state: its standing and the statistics of its characters.` |
| `record.go`, `CharStats` | `CharStats tracks one character's recent answers within one course.` |

The commit reads "Say course where drill's record comments said mode".

## Verify

After step V.5:

- `make ci` passes.
- `grep -rnE "training mode's|one mode's|within one mode" --include='*.go'
  .` prints nothing.
- A progress file written before step V.3 fails to load, and `morse`
  names `morse reset all`: check by hand with a copy of a format 1 file
  passed through `-progress`.
- PLAN.md's Settings and progress section and the README need no change:
  neither names a renamed identifier or JSON key.

## Done when

Every check under Verify gives its result, and PLAN.md marks the plan
done.

## Do not

- Rename `drill.Course`, `drill.Kind`, `store.File`, `Config.Progress`,
  the progress lines, `progress.json` or the `-progress` flag.
- Change progress in text the learner reads.
- Change `SettingsVersion` or the settings file.
- Migrate or convert a format 1 progress file.
- Settle the mode, skill and `Kind` names in these steps.
