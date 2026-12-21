# Test support

Status: built.

Tests in one package often need values and rules that belong to another:
a speed's durations, a course one answer short of a promotion, a progress
file at some level, a keyed item.

| habit today | cost |
|---|---|
| `internal/testutil` holds helpers that serve one package each: `Durations` and `Timeline` serve `timing`, `Fill` serves `koch`. | `testutil` imports `koch` and `timing`, so tests inside `code`, `koch`, `running` and `timing` cannot use it. A reader looking for `timing`'s test helpers finds none in `internal/timing`. |
| Production packages export names that only other packages' tests use. | Each one widens a package's API for code that ships in no binary. `File.Record` and `WordList.All` have no production caller at all. |
| Tests in five packages import a module package their own code does not. | The test checks another package's rule or pins another package's data. |

## Rules

1. **A test checks its own package.** It takes expected values from its
   own inputs, or from what its package's code receives from a dependency:
   a prompt, a keying's deadline. It does not recompute a dependency's
   rule. The dependency's own tests cover that rule.
2. **A test gets a dependency's value the way its package's code does,**
   when that path is short. `tui` gets a paddle from a `keyer.Keying`, and
   a keyed item from `Keying.Item`.
3. **Setup that several packages' tests share sits in a test package
   beside the package whose values it builds,** named `<package>test`, as
   `net/http/httptest` sits beside `net/http`. It uses only exported names.
   `testutil` keeps the helpers that import no package of this module.
4. **A name that only tests in other packages use stays exported when
   those tests cannot build or check a value without it.** The cases:
   - the only constructor of a type whose zero value is invalid
   - a parameter of a rule that tests need in order to build a state at
     the rule's edge
   - the type of an exported field, or a value such a field holds
   - an error that callers match with `errors.Is`
5. **A test imports the module packages its package's code imports, their
   test packages, and `testutil`.** A test may also import `koch` to check
   its package's own lists or fixtures against the course order.

## Test packages

| helper | now in | moves to | tests that use it |
|---|---|---|---|
| `Durations`, `Timeline` | `testutil` | `internal/timing/timingtest` | `audio`, `cmd/morse`, `keyer`, `tui`: 29 uses in 7 files |
| `Fill` | `testutil` | `internal/koch/kochtest` | `drill`, `tui`: 17 uses in 9 files |
| `File.Record` | `store`, a method | `internal/store/storetest`, as `Record(f, c)` | `cmd/morse` 14, `tui` 9 |

- `storetest.Record` builds a missing record from `File.Course`, which
  gives the progress a new course starts with, and adds it to `File.Modes`.
  It uses only names that production code uses.
- `store`'s tests are in package `store`, which `storetest` imports, so
  they cannot import `storetest`. Their 18 calls go to `recordOf(f, c)` in
  `store`'s `harness_test.go`, with the body `File.Record` has now.
- `TestRecordCreatesPerCourse` and `TestRecordStartsAMaterialAtItsLevel`
  test `File.Record` itself and go with it. `TestCourseAddsNoRecord`
  checks a material's starting level, and `TestStartResumesARecord`,
  `TestStartedNeedsAnAnswer` and the round trip fail when two courses
  share a record.
- `timing`'s tests keep their own `durations` in `harness_test.go` for the
  same reason.
- `testutil` keeps `T0`, `Rand` and `Swap` and imports no package of this
  module, so any package's tests can use it.

## Names the tests stop using

| name | becomes | tests in other packages that use it |
|---|---|---|
| `drill.GroupLength` | `groupLength` | 9 assertions in `tui` |
| `drill.NewRecord` | `newRecord` | `tui`'s `progressOver` |
| `store.Version` | `version` | `tui`'s `progressOver` |
| `store.SettingsVersion` | `settingsVersion` | `cmd/morse`'s `TestParseTrainFlags` |
| `keyer.NewPaddle` | `newPaddle` | `tui`'s `TestSendIgnoresStaleElements`, `audio`'s `TestKeyerTapPaddleSendsAtSetSpeed` |
| `keyer.Read` | `read` | `tui`'s `TestKeyedTiming` and `TestItemTimingLeavesOutWhatTheItemLacks` |
| `keyer.Rhythm.CharEnd` | `charEnd` | `tui`'s `TestSendCharactersWaitTheStandardGap` and `TestSendCharactersEndAtTheLearnedGap` |
| `content.WordList.All` | deleted | `drill`'s `TestWordSessionDrawsSpellableWords`, `tui`'s `TestWordsPlayAWordAsOneWord` |

- The `GroupLength`, `CharEnd` and word list checks in `tui` test `drill`'s
  and `keyer`'s rules through the screen (rule 1). `keyer`'s
  `TestKeyingEndsCharactersAtTheLearnedRhythm` already checks the learned
  4-dit end and the 3-dit floor. `tui`'s tests check that the screen ends
  a character at the keying's deadline.
- `tui` gets a paddle and a keyed item through a `Keying`, as its code does
  (rule 2). `Keying.Item` is `Read` at the keying's dit and rhythm.
- `TestKeyerTapPaddleSendsAtSetSpeed` drives a real paddle through the
  synthesizer. `audio`'s `TestKeyerElementsLandOnSamples` and `keyer`'s
  `TestNextReturnsElementTiming` cover its two halves, so it goes.

`content.MaxCallsign` stays exported and gains a production caller.
`drill` defines `maxWholeTyped` as `content.MaxCallsign`, which replaces
`drill`'s `TestMaxCallsignFitsTheAnswer` with code.

The group length also appears as text. Three of `tui`'s menu descriptions
say "five characters", the README says the same, and four `tui` tests
check feedback that reads "5 of 5 right" or "4 of 5 right". That text
describes the product, so it stays, and a change to `groupLength` needs it
changed by hand.

## Names that stay exported

| name | reason |
|---|---|
| `koch.Window` | The promotion rule's window (rule 4). Tests in `drill` and `tui` build a course one or two answers short of a promotion, and nothing exported says how many answers that takes. |
| `keyer.Textbook` | `Rhythm`'s only constructor (rule 4). A zero `Rhythm` fails validation, and building one from its fields copies `keyer`'s starting spread. |
| `store.NewFile` | `File`'s constructor (rule 4). A zero `File` has no `Modes` map. |
| `output.ErrClosed`, `timing.ErrSpeed`, `koch.ErrProgress` | Callers check them with `errors.Is`. |
| `keyer.IambicA`, `keyer.IambicB` | Members of `keyer.Kind`, which `store.Settings` holds. |
| `keyer.Mark` and its fields | `Char.Marks` holds marks. |
| `keyer.Rhythm`, `keyer.Spread`, `store.Materials` | The types of `Profile.Rhythms`, `Rhythm.Inside` and `Rhythm.Between`, and `Settings.Materials`. Tests build them by name. |

## Test imports

| package | its tests import | change |
|---|---|---|
| `audio` | `keyer` | `TestKeyerTapPaddleSendsAtSetSpeed` goes. |
| `cmd/morse` | `koch` | The `savedProgress` helper sets the My calls record's order and level in place of assigning a `koch.Progress`. |
| `store` | `code` | The round-trip test keys the prosign course's stats by the course's first character in place of `code.SK`. |
| `content` | `koch` | Stays (rule 5): its tests check the word and vocabulary lists, which only `content` can see, against the course order. |
| `keyer` | `koch` | Stays (rule 5): `TestDecoderReadsTheWholeCourse` checks that its course text covers `koch.Order`. |

## Unused parameters

`unparam` reports three test helpers. The linter is off.

- `keyer`'s `loneChars`: every call passes 300 for `n`.
- `tui`'s `harness.release`: no caller uses the `tea.Cmd` it returns.
- `tui`'s `harness.keyItem`: every call passes 3 for `between`, the
  standard gap between characters.

## The vocabulary plan

The vocabulary plan renames `koch.Progress` to `koch.Standing` and
`drill.Record.Course` to `Record.Standing`. Its `gopls` renames reach
`storetest.Record` and `recordOf`. Its row for `File.Record`'s doc
comment goes with the method in step 3: neither helper's comment holds
the sentence the row rewrites. Steps 4, 5 and 8 rename `version`,
`settingsVersion` and `read` where the vocabulary and milestone 11 plans
name them.

## Steps

Each step is one commit that passes `make ci`, with the zen checks: the
declaration order diff of each changed file, the full linter, and the
repo-wide scan for an exported function below an unexported one.
`gopls rename -w` makes each rename and also renames the first word of the
name's doc comment. `git grep` for the old name then finds the comments
and docs that still name it. Steps 1 to 3 each add their package to
PLAN.md's Layout, on the line after the package it serves.

1. **timingtest.** Add `internal/timing/timingtest/timingtest.go`, with
   the comment `// Package timingtest holds test helpers for code that
   uses timing.`, and move `Durations` and `Timeline` into it from
   `testutil.go` with their doc comments. Change `testutil.Durations` and
   `testutil.Timeline` to `timingtest.Durations` and `timingtest.Timeline`
   in their 7 files. `gopls imports -w` on each changed file settles its
   imports, `testutil.go`'s among them.
2. **kochtest.** Add `internal/koch/kochtest/kochtest.go`, with the
   comment `// Package kochtest holds test helpers for code that uses
   koch.`, and move `Fill` into it the same way, across its 9 files.
   `testutil.go` loses its import of `koch`, and its package comment loses
   the sentences about the packages whose tests cannot import it.
3. **storetest.** Add `internal/store/storetest/storetest.go`:

   ```go
   // Package storetest holds test helpers for code that uses store.
   package storetest

   // Record returns c's record in f, adding the record a new course starts
   // with when f has none.
   func Record(f *store.File, c drill.Course) *drill.Record {
       r, ok := f.Modes[c.Key()]
       if !ok {
           r = &drill.Record{Course: f.Course(c), Stats: map[string]*drill.CharStats{}}
           f.Modes[c.Key()] = r
       }
       return r
   }
   ```

   - `store`'s `harness_test.go` gains `recordOf(f *File, c drill.Course)
     *drill.Record`, with `File.Record`'s body, and `store`'s tests call it.
   - `tui` and `cmd/morse` call `storetest.Record(f, c)` in place of
     `f.Record(c)`.
   - `cmd/morse`'s `savedProgress` sets `Order` and `Level` on the My
     calls record, and its tests drop `koch`.
   - Delete `File.Record`, its two tests, and the vocabulary plan's row
     for its doc comment.
4. **Progress fixtures.** `tui`'s `progressOver` starts from
   `store.NewFile()`, takes its record from `storetest.Record`, and sets
   the record's `Order` and `Level`. Rename `drill.NewRecord` to
   `newRecord` and `store.Version` to `version`. `newRecord` moves below
   `NewCourseRecord`, its one caller.
5. **Settings fixture.** `cmd/morse`'s `TestParseTrainFlags` builds `want`
   from `store.DefaultSettings()` and sets the ten fields its flags change.
   Rename `store.SettingsVersion` to `settingsVersion`.
6. **Groups.** In `tui`'s tests:
   - `TestGroupsPlaysAGroupAsOneWord` requires more than one character in
     the prompt and counts `len(d.prompt.Word)-1` Farnsworth gaps.
   - `TestGroupsLeaveTheCharacterCourseAlone`,
     `TestGroupsEmptyAnswerScoresFiveMisses` and
     `TestSendGroupsCountEachCharacter` compare the course's recent answers
     with `len(d.prompt.Word)`, and the first compares its correct count
     too.
   - `TestFlashGroupsRun` compares the course's recent answers with
     `len(group)` right ones, and drops its length check.
   - `TestMenuStartsTheSavedMaterial` drops its length check, which tests
     `drill`'s rule.

   Rename `drill.GroupLength` to `groupLength`. `Session.MaxTyped`'s doc
   comment names it.
7. **Paddles.** `tui`'s `TestSendIgnoresStaleElements` sends the paddle of
   a second `keyer.NewKeying(keyer.Tap, d.durations, &keyer.Profile{},
   false)`. Delete `audio`'s `TestKeyerTapPaddleSendsAtSetSpeed`, and
   `audio`'s tests drop `keyer`. `keyer`'s test helper `newPaddle(t, kind)`
   becomes `paddleOf(t, kind)`, which frees the name. Then rename
   `keyer.NewPaddle` to `newPaddle`.
8. **Keyed items.** `tui`'s `harness_test.go` gains
   `keyedOf(t *testing.T, r keyer.Rhythm, marks ...keyer.Mark) keyer.Keyed`.
   It starts a straight key `Keying` at 20 WPM, in sequence mode, with
   profile rhythm `r`. It keys each mark with `Down` and `Up`, and returns
   `Item()`.
   - The keying records marks with no element. For the tests' marks at a
     60 ms dit, `Read` classifies 180 and 240 ms as dahs and 60 ms as a
     dit, the elements those tests set by hand.
   - `TestKeyedTiming` and `TestItemTimingLeavesOutWhatTheItemLacks` call
     `keyedOf`.

   Rename `keyer.Read` to `read`. `docs/plans/milestone-11.md` step 11.2.1
   names it.
9. **Deadlines.** In `tui`'s `send_test.go`:
   - `TestSendCharactersWaitTheStandardGap` becomes
     `TestSendCharactersEndAtTheDeadline`. After the release it reads
     `d.keys.keying.Deadline()`. A flush 1 ms before the deadline leaves
     the prompt, and a flush at it shows the feedback.
   - `TestSendCharactersEndAtTheLearnedGap` gives the progress a learned
     rhythm whose gaps inside a character after a dah center on 3 dits. It checks that the
     keying's deadline falls more than `timing.CharGapDits` dits after the
     release, where the textbook rhythm would end the character, then
     flushes around the deadline as above.

   Rename `Rhythm.CharEnd` to `charEnd`. It moves below `loneCharEnd`, its
   first caller in `rhythm.go`, which is where
   `TestCharEndBetweenLearnedClasses` sits in `rhythm_test.go`.
10. **Word list.**
    - `content`'s word tests range over `Words.words`.
    - `drill`'s `TestWordSessionDrawsSpellableWords` drops its
      `assert.Contains` and checks that `Words.source()` is
      `content.Words`.
    - `tui`'s `TestWordsPlayAWordAsOneWord` drops its list check.
    - Delete `WordList.All`.
11. **Callsign limit.** `drill`'s `const maxWholeTyped =
    content.MaxCallsign`, documented as the longest callsign a learner can
    enter, which every word in the list undercuts. `content` gains
    `TestWordsFitTheLongestAnswer`: every word is shorter than
    `MaxCallsign`. Delete `drill`'s `TestMaxCallsignFitsTheAnswer`.
12. **Prosign key.** `store`'s round-trip test keys the prosign course's
    stats by `string(prosigns.Course.Characters()[0])` in place of
    `string(code.SK)`. `store`'s tests drop `code`.
13. **Unused parameters.**
    - `loneChars` drops `n` and keys 300 characters.
    - `harness.release` returns nothing.
    - `harness.keyItem` drops `between` and spaces characters by
      `timing.CharGapDits` dits. Its doc comment says so.
    - `.golangci.yml` enables `unparam`.

## Done when

- `go list -f '{{join .Imports " "}}' ./internal/testutil` names no
  package of this module.
- Comparing each package's test imports with its code's imports lists
  only `testutil`, test packages of imported packages, and `koch` in
  `content` and `keyer`.
- A per-name gopls reference count finds no exported name that only other
  packages' tests use, apart from the names that stay exported.
- `unparam` reports nothing.
