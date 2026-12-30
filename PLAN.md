# Plan

A Morse code trainer for amateur radio operators, built on the Koch method.

This file holds the rules morse keeps, the reasons the code cannot show, and the
work ahead. The README describes what morse does for a learner, and
`git log PLAN.md` holds the finished milestones.

- [Constraints](#constraints)
- [Training](#training)
- [Keying](#keying)
- [Audio](#audio)
- [Database](#database)
- [Frontend](#frontend)
- [Layout](#layout)
- [Build and release](#build-and-release)
- [What comes next](#what-comes-next)
- [Open questions](#open-questions)

## Constraints

- `CGO_ENABLED=0` on every target, and one binary per platform with its assets
  embedded. Linux binaries are statically linked. macOS binaries link libSystem,
  and Windows binaries load system DLLs through `syscall`.
- The keyboard drives every screen, and every keypress in a drill goes to the
  drill.
- morse asks for no first-run setup, such as access to a device granted with
  `sudo`.
- No global keyboard hook. On Linux it needs root or the `input` group, and it
  receives the keystrokes of every window.
- `make ci` runs everything the Linux CI job runs.

## Training

- **Courses.** Each skill and material is a Koch course of its own, and answers
  in one never count toward another. Mixing them would move the 90% bar with how
  a learner splits their time.
- **Unlocking.** The next character comes at 90% over the last 50 answers at the
  level, with 8 of the last 10 answers to the newest character right. Without
  the second condition the known characters carry the newest: at level 40 it
  fills about 5 of 50 prompts, as many as the 90% lets a learner miss. The
  window carries across sessions. A session's length is a separate setting, also
  50 by default.
- **Lookalikes.** The next character also waits until each lookalike of the newest
  is right twice in a row at the level. An old character fills about one prompt
  in 40 at the late levels, so the 90% cannot tell that a new one displaced it.
  - Two characters are alike when their patterns have equal length and differ in
    one element (D and K), or when one has a run of equal elements one longer (5
    and H). This finds 25 of the 31 pairs that at least half of Rothkopf's 598
    listeners took for the same (1957).
  - A character the learner answers for the newest, or the newest for it, counts
    as a lookalike for the rest of the level.
  - Simulated learners who are right 90% of the time finish the course in 2,096
    answers with this rule, and in 2,075 without it.
- **Speed.** Character speed stays fixed, 20 WPM by default. Farnsworth spacing
  follows the ARRL formula (KE3Z).
- **Flash** runs at the speeds signal lamps and beacons use: 4 to 15 WPM, and 8 by
  default. It does not follow the character speed, which is set for the ear.
- **The lamp** covers 36 cells, and 12 in the compact layout. WCAG 2.3.1 lets a
  light flash at any rate while it covers under 2.8% of the screen, 53 cells of
  80 by 24 and 13 of 40 by 12. At 8 WPM or slower it also keeps to three flashes
  in any second. A test holds both.
- **Each sending** starts after 0.4 seconds of the dark lamp. The learner sees the
  first mark begin, and a sending cut short stands apart from the next.
- **The lamp's color** is a warm white, as IMO asks of ships' signal lamps
  (MSC.95(72)). It carries no meaning, so it has no setting. Red stays out: WCAG
  counts saturated red flashes separately.
- **Prompts.** A draw weighs each character by its errors and response time over
  its last 10 answers. The newest takes about one draw in five until it has its
  8 right answers, and its lookalikes split three in ten until each has its two.
  A character the session has not asked for weighs three times as much, so 50
  answers at the last level leave out fewer of the 41.
- **Introductions.** A course introduces a character before asking for it, unless
  the same skill's character course already has.
- **Order.** `koch.Order` is the only order. A saved level moves into the range
  its course has now.

| material | scored by | course |
|---|---|---|
| Characters | the character | 41 characters, from K and M |
| Groups | each character, aligned by edit distance, so one missed character leaves the rest right | the same order |
| Words | the whole word | the letters, from level 8; each later level takes the next letter that ten words hold, and Z and Q, which too few words hold, come last |
| Callsigns | the whole callsign | letters, digits and `/`, from level 21, the first with a digit |
| My calls | the whole callsign | no levels; open from the first day |
| Prosigns | the prosign | eleven, in an order of their own; open from the start |
| Q-codes, Abbreviations | the whole item | from the first level that spells ten items; each later level completes another item |
| Phrases | each word | from level 26, the first that draws ten templates |

A material opens once the same skill's character course has unlocked every
character of its first lesson. Phrases open at character level 32. A course that
holds an answer stays open.

- An answer is right when it sends the prompt's code, so `+` answers AR.
- Response time runs from the end of the prompt to the keypress. Groups,
  words and phrases record none, since typing trails the sound by the learner's
  copy-behind delay.
- Typed spaces and keyed word gaps in a phrase score nothing.

## Keying

- **Terminals.** Straight and iambic keys need key release events. morse checks
  at run time and uses the tap paddle, the default, where none arrive.
  Bubble Tea reads the Windows console in a mode that drops key-up records, so
  releases there depend on the kitty protocol too. For conhost, win32-input-mode
  (`CSI ? 9001 h`) would deliver them; that needs testing on Windows.
- **Tabs.** Bubble Tea moves the cursor with tab characters unless the terminal
  expands them, and iTerm2 shows a question mark beside text drawn over one. So
  `cmd/morse` sets TAB3 on Linux and macOS while the program runs.
- **Drills** learn the learner's dit and rhythm for each keyer, and read by them.
  A character ends after the silence the rhythm gives, never under three dits. A
  mark is a dah from the square root of the learned dah length, counted in dits:
  about 1.7 dits for a dah of 3.
- **Free keying** learns nothing and reads by the standard proportions, so the
  text shows what another operator would hear. On a straight key it takes the
  speed from the last 12 marks together: an estimate that moves a mark at a time
  never recovers when a learner doubles their speed.
- **The Send speed** serves every keyer and what Send plays. A paddle's circuit, a
  remapping program and the sound's delay can need a slower speed than the ear. It
  follows the character speed until the learner sets it, since practice at a
  slower speed may have to be unlearned. A straight key follows the learner's hand.
- **Paddles** run on the synthesizer's sample clock, so element lengths are exact.

| input source | release events |
|---|---|
| Windows Terminal | through the kitty protocol query, from 1.25 |
| conhost | only through the kitty protocol query; untested |
| kitty keyboard protocol terminals: kitty, foot, Ghostty, Alacritty, iTerm2 | yes |
| WezTerm | with `enable_kitty_keyboard = true` in its configuration |
| VTE terminals (GNOME Terminal, Terminator, Tilix), Konsole, macOS Terminal.app | no |

## Audio

| platform | backend | linkage |
|---|---|---|
| Linux | `github.com/jfreymuth/pulse`: the PulseAudio native protocol in pure Go; PipeWire serves it through pipewire-pulse | static |
| Windows | `github.com/ebitengine/oto/v3`: WASAPI through `syscall` | system DLLs |
| macOS | `github.com/ebitengine/oto/v3`: AudioToolbox through purego | libSystem |

- oto stays out of Linux builds. Its ALSA fallback loads libasound through
  purego, which makes the binary dynamically linked even with `CGO_ENABLED=0`.
- One stream stays open for the whole run. Opening one per prompt clips the first
  element.
- A stream has stopped once the server closes it, or after three seconds in which
  it takes no samples. Listen and paddle Send then end with the error, and the
  other drills go on without sound.
- morse checks the sound every two seconds. With none, it opens a stream from a
  command, since a sound server that hangs takes up to three seconds to fail. A
  stream counts as open once it takes samples.
- On macOS and Windows oto recovers from a changed or restarted device by itself.
  It allows one context per process, so once that fails, only a restart of morse
  brings the sound back.
- The stream recovers a panic in the render function, which would otherwise end
  the program with the terminal in raw mode.
- Target: 30 ms or less from key press to sidetone. Measured on Linux with
  PipeWire: 16.2 ms to the server's mix, and 2.7 ms more in the sink.

## Database

- `morse.db` holds progress, every answer, settings and the last update check.
  `schema.sql` describes the tables. Statistics are queries over the answers.
- Each answer saves in one transaction. The write-ahead log keeps a typical save
  under 1 ms on the update loop. A crash loses no saved answer, and a power
  failure can lose the newest.
- Before v1 a build reads only its own format and migrates nothing. From v1, a
  numbered list of SQL migrations, run in one transaction from the file's
  `user_version`, will bring an older database up to date.
- The SQL is written by hand, through `database/sql`. A port to GORM passed the
  same tests and came out no shorter: 1,070 lines against 1,040. GORM's automatic
  migration renames no column and changes no existing check, and reports no
  error.
- `morse reset all` clears a database it can read and keeps the settings. It
  renames a file it cannot read to `.bak`, since a mistyped `-data` can name
  another program's file.
- `train` and `reset` hold an advisory lock on a `.lock` file. `play` takes none
  and opens the database read-only. Where locks fail, morse warns and goes on.
- A refused setting brings the defaults and a warning, and keeps the callsigns.

## Frontend

The frontend is a TUI on Bubble Tea v2. Its screens fit 40 by 12,
and none relies on color alone. A graphical one would need cgo or system
libraries on Linux, so it waits on a change to the static-binary constraint. The
drill engine, keyers and store hold no frontend code.

- **Colors.** The learner picks a mode: standard, one for red-green and one for
  blue-yellow color blindness, or the terminal's own 16 colors. The first
  three each have a set for dark backgrounds and one for light. In the last, the
  terminal's theme decides.
  - Each color of text in the first three reaches the 4.5:1 that WCAG 2 asks for
    on common backgrounds of its kind, in true color and in 256 colors. Right,
    wrong and headings turn into three different colors where a terminal has 16.
    Tests hold both. A background between dark and light can fall short on either
    set.
  - For the learners a mode serves, DaltonLens simulations keep right and wrong
    at least 50 apart and headings and hints at least 15 (CIEDE2000). Measure again
    before changing a color.
  - System color filters shift the whole screen, and a terminal program cannot
    tell that one is on, so the mode is the learner's choice.
- **The terminal's background** picks the dark or the light set. The menu asks
  for it each time it opens, since Bubble Tea passes on no later change. A
  terminal that gives no answer gets the dark set.
- **Two layouts.** A window of 80 by 24 or more gets the full layout, and a smaller
  one the compact layout. Its smallest window, 40 by 12, is 80 by 24 with the text
  at twice the size, the growth WCAG 2 asks for. The terminal sets the text size.
  - The progress pages are charts and tables that need the full layout. A smaller
    window shows a summary and the size they need.
  - Under 40 by 12 a notice takes the screen's place, and a drill pauses.
  - Tests check each screen in its states at 40 by 12, 60 by 20, 79 by 24 and 80
    by 23.
- **The cursor** is on the selected row of a list, or in a text field, so that a
  screen magnifier follows it. Drills and results hide it.
- **The screen reader mode** writes lines and draws nothing. The learner's own
  screen reader speaks them, so the voice, the language and a braille display stay
  theirs.
  - The lines come from the same screens. `Config.Say` takes a line, as
    `Config.Log` takes a record, and each message writes one at most. The drill's
    states, timing and saving stay in one place.
  - Bubble Tea runs without its renderer. A line goes out whole, as a line break
    followed by the text, with the cursor left at its end. Orca speaks that form
    once and complete, misses a line that ends with its break, and repeats parts of
    one that the renderer updates in place. The terminal setup that Bubble Tea does
    along with its renderer is in `withRawInput`.
  - Morse and speech never play together. morse cannot tell when the speech ends, so
    no sound starts by itself after a line, and a prompt still sounding stops before
    one. A right Listen answer says nothing, so the next prompt can follow it. The
    settings play their samples on Enter.
  - Orca names some keys as they are pressed, "return" for Enter, and by default it
    does. Morse waits until `nameLead` after such a press. Of the characters typed in
    a terminal, Orca names Space alone, so a prompt that follows any other starts at
    once. The hiss starts with the wait and ends with the Morse.
  - A letter speaks with its spelling word, since B, D, E, G, P and T sound alike.
    Punctuation speaks as words, since a screen reader can be set to skip it.
  - Send records no response times, since the prompt takes as long as the learner's
    speech rate makes it.
  - morse does not look for a running screen reader. Each system has its own way to
    ask, and a wrong guess would take the screens from a learner who sees them.

## Diagnostic log

`-log FILE` on `train` writes text records through `log/slog`. A nil `diag.Log`
writes nothing, so the screens record without asking whether a log is open.

- The file opens before the lock and the database, so it holds a start that
  fails. `Open` refuses a file that holds something other than a log, since a
  mistyped path could name the database.
- The audio goroutine writes no records. `diag.Paddle` notes each press and each
  element under the kind of short lock the keyer itself takes, into space it set
  aside at the start, and the update loop writes them out. `diag.Meter` counts
  render calls on atomics.
- The cause of a wrong paddle character comes from running the keyer again on the
  recorded presses. `keyer` means that choosing each element on time gives the
  character asked for, `delay` that moving each press earlier by the sound delay
  does, and `hands` that neither does.
- Key travel through the keyboard, the system and the terminal counts under
  `hands`, since nothing reports it. One verdict proves little, so the summary
  counts many.
- A paddle's circuit can round its times, which the verdict cannot see. At the
  end of a session `diag.Step` looks for a step of 20 to 70 ms that the gaps
  between presses and releases keep to. In simulation, hands that scatter by
  10 ms or more around the beat set it off in under 1% of sessions.
- My calls prompts, and phrases that hold a callsign from the settings, log no
  text and no keys. Free keying logs every key, which `SUPPORT.md` says.
- `App.Update` and `App.View` log a panic and pass it on to Bubble Tea, which
  restores the terminal. A panic in a Bubble Tea command reaches the terminal
  alone.
- The update check and the delay query log the errors they keep off the screen,
  where a learner could do nothing about them.

## Layout

```
cmd/morse/                  entry point and subcommands
internal/code/              character table, prosigns, text to elements, patterns to characters
internal/timing/            PARIS and Farnsworth timing, element timelines
internal/timing/timingtest/ test helpers for code that uses timing
internal/window/            window of the newest values of a stream
internal/enum/              parsing and listing names chosen from a list
internal/koch/              course order, level, promotion rule
internal/koch/kochtest/     test helpers for code that uses koch
internal/drill/             drill engine: prompt selection, scoring, response time, item alignment
internal/content/           word, Q-code, abbreviation and phrase lists; callsign generator, rules and call list
internal/keyer/             decoder, iambic and tap keyers, Send keying and learning
internal/audio/             synthesizer: the tone and the hiss under it
internal/audio/output/      platform output: pulse on Linux, oto on Windows and macOS
internal/diag/              diagnostic log, sound call times, and the cause of a misread paddle character
internal/store/             the database and its lock; starts sessions, says when a course opens
internal/store/storetest/   test helpers for code that uses store
internal/stats/             practice totals, course summaries, trends and character records
internal/update/            update check against GitHub's latest release
internal/tui/               terminal frontend
internal/testutil/          test setup several packages' tests share
docs/                       the README's recordings
docs/demo/                  the recordings' tapes, and the program that writes their database
```

The drill engine, decoder, keyers and statistics take times as input and never
read the clock, so tests drive them with exact times.

### Inside a package

Each file holds one concern, named in the package's own words: a screen, a
type with its methods, a feature, or a family of functions with one job. A
small concern joins the concern it serves, and no file collects leftovers
under a name such as `util`, `helpers`, `misc`, `common`, `types` or
`constants`. `<package>.go` holds the package comment and the package's
entry point.

Every source file follows one outline:

1. Constants and variables.
2. Types with neither methods nor a constructor: enumerations with their
   constants, messages, interfaces, and plain data such as a menu row.
3. The main type, the one the file's concern centers on, with its
   constructor and methods.
4. Methods of a type declared in another file, as `items.go` and `send.go`
   hold `drillScreen` methods.
5. Other types, each with its constructor and methods.
6. Free functions, the exported ones before the unexported.

A type's exported methods come first, in the order a caller uses them
(`Init`, `Update`, `View`). A screen's methods follow with `init`, then
`update` and the methods it leads to, then `view` and the methods it leads
to, and last the methods that several others call. A method or function
sits below the first one that calls it, and a helper with one caller sits
close under it. Files carry no section banner comments.

`x_test.go` holds the tests of `x.go`, in the order of the code they test.
`<package>_test.go` also holds the tests that run a whole session, which
cross every file. A helper that one test file uses sits in that file, and
one that several use goes to `harness_test.go`. A test file puts its
helpers above its tests: constants, variables, types, then functions.

A renamed file lands in a commit of its own, with no other change, so git
detects the rename and `git log --follow` traces the file through it.

### Tests across packages

- A test checks its own package. It takes expected values from its own
  inputs, or from what its package's code receives from a dependency, such
  as a prompt or a keying's deadline. The dependency's own tests cover the
  dependency's rules.
- A test gets a dependency's value the way its package's code does, when
  that path is short: `tui`'s tests get a paddle from a `keyer.Keying`, and
  a keyed item from `Keying.Item`.
- Setup that several packages' tests share sits beside the package whose
  values it builds, in a `<package>test` package that uses only exported
  names, as `net/http/httptest` sits beside `net/http`. `testutil` holds
  the shared setup that imports no package of this module.
- The tests also run on macOS and Windows. A test takes the user config
  directory from `testutil.ConfigDir`, which sets it on each system, and makes
  links with `testutil.Symlink`, which skips where Windows refuses them.
- A test imports the module packages its package's code imports, their
  `<package>test` packages, and `testutil`. A test may also import `koch`
  to check its package's lists or fixtures against the course order.

A package exports the names other packages' code uses. A name that only
other packages' tests use stays exported when those tests cannot build or
check a value without it:

| case | example |
|---|---|
| the only constructor of a type whose zero value is invalid | `koch.NewStanding`, `store.NewProgress` |
| a parameter of a rule that tests need to build a state at the rule's edge | `koch.Window` |
| the type of an exported field, or a value such a field holds | `keyer.Rhythm`, `keyer.Mark`, `keyer.IambicB`, `store.Materials` |
| an error that another package's tests return or match with `errors.Is` | `timing.ErrSpeed`, `output.ErrClosed` |

### Words

| word | means | in code |
|---|---|---|
| skill | Listen, Read, Flash or Send | `drill.Skill` |
| course | a skill and a material, which the learner works through by the Koch method | `drill.Course` |
| standing | where a course stands in its order: the order, how many of its characters are unlocked, and the answers since the last unlock | `koch.Standing` |
| sitting | one run of a course, as the database keeps it: when it began, its speeds, its noise level and its keyer | `store.Sitting`, the `sitting` table |
| record | a course's saved state: its standing and the statistics of its characters | `drill.Record` |
| progress | the learner's saved training state, for one course or for all: one course's progress is its record, and all progress is every course and the Send keying profile | `drill.Record` for one course; `store.Progress`, the course tables of `morse.db` for all; `morse reset` clears either |

## Build and release

`make help` lists the targets, and the Makefile pins each tool's version.
`make ci` runs the format check, tests with the race detector (which needs a C
compiler), lint for all three systems, govulncheck, a check that Linux links no
purego, the GoReleaser check and the six release binaries.

| workflow | runs on | does |
|---|---|---|
| `ci.yml` | every branch push and pull request | `make ci` on Linux |
| `platforms.yml` | a branch push or pull request that changes Go code, the modules, `cmd/`, `internal/`, `.gitattributes` or the workflow, and every release | `go test ./...` on macOS (Intel) and Windows |
| `release.yml` | a pushed tag that starts with `v` | `platforms.yml`, then `make verify release-check` and `make release` on Linux |

- GitHub compares a push with the one before it, so a push that changes only
  documents after a failed `platforms.yml` run starts no new one. The release
  repeats the tests.
- The macOS tests run on Intel, since jobs for GitHub's Apple silicon runners
  timed out waiting for a machine. They can move to `macos-latest` when those
  free up.
- The workflows name each action by commit. Dependabot asks monthly for updates
  to the actions and the Go modules. The Makefile's tool versions change by hand.
- Archive names hold no version, so the README links to the latest release's
  files.
- Two builds of a commit with the same Go give identical archives. The workflow
  attests them.
- Each archive holds the licenses of every module its binary links and of Go
  itself, as the MIT, BSD and Apache licenses require for binary copies. The
  modules differ by platform, so each has its own `make licenses`.

## What comes next

- **The screen reader mode with other readers.** Orca 46.1 in GNOME Terminal speaks
  the lines of every screen whole, and a key press stops it within a line. NVDA,
  Narrator, VoiceOver and braille displays are untested.
  - Pressing Enter while a long line is spoken should stop the speech in each of
    them. With NVDA's audio ducking on, the Morse should stay loud enough to copy.
  - Orca speaks "space" for each press of Space, the straight key's default.
  - By its log, Orca sends a braille display the terminal's last row alone, so a line
    that wraps, such as a missed phrase or a session's results, loses its start.
  - `orca -u DIR --debug-file FILE` records what Orca speaks and would show in
    braille, with its settings kept out of the way. It turns on GNOME's
    `toolkit-accessibility` and leaves it on. `gnome-shell --headless` on a message
    bus of its own keeps the test off the desktop, and Mutter's `RemoteDesktop`
    interface presses the keys.
- **Milestone 15, easy installation, tabled.** Install scripts, Linux packages,
  a Windows setup program and the Microsoft Store, at no cost.
  [docs/plans/milestone-15.md](docs/plans/milestone-15.md) holds the plan.
- **Milestone 18, keying as a library, tabled** until a program needs it. The
  character table, the timing, the keyers and the synthesizer become packages
  that other Go programs can import, from this repository.
  [docs/plans/milestone-18.md](docs/plans/milestone-18.md) holds the plan.

If users ask:

- **More ways to connect a paddle.** A remapping program covers
  paddles that act as a mouse or send Ctrl. None of these may need a setup
  step with `sudo`:
  - Mouse buttons and the Ctrl keys as dit and dah. Mouse releases should reach
    morse in GNOME Terminal too, while the pointer is over its window. Ctrl
    keys need the kitty protocol's report-all-keys mode.
  - MIDI adapters, read directly, for iambic keying in any terminal.
  - Serial port control lines, given a cgo-free serial library on all three
    platforms. Ubuntu opens serial ports only to the `dialout` group, so this
    route fails the rule there.
- **A pure Go ALSA backend, if users ask.** oto v3.6.0-alpha.1 adds a
  PulseAudio driver but still links its ALSA fallback through purego on
  Linux, which breaks the static build, and has no build tag that leaves the
  fallback out. With such a tag `audio/output` could use oto everywhere.
- **Sound on Linux without a sound server.** oto v3.6.0-alpha.1 still links
  ALSA through purego there. With a build tag that leaves it out, or a backend of
  morse's own over kernel ioctls, the binary stays static.
- **More statistics.** The straight key's speed over time, which needs new
  columns; one character's record across a skill's courses; and an export for a
  spreadsheet.
- **Practice past the last character.** Nothing changes once a course is
  complete. Steps up in speed, words copied in the head and typed after they end,
  and the learner's own text are the candidates.
- **More noise.** Fading, static crashes and other stations' Morse.
- **Sound after sleep on Windows.** Nobody has checked it. morse's clock may run
  through sleep there, so the wake would look like a stopped stream, and morse
  would open another.

## Open questions

Learners' sessions settle these:

- Whether the color modes help color-blind learners, whom a simulation cannot
  replace.
- Whether learners who enlarge the text miss the grid of characters in the drills,
  or need a compact form of the progress pages.
- Whether the spelling words help blind learners or slow them, whether silence is
  enough after a right Listen answer, and whether Send should offer its prompts as
  Morse.
- Whether the unlock rule suits real learners: the 90%, the 50 answers, and 8 of
  10 for the newest character.
- Whether two right answers in a row show that a learner tells a lookalike from
  the newest character. A simulated learner who guesses between D and K
  still passes, after a median of 235 answers and with K asked 26 times. No study
  found tests this kind of practice on sounds.
- Whether learners reach 90% on whole words, callsigns and phrases. For callsigns
  that takes about 98% of characters.
- Whether two or three sessions for a character suit the later levels of Phrases.
- Whether real keying stays within the rhythms the decoder was tested on. A
  learner who reports a misread sends a `morse -log` file, kept outside the
  repository.
- Whether the learned gap between characters settles at the same length from Send
  phrases as from Send words.
- Whether learners copy at 100% noise what they copy without it.
- Whether a minute is the right most time before an answer to count as practice.
- Whether learners find free keying at the end of the Send row.
- Whether render calls on Windows and macOS are long enough to blur paddle
  times. The `sound` records of a log from each show their size and the wait
  between them.
- Whether mode B should overlook a dit paddle let go early in the dah. Logs from a
  paddle with `step=0` would show it: many `F` for `U`, with `dit_up` a few
  milliseconds past the start of the dah.
