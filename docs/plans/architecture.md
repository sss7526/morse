# Architecture

Status: in progress. Parts 1 to 11 are done and passed their checks by
hand; parts 12 and 13 are planned.

A review of the whole tree found the package graph sound: no import
cycle, no package importing one above it, interfaces declared beside the
code that calls them, and time, randomness, audio and the network
entering from `cmd/morse`. It found reliability gaps around the audio
output and the saved files, keying and session rules that live in the
screens, setting bounds and flags written twice, and gaps in diagnostics
and in the platforms the tests run on. Each part below closes one of
them.

| part | changes | check by hand |
|---|---|---|
| 1 | an audio output that stops mid-session | restart the sound server during a Listen session |
| 2 | one trainer per progress and settings file | a second trainer and `morse reset` while one runs |
| 3 | files that fail to load, and no migrations | a cut-off progress file, through train and `morse reset all` |
| 4 | unknown keys in the settings file | a settings file with a misspelled key |
| 5 | marks that do not rely on color | Flash and Listen groups with `NO_COLOR=1` |
| 6 | keying rules in `keyer` | Send characters and Send words on each keyer |
| 7 | the keying profile's home | a reset of Send characters keeps the learned dit |
| 8 | session start and course opening in `store` | the menu rows, the locked notices and each drill's start |
| 9 | one prompt type | each drill's prompts, introductions and meanings |
| 10 | setting bounds and flags in one place each | the settings screen's steps; flags past its ranges |
| 11 | small moves and standard library use | the callsign editor's paste; each screen |
| 12 | a diagnostic log | a session with `-log` |
| 13 | tests and builds on every platform | `make ci`; the GitHub runs |

Parts 1 to 5 come first: they fix failures a learner can meet today.
Part 6 comes before milestone 11.2, which adds to the keying code it
moves, and part 9 before milestone 11.1.2, which adds a meaning to the
prompt it merges.

## Decisions

**D1. A stopped audio output ends what needs it and frees what waits on
it.**

- `output.Stream` gains `Err() error`: the error that stopped the
  stream, or nil while it plays, read from what the stream already
  knows. A stream has stopped once its render function panicked, once
  pulse reports the connection closed through `PlaybackStream.Closed()`
  (`output.ErrClosed`), once oto keeps a driver failure on
  `Context.Err()`, or once `Player.Err()` reports a read error. It has
  also stopped once it has asked for no samples for `stallLimit`, three
  seconds: each backend asks every few milliseconds while it plays,
  silence included, and a stream pulse never reports closed can still
  stop (M1). The stall check reads the monotonic clock, which on Linux
  stops while the machine sleeps.
- `tui.Config.Latency` gives way to `Config.Output`, an interface of
  `Latency` and `Err` that `output.Stream` satisfies and `train` sets.
  `App.Update` calls `Config.checkSound()` on every message: once `Err`
  returns an error, it detaches the paddle, stops the synthesizer, which
  closes every channel `Play` returned, and sets `Sound` to nil and
  `SoundError` to the error.
- `needsSound(kind, keyer)` names the drills that cannot run without
  sound: Listen, and Send on any paddle, the tap paddle included. The menu
  starts neither without sound. A drill of either kind finds the sound
  lost at the top of its update, saves, and ends on the results screen,
  whose status reads `Audio stopped: <error>` above any save failure; the
  message that found it answers nothing. The menu then shows `No audio:`
  as it does when no output opened. Read, Flash and Send on the straight
  key carry on without sound.
- `next()` asks `Output.Latency` before each Listen and Send prompt and
  keeps the answer for the prompt's waits. A query that fails keeps the
  last answer: a pulse request times out after one second with the
  connection still open, so a slow server holds a prompt at most that
  long and leaves the sound on. Read and Flash play no sound and ask
  nothing.
- `after` waits for the synthesizer's done channel, then for its extra
  time, and also schedules its message through the replaceable `tick`
  for when the sound still scheduled (`Sounder.Pending`), the extra time
  and `soundSlack` (one second) have run out. Whichever comes first
  delivers the message, and only once, so a stream that stops
  mid-timeline sends a message that finds it stopped, and a sound that
  ends sets no second expected end.
- The output's render function runs inside a `guard` that recovers a
  panic, renders silence from then on, and keeps the panic as the error
  `Err` returns. A panic would otherwise end the program from the
  backend's goroutine, where Bubble Tea cannot restore the terminal.
- `morse play` checks `Err` every 100 ms while it waits for its sound to
  end, and exits 1 with the error once the stream stops.

**D2. One trainer holds each file.** `configfile.Lock(path) (unlock
func(), err error)` takes an advisory lock on `<path>.lock` with
`github.com/gofrs/flock` (BSD-3-Clause, pure Go: flock on Unix,
LockFileEx on Windows), making the directory 0700 and the lock file 0600
when they are missing. A lock another process holds returns
`configfile.ErrLocked`. A system or filesystem without locks
(`errors.ErrUnsupported` or `ENOLCK`) returns an unlock that does nothing
and no error. Any other failure, as a `.lock` file another user owns,
returns an unlock that does nothing and the error, which `train` shows
on its menu (D4) and `reset` prints as a warning before they go on
without the lock.

`train` resolves both paths, refuses `-progress` and `-settings` naming
one file (a usage error), locks the progress file and the settings file
for the whole run, and only then reads them, so no other morse changes a
file between the read and the lock. `morse reset` locks the progress file
before it loads it. A held lock fails with
`morse: <path> is open in another morse` (exit 1), or for reset
`morse reset: <path> is open in another morse; quit it first`. The lock
sits on a file of its own because a lock on the data file would not
survive the rename that saves it. The system releases the lock when the
process exits, so a crash leaves no stale lock; the empty lock file
stays.

**D3. A file that fails to load has a way out.**

- `morse reset` with no mode, or with `all`, reads nothing. It refuses
  a path that is not a regular file (`<path> is not a progress file`).
  After confirmation it renames the file to `<path>.bak`, replacing an
  older backup; a missing file is empty progress, and the trainer writes
  a new one at its first save. The question and the closing line name
  the backup: `Reset all progress in <path>? The file stays as
  <path>.bak. [y/N]` and `Reset all progress. The file stays as
  <path>.bak.`, with `, in place of the backup there` when one exists.
  `morse reset -h` says the same. A reset of a mode or a course loads
  the file as it does now.
- `Load` refuses a course its mode does not offer, as `Settings.Validate`
  refuses such a material: `read has no groups course; want characters`.
- When `train`, or `morse reset` of a mode, cannot read the progress
  file's contents, its error gains a second line:
  `morse reset all starts over and keeps the file as <path>.bak.` For a
  file other than the default, the command carries `-progress <path>`,
  with the path in single quotes when a POSIX shell would read a
  character of it, or on Windows in double quotes when it holds a
  space. A file the system will not open, as a directory, gets no second
  line, since a reset does not mend it.
- `store.Save` checks the file as `Load` does and refuses to write one
  `Load` would refuse; the drill shows that error as it shows any save
  error. `Load` and `Save` share one `(*File).check` method.

**D4. Settings report a key they do not know.**
`configfile.Unknown[T any](path string) (name string, found bool)`
returns the first member of the JSON object at path that `Read` leaves
out of a `T`. It decodes into a fresh `T` with `encoding/json/v2`,
passing `json.DefaultOptionsV1()`,
`json.ReportErrorsWithLegacySemantics(false)` and
`jsonv2.RejectUnknownMembers(true)`, and returns the member from the
`jsonv2.ErrUnknownName` error's `JSONPointer`, written with dots:
`materials.lisen`. `found` tells a member named "" from none. The v1
options match names as `Read` does, across case alone; `encoding/json/v2`
matches exactly, or under `MatchCaseInsensitiveNames` across underscores
and dashes too, so `updatecheck` would fill `update_check` and no warning
would name it. Turning legacy error reporting off keeps the error's
`JSONPointer`. A file `Unknown` cannot read or decode holds no member
for it: `Read` reports a broken file, and a type the v1 options decode
with an error, such as one with two fields whose names differ by case
alone, gives no warning rather than a failure. A fuzz test holds
`Unknown` to `encoding/json`'s `DisallowUnknownFields` over `Settings`.

`LoadSettings` returns `(Settings, []string, error)`. It calls `Unknown`
right after `Read`, so its warnings, such as `<path>: unknown setting
"updatecheck", ignored`, come with an error from the version check or
`Validate`, which a misspelled name can explain. `train` joins them with
a lock it could not take (D2) into `Config.Notice`, one per line, which
the first menu shows until another notice replaces it or the learner
leaves the menu; `cmd/morse`'s `lock` returns its warning instead of
printing it. When `train` stops before the menu, it prints each warning
after `morse: `, following the error. The menu wraps the notice and the
`No audio` line to the width of its rows, since a path or an error can
run past the window's edge. `morse reset` prints its lock warning after
`morse reset: `, and `morse play` prints each settings warning after
`morse play: ` before any error. The progress file stays lenient:
learners do not edit it by hand, and D15 keeps the format version for a
field a build stops reading, which a strict read would refuse.

**D5. Right, wrong, lit and dark differ in shape as well as color.** The
dark lamp draws `░` where the lit lamp draws `█`, so the two differ
under `NO_COLOR`, on a light background and to a learner who cannot
tell the colors apart. In the groups and items panel, a character that
does not match the one sent renders in `wrongStyle`, `badStyle` with an
underline, and so does a missed character's gap mark in the answer
row. The dark lamp draws in `colorDim`, which shows the lamp's place on
a dark background. The callsign editor draws the focused field's label
in bold, since its blinking cursor is the only other mark of focus. The
character feedback already says `correct`, `you pressed` or `you sent`,
and the results bars already pair `█` with `░`. The lit lamp's yellow
stays faint on a light background, which a color chosen from the
terminal's background would mend; that is outside this part.

**D6. `keyer` reads a learner's keying and learns from it.**

- `keyer.Profile{StraightDit time.Duration; Rhythms map[Kind]Rhythm}`
  holds what keying learns between sessions, with the JSON tags
  `straight_dit` and `rhythms` and a `Validate` that takes over
  `drill.Record.Validate`'s dit and rhythm checks. `drill.Record` embeds
  it, so the progress file reads and writes as before.
- `keyer.NewKeying(kind Kind, d timing.Durations, p *Profile, sequence
  bool) (*Keying, error)` starts a Send session's keying: the paddle
  for a paddle kind, the starting dit (the profile's straight key dit,
  or the speed's), the rhythm (the profile's for the kind, or
  `Textbook`), and a `Decoder` or, for a sequence, an `ItemReader`.
- Its methods take times and return what the screen shows: `Down(at)`,
  `Up(at)` and `Element(e, at)` for key and paddle events, `Deadline()`
  for the next check (the decoder's for a character, the item's last
  character's for a sequence), `Flush(at)` for a character the silence
  ends, `LearnChar(c Char, pattern string) Keyed`, `Item() Keyed`,
  `Marks() int`, `LearnItem(k Keyed, patterns []string)` and `Reset()`,
  with `Kind()` for the screen's sound check and timing lines and
  `Paddle()` for its sidetone and element messages. `LearnChar` and
  `LearnItem` write what they learn into the profile, each with the dit
  rule the optimization plan set aside: the decoder's running estimate
  after a character, `Follow` after an item.
- `tui.keyState` keeps the `Keying`, the bindings, the held keys, the
  first press, and the values it draws; `newKeyState` builds it over
  `NewKeying`, and the screen drops a paddle's queued elements after an
  answer. `learn`, `read`, `setCharGaps` and the learning in
  `submitKeyed` and `keyed` go.

**D7. The keying profile belongs to the learner.** `store.File` gains
`Keying *keyer.Profile` with the JSON tag `keying,omitempty`, and
`drill.Record` drops the embedded profile, so `drill` stops importing
`keyer`. `File.Clear` clears `Keying` for a reset of all of Send, and
`ClearAll` clears it; a reset of Send characters alone keeps it. The
settings screen's reset rows follow `File.Clear`. Under D15 the format
keeps version 1 and nothing moves the old fields: a file written before
this part loads with no profile, its Send drill starts once from the
speed and the textbook rhythm, and the next save drops the old fields.

**D8. `store` starts sessions and says when a course opens.**
`(f *File) Start(c drill.Course, s Settings, rng *rand.Rand)
(*drill.Session, error)` makes the session for c: the my calls session
from the settings' callsigns, or the material's session, which knows
the characters of the mode's character course. `(f *File) Opens(c
drill.Course) Opening` gives the level of the mode's character course at
which c opens and that course's level now, and `Opening.Open` compares
them, so the menu's lock line and notice name no course of their own.
`(f *File) Course(c drill.Course) koch.Progress` returns c's progress, a
new course's when the file has none, without adding a record.
`(f *File) Profile() *keyer.Profile` returns the profile `NewKeying`
takes, creating it when the file has none. Only `store` passes
`koch.LCWO`; `tui`'s `characterLevel`, `opens`, the menu's throwaway
record and `newDrill`'s session code go.

**D9. A session hands out one kind of prompt.**
`drill.Prompt{Word code.Word; Intro bool; Meaning string}`, and
`Session.Next() (Prompt, bool)` serves every material: a character
course's prompt holds one symbol. `ItemPrompt` and `NextItem` go. The
session fills `Meaning` from `code.Meaning` for a character and from
`Material.Meaning` for a vocabulary item, and the screens read it there.
The answer methods stay as they are, since their inputs differ. The
screen starts every prompt the same way and answers it on one path for
characters and one for items, chosen by `Material.Sequence`. Milestone
11's D14 then adds a phrase's gloss to `Prompt.Meaning`.

**D10. Each setting's bounds and each flag have one home.**

- `store` holds every bound a setting has, beside `MinTone` and
  `MaxTone`: `MinWPM` and `MaxWPM` (5 and 60), `MinSession` and
  `MaxSession` (5 and 500), `MaxPause` (3 s) and `MaxVolume` (1), which
  the settings screen steps within. `Validate` keeps refusing only what
  no drill can run, since flags may set a run past the screen's ranges,
  as `-session 1000` does in a test. The decoder's dit limits stay in
  `keyer`: they bound an estimate, not a setting.
- `settingFlags` registers each flag with the function that applies it
  to the effective settings, in a map `load` reads for each flag given.
  The `Visit` switch goes, and a test checks that every registered flag
  has a function.
- A test in `tui` checks that every key a drill binds while it reads a
  key or a paddle, and `interruptKey`, fails `Settings.Validate` as a
  binding.

**D11. Small moves.**

- `drill.Percent` moves to `tui`, which alone writes it.
- `code.Symbol` gains `Prosign() bool`, true for a symbol that shows by
  name, and `tui`'s `prosign` goes.
- `code` declares the pattern characters, `Dit = '.'` and `Dah = '-'`.
  `keyer.Dit` and `keyer.Dah` take their values from them, and
  `timing.Timeline` compares with `code.Dah`.
- `Config.ReleasePage` holds the release page URL, which `train` sets
  from `update.PageURL`, and `tui` stops importing `update`.
- The built-in `min` and `max` replace `clamp`'s float conversions,
  `slices.Index` the search in `stepKeyer`, `cmp.Compare` the
  comparator in `keyer/item.go`, `strings.Map` the loop in
  `content.Usable`, and `utf8.RuneCountInString` the `len([]rune(s))`
  counts.
- Every screen width comes from `lipgloss.Width`, where some use byte
  length and some a rune count.
- The callsign editor's text fields disable their `Paste` binding, so
  Ctrl+V never runs a clipboard program; the terminal's own paste still
  arrives as a paste message.

**D12. A log says what happened.** `train` and `play` take `-log FILE`,
which appends `log/slog` text records to FILE (mode 0600). `Config.Log`
carries the logger; nil discards. The records: the start (version,
platform, whether the terminal sends key releases, the audio output's
result and latency), each latency query and audio error, each Send key
event with its binding and time, each character the decoder reads with
its pattern and dit, the profile after each learn, each save error, each
session's start and end, and the update check's answer or error, which
`update.Checker` reports through a `Log` field. The log never holds the
callsign or the contacts. The README documents `-log`, and `TEA_TRACE`,
which makes Bubble Tea record the terminal's input and output.

**D13. Tests run on every platform the releases build for.** `make test`
runs with `-race`; the release builds stay `CGO_ENABLED=0`. `ci.yml`
gains a job that runs `go test ./...` on `macos-latest` and
`windows-latest`, which needs no audio device since the tests use fakes.
A test that checks Unix file modes checks them only where the platform
has them. `.goreleaser.yaml` sets `mod_timestamp` to the commit time, so
a rebuild of a tag gives the same archives. `release.yml` sets `cache:
false` on its Go setup, so a release builds from nothing another run
saved. Both workflows pin each action by commit SHA, with its tag in a
comment, and `.github/dependabot.yml` asks once a month for updates to
the actions and to the Go modules, each ecosystem's updates grouped into
one pull request. The Makefile's tool versions stay manual, since
Dependabot reads no Makefile.

**D14. Every package stays in `internal/`.** `keyer` has the strongest
case for a module of its own: no Go library offers iambic keying or an
adaptive straight key decoder, and the nearest, G0WCZ/cwc, is GPL.
Milestones 11.2 and 13 change it, and each change would cross two
repositories. The question returns after milestone 11.2. `code`,
`timing` and `audio` would go with it as one module if it goes.

**D15. Files keep no compatibility across versions before v1.** A build
reads the files of its own format. A change that files written before it
satisfy, such as a new field whose zero value works or a field the build
stops reading, keeps the format version; any other change raises it, and
the build refuses an older file with D3's error, which names `morse
reset all`. No build migrates a file or keeps what it does not know, and
an older build refuses a newer file holding a course or material it
lacks. Two migrations go: `store.moveFlashGroups`, which moves a v0.4.0
file's `read:groups` course to Flash, and `keyer.Rhythm.UnmarshalJSON`,
which gives a rhythm saved without `dah_var` a starting variance. A file
that needs either fails to load. The README states the rule once, in
place of its notes on which versions open which files.

## Measured

- **M1. The stopped output.** `Synth.Play`'s channel closes in `Render`
  once the timeline has sounded, or in `Stop`; a stream that has stopped
  calls `Render` no more. On a dropped connection, jfreymuth/pulse
  v0.1.3 closes each playback stream's request channel and marks it
  `serverLost` (`client.go:101`), so `Closed()` reports true. pulse
  parses the server's `PLAYBACK_STREAM_KILLED` (`proto/client.go:174`)
  and drops it in its message loop's `default` case (`client.go:143`),
  so a stream the server kills, as when its sink goes away with no other
  to move to, shows no sign beyond asking for no samples. oto v3.5.1
  keeps a driver failure on `Context.Err()`, after which its macOS and
  WASAPI drivers read from no player.
- **M2. Saves.** `train` loads progress once (`cmd/morse/train.go:79`)
  and writes the whole file after every answer (`tui/drill.go:291`) and
  every settings change. `morse reset` loads, clears and saves
  (`reset.go:66, 85`), so a trainer open at the time writes the cleared
  courses back after its next answer.
- **M3. Loads.** One invalid course refuses the whole file
  (`store/store.go:83`). A cut-off progress file made `morse reset -y`
  exit 1 with `unexpected end of JSON input`, a `listen:phrases` course
  made `morse reset all` exit 1 with `unknown material "phrases"`, and
  a settings file naming phrases made `morse play K` exit 2.
- **M4. Unknown settings.** `{"updatecheck": false}` loads with no error
  and leaves the update check on. `encoding/json/v2` ships with Go 1.27
  and needs no experiment setting. Its `MatchCaseInsensitiveNames`
  ignores underscores and dashes, so with that option alone
  `updatecheck` fills `update_check`, while `encoding/json` leaves it
  out; the v1 options (`json.DefaultOptionsV1()`) match as
  `encoding/json` does.
- **M5. Color.** `lamp` (`tui/styles.go:107`) and the panel's marks
  (`tui/items.go:163`) differ by color alone; under the ASCII profile
  that `NO_COLOR` selects, the lit and dark lamps render byte for byte
  the same, and so do `goodStyle` and `badStyle`.
- **M6. Keying in the screens.** `tui/send.go` chooses the starting dit
  and rhythm (`newKeyState`, line 67), writes the rhythm into the record
  (`learn`, 101), follows and saves the straight key's dit after an item
  (`submitKeyed`, 259) and saves the decoder's after a character
  (`keyed`, 296). Seven tests check these rules only by driving the
  screen.
- **M7. Sessions in the screens.** `newDrill` (`tui/drill.go:92`)
  chooses the session constructor, calls `Know` and finds the keying
  record, passing `koch.LCWO` three times; `characterLevel` and `opens`
  (`tui/menu.go:159`) hold the open rule; the menu builds a throwaway
  record to draw a course with none (`menu.go:213`).
- **M8. Save cost.** A progress file holding all 19 courses takes 191 KB;
  writing it takes 8.2 ms and reading it 0.5 ms, on NVMe under ext4.
- **M9. Output timing on Linux.** PipeWire asks for 256 samples (5.3 ms)
  per render call, and the latency read 12 to 18 ms across stream
  starts.
- **M10. Untested paths.** `after` runs at 33% coverage and
  `waitElement` at 20%; no test compiles the oto backend, which serves
  four of the six release binaries, and CI runs on Linux alone.
- **M11. Bounds.** The settings screen's ranges sit in
  `tui/settings.go:109`, the tone range in `store/settings.go:20`, and
  the decoder's dit limits in `keyer/decoder.go:15`.
- **M12. Checks that passed.** `go test -race ./...` passes,
  govulncheck finds no vulnerability, and gosec reports nothing.

## Set aside

- **Paddle element times from the audio clock.** The drill stamps a
  paddle element when its message arrives, up to one render call
  (5.3 ms, M9) after the synthesizer started it. The rhythm's spread
  floor covers that much. Part 12's log shows the call size on macOS
  and Windows; a larger one brings this back.
- **Package prefixes in errors.** `morse reset: store: <path>: drill:
  ...` names each layer a failure passed through, which a bug report
  needs. The settings screen already shows `store`'s validation
  messages without them.
- **`lipgloss.LightDark` for the lamp.** D5's glyphs tell the lamps apart
  on any background.
- **A screen reader front end.** A linear text mode suits blind
  operators, and the engine has no screen code to stand in its way. It
  is a feature, for a milestone of its own.
- **Translation.** Every text is English, and no milestone plans a
  translation.
- **An oto build without its ALSA fallback.** oto's next release adds a
  PulseAudio driver but still links its ALSA fallback through purego on
  Linux, which breaks the static build. A build tag to leave the
  fallback out is a request to the oto project, outside this
  repository; with it, `audio/output` could use oto everywhere.
- **Libraries weighed for code this repository keeps.**
  `google/renameio` exports nothing on Windows, and `natefinch/atomic`
  has had no release since 2021, so `configfile.Write` stays.
  `adrg/xdg` adds nothing to `os.UserConfigDir` and `os.UserCacheDir`.
  cobra, kong and ff would change the error and usage texts the
  optimization plan's D9 fixes. The update check needs one request,
  which go-github and the self-update libraries wrap in far more code.
  Edit distance libraries return distances, where `drill/align.go`
  needs the alignment itself. `gonum/stat` is large for a mean and a
  split, and `gopxl/beep` would wrap the same synthesis in oto, which
  needs cgo on Linux.
- **More bubbles and lipgloss components.** list, table and viewport do
  not fit menu rows that cycle materials and carry progress lines, and
  no screen scrolls. timer, stopwatch and spinner draw clocks no screen
  shows. `bubbles/progress` rounds where the results bars floor, and
  animates.
- **`testing/synctest`.** The tests replace `tick` and `Now` already,
  and the update check's timeout test uses loopback sockets, which
  synctest does not count as blocked.
- **Storage for the answer history.** Milestone 12 chooses it, leaning
  toward an embedded database: bbolt, or SQLite through a cgo-free
  driver such as `modernc.org/sqlite`. An append-only log beside
  progress.json is the other candidate. Writing the whole file after
  every answer (M8) rules out keeping the history in progress.json.
- **Saving off the update loop.** It belongs with milestone 12's
  storage.

## Part 1: Audio that stops (done)

- `audio`: `Synth.Pending`, with a test that it counts down to the last
  channel `Play` returned and drops to zero after `Stop`.
- `audio/output`: `Stream.Err`, `ErrClosed`, and `guard` with its stall
  check in `output.go`, used by both backends, with tests for a render
  that passes through, one that panics, a stream that stops taking
  samples, and each backend reporting the panic.
- `tui`: `Output`, `Config.Output`, `delay`, `checkSound`,
  `measureLatency` and `needsSound`, `Sounder.Pending`, `after` as a
  drill method with its bound, and the lost sound handling, as D1 gives
  them.
- `cmd/morse`: `train` sets `Output` to the stream; `play` gives up on a
  stopped stream.
- Tests: a stopped output ends Listen when its prompt's sound runs out,
  on a key and on resuming, and Send on an iambic and the tap paddle on a
  press, on the results screen with the notice and no answer scored, and
  the menu then shows `No audio:`; a save failure shows below the
  notice; Read, Flash and straight key Send carry on to the next prompt;
  each prompt measures the latency and a failed query keeps the last
  one; `after` delivers its message once whichever path fires first,
  with both running at once; `play` exits on a stopped stream within two
  seconds; `TestFeedbackHolds` pins the bound.
- README and PLAN.md: what a stopped output does.

## Part 2: One trainer per file (done)

- `go.mod`: `github.com/gofrs/flock` at its latest release.
- `configfile`: `Lock` and `ErrLocked` as D2 gives them, with tests for
  a held lock, a free one, a lock that cannot be taken, and the errors
  that mean no locks.
- `cmd/morse`: `train` resolves the paths, locks both files and then
  reads the settings; `reset` locks the progress file; both warn of a
  lock they cannot take. Tests hold a lock and run each, check that the
  trainer holds both files while it runs and frees them after, that a
  held settings file goes unread, that one file for both is refused, and
  that a lock that cannot be taken warns.
- The license bundle gains flock's license through `make licenses`.
- README: a second trainer on the same files refuses to start.

## Part 3: Files that fail to load (done)

- `cmd/morse/reset.go`: a reset of all progress renames the file to
  `.bak` without loading it, with the question D3 gives; the load error
  of `train` and of a mode reset gains the second line.
- `store`: `(*File).check`, called by `Load` and `Save`, which refuses a
  course its mode does not offer.
- D15's removals: `moveFlashGroups`, `Rhythm.UnmarshalJSON` and their
  tests.
- README: the rule D15 states, in place of the paragraph on files from
  older versions. PLAN.md: the rule and the backup.
- Tests: a cut-off file and a file holding `read:groups`, through
  `train`, `reset all` and a mode reset, and the trainer starting over
  after `reset all`; the hint for the default file and its quoting on
  each system; no hint for a directory, and `reset all` refusing one;
  `Save` refusing each kind of file `Load` refuses with `Load`'s error;
  `reset all` replacing an older backup and saying so; a rhythm without
  `dah_var` failing to load.

## Part 4: Unknown settings keys (done)

- `configfile.Unknown` as D4 gives it, with tests for a top-level key, a
  nested key, keys differing only by case, keys differing by an
  underscore or a dash, a name with `/` and `~`, an empty name, a file
  with none, a file `Read` refuses, and a type the v1 options cannot
  decode; the fuzz test against `DisallowUnknownFields`.
- `store.LoadSettings` returns the warnings, with an error too;
  `settingFlags.load` passes them on; `train` joins them with its lock
  warning in `Config.Notice`, or prints them when it stops before the
  menu; the first menu shows the notice, wrapped; `morse play` and `morse
  reset` print theirs.
- Tests: the warning text from `LoadSettings`, none for a file
  `SaveSettings` wrote, and a warning alongside an error; `train`'s
  notice holding both warnings and nothing on stderr, and both printed
  after the error when the settings fail; `morse reset` printing its lock
  warning; `morse play` printing the settings warning, also before a
  settings error; the first menu showing the notice, a later menu leaving
  it out, and wide warnings wrapping to the menu's width.

## Part 5: Marks beyond color (done)

- `tui/styles.go`: `lamp` and `wrongStyle` as D5 gives them.
- `tui/items.go`: a mismatched character renders in `wrongStyle`.
- `tui/calls.go`: `fieldLabel` bolds the focused field's label.
- Tests: rendered through `colorprofile.Writer` with the ASCII profile
  (a test helper, `withoutColor`, which makes `colorprofile` a direct
  requirement in `go.mod`), the lit lamp draws `█` and the dark one `░`,
  the answer row of a wrong character and of a missed one matches the
  marks expected in each column, and the callsign editor's bold label
  follows Tab. The Flash groups test finds the lamp by the row `lamp`
  draws.
- README and PLAN.md: the underline in the groups panel; PLAN.md: the
  dark lamp's shade.

## Part 6: Keying in keyer (done)

- `keyer`: `Profile` and `Keying` as D6 gives them, with tests that
  drive `Keying` with exact times for the rules M6 names: the starting
  dit, the rhythm, learning from characters and items, the clipped dah
  ratio, the learned character end and the dit each drill saves; and
  for `Profile.Validate` and its JSON. A `spaced` test helper keys text
  with set gaps, and `exact` calls it.
- `drill.Record` embeds `keyer.Profile`, and `Record.Validate` calls
  `Profile.Validate`; a test reads and writes a record with a profile
  byte for byte as before.
- `tui/send.go` calls `Keying`. The screen tests keep one case each for
  the wiring: the learned gap ends a character, a right character and a
  right word save a rhythm and a dit, a wrong character and a missed
  word save nothing, the saved dit reads the next session, and a learned
  rhythm reads a word. The glitch and saved-dit rules, and the paddle
  test's learning assertions, move to the `keyer` tests. The tap paddle
  tests check that an answer drops a press the paddle had yet to send.

## Part 7: The keying profile's home (done)

- `store`: `File.Keying`, `Clear` and `ClearAll` as D7 gives them.
  `File.Profile()` returns the profile and starts an empty one when the
  file has none, and `check` validates it for `Load` and `Save` alike.
  Tests cover each reset, a bad profile in either direction, and a file
  written before this part, which loads with no profile and saves
  without the old fields.
- `drill`: `Record` drops the profile, and the import of `keyer` goes.
- `tui`: the Send drill passes `Progress.Profile()` to `newKeyState`.
  The settings tests reset one Send material, which keeps the profile,
  and all of Send, which clears it.
- README, PLAN.md and `morse reset -h`: what each reset clears.

## Part 8: Sessions in store (done)

- `store`: `Start`, `Opens` and `Course` as D8 gives them, in
  `session.go`; `Profile` came with part 7. A `base` constant names
  `koch.LCWO` once, `Record` drops its order argument, and `Find` goes.
  `Start` adds a course's record only when the session starts, so a
  refused My calls start leaves the file as it was. Tests cover each
  material's session, a resumed record, the characters a session knows
  from its own mode's character course, the my calls list and its
  refusal on an empty list, a course with no record, and the open level
  of each material against its own mode. `File.Record` stays exported
  under D11 of the optimization plan, since the `tui` and `cmd/morse`
  tests build their progress with it.
- `tui`: `newDrill` calls `Start` and `Profile`; the menu calls `Opens`
  and `Course`.
- Milestone 11's step 11.1.3 starts Phrases in `File.Start`.

## Part 9: One prompt (done)

- `drill`: `Prompt` and `Next` as D9 gives them. `Next` picks the
  character or the item by `Material.Sequence`, and a private `nextItem`
  draws the item. An answer method of the other kind refuses the prompt.
  The tests of `NextItem` move to `Next`, and tests cover a prosign's
  meaning, a vocabulary item's meaning, the refused answer methods and
  an introduction after a prompt left unanswered.
- `tui`: `d.prompt` holds the `Prompt` and `d.sent` goes. `next` serves
  both paths, and `nextItem` goes. `promptLine` shows a character
  prompt's label and `Prompt.Meaning`, and `keyingPanel` and `itemPanel`
  read `Prompt.Meaning`, which a test pins with a meaning no list holds.
  `waitsForEnter` holds for any prompt with a meaning; only Listen and
  Send offer Q-codes and abbreviations, and both already held for them.
  `symbolLine` and `hasMeaning` go.
- Milestone 11's D14 and steps 11.1.2 and 11.1.3 name `Prompt.Meaning`
  and `next`.

## Part 10: Bounds and flags (done)

- `store`: the bounds D10 gives, beside `MinTone` and `MaxTone`.
  `Validate` and the `-volume` usage read `MaxVolume`. `tui/settings.go`
  keeps only its steps and steps within the bounds, and
  `TestSettingsSteps` pins each end of each range by its number.
- `cmd/morse/settings.go`: a generic `override` registers each flag with
  the function that sets its value, in `settingFlags.apply`, and `load`
  calls the function of each flag given. `TestEverySettingFlagApplies`
  checks that every flag but `-settings` has one, and a test runs
  `-wpm 80 -fwpm 2 -session 1000 -pause 5s`, then `-wpm 4 -session 1`,
  past the screen's ranges.
- `tui`: `TestBindingsRefuseTheDrillsOwnKeys` collects the keys a Send
  characters and a Send words prompt enable, beside `interruptKey`, and
  checks that `Validate` refuses each as reserved. It reads the
  bindings through `ownBindings`, which
  `TestOwnBindingsListsEveryBinding` holds to `drillKeyMap`'s fields, so
  a binding without help text still reaches it.

## Part 11: Small moves (done)

Each item of D11, one commit per package group:

- `tui`'s `percent` in place of `drill.Percent`, its test moving with it.
- `code.Dit`, `code.Dah` and `code.Symbol.Prosign`; `keyer` and
  `timing` take the pattern characters from `code`, and `tui`'s
  `prosign` goes.
- `tui.Config.ReleasePage`, which `train` sets from `update.PageURL`.
- A generic `clamp` on the built-in `min` and `max`, `slices.Index` in
  `stepKeyer`, `cmp.Compare` in `keyer`'s `split`, `strings.Map` in
  `content.Usable` and `utf8.RuneCountInString` for course lengths. A
  test pins the Prosigns drill's header, where a byte count differs.
- `lipgloss.Width` measures, and `lipgloss.PlaceHorizontal` pads, the
  drill header, the menu's skill column, the settings labels, the
  results labels, the timing strips, a missed Send item's pattern lines
  and the key test's event column. The menu's material column takes its
  width from the widest label by `lipgloss.Width`. A missed Send item
  names a prosign by its letters. Tests pin a short skill name's header
  and that prosign line.
- The callsign editor disables both fields' `Paste` binding and the
  contacts field's `CopySelection`, and a test checks that Ctrl+V and
  the copy key return no command.

## Part 12: The log

- `cmd/morse`: `-log` on `train` and `play`.
- `tui`, `update`: `Config.Log` and `Checker.Log`, and the records D12
  lists.
- Tests: a session through the harness writes the records D12 lists,
  and none holds the callsign or a contact.
- README: `-log` and `TEA_TRACE`.

## Part 13: Tests and builds

- `Makefile`: `make test` runs with `-race`.
- `.github/workflows/ci.yml`: the macOS and Windows test job.
- `.goreleaser.yaml`: `mod_timestamp`.
- `.github/workflows/release.yml`: `cache: false`.
- Both workflows: the actions pinned by SHA, as D13 gives them.
- `.github/dependabot.yml`, as D13 gives it.
- Check: `make ci` passes, and `GOOS=windows go vet ./...` and
  `GOOS=darwin go vet ./...` compile every test. The GitHub runs show
  the new job's result after the next push.

## Check by hand

On copies of the settings and progress files, after the part named:

- 1: during a Listen session, `systemctl --user restart pipewire-pulse`
  ends the session on the results screen with `Audio stopped:` within a
  few seconds or at the next key press, the menu shows `No audio:`, and
  Read still runs.
- 2: a second `morse` on the same files refuses with the file's name;
  `morse reset` refuses while the first runs, and works after it quits.
- 3: a progress file cut off mid-line fails with the `morse reset all`
  line; `morse reset all` keeps it as `.bak`, and train starts fresh.
  A file holding a `read:groups` course fails the same way.
- 4: a settings file holding `"updatecheck": false` shows the warning
  on the menu, and `morse play K` prints it.
- 5: with `NO_COLOR=1`, the Flash lamp shows lit and dark, and a wrong
  character in a Listen groups answer shows underlined.
- 6: Send characters and Send words read, learn and score as before on
  the straight key and the iambic paddle.
- 7: after a reset of Send characters, the straight key starts at the
  learned dit.
- 8: the menu rows and the locked notices read as before, and each
  drill starts.
- 9: every drill's prompts, introductions and meanings read as before.
- 10: the settings screen steps through the same ranges, and
  `-session 1000` still runs.
- 11: Ctrl+V in the callsign editor does nothing, the terminal's paste
  works, and each screen reads as before.
- 12: a session with `-log` writes the records D12 lists, without the
  callsign.
- 13: none.

## Do not

- Change what the drills ask or score.
- Change the progress or settings file format version.
- Write a migration of an older file.
- Change a stored value, beyond D7, whose first save drops the old
  keying fields.
- Drop a test's assertion while moving a test.
- Write the callsign or the contacts to the log.
- Add a dependency beyond `github.com/gofrs/flock`.
- Use a known station's callsign in tests or documentation.
