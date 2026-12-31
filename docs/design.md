# Design

The rules morse keeps, and the reasons the code cannot show. The
[README](../README.md) describes what morse does for a learner,
[CONTRIBUTING.md](../CONTRIBUTING.md) covers working on the code, and
[ROADMAP.md](../ROADMAP.md) holds the work ahead.

- [Constraints](#constraints)
- [Training](#training)
- [Keying](#keying)
- [Audio](#audio)
- [Database](#database)
- [Frontend](#frontend)
- [Diagnostic log](#diagnostic-log)
- [Packaging](#packaging)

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
| Groups | each character, aligned by edit distance, so one missed character leaves the rest right; each character keyed beyond the five is one more wrong answer, held against no character | the same order |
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
- Response time runs from the end of the prompt to the keypress. A replay leaves it
  running, since a character worked out over several plays is a slow one, and a
  pause starts it again. Groups, words and phrases record none, since typing trails
  the sound by the learner's copy-behind delay.
- **Time to answer.** The learner can set a limit in Listen Characters, the drill
  Koch and the US Army timed. It starts off, since no study found compares timed
  with untimed Morse practice.
  - It runs from the end of the prompt's play, as the response time does.
  - A late answer is a wrong one, under the same unlock rule and in the same course,
    so turning the limit on or off loses nothing.
  - Tab gives up in place of a replay, and a pause brings another prompt. Either
    one would otherwise give the learner more time.
  - The screen shows no countdown, which would compete with the sound.
  - The database holds a late answer as a wrong one with no character in its place.
    The progress pages cannot tell the two apart; the summary and the log can.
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
- A refused setting brings the defaults and a warning, and keeps the callsigns and
  the screen reader mode. Without the mode, a blind learner could not hear what went
  wrong.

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

## Packaging

- **One user, no password.** The install script and the Windows setup program
  install for the current user. The script refuses `sudo`, which would leave
  root's files in the learner's home.
- **Installing again is the update.** Every route replaces the program in place,
  and none touches the folder that holds `morse.db`.
- **One release.** The script ships with each release and takes the archive and
  its checksum from one tag. It runs the new program once before that replaces the
  old one.
- **The icon opens the system's own terminal,** with `Terminal=true` on Linux and an
  app that opens Terminal on macOS. The tap paddle, the default, works in every
  terminal.
- **`-hold`** keeps the window of an icon open after an error, which would close
  with morse. Terminal on macOS keeps its window by default.
- **The packages are named `morse-trainer`,** since Debian has another trainer named
  `morse`. They declare a conflict with it, and with Fedora's `bsd-games`, because
  all three hold `/usr/bin/morse`. The script stops when the package is there: its
  menu entry would hide the package's.
- **A long Path stays as it is.** NSIS cuts text at 1,024 characters, and writing a
  cut Path back would lose the rest. The setup program asks Windows for the length
  first, and above 800 characters leaves the Path alone.
- **`cmd/morse/rsrc_windows_*.syso`** give `morse.exe` its icon. Go links them by
  their names.
