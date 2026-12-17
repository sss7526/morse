# Optimization

Status: planned. Part 1 runs first and adds a part to this plan for each
thing it finds, before any other part is built.

Two packages each write logic that belongs in one place, and some jobs
are done more than one way. A list of the functions that more than one
package defines under the same name found three cases (M1 to M3). That
list finds only code that shares a name, so part 1 reads the whole tree
for logic that repeats under different names.

The work runs as four parts, each reviewed and checked before the next
starts:

| part | changes | check by hand |
|---|---|---|
| 1 | the scan; this plan gains a part for each finding | none |
| 2 | one parser for a name chosen from a list | the keyer error of a bad settings file |
| 3 | one way from text to a timeline | `morse play` |
| 4 | a test-support package for the seeded random source and `fill` | none |

## Decisions

**D1. One function parses a name chosen from a list.** Package
`internal/enum` holds
`func Parse[T ~string](what, name string, all []T) (T, error)`. It
returns the choice named name, or the error
`unknown <what> "<name>", want <list>`, with the list written by
`english.WordSeries(…, "or")`. `drill.ParseKind`, `drill.ParseMaterial`
and `keyer.ParseKind` call it and add their package's prefix. The drill
errors keep their text. The keyer error lists its kinds as the drill
errors list theirs: `want a, b or c` in place of `want one of a, b, c`.

The function sits in a package of its own. `keyer` could hold it for
`drill`, which imports `keyer`, but parsing a name has nothing to do with
keying. Code generators such as enumer and go-enum write a parser for
each type from `go:generate` comments; one generic function covers the
three types with no generation step.

`morse reset` keeps its own `unknown mode %q`: it takes `all` as well as
the modes, and the mode list would leave `all` out.

**D2. `timing` turns text into a timeline.**
`func TextTimeline(text string, s Speed) ([]Span, error)` encodes the
text, works out the durations and builds the timeline. `parsePlay` calls
it, and the `timeline` helpers of the audio and play tests each become a
call to it and a `require.NoError`. `parsePlay` then loads the settings
before it encodes the text, so a run with a bad settings file and text
with no Morse reports the settings file first.

**D3. A test-support package holds the setup that several test packages
repeat.** Package `internal/testutil`, imported only by tests, holds:

- `Rand(seed, stream uint64) *rand.Rand`, with the one `#nosec G404`
  note. Its doc says a test that records counts from the sequence keeps
  its seed and stream, since a change of either changes the counts.
  `seeded()` in the content and drill tests becomes `testutil.Rand(1, 2)`,
  the two sources the TUI tests build inline call it, and `newRand` in
  the keyer tests goes, its four callers passing their seeds and streams
  to `testutil.Rand`.
- `Fill(p *koch.Progress, n int)`, from the drill and TUI tests.

`seen` in the drill tests and `answer` in the TUI tests both mark every
unlocked character of a record answered, and they stay apart. The drill
tests run inside package `drill`, which cannot import a package that
imports `drill`, and exporting them from `drill` would put API only tests
read in production code (consolidation D12).

## Measured

- **M1. Name parsers.** `drill.ParseKind` (`course.go:12`) checks the
  name with `slices.Contains` and lists `Kinds`; `drill.ParseMaterial`
  (`material.go:88`) looks the name up in the material table and lists
  its rows. Both write the list with `english.WordSeries`.
  `keyer.ParseKind` (`keyer.go:56`) loops over `Kinds` and writes the
  list with `strings.Join`. Callers: course names (`course.go:43, 49`),
  rhythm keys in `Record.Validate` (`drill.go:90`), `Settings.Validate`
  (`settings.go:134, 153`) and `morse reset` (`reset.go:106, 113`). Tests
  pin the drill texts (`course_test.go:46`, `material_test.go:152`,
  `settings_test.go:120`); none pins the keyer text, which a settings
  file with an unknown keyer shows.
- **M2. Text to timeline.** `parsePlay` encodes the text (`play.go:47`),
  takes the durations from the settings' speed (`:56`) and builds the
  timeline (`:63`). The `timeline` helpers of the audio tests
  (`synth_test.go:53`, 7 calls) and the play tests (`play_test.go:63`, 3
  calls) repeat the three steps and differ only in taking a WPM or a
  `Speed`. The TUI builds its timelines from symbols, never from text.
- **M3. Test setup.** Five places build a seeded random source, three
  ways: `seeded()` in `content/words_test.go:16` and
  `drill/drill_test.go:19`, inline in `tui/tui_test.go:123` and
  `tui/vocabulary_test.go:33`, and `newRand` in `keyer/gen_test.go:87`.
  Each carries its own `#nosec G404` note. `fill` is the same in
  `drill_test.go` and `tui_test.go`, with 16 calls between them.
- **M4. Names shared without shared logic.** `draw`: `content` picks a
  word, `tui` renders spans, and the keyer tests draw a number from a
  range. `patterns`: the code tests label symbols, and the keyer tests
  map text to patterns. `release` and `run` name unrelated jobs.

## Part 1: The scan

Two readers, one of them given none of M1 to M3, read the whole tree
(production code, tests, build files and docs) for logic that two
packages write separately and for one job done more than one way. Each
reports every case with its files and lines. Each finding becomes a part
of this plan with its measurement and decision, or goes into M4 with the
reason it stays.

## Part 2: One name parser

- `internal/enum/enum.go`, new: `Parse` as D1 gives it.
- `internal/enum/enum_test.go`: `TestParse` checks a match, an unknown
  name and the error text, for a list of one, two and three choices.
- `drill.ParseKind`, `drill.ParseMaterial` and `keyer.ParseKind` call
  `enum.Parse` and wrap its error with their prefix.
- `keyer_test.go`: `TestParseKind` pins the new keyer text.
- The drill and settings tests keep their texts unchanged.

## Part 3: Text to timeline

- `internal/timing/timing.go`: `TextTimeline` as D2 gives it.
- `timing_test.go`: `TestTextTimeline` checks text with no Morse, a bad
  speed, and spans equal to `Timeline` of the encoded words.
- `cmd/morse/play.go`: `parsePlay` loads the settings, then calls
  `TextTimeline`.
- `synth_test.go` and `play_test.go`: `timeline` calls `TextTimeline`.

## Part 4: Test support

- `internal/testutil/testutil.go`, new: `Rand` and `Fill` as D3 gives
  them.
- The content, drill, keyer and TUI tests call them; `seeded`, `fill`
  and `newRand` go.
- Check: the counts `TestRhythmLearnsEachRhythm` and
  `TestLoneCharactersReadNoWorseThanTheStandardGap` log match M5 of
  `dah-ratio.md`.

## Check by hand

On copies of the settings and progress files:

- Part 2: a settings file with `"keyer": "bug"` fails with a list of the
  keyer kinds ending in `or`.
- Part 3: `morse play CQ` sounds as before, and `morse play "~"` fails
  as before.

## Do not

- Change what the drills ask, score or save, or the settings and
  progress file formats.
- Change an error text beyond the keyer's list (D1), or an error order
  beyond `parsePlay`'s (D2).
- Change the seed or stream a test uses.
- Export from production code what only tests read.
- Leave a finding out of this plan without its reason in M4.
