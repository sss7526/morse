# Optimization

Status: done. After part 15, parts 2 to 4, 6 to 11 and 15 passed their
checks by hand beside v0.4.2. Parts 13 and 14 passed their own checks,
and parts 1, 5 and 12 have no check by hand.

Several packages write logic that belongs in one place, some jobs are done
more than one way, and some exported API has no use outside its package.
Part 1 found them; each later part gives one area one home and one way.

| part | changes | check by hand |
|---|---|---|
| 1 | the scan | none |
| 2 | names chosen from a list | the keyer error of a bad settings file; `morse reset -h` |
| 3 | symbol and pattern helpers in `code` | a Send words session on the straight key |
| 4 | element lengths, the Farnsworth rule and text to timeline in `timing` | `morse play CQ`; the menu and settings speed lines |
| 5 | counts in a window and characters in base order | none |
| 6 | which modes offer which material, and which wait for Enter, in `drill` | the menu rows; a Listen callsigns session; `morse reset -h`; a settings file naming a material its mode lacks |
| 7 | config file paths, reads and writes | train with a missing and with a present settings file |
| 8 | progress resets and key binding rules | a reset from settings and from `morse reset`; rebinding a key to a used one |
| 9 | TUI repeats | the results screen; a session with no sound |
| 10 | flags and errors in `cmd/morse` | bad flags and arguments to each subcommand |
| 11 | audio output byte math | `morse play -v CQ` |
| 12 | dead, test-only and over-exported API | none |
| 13 | a test-support package | none |
| 14 | the build files | `make ci` |
| 15 | key bindings that carry their help text | every screen's keys and help line |

## Decisions

**D1. One function parses a name chosen from a list, and one writes the
list.** Package `internal/enum` holds
`func Parse[T ~string](what, name string, all []T) (T, error)`, which
returns the choice named name or the error
`unknown <what> "<name>", want <list>`, and
`func Series[T ~string](all []T, conjunction string) string`, which writes
the list with `english.WordSeries`, and
`func Strings[T ~string](all []T) []string`, for a list that adds a word
of its own, as `morse reset` adds `all`. `drill.ParseKind`,
`drill.ParseMaterial` and `keyer.ParseKind` call `Parse` and add their
package's prefix. The drill errors keep their text; the keyer error lists
its kinds as the drill errors do, `want a, b or c` in place of
`want one of a, b, c`. The `-keyer` usage and `morse reset`'s usage take
their lists from `keyer.Kinds`, `drill.Kinds` and `drill.Offers` (D5)
through `Series`. `morse reset` wraps its usage paragraph at 75 columns
with `ansi.Wordwrap` from `github.com/charmbracelet/x/ansi`, a dependency
already; the lines break where they do now, and the mode list loses the
comma before `or all`. Every list the code writes in prose goes through
`Series`, `morse reset`'s three included, so `english.WordSeries` has one
caller.

The functions sit in a package of their own. `keyer` could hold them for
`drill`, which imports `keyer`, but parsing a name has nothing to do with
keying. Code generators such as enumer and go-enum write a parser for
each type from `go:generate` comments; one generic function covers the
three types with no generation step. `morse reset` keeps its own
`unknown mode %q`: it takes `all` as well as the modes, and the mode list
would leave `all` out.

**D2. `code` owns what a symbol and a word read as.** `code` gains:

- `func (s Symbol) Rune() rune`, the first rune of `Text`, for the five
  `[]rune(sym.Text)[0]` (M5);
- `func (w Word) Text() string` and `func (w Word) Patterns() []string`,
  for `symbolText`, `sentPatterns` and the test copies, and
  `func (w Word) Runes() []rune`, for the sent runes the session scores
  and the send screen compares;
- `func Spell(patterns []string) []rune`, with
  `const Unreadable = utf8.RuneError` for a pattern no symbol has.
  `drill.KeyedText` and `drill.Unreadable` move here, and the keyer
  tests' `spell` calls it, so their failure output shows the replacement
  character where it shows `#` now.

**D3. `timing` owns element lengths, the Farnsworth rule and text to
timeline.** `func (d Durations) Mark(dah bool) time.Duration` gives a
mark's length for `Timeline`, the keyer's sender and the send screen.
`func (s Speed) Farnsworth() bool`, true when 0 < FWPM < WPM, decides
whether the menu and the settings screen show Farnsworth, and `stepWPM`
turns Farnsworth off when it reads false.
`func TextTimeline(text string, s Speed) ([]Span, error)` encodes text,
works out the durations and builds the timeline; `parsePlay` calls it and
loads the settings before it encodes the text. A run with text that has
no Morse and a bad settings file, or a flag the settings refuse such as
`-wpm 0`, then reports the settings first.

**D4. A window's count and a base order's filter each have one home.**
`running.Count(window []bool) int` counts the right answers for
`koch.Progress.Accuracy` and `drill.CharStats.accuracy`.
`content.Usable(base string, uses func(rune) bool) string` returns the
characters of base that uses accepts, in base's order, for
`drill.sourceOrder`, `Vocabulary.Order` and the test helper `usedOrder`.

**D5. `drill` owns which modes offer which material.**
`func Offers(k Kind) []Material` returns the material table's order for
Listen and Send, characters for Read, and characters and groups for
Flash. The menu builds its rows from it and keeps each row's key and
each choice's description, and a test fails when a choice has none.
`func CheckOffered(k Kind, m Material, name func(Material) string) error`
writes the sentence `<mode> has no <material> course; want <list>`,
naming each offered material as name writes it, so `morse reset` names
them as `flash:groups` and a settings file as `groups`. `morse reset`
reads `drill.Offers` and `CheckOffered` and no longer imports `tui`; its
`courseList` goes. The material table gains `listenWaits`, true for
callsigns, my calls, Q-codes and abbreviations, and
`func (m Material) ListenWaits() bool`; `waitsForEnter` reads it in place
of its own list.

**D6. One package reads and writes the config files.** Package
`internal/configfile` holds `Path(name string) (string, error)`, which
returns `morse/<name>` under `os.UserConfigDir`, and `CachePath`, the
same under `os.UserCacheDir`, where `update.json` stays;
`Read(path string, v any) (found bool, err error)`; and
`Write(path string, v any) error`, which writes indented JSON through a
temporary file and a rename. `store` and `update` call them, and
`store.writeJSON` goes. `store.checkVersion(path string, got, want int)`
checks both files' versions and reports a version of 0 as
`no version field`. Visible changes: a progress file with no version
reports `no version field` in place of `format version 0, want 1`, and
`update.json` is written indented and atomically. The rename gives it
mode 0600 and replaces a symbolic link at its path with a file, as the
settings and progress files already work. A checker with no
state path writes nothing; `configfile.Write` with an empty path would
make a temporary file in the working directory before its rename fails.

**D7. Resets and binding rules each have one home.**
`func (f *File) Clear(c drill.Course)` clears c's course, or every course
of c's kind when c has no material, and `func (f *File) ClearAll()`
clears every course; they replace `Reset` and `ResetCourse`.
`func (c Course) Name() string` names a course, as in `listen groups`, or
its mode alone. `morse reset` and the settings screen call them; a
settings reset row holds one mode, or none for all progress.
`Settings.Validate` returns a
`*BindingError{Flag, Key string; Reserved bool}` for a binding it
refuses, and the settings screen's `bindingConflict` validates the
changed settings and words its sentence from that error. `ReservedKeys`
becomes `reservedKeys`, since `store` alone reads it. No text changes.

**D8. The TUI repeats nothing go-humanize or a shared value does.**
`plural` becomes `count`, which writes the number plain, as the drill
header does, and takes the word from `english.PluralWord`, as the drill
header's `noun + "s"` now does too; the word is the same for every noun
the materials use, which a test checks. `english.Plural` would write
1000 as `1,000`, and the `-session` flag allows sessions that long.
`Config.sound()` returns a silent `Sounder` when `Sound` is nil, whose
`Play` returns nil as `after` expects of no sound, and the guards around
playing go. The nil checks that decide what a screen offers stay, and so
does the drill's check that starts a paddle only with sound, since the
output clocks the paddle. `noteReleases(seen bool, msg tea.Msg) bool`
notes from a message whether the terminal sends key releases, for the
app and the keytest model.

**D9. Every subcommand registers `-progress` one way and reports errors
one way.** `addProgressFlag(fs *flag.FlagSet) func() (string, error)`
registers `-progress` and resolves its default, for `train` and `reset`.
A flag error prints once, as the flag package prints it. An argument
error prints as `<prefix>: <error>` and then the usage, the order the
flag package uses. The prefix is `morse:` for `train`, which a bare
`morse` runs, and for an unknown command, and `morse <name>:` for every
other subcommand, `keytest` and `version` included; those two take no
arguments and print the top-level usage after the error.

**D10. The audio outputs share their byte math.** `queue.go`, built for
linux, darwin and windows, holds `bytesPerSample` and
`queued(bytes int64, rate int) time.Duration`, for the PulseAudio and oto
outputs. The oto output's `Latency` wraps its
error as `output: %w`, as every other error in the package reads.

**D11. Exported API has a use outside its package.**
`Session.Kind` and `update.Checker.Client` go, and the update check
uses `http.DefaultClient`. `Session.Material` and `Vocabulary.All` go
and their tests read the fields. `Checker.Timeout` becomes the package
variable `timeout`, commented `Tests replace it.` as the repository's
other test hooks are. These become unexported, each only where nothing
outside its package, tests included, uses it: keyer's `iambic`,
`tapPaddle` and `learnRate`; koch's `passPercent`; content's
`ownShare`, `minItems` and `minWords`; update's `interval`; drill's
`align`, `itemSource` (the `Source` interface; `source` names the
material's method), `Session.done`, `Material.order` and
`Material.startLevel`; audio's `errTone`; keyer's `Keyed.chars`;
store's `BindingError.flag` and `.key`; timing's `Durations.wordGap`;
the TUI's `Config.releases` and `Config.newerVersion`, which the app
sets as it runs. A test in another package
uses each of these, so they stay exported: koch's `ErrProgress` (drill's
tests match it), timing's `ErrSpeed` (play's tests match it) and
`WordList.All` (drill's tests check drawn words against it). Comments
and docs that name a renamed identifier name it as it reads after the
change; finished plans keep the names they were built with.

**D12. A test-support package holds the setup that several test packages
repeat.** Package `internal/testutil`, imported only by tests, holds:

- `Rand(seed, stream uint64) *rand.Rand`, with the one `#nosec G404`
  note. Its doc says a test that records counts from the sequence keeps
  its seed and stream. `seeded()` becomes `testutil.Rand(1, 2)`, the TUI
  tests' inline sources call it, and the keyer tests' `newRand` goes,
  its callers passing their seeds and streams.
- `T0`, the fixed time the drill, keyer and TUI tests share.
- `Fill(p *koch.Progress, n int)`.
- `Swap[T any](t *testing.T, v *T, value T)`, which sets a variable for
  the rest of the test: the morse command's `swap` moves here, and the
  TUI's tick hook and the update check's `timeout` use it.
- `Durations(t *testing.T, s timing.Speed) timing.Durations` and
  `Timeline(t *testing.T, text string, s timing.Speed) []timing.Span`,
  each failing the test on an error.

`testutil` imports code, koch, running and timing, so a test inside one
of those packages cannot import it; timing's tests keep their own
`durations` helper. `TestSwapRestoresTheValueAfterTheTest` checks the
restore; the other helpers run in other packages' tests, so
`make test-coverage` leaves `testutil` out of the profile.

**D13. GoReleaser's platform list feeds lint, and one macro installs the
tools.** `LINT_GOOS` reads the `goos` list from `.goreleaser.yaml`, and
`lint` fails when the list comes out empty. `define go-install-tool`
installs a versioned tool into `bin/` through a temporary directory and
a rename, for golangci-lint and go-licenses.

**D14. Each key binding carries its help text.** Every screen matches
keys through `bubbles/key` bindings, made with `key.NewBinding`,
`key.WithKeys` and `key.WithHelp`, and checked with `key.Matches`. Each
help line comes from `help.Model.ShortHelpView` over the bindings the
current phase enables, with `ShortSeparator` set to three spaces and
plain styles under `dimStyle`, so the lines read as they do now. A phase
disables the bindings it does not take, so a key and its hint appear and
disappear together. A binding that shares an entry, as down shares
"up/down select" with up, or that no help line names, as ctrl+c and the
menu's Enter, carries no help text. The learner's straight key and
paddle bindings come from the settings. `bubbles` is already a
dependency. Hand-written key switches (29 matches across six files) and
help strings go.

**D15. Settings refuse a material the mode does not offer.**
`Settings.Validate` refuses a material the mode lacks through
`drill.CheckOffered`, as in `read has no groups course; want characters`.
A settings file with `"read": "groups"` then fails to load in place of
being ignored. Only an edit by hand writes such a file: every release
offered Read characters alone and saved Flash's choice under `flash`.

## Measured

- **M1. Name parsers.** `drill.ParseKind` (`course.go:12`) and
  `drill.ParseMaterial` (`material.go:88`) write their lists with
  `english.WordSeries`; `keyer.ParseKind` (`keyer.go:56`) loops and joins
  with `", "`. The `-keyer` usage (`cmd/morse/settings.go:39`) and
  `resetUsage` (`reset.go:23`) write their lists by hand. Tests pin the
  drill texts (`course_test.go:46`, `material_test.go:152`,
  `settings_test.go:120`); none pins the keyer text.
- **M2. Text to timeline.** `parsePlay` encodes, takes the durations and
  builds the timeline (`play.go:47, 56, 63`). The `timeline` helpers of
  the audio tests (`synth_test.go:53`) and play tests (`play_test.go:63`)
  repeat the three steps. Eleven test sites call `Durations()` and then
  `require.NoError`.
- **M3. Test setup.** Five places build a seeded random source, three
  ways, each with its own `#nosec G404` note: `seeded()` in
  `content/words_test.go:16` and `drill/drill_test.go:19`, inline in
  `tui/tui_test.go:123` and `tui/vocabulary_test.go:33`, and `newRand`
  in `keyer/gen_test.go:87`. `fill` is the same in `drill_test.go:38` and
  `tui_test.go:203`. `t0` is the same date in the drill, keyer and TUI
  tests.
- **M4. Element length.** `Timeline` (`timing.go:100`), the keyer's
  sender (`keyer.go:146`) and the send screen (`send.go:212`) each pick
  `Dit` or `Dah`. The menu (`menu.go:242`) and the settings screen
  (`settings.go:92`) each decide whether Farnsworth is on.
- **M5. Symbols.** `[]rune(sym.Text)[0]` appears at `tui/drill.go:285`,
  `drill/drill.go:332` and `drill/item.go:165, 183, 203`. `symbolText`
  (`tui/items.go:214`) joins symbol text, and `sentPatterns`
  (`tui/send.go:286`) lists patterns. `drill.KeyedText` (`item.go:178`)
  and the keyer tests' `spell` (`gen_test.go:92`) both decode patterns.
- **M6. Counts and orders.** `koch.Progress.Accuracy` (`progress.go:83`)
  and `drill.CharStats.accuracy` (`drill.go:49`) both count the trues in
  a window. `drill.sourceOrder` (`material.go:161`), `Vocabulary.Order`
  (`vocabulary.go:73`) and the test helper `usedOrder`
  (`vocabulary_test.go:17`) each keep the characters of a base order a
  source uses.
- **M7. Material facts outside the table.** Which modes offer which
  material lives in `tui.menuItems`, and `morse reset` imports `tui` to
  read it (`reset.go:117`). `waitsForEnter` (`tui/drill.go:642`) lists
  four materials by hand.
- **M8. Config files.** `store.DefaultPath` (`store.go:66`) and
  `DefaultSettingsPath` (`settings.go:202`) each join a name under
  `os.UserConfigDir`, and `update.DefaultStatePath` (`update.go:139`)
  joins one under `os.UserCacheDir`. `Load`
  (`store.go:75`) and `LoadSettings` (`settings.go:212`) each read, treat
  a missing file as the defaults, decode and check the version, and they
  word a missing version differently. `store.writeJSON` writes through a
  temporary file and a rename; `update.save` (`update.go:127`) calls
  `os.WriteFile`.
- **M9. Resets and bindings.** `morse reset` (`reset.go:76`) and the
  settings screen (`settings.go:400`) each choose between `Reset` and
  `ResetCourse` and each name what they cleared. `Settings.Validate`
  (`settings.go:137`) and `bindingConflict` (`tui/settings.go:322`) each
  check reserved keys and a dit key equal to the dah key.
- **M10. TUI repeats.** `plural` (`results.go:72`) and `noun + "s"`
  (`tui/drill.go:479`) pluralize by hand. Seventeen checks of
  `cfg.Sound` against nil, most guarding a call. The app
  (`app.go:114`) and the keytest model (`keytest.go:35, 48`) each work
  out whether the terminal sends key releases. Seven of the nine returns
  of the drill screen's `help` end in `Esc pause`.
- **M11. Subcommands.** `train` (`train.go:51, 64`) and `reset`
  (`reset.go:40, 53`) register `-progress` with the same text and
  default. `train` and `play` print a flag error twice, once from the
  flag package and again after the usage; `reset` prints it once.
  `reset` prints an argument error before the usage, `train` and `play`
  after it. `keytest` prefixes its errors `morse:`.
- **M12. Audio output.** `bytesPerSample` and the queued-bytes-to-time
  conversion appear in `output_linux.go:69` and `output_oto.go:14, 51`.
  `output_oto.go:49` returns an error without the `output:` prefix.
- **M13. API.** `deadcode` finds no unreachable function. `Session.Kind`
  has no caller, and nothing sets `Checker.Client`. Only tests call
  `Session.Material`, `WordList.All` and `Vocabulary.All`, and only tests
  set `Checker.Timeout`. The names D11 unexports have no use outside
  their package, tests included. Another package's tests match
  `ErrProgress` and `ErrSpeed`.
- **M14. Build files.** `LINT_GOOS` (`Makefile:28`) repeats the `goos`
  list of `.goreleaser.yaml:18`. golangci-lint installs into `bin/` and
  then moves the binary (`Makefile:117`); go-licenses installs through a
  temporary directory and a rename (`Makefile:149`).

## Set aside

These repeat a name or a shape, and each stays as it is:

- `draw`, `patterns`, `release` and `run` name unrelated jobs in the
  packages that define them.
- `code.index` and `code.reverse` build the two directions of one table.
- The drill tests' `seen` and the TUI tests' `answer` and `seenCourses`
  build `drill` records. The drill tests run inside package `drill`,
  which cannot import a package that imports `drill`, and exporting them
  from `drill` would put API only tests read in production code.
- `const ms = time.Millisecond` in three test packages names a unit.
- Table-driven tests whose loops share a shape check different rules.
- `store` and `audio` both check the volume and tone ranges: `audio`
  guards its own API, and `store` names the setting for the learner.
- `store`'s validation messages carry no package prefix: the settings
  screen shows them to the learner as they are.
- `NewSession` and `NewCallsSession` take different arguments: my calls
  draws from the learner's settings and fails on an empty list, which no
  other material does.
- `koch.Window`, `store.Version`, `store.SettingsVersion`,
  `drill.MaxTyped` and `drill.NewRecord` are read outside their package
  only by tests, which build valid values with them.
- `MaxCallsign` and `MaxTyped` hold different rules.
- `Session.decode` and `code.Decode` differ: the course order picks the
  prosigns.
- The decoder's 2-dit cut and `Read`'s cut at the square root of the dah
  ratio belong to different readers.
- `checkout` and `setup-go` repeat in two workflows: a composite action
  cannot hold `checkout`.
- `make install` builds outside GoReleaser, which builds only releases
  and snapshots.
- `carry`'s field list has a test that guards it.
- `morse reset`'s `listen:characters` and `Course.Key` are different
  syntaxes.
- The two `Kind.Label` methods belong to different types with different
  rules.
- The straight key's dit is learned two ways. A character drill saves
  the decoder's running estimate, which moves a quarter of the way toward
  each mark (`send.go:327`), since it reads each mark as the learner keys
  it. An item drill saves `Follow`, which moves a fifth of the way toward
  each item's dit (`send.go:273`), since it reads the item once keying
  ends. One rule for both would change how fast the straight key adapts
  in one of the two drills.

## Part 1: The scan

Done. One reader, given none of these findings, read the whole tree. A
second pass ran `dupl` and `goconst` through golangci-lint, `deadcode`
from golang.org/x/tools (which reports a function planted for the check),
a list of exported names with no outside use, and searches for repeated
formatting and error wording. Every finding above was checked against the
code before it went into this plan.

## Part 2: Names from a list

- `internal/enum/enum.go`, new: `Parse`, `Series` and `Strings` as D1
  gives them.
- `enum_test.go`: `TestParse` checks a match, an unknown name and the
  error text for lists of one, two and three; `TestSeries` and
  `TestStrings` check the lists.
- `drill.ParseKind`, `drill.ParseMaterial` and `keyer.ParseKind` call
  `Parse`. `paddle_test.go`: `TestKinds` pins the new keyer text.
- `cmd/morse/settings.go`: the `-keyer` usage lists `keyer.Kinds`;
  `TestTrainHelpNamesTheKeyers` checks it.
- `cmd/morse/reset.go`: `resetUsage` lists the modes from `drill.Kinds`
  and wraps; `TestResetUsage` pins the paragraph with its line breaks.

## Part 3: Symbols and patterns

- `internal/code/code.go`: `Symbol.Rune`, `Word.Text`, `Word.Runes`,
  `Word.Patterns`, `Spell` and `Unreadable` as D2 gives them, with
  `TestSymbolRune`, `TestWordTextRunesAndPatterns` and `TestSpell`,
  which takes over `TestKeyedText`.
- `drill.ItemPrompt.Symbols`, the session's item and the drill screen's
  `sent` become `code.Word`. `drill` and `tui` call the new methods;
  `KeyedText`, `drill.Unreadable`, `symbolText`, `sentPatterns` and the
  tests' `groupText` and `sentText` go. The keyer tests' `spell` returns
  `string(code.Spell(patterns))`.
- `TestSendWordsMissWaitsForEnter` checks that a missed word teaches the
  rhythm nothing and leaves the saved straight key dit, which no test
  checked.

## Part 4: Timing

- `internal/timing/timing.go`: `Durations.Mark`, `Speed.Farnsworth` and
  `TextTimeline` as D3 gives them. `TestMark`, `TestFarnsworth` and
  `TestTextTimeline` (text with no Morse, a bad speed, and spans equal to
  `Timeline` of the encoded words).
- `Timeline`, the keyer's sender, the send screen, the menu, the
  settings screen's Farnsworth row and `stepWPM`, `parsePlay`, and the
  audio and play tests' `timeline` helpers call them.
- `TestFarnsworthShowsOnlyWhenItStretchesTheGaps` checks the menu and
  the settings row at an FWPM of 0, below WPM and equal to WPM; no test
  checked the menu line or an FWPM equal to WPM.
- `TestParsePlayChecksTheSettingsBeforeTheText` pins D3's order.

## Part 5: Counts and orders

- `internal/running`: `Count`, with `TestCount`.
- `internal/content`: `Usable`, with `TestUsable`.
- `Progress.Accuracy`, `CharStats.accuracy`, `Vocabulary.Order`, the
  my calls session and the material orders call them; `sourceOrder`
  goes, and `usedOrder` becomes a call to `Usable`.
- `TestAccuracy` checks `Progress.Accuracy` directly, which no test did.

## Part 6: Material facts

- `internal/drill`: `Offers`, `CheckOffered` and `Material.ListenWaits`
  as D5 gives them. `TestOffers` pins each mode's materials in menu
  order; `TestCheckOffered` and `TestListenWaits` cover the others.
- `internal/tui/menu.go`: the rows come from `drill.Offers`, with a
  description per mode and material in the map `about`;
  `TestEveryMenuRowHasADescription` checks that each choice has one and
  each description has a choice. `tui.Materials` and
  `TestMaterialsFollowTheMenu` go.
- `waitsForEnter` reads `ListenWaits`. `morse reset` reads `drill.Offers`
  and `CheckOffered`, and `resetUsage` names the materials of Read and
  Flash from `Offers`; `TestResetUsage` pins the paragraph.
- `store.Settings.Validate` refuses a material its mode lacks (D15);
  `TestValidateRefusesAMaterialTheModeLacks` pins the sentence, and
  `TestLoadSettingsRejectsBadFiles` gains the file case.

## Part 7: Config files

- `internal/configfile/configfile.go`, new: `Path`, `CachePath`, `Read`
  and `Write` as D6 gives them, with `TestPath`, `TestReadMissing`,
  `TestReadBadJSON`, `TestReadUnreadable`,
  `TestReadFillsOnlyTheFieldsTheFileHolds`,
  `TestWriteRoundTrip`, `TestWriteLeavesNoTemporaryFile`,
  `TestWriteRefusesAValueJSONCannotHold` and
  `TestWriteThatFailsToRenameLeavesNoTemporaryFile`.
- `store`: `DefaultPath`, `DefaultSettingsPath`, `Load`, `LoadSettings`,
  `Save` and `SaveSettings` call them; `writeJSON` goes;
  `checkVersion` as D6 gives it. The missing-version case of
  `TestLoadRejectsANewerOrMissingFormat` expects `no version field`.
- `update`: `DefaultStatePath`, `load` and `save` call them, and `save`
  skips an empty state path. `TestNewerWithoutState` checks that the
  working directory stays empty; `TestNewerWritesTheStateIndented` pins
  the file. PLAN.md's layout and storage section name the package.

## Part 8: Resets and bindings

- `store.File.Clear`, `ClearAll` and `drill.Course.Name` as D7 gives
  them, with `TestClearAModeClearsEveryCourseInIt`,
  `TestClearACourseClearsItAlone`, `TestClearAll` and `TestCourseName`.
- `morse reset` and the settings screen's reset call them; the settings
  screen's `resetCourse` gives the row's course in its scope.
- `store.BindingError` as D7 gives it, with `Clash`,
  `TestValidateReturnsABindingError` and `TestBindingErrorText`, which
  pins the three texts no test read before; `bindingConflict` reads it
  with `errors.As` and words only a reserved key or a clash, which
  `TestBindingConflictNamesOnlyReservedKeysAndClashes` checks, and
  `TestSettingsRebind` keeps its texts.

## Part 9: TUI repeats

- `count` and `english.PluralWord` replace `plural` and `noun + "s"`;
  `TestPluralsMatchEveryNoun` checks each material's noun and a count
  of 1200, and `TestMenuShowsTheSessionLength` the menu's count at 1
  and 1000.
- `Config.sound` and the silent `Sounder`; the play guards go.
  `TestSilentSoundPlaysNothing`, and the screens' no-sound tests stay.
- `noteReleases` for the app and the keytest model, with
  `TestNoteReleases`.

## Part 10: Subcommands

- `cmd/morse/args.go`, new: `addProgressFlag` as D9 gives it;
  `parseFlags`, which marks a flag error the flag package printed;
  `usageError`, an argument error that carries the usage; and
  `argFailure`, which prints either as D9 gives it and returns the exit
  code.
- `train`, `play` and `reset` report argument errors through them, and
  so do `keytest` and `version` given an argument and an unknown
  command; `keytest` reports a failed run under `morse keytest:`.
  `TestSubcommandsReportArgumentErrorsOneWay` pins one flag error, one
  argument error, their order and a single usage for `train`, `play`
  and `reset`, and the argument errors of `keytest`, `version` and an
  unknown command; `TestKeytestCommand` pins the run error's prefix.

## Part 11: Audio output

- `internal/audio/output/queue.go`: `bytesPerSample` and `queued`, with
  `TestQueued` in `queue_test.go`, the package's first test file. Both
  carry the build constraint of the platforms with an output, so no
  platform compiles them unused. Both outputs call them; the oto
  `Latency` wraps its error. The call sites need a device, so
  `make lint`'s builds for each platform and `morse play -v CQ` by hand
  check them.

## Part 12: API

- D11's removals and renames, made with `gopls rename` so every
  reference follows, and the comments, PLAN.md and the milestone 11 plan
  that name them.

## Part 13: Test support

- `internal/testutil/testutil.go`, new: D12's helpers.
- The content, drill, keyer, TUI, audio and cmd/morse tests call them;
  `seeded`, `fill`, `newRand`, `durations20`, `swap`, `t0` (and
  `TestKeyedTiming`'s zero time) and the `timeline` helpers go. PLAN.md's
  layout lists the package, and `make test-coverage` leaves it out.
- Check: every line the tests log, the counts of
  `TestRhythmLearnsEachRhythm`,
  `TestLoneCharactersReadNoWorseThanTheStandardGap` and
  `TestCallsSessionOwnShare` among them, reads as before.

## Part 14: Build files

- `Makefile`: `LINT_GOOS` and `go-install-tool` as D13 gives them.
  `LINT_GOOS` reads every one-line `goos: [...]` list with `sed`, a
  trailing comment allowed, and `sort` drops a platform two builds
  share; a list written another way comes out empty and stops
  `make lint`. The macro renames the binary out of its temporary
  directory and removes the then-empty directory with `rmdir`, and its
  comment holds the reason both tools install to `bin/`.
- `GOTEST` and `GOVULNCHECK` name their `go run` commands as
  `GORELEASER` does, and `COVERAGE_PROFILE` names the profile path
  `test-coverage` writes, the help text shows and coverage-report reads
  when `PROFILE` is empty.
- PLAN.md's `make lint` row names the source of the list, and its tool
  table and release section leave the versions to the Makefile.
- Check: `make lint` names the three platforms; an empty `goos` list
  stops it with `lint: .goreleaser.yaml has no goos list`; and in a
  clone without `bin/`, `make ci` installs both tools.

## Part 15: Key bindings

- `internal/tui/keys.go`, new: the bindings of each screen (`menuKeys`,
  `settingsKeys`, `callsKeys`, `resultsKeys`, `drillKeys`, and `upKey`,
  `downKey` and `interruptKey`, which several screens share), the
  learner's keyer keys from the settings (`keyerKeys`), and
  `helpLine(bindings ...key.Binding) string` as D14 gives it. The menu's
  start binding takes its keys from the menu rows, and the map that
  gives each mode its row key becomes `modeKeys`.
- Each screen's `update` matches with `key.Matches`, and its view draws
  its help line with `helpLine`. The drill's `bindings` enables each
  binding in the phases that take it; `key`, `itemKey`, `entryKey` and
  `help` read it, and `keyHelp` goes. `keyState` holds the keyer keys
  and matches a press or release with `element` in any phase, so
  `bindings` carries them for the help line. Four places still read a
  key by name, matching no binding: the settings screen stores a
  rebinding's key, the answer entry reads typed characters, the menu
  finds the row of a start key, and `keyState.down` records which keys
  are held.
- Tests: `TestHelpLines` and `TestDrillHelpLines` pin each screen's and
  each drill phase's and keyer's help line, written out as they read
  before the switch; `TestEveryKeyOfABindingActs` presses the second
  key of the bindings no other test presses. The screen tests that press
  keys stay, and `TestPromptHelpOffersTabWhereItReplays` goes, since
  `TestDrillHelpLines` holds its three cases.

## Check by hand

On copies of the settings and progress files, for the part named:

- 2: a settings file with `"keyer": "bug"` fails with the keyer kinds
  ending in `or`; `morse reset -h` lists the modes.
- 3: a Send words session on the straight key reads and scores as before.
- 4: `morse play CQ` sounds as before; the menu and settings screen show
  Farnsworth as before.
- 6: the menu shows the same rows; a Listen callsigns session waits for
  Enter after each answer; `morse reset -h` names the materials of Read
  and Flash; a settings file with `"read": "groups"` fails with the
  sentence D15 gives.
- 7: train starts with no settings file and with one; a progress file
  with no version fails with `no version field`.
- 8: a reset from the settings screen and from `morse reset` clears and
  names the same courses; rebinding the dit key to the dah key refuses
  with the same sentence.
- 9: the results screen reads as before; with no sound device, the
  screens offer what they offered before.
- 10: a bad flag prints its error once, and a bad argument prints the
  error and then the usage, for each subcommand.
- 11: `morse play -v CQ` sounds as before and prints the output's
  latency.
- 15: every screen's help line reads as before, and every key does what
  it did, in each drill phase and on each keyer.

## Do not

- Change what the drills ask, score or save, or the settings and
  progress file formats.
- Change an error or help text beyond D1, D3, D6, D9 and D15.
- Change the seed or stream a test uses.
- Leave a finding out of this plan without its reason under Set aside.
