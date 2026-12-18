# Consolidation

Status: done. Parts 2 to 4 and 7 passed their checks by hand. The screens,
saved settings and progress of parts 2 to 4 matched v0.4.1's, and part
7's matched the build before it. Parts 1 and 5 have no check by hand. Part
6's checks on GitHub run with the v0.4.2 release.

The code keeps several facts in more than one place and does several jobs
in more than one way. Adding a material today means editing three switches
and an error message in `internal/drill/material.go`. Release builds rely on a
platform list that the Makefile and `.goreleaser.yaml` each keep. Tests
start a drill in nine different ways. This plan gives each fact one home
and each job one way, without changing what the program does, except
where a decision says otherwise.

The work runs as seven parts, each finished and run by hand before the
next starts:

| part | gives one home to | needs |
|---|---|---|
| 1 | the facts about each material | nothing |
| 2 | the modes, on `drill.Kind` | 1 |
| 3 | the path that saves settings | 2 |
| 4 | repeated work in the drill screen | 2 |
| 5 | the test helpers | 2, 3, 4 |
| 6 | the build and release definitions | nothing |
| 7 | the tone defaults, the `-latency` flag, the moving averages and the rolling windows; test-only API goes | 5 |

Part 2 removes the type that parts 3 to 5 would otherwise touch. Part 5
comes after the code it tests has settled. Each step below is one commit
on `main` that builds and passes `make ci`.

## Decisions

**D1. A table holds each material's facts.** Its row gives the material,
its label, its noun and its source. `ParseMaterial`, `Label`, `Name`,
`Noun` and `source` read the table, and the parse error lists the
materials from it. Lists in prose, such as "a, b or c", come from
`english.WordSeries` in `github.com/dustin/go-humanize`.

**D2. `drill.Kind` is the only mode type.** The TUI's `presentation` type
goes. `drill.Kinds` lists the modes in menu order, `drill.ParseKind` reads
the list, and `store.Materials.For(k)` returns the field that holds mode
k's material. `morse reset` parses its modes with `drill.ParseKind`.

**D3. Every settings change goes through `Config.change`.** Cycling a
menu row's material calls it too, and `carry` copies a changed material
row. A test fails when a `store.Settings` field reaches neither `carry`
nor the test's list of fields `carry` leaves alone.

**D4. A scored item reaches its feedback one way,** typed or keyed. A
keyed character reaches it the way a typed one does.

**D5. One estimator reads a keyed character's speed and dah ratio:**
`keyer.Keyed`, which already reads keyed items. The straight key's
character feedback shows the speed and dah ratio that `keyer.Read` gives,
and each gap in the read character's own dits. The figures change: a
geometric mean takes the place of an arithmetic one, and the learned dah
ratio takes the place of 3 for a character without a dit.

**D6. The drill screen builds each repeated piece once:** the unlock
line, a course's progress line, a recent-accuracy window, the key names,
the failed-save notice, the parse of a key into a Morse character, the
sent runes, the test for a keyed item, and the key rows of the settings
screen. The menu and the Send help line both write the keys as
`[ dit   ] dah`, three spaces apart.

**D7. Tests start a drill through one harness method,**
`h.start(c drill.Course)`, read the screen through `h.view()`, and check
the current screen through `current[T](h)`.

**D8. GoReleaser defines the builds.** `make dist` runs
`goreleaser build --snapshot`, so CI builds the six release binaries the
way a release does: with the license files and `linkcheck` on each
binary. The platform list lives in `.goreleaser.yaml` alone, and the
Makefile's `licenses` target writes one platform's files.

**D9. A tag push runs the checks once.** `ci.yml` runs on branch pushes
and pull requests. `release.yml` runs `make verify release-check`, then
`make release`.

**D10. `store` owns the learner's tone defaults.** `DefaultSettings`
keeps the frequency and volume a new learner hears. `audio` keeps only
`DefaultRamp`, the rise and fall time no setting holds.

**D11. One `-latency` flag.** `addLatencyFlag` registers it on a command's
flag set as a `flag.Value` that refuses a duration of zero or less while
the flags parse, and `openAudio` opens the output with the options
`train` and `play` share. A bad value then fails as the other flags'
values do, after the usage: `invalid value "0s" for flag -latency: 0s,
want a positive duration`, and for a value that is no duration the flag
package's own `parse error`.

**D12. Production code keeps nothing only tests read.** `Session.Results`
goes, and the drill tests read `s.results`. `playConfig.speed` goes, and
the play tests compare `cfg.spans` with the timeline their speed gives.
`keyer.CharGap` becomes `streamGap` in `decoder_test.go`.

**D13. One moving average and one window.** Package `internal/running`
holds `Toward`, which moves a value a weight's share of the way to a
sample, and `Append`, which adds a value to a window and drops the oldest
past its length. Every moving average and every window calls them.

`github.com/VividCortex/ewma` can hold one of these averages:
`NewMovingAverage(age)` sets the weight to 2/(age + 1), so an age of 17/3
gives 0.3, and `Set` loads a stored average. Each update would then build
an average, set it, add the sample and read the value back as a
`float64`. Its form, `new·w + old·(1 − w)`, would change the rounding of
the decoder's and the rhythm's averages (M9), and the module would add a
dependency and its license to every archive. `container/ring` keeps a
fixed ring where the progress file saves a slice.

The response average moves by at most 1 ns (M9). `Toward` rounds its
step before the add, so on arm64, where the compiler fused `Spread.add`'s
multiply and add, the spreads now round as on amd64 and can differ from
before by rounding (M10). The decoder's dit estimate and `Follow` compute
the same values as before on every architecture, and the spreads do on
amd64.

## Measured

- **M1. Material switches.** `ParseMaterial` lists every material in a
  case and again in its error text. `Noun` and `source` each branch on the
  materials that have one. `Label` and `Name` branch on the materials whose
  label differs from the capitalized name: My calls and Q-codes.
- **M2. Screen reads in the TUI tests.** 89 calls to `h.view()`, 12 to
  `ansi.Strip(h.view())`, which strips twice, 43 to
  `ansi.Strip(h.app.View().Content)` and 47 to `h.app.View().Content`
  bare. Screen checks: 19 type assertions on `h.app.current` and 13
  `IsType` calls.
- **M3. Slow tests.** `TestCallsignsMatchTheirFormat` takes 0.68 s and
  `TestRhythmLearnsEachRhythm` 0.58 s; the keyer package takes 0.69 s.
  After step 5.7, three runs each: `TestCallsignsMatchTheirFormat` takes
  0.31 to 0.38 s, the content package 0.40 to 0.45 s, and the keyer
  package 0.21 s.
- **M4. Builds, with warm caches.** `make dist static-check` takes 1.4 s.
  `goreleaser build --snapshot --clean`, licenses and `linkcheck`
  included, takes 3.1 s, and `goreleaser check` 0.6 s. After step 6.1 a
  warm `make dist` takes 1.3 s, and 4.5 s when it must install
  go-licenses.
- **M5. License files.** GoReleaser running the license step once per
  target, as a build pre-hook with `{{ .Os }}` and `{{ .Arch }}`, writes
  a `dist/licenses` tree identical to `make licenses` (`diff -r`), and a
  snapshot release packs it into each archive.

- **M6. Tone defaults.** `audio.DefaultTone` is 600 Hz at volume 0.4 with
  a 5 ms ramp, and `store.DefaultSettings` sets 600 Hz and 0.4 again.
  Production reads only `DefaultTone.Ramp` (`train.go` and the `-ramp`
  default in `play.go`); the audio tests use `DefaultTone` as their tone
  in 15 places.
- **M7. The `-latency` flag.** `train.go` and `play.go` each register it
  with the same default and text, check it with the same sentence, and
  open the output with the same `output.Options`.
- **M8. API only tests read.** `Session.Results` has no caller outside
  seven drill test lines. `playConfig.speed` is set and read in
  `parsePlay`, and read in three play test lines. `keyer.CharGap` has no
  use outside 19 lines of `decoder_test.go`: the send drill passes
  `StandardCharGap` and then the learned gaps.
- **M9. Moving averages and windows.** The decoder's dit estimate writes
  `dit += w·(sample − dit)`, the response average
  `old·(1 − w) + new·w`, and `Spread.add` and `Follow`
  `old + rate·(new − old)`. Over a million random pairs of durations up to
  5 s, the response form and the first differ in 47% of cases, by at most
  1 ns. `Progress.Record` trims its window with `slices.Delete`,
  `CharStats.addResult` reslices from `len − n`, and `Session.remember`
  drops `[1:]`.
- **M10. Fused multiply and add.** The Go spec lets a compiler fuse
  `x*y + z` into one instruction that rounds once, and an explicit
  conversion stops it. On arm64, `Spread.add` compiles to 5 fused
  instructions (`FMADDD`, `FNMSUBD`); amd64 at the default `GOAMD64=v1`
  has none. Built with `GOAMD64=v3`, which fuses as arm64 does, the old
  `Spread.add` and one through `Toward` give a different mean in 415,117
  of 2 million random steps and a different variance in 317,396; at the
  default they never differ. The decoder's dit estimate and `Follow`
  convert their product to a duration before the add, so nothing fuses,
  and they never differ.

## Part 1: The material table

### Step 1.1: One row per material

`internal/drill/material.go`:

```go
type materialInfo struct {
	material Material
	label    string
	noun     string
	source   Source
}

var materials = []materialInfo{
	{Characters, "Characters", "", nil},
	{Groups, "Groups", "", nil},
	{Prosigns, "Prosigns", "", nil},
	{Words, "Words", "word", content.Words},
	{Callsigns, "Callsigns", "callsign", content.Callsigns},
	{MyCalls, "My calls", "callsign", nil},
	{QCodes, "Q-codes", "Q-code", content.QCodes},
	{Abbreviations, "Abbreviations", "abbreviation", content.Abbreviations},
}

func (m Material) info() (materialInfo, bool)
```

- `ParseMaterial` returns the material whose row it finds. Its error
  lists the names in table order, as today:
  `want characters, groups, prosigns, words, callsigns, mycalls, qcodes or
  abbreviations`. `english.WordSeries(names, "or")` joins them.
- `Label`, `Noun` and `source` return the row's fields. An unknown
  material's label is its name.
- `Name` keeps its rule: the label in lower case, except Q-codes.

Tests: the existing material tests pass unchanged. Add
`TestMaterialTableNamesEachMaterialOnce`: every constant appears once,
and `ParseMaterial` returns each row's material from its name.

### Step 1.2: One list joiner

`cmd/morse/reset.go`: `english.WordSeries` replaces `join`, and
`TestJoin` goes. The reset tests that check the messages pin the output.

### Check by hand

None: the menu, the results and `morse reset` read as before.

## Part 2: One mode type

### Step 2.1: Kinds in drill and store

- `internal/drill/course.go`: `var Kinds = []Kind{Listen, Read, Flash,
  Send}`. `ParseKind` returns the kind it finds there, and its error lists
  them through `english.WordSeries`: `want listen, read, flash or send`.
- `internal/store/settings.go`:
  `func (m *Materials) For(k drill.Kind) *drill.Material`. `Validate`
  checks the material of each kind in `drill.Kinds`.
- `cmd/morse/reset.go`: `resetModes` goes. `resetTargets` calls
  `drill.ParseKind`, keeping the error `unknown mode %q`.
  `TestResetTakesEveryCourseTheMenuPlays` ranges over `drill.Kinds`.
- Tests: `TestMaterialsFor`: `For` returns a different field for each
  kind, and a material set through it reads back from that kind's
  field.

### Step 2.2: The TUI on drill.Kind

`internal/tui`:

- `presentation`, its constants, `kind()` and `material()` go.
- `menuItem` becomes `{key string; kind drill.Kind; materials
  []materialChoice}`. Its `name` goes: the screens print `kind.Label()`.
- `drillScreen.present` becomes `kind drill.Kind`. `newDrill`,
  `newResults`, `title`, `answered` and `responseFrom` take a
  `drill.Kind`.
- `results.present` goes. The results screen reads `summary.Kind`.
- `Materials(k)` returns the materials of the row whose kind is k.
- `title(k, m)` prints `k.Label()`, with ` · ` and the material's label
  unless m is Characters.
- The tests use `drill.Listen` and the other kinds in place of the
  presentation constants.

### Check by hand

The four menu rows, a drill's header and the results title read as
before. `morse reset bogus` still answers `unknown mode "bogus"`.

## Part 3: One way to save settings

### Step 3.1: Material cycling through Config.change

- `internal/tui/menu.go`: `cycle` calls
  `m.cfg.change(func(s *store.Settings) { *s.Materials.For(item.kind) = next })`
  and shows the notice it returns.
- `internal/tui/settings.go`: `carry` copies each `drill.Kinds` row of
  `Materials` whose value changed.
- Tests:
  - `TestCarryCoversEverySetting` walks `store.Settings` with `reflect`,
    into `Materials`, skipping the top-level `Version`. For each field it
    changes the field alone and checks two things. From the settings in
    effect, `carry` copies the change, and clones a slice. From a file
    that differs in every field, `carry` copies nothing else. An
    unexported field, or one of a kind the test cannot change, fails the
    test.
  - `TestMenuCycleKeepsAFlagOverride`: a settings speed that differs from
    the saved one stays out of the saved file when the material cycles.
  - `TestMenuCycleReportsAFailedSave`: the choice holds for the run, the
    menu shows the save error, and a later save clears it.

### Check by hand

On copies of the settings and progress files, cycle the Listen row's
material with left and right, quit, start again: the row opens on the
material last chosen.

## Part 4: The drill screen

### Step 4.1: One feedback path

- `internal/tui/items.go`:
  `func (d *drillScreen) showItem(g drill.ItemResult) tea.Cmd` sets the
  item and the feedback phase, saves, advances the token, holds a Flash
  item, plays a missed item when sound is on, and waits for Enter or
  schedules the next item. `submitItem` and `submitKeyed` call it.
- `internal/tui/send.go`: `keyed` ends with `return d.scored(res, true)`.

### Step 4.2: One timing estimator

- `internal/tui/send.go`: `keyed` keeps the `keyer.Keyed` it reads for
  learning in `ks.keyedChar`. `keyedTiming(k keyer.Keyed, c keyer.Char)`
  prints `speedLine(k)` and each of `c.Gaps()` in `k.Dit`.
- `internal/tui/items.go`: `func speedLine(k keyer.Keyed) string` prints
  the speed and, when `k.Dah()` has one, the dah ratio. `itemTiming`
  calls it.
- `internal/timing/timing.go`: `func WPM(dit time.Duration) float64`, the
  inverse of the dit that `Durations` gives. `speedLine` calls it.
- `internal/keyer/decoder.go`: `Char.MeanDit` and `Char.MeanDah` go when
  nothing else calls them; `TestCharTiming` keeps its gap checks as
  `TestCharGaps`.
- `internal/timing/timing.go`: `Durations` and `WPM` share `parisDit`.
- Tests: `TestKeyedTiming` reads its characters with `keyer.Read`, and a
  lone 240 ms dah at a dah ratio of 4 reads 20 WPM.
  `TestKeyedTimingUsesTheReadDit`: a character keyed with dits of 40 and
  90 ms reads 20 WPM, the speed of their geometric mean, where their
  average reads 18. `TestKeyedTimingUsesTheLearnedDahRatio`: the same
  through the drill with a stored rhythm. `TestWPMInvertsDurations`.

### Step 4.3: Repeated pieces

| piece | function | replaces |
|---|---|---|
| unlock line | `unlockedLine(rs []rune) string` | four `goodStyle.Render("Unlocked "+labels(…))` |
| a course's progress line | `courseLine(cfg *Config, m drill.Material, c koch.Progress) string` | the My calls branch in `menu.view` and `results.view` |
| recent accuracy | `windowText(right, total int) string` | `last %d: %s` in `progressLine` and `callsLine` |
| key names | `keyNames(s store.Settings, k keyer.Kind) string` | the strings in `keyerLines` and `keyHelp` |
| failed save | `func (c *Config) saveProgress() string` | the blocks in `drillScreen.save` and the settings reset |
| key to character | `morseRune(msg tea.KeyPressMsg) (rune, bool)` | the parses in `entryKey` and `itemKey` |
| sent runes | `[]rune(symbolText(d.sent))` | `sentRunes` |
| keyed item | `func (d *drillScreen) keyingItem() bool` | `d.keys != nil && d.keys.reader != nil`, `Sequence()` with `d.keys != nil`, and `d.kind == drill.Send` in `itemPanel` |
| key rows | `keyRow(label string, bind func(*store.Settings) *string) settingRow` | the three key rows that name each field twice |

Tests: the existing view tests pass, apart from the menu's key line,
which reads `[ dit   ] dah` (D6). `TestDrillReportsAFailedProgressSave`
and `TestSettingsResetReportsAFailedSave` show the failed-save notice;
`TestGroupsIgnoreTextOfSeveralCharacters` covers `morseRune`'s one-rune
check.

### Check by hand

Send characters on the straight key: the timing lines read as before,
with figures close to today's. Send words: the feedback waits for Enter
and plays a miss. Listen groups and Flash groups: the feedback moves on
as before.

## Part 5: The tests

### Step 5.1: One way to start a drill

- `internal/tui/tui_test.go`:
  - `func (h *harness) start(c drill.Course) *drillScreen` sets the
    course's material on its row, presses the row's key, advances, and
    returns the drill. It forgets the sidetone calls the start made, as
    the Send helpers did. It accepts a drill in its introduction, for the
    tests that check one; `startSendWords` and the other tests that key
    or type into the first prompt require the prompt phase, as the old
    helpers did.
  - `func (h *harness) useKeyer(k keyer.Kind)` sets the keyer, with
    releases unless k is the tap paddle.
  - `func (h *harness) mute()` takes the audio away and sets
    `SoundError`, in place of the eight assignments of `Sound` and the
    `sound` parameter of the old `flashGroups` helper.
- `startWords`, `startListenCallsigns`, `flashGroups`,
  `startFlashGroups`, `startGroups`, `startListenGroups`,
  `startProsigns`, `startSend`, `sendDrill` and `h.start(key)` go.
  `startItem` keeps its seed loop around `h.start` and loses its key.
  `startSendWords` keeps its fixture and calls `h.start`. The tests that
  write `newHarness`, a press and `advance` inline call `h.start`, except
  those that check the menu's own choice of material or a state on the
  way in: Get ready, a locked row, a refusal.
- The course variables (`listenCharacters`, `listenGroups` and the rest,
  with `readCourse` renamed `readCharacters` and `flashGroupCourse`
  `flashGroups`) move to `tui_test.go`, and the inline copies use them.

### Step 5.2: One way to read the screen

- `func (h *harness) view() string` moves to `tui_test.go`. Every test
  reads the screen through it, the ANSI codes stripped.
- `func current[T screen](h *harness, msgAndArgs ...any) T` requires the
  current screen to be a T and returns it; the name `screen` belongs to
  the screen interface. It replaces `h.drill()`, `h.calls()`, the type
  assertions on `h.app.current` and the `IsType` calls, so a check of the
  screen stops the test when it fails.

### Step 5.3: One builder for each kind of fixture

- `internal/drill`: `seen(c Course, level int) *Record` replaces
  `seenRecord`, `prosignRecord`, `seenWords` and the inline copies in
  `item_test.go` and `material_test.go`. `listenCharacters` and
  `listenProsigns` join `listenWords` as course variables.
- `internal/tui`: `answer(r *drill.Record, unseen ...rune)` gives each
  unlocked character but those in `unseen` an answer. `seenCourses`,
  `progressOver` and `vocabularyProgress` call it, and `prosigns` builds
  on `seenCourses`.
- `cmd/morse`: `saveProgress(t *testing.T, edit func(*store.File)) string`
  replaces the load, record and save in `savedProgress`,
  `TestResetVocabulary`, `TestResetProsigns` and
  `TestTrainLoadsAndSavesProgress`.
- `internal/drill` and `internal/tui`: `fill(p *koch.Progress, n int)`
  sets the recent window to `n` right answers. It replaces the
  `Record(true)` loops and the `slices.Repeat` assignments to a course's
  window. The assertion in `flash_test.go` and the progress literal in
  `TestProgressLineListsTheNewestCharacters` keep `slices.Repeat`.
- `internal/store`: `writeFile(t *testing.T, content string) string`
  replaces the temporary-file setup in eleven places.
- `cmd/morse`: `swap[T any](t *testing.T, v *T, value T)` replaces the
  seven hand-written swaps of package variables and restores them through
  `t.Cleanup`.

### Step 5.4: Duplicate tests

- `TestMenuLocksWordsBelowTheirLevel`,
  `TestMenuLocksCallsignsBelowTheirLevel`,
  `TestMenuLocksQCodesBelowTheirLevel` and `TestSendWordsLockBelowLevel8`
  become one table, `TestMenuLocksMaterialsBelowTheirLevel`. Each case
  checks the menu row, the lock line, the notice and that no record
  appears. `rowKey(t, k)` returns a skill's menu key, for the table and
  for `h.start`.
- The groups and words tests of Tab replay and of pausing become
  `TestItemTabReplayKeepsTheAnswer` and
  `TestItemPauseClearsTheAnswerAndResumeReplays`, each a table over
  `listenItems`: groups and words.
- `TestGroupsNeedSound` becomes a case of `TestListenNeedsSound`, which
  checks each Listen material open at the start: Characters, Groups and
  Prosigns.
- `TestCallsignSuffixNeverStartsWithQ` becomes an assertion in
  `TestCallsignsMatchTheirFormat`, at every level from 21 to 37.

### Step 5.5: Keying and decoding helpers

- `keyStraightAt` calls `keyPattern` and a flush.
- `keyEvents(marks []Mark) []paddleEvent` replaces the four conversions
  in `decoder_test.go`. `TestDecoderFollowsSpeed` builds its marks with
  `exact`.
- `spell(patterns []string) string`, in `gen_test.go` beside `patterns`,
  replaces `readText` and the decode in `learner.answer`; `text` calls
  it. The name `decodeAll` already belongs to the helper that feeds a
  decoder.
- One `wrongPattern(pattern string) string` in `send_test.go` replaces
  the method in `prosign_test.go` and the two inline copies.
- `newRand(seed, stream uint64) *rand.Rand` replaces the four inline
  sources in the keyer tests. Each test keeps its stream, so the counts
  `dah-ratio.md` records stay reproducible.
- `TestDecoderClipsEachSample` covers both bounds of the decoder's sample
  clip, which no test reached.

### Step 5.6: Small differences

- `slices.Collect(maps.Keys(…))` replaces `keys` in `store_test.go` and
  `words_test.go`, and the loop in `modes`, which still loads the file.
- `keyMsg` builds `up` and `down` as arrow keys. `TestMenuNavigation`
  presses down and `j`, in place of a hand-built arrow key.
- The assignments that repeat `newHarness`'s defaults go: seven of
  `Keyer = keyer.Straight` and one of `Releases = true`.
- `selectScope(label)` moves a reset row to a scope by its label. Four
  settings tests use it in place of counted presses. Since it finds a
  label wherever it sits, `TestResetScopesFollowTheMenu` checks that each
  reset row's scopes are All and then its skill's materials in menu
  order. The test that walks every Listen scope in both directions keeps
  its presses.
- `letterOrder` and `callsignOrder` in the content tests derive from
  `koch.Order` through `usedOrder`, which `vocabularyOrder` becomes.
- Tests move to the file of what they test:
  `TestListenWordsMoveOnWithoutEnter` to `words_test.go`;
  `TestFeedbackHolds` and `TestLetterFeedbackMovesOn` to `tui_test.go`;
  `TestSettingsResetFlashGroups`, `TestSettingsResetFlashScopes` and
  `TestSettingsResetReadKeepsFlash` to `settings_test.go`. The content
  tests `TestDraw…` become `TestWordsDraw…`.

### Step 5.7: Slow tests

- `TestCallsignsMatchTheirFormat` looks prefixes up in a set and collects
  each call that breaks a rule, with the rule. One `assert.Empty` reports
  the first ten and the count.
- `TestRhythmLearnsEachRhythm` runs its subtests with `t.Parallel()`. The
  counts it logs are those `dah-ratio.md` records after its step 1.
- M3 records the times after the change.

### Check by hand

None: part 5 changes tests alone. `make ci` and `go test -race ./...`
pass.

## Part 6: Builds and releases

### Step 6.1: GoReleaser builds dist

`Makefile`:

- `verify`: fmt-check, test, lint, vuln and `deps-check`. `deps-check`
  keeps the purego check of the Linux dependency graph.
- `dist`: `$(GORELEASER) build --snapshot --clean`.
- `licenses`: one platform's files, for `LICENSE_OS` and `LICENSE_ARCH`
  (the host's by default), into `dist/licenses/OS_ARCH/`.
- The go-licenses install goes through a temporary folder in `bin/` and a
  rename, since GoReleaser runs the license hooks in parallel and a fresh
  checkout has no `bin/`.
- `ci`: verify, release-check and dist.
- `PLATFORMS`, `static-check` and the `dist` loop go. `build` stays as a
  target, outside `ci`. `VERSION` now links only `make install` builds.

`.goreleaser.yaml`:

- `dist: dist`.
- The before hook `make licenses` goes. A build pre-hook runs
  `make licenses LICENSE_OS={{ .Os }} LICENSE_ARCH={{ .Arch }}`.
- The comment about `make dist`'s folder goes.
- `snapshot.version_template` is
  `{{ incpatch .Version }}-SNAPSHOT-{{ .ShortCommit }}`. GoReleaser's
  default, `0.4.1-SNAPSHOT-…` after v0.4.1, would sort before the release
  it follows, so the update check would announce v0.4.1 to a build that
  holds it. Before this step `make dist` linked no version off a tag, and
  Go's pseudo-version sorted after the tag.

`.github/workflows/release.yml`: the attest step reads
`dist/checksums.txt`, where GoReleaser now writes it.

Docs: PLAN.md's Local CI table, Release section and the linkcheck line of
the layout; U9 in `update-check.md`.

Checks, all run:

- `make ci`, `make release-check` and `make release-snapshot` pass.
- With `bin/go-licenses-v2.0.1` removed, `make dist` installs it once per
  hook without a collision and writes a `dist/licenses` tree identical
  (`diff -r`, 150 files) to the old `make licenses`.
- Each snapshot archive holds its platform's licenses (25, 25, 26, 26, 24,
  24 files), and `sha256sum -c dist/checksums.txt` passes.
- `morse version` on a `make dist` binary prints `v0.4.2-SNAPSHOT-d62dcc1`.
- In a scratch clone, a linux build with `CGO_ENABLED=1` fails at the
  linkcheck post hook, and a license step that cannot copy the notice
  fails at the pre hook; `make dist` exits nonzero for both.

### Step 6.2: Workflows

- `.github/workflows/ci.yml`: `on: push: branches: ["**"]` and
  `pull_request`.
- `.github/workflows/release.yml`: `make verify release-check`, then
  `make release`. `goreleaser check` fails on a deprecated property,
  where `goreleaser release` only warns, so a tag whose commit no branch
  push checked still gets the strict check.
- Docs: PLAN.md's Release section.

### Check by hand

Push a branch: the ci workflow runs once. Tag a release: only the release
workflow runs, and its archives hold the licenses. These checks run with
the v0.4.2 release.

## Part 7: Leftover duplicates and test-only code

### Step 7.1: Tone defaults

- `internal/audio/synth.go`: `DefaultTone` becomes
  `const DefaultRamp = 5 * time.Millisecond`.
- `cmd/morse/train.go` and `play.go` read `audio.DefaultRamp`.
- The audio tests build their tone from `testTone`, 600 Hz at 0.4 with
  `DefaultRamp`, in `synth_test.go`. `TestParsePlayUsesSavedSettings`
  checks the ramp against `audio.DefaultRamp`.

### Step 7.2: One latency flag

- `cmd/morse/output.go`, new:
  - `const defaultLatency = 20 * time.Millisecond`.
  - `type latencyFlag time.Duration`, a `flag.Value` whose `Set` parses a
    duration, fails a value that is no duration with the flag package's
    `parse error`, and refuses one of zero or less with
    `"%v, want a positive duration"`.
  - `func addLatencyFlag(fs *flag.FlagSet) *time.Duration`. Its usage,
    ``output buffer `duration` to request``, keeps the help's
    `-latency duration`, which a `flag.Value` would otherwise print as
    `-latency value`.
  - `func openAudio(render output.Render, latency time.Duration)
    (output.Stream, error)` calls `openOutput` with the sample rate, the
    latency and the app name. `sampleRate` and `openOutput` move here
    from `play.go`.
- `train.go` and `play.go` call both and drop their own check.
- Tests: the `-latency 0s` cases of `TestParsePlayErrors` and
  `TestParseTrainErrors` stay. `TestLatencyFlag` checks the default, a
  set value, the refusal text, the help's type name, and that a value
  that is no duration fails with a `flag.Duration`'s text.
  `TestPlayRendersWholeTimeline` passes `-latency 35ms` and checks that
  it reaches the output options; `TestBareMorseRunsTrainer` checks that
  `train`'s default does.

### Step 7.3: API only tests read

- `internal/drill/drill.go`: `Session.Results` goes; the drill tests read
  `s.results`.
- `cmd/morse/play.go`: `playConfig.speed` goes, and `parsePlay` takes
  the durations from `settings.Speed()`. `TestParsePlay` and `TestParsePlayUsesSavedSettings`
  check `cfg.spans` against `timing.Timeline` of the text at the speed
  they set.
- `internal/keyer/decoder.go`: `CharGap` goes. `decoder_test.go` gains
  `const streamGap = 2` with the comment `CharGap` had.
- `docs/plans/milestone-8.md` names the 2-dit gap without `keyer.CharGap`.

### Step 7.4: One moving average and one window

- `internal/running/running.go`, new:
  - `func Toward[T ~int64 | ~float64](current, sample T, weight float64) T`
    returns `current + T(weight·float64(sample − current))`. The
    conversion to T rounds the step, so no compiler fuses the multiply
    and the add (M10).
  - `func Append[T any](window []T, v T, n int) []T` appends v and keeps
    the last n.
- Callers: the decoder's dit estimate, `CharStats.add`, `Spread.add`
  (mean and variance), `Follow`, `Progress.Record`,
  `CharStats.addResult` and `Session.remember`. `Follow` gains a doc
  comment.
- Tests: `TestToward` on durations and floats, with a weight of 0 and 1;
  `TestAppend` below, at and past n, and on a nil window.
- PLAN.md's package list names `internal/running`.
- Check: the counts `TestRhythmLearnsEachRhythm` and
  `TestLoneCharactersReadNoWorseThanTheStandardGap` log match M5 of
  `dah-ratio.md`.

### Check by hand

`morse play -latency 0s CQ` prints the flag error after the usage. `morse
play CQ` and a Listen session sound as before, and a Send session on the
straight key reads and learns as before, on copies of the settings and
progress files.

## Do not

- Change what the drills ask, score or save.
- Change the settings or progress file format.
- Change the error texts of `ParseMaterial`, `ParseKind` or
  `morse reset`.
- Change a stored value beyond the 1 ns rounding of the response average
  and the rounding of the spreads on arm64 (D13).
- Change the tone, volume or ramp a new learner hears.
- Drop a test's assertion while merging tests.
