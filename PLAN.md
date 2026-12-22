# Plan

A Morse code trainer for amateur radio operators, built on the Koch method.
Each platform gets one Go binary, built with `CGO_ENABLED=0`, with every asset
embedded.

Status: milestones 0 through 12 are done. Milestones 0 through 4 make up the
proof of concept, released as v0.1.0,
and v0.2.0 adds milestones 5 through 7. Milestone 5 adds group copy, milestone
6 the menu's choice of material, milestone 7 a course per material, milestone
8 words and callsigns for Listen and Send, and groups for Send, milestone 9
the learner's own callsigns, milestone 10 prosigns, Q-codes, abbreviations and
Flash groups, milestone 11 noise in Listen, and milestone 12 QSO phrases for
Listen and Send.

## Constraints

- `CGO_ENABLED=0` on every target. Linux binaries are statically linked: no ELF
  interpreter and no `DT_NEEDED` entries. macOS binaries link libSystem, as
  every macOS binary does. Windows binaries load system DLLs through `syscall`.
- Assets ship inside the binary through `embed`.
- The keyboard drives every screen. No screen requires a mouse, and no screen
  has a text field that needs focus before it accepts input.
- `make` runs local CI, and the GitHub workflow calls the same targets.

## Training model

Four modes share one content source:

| mode | prompt | answer |
|---|---|---|
| listen | the program plays a character | the learner presses its key |
| read | the program shows the character's code | the learner presses its key |
| flash | the program blinks the character's code as light | the learner presses its key |
| send | the program shows a character | the learner keys it in Morse |

Each mode keeps its own courses: reading a pattern on the screen and
recognizing a lamp's flashes are separate skills, as copying and sending
are. The lit lamp draws full blocks and the dark lamp a light
shade, so the two differ without color.

Group copy (milestone 5) plays five-character groups by ear.

### Materials

Each skill plays one of several materials, chosen on the menu (milestone 6),
and each material in a skill is a Koch course of its own (milestone 7). A
material's course follows the Koch order with the 90% rule over 50 answers:
at level N it uses only the first N characters of the order. Answers in one
material never count toward another. Copying a stream of groups tests more
than recognizing one character at a time, and a word is copied or missed
whole, so mixing their answers into one window would move the 90% bar with
how a learner splits their time. A learner who finishes the character
course and then opens groups starts groups at K and M, not at 41 possible
characters.

A material's course introduces each new character as its skill does, except
a character that the same skill's character course has already introduced.

Words and callsigns follow the same model, each over the characters its
items use: the words course over the 26 letters in Koch order, the callsigns
course over the letters, the digits and `/`. Each starts at the first level
with enough items to drill: words at level 8 (KMURESNA), callsigns at level
21, the first with a digit. A material opens on the menu once the same
skill's character course has unlocked every character of its first lesson,
words at level 8 and callsigns at level 24, so its first lesson holds only
characters the learner has met one at a time. A course that holds an answer
stays open after a reset of the character course. A word or a callsign is one
answer, right only when copied exactly.

My calls drills the callsigns the learner enters in the settings, on Listen
and Send, outside the Koch progression. Its course's order holds the
characters those callsigns use, all unlocked, so it opens from the first day
and unlocks nothing. Each character comes in just before the first callsign
that uses it, unless the same skill's character course or an earlier My
calls session has answers for it. With two or more contacts, the own
callsign takes about a third of the prompts.

Prosigns, on Listen and Send, keep a course of their own over eleven
prosigns, open from the start: AR, SK, KN, BT, BK, AS, SN, CL, HH, CT, SOS,
the prosigns of an ordinary contact first. One prosign is one answer, as one
character is. Listen takes a prosign's letters typed, and Send takes it keyed
as one character.

Q-codes and abbreviations follow the words model on Listen and Send, each
over the characters its list uses: 20 Q-codes over 18 characters, and 47
abbreviations over 28. Each starts at the first level that spells ten of its
items, Q-codes at level 15 and abbreviations at level 10, and opens on the
menu at character level 26 and 10. Past the start level, each level takes
the earliest character left in the Koch order that completes an item, so a
new character arrives with an item that asks it, and a favored character
that no item at the level holds comes alone. Each item carries its meaning,
which the Send prompt and the feedback in both skills show; Listen feedback
for both waits for Enter.

Phrases plays the lines of a contact: 30 templates of two to six words, each
with its meaning, with slots for callsigns, reports, names, places, power,
antennas and weather. One word is one answer: it is right when each of its
characters matches and no extra character follows one of them. Typed spaces
and keyed word gaps score nothing, and the learned rhythm takes nothing from a
word gap. A typed word that spells a prosign, such as AR, reads as the
prosign, or as its letters when those match the phrase with fewer mistakes, as
`C AR L` does for CARL. While the learner keys a phrase, Send shows a word
break where a gap reaches √(7/3), about 1.5, times their learned gap between
characters. The course covers the 42 characters the phrases use, four
prosigns among them. It starts at level 26, the first at which ten templates
draw, and opens at character level 32; each later level takes the earliest
character left that lets another template draw. The learner's callsign signs
the phrases once the course has all its characters, where the phrase then
fits 32 columns, and generated callsigns fill the other callsign slots. A new
character gets no introduction when the skill's character course or its
prosigns course has answers for it.

Flash offers Groups as well as Characters. The lamp keys the five characters
as one timeline, the learner types them as in Listen groups, and Tab flashes
them again. Flash groups keep the `flash:groups` course. A missed group
plays nothing and stays up for the group's length, the 0.4 s gap Listen
leaves before a replay, and the pause after a correct answer.

Content sources, in build order: Koch characters, five-character groups,
words and callsigns (milestone 8), the learner's own callsigns (milestone
9), then prosigns, Q-codes and abbreviations (milestone 10), then QSO
phrases (milestone 12).

### Koch progression

- The course starts with K and M. It adds one character once accuracy over the
  last 50 answers at the current level reaches 90% and at least 8 of the last
  10 answers to the newest character are right. Without the second condition,
  the characters already known can carry the newest: at level 40 it fills
  about 5 of 50 prompts, as many as the first condition lets a learner miss.
  The window carries across sessions. Each skill keeps its own course:
  listening, reading and sending are separate skills. Within a skill, each
  material keeps its own course (see Materials).
- Character speed stays fixed (default 20 WPM). Farnsworth spacing lowers the
  effective speed when the learner sets one.
- The default order is `koch.Order`:
  `K M U R E S N A P T L W I . J Z = F O Y , V G 5 / Q 9 2 H 3 8 B ? 4 7 C 1 D 6 0 X`.
  Each course's order comes from the code, and a saved level moves into the
  range its course has now. The program offers no way to choose another order
  yet.
- The prosigns course has an order of its own (see Materials). Each prosign
  has a rune of its own in the Unicode private use area, AR at U+E000
  through SOS at U+E00A in alphabetical order, which course orders and
  statistics hold, and screens show it as its letters. A prosign and `=`,
  which sends BT, show their meaning on their introduction, the Send prompt
  and the feedback, and their feedback waits for Enter.
- Prompt selection weights each learned character by the error rate and the
  mean response time of its last 10 answers in the course. The newest
  character takes about one draw in five or more until it has its 8 right
  answers, so 50 answers ask it about 10 times. No character comes up three
  times in a row.
- A drill introduces each newly unlocked character, and each unlocked
  character with no answers yet, before asking for it: listen mode plays it
  three times, the read modes show its pattern, and the send drill shows its
  pattern and plays it once.

### Timing

- PARIS standard: a dit lasts 1200/WPM milliseconds. A dah lasts 3 dits, the
  gap inside a character 1, the gap between characters 3, the gap between
  words 7.
- Farnsworth spacing follows the ARRL formula (KE3Z). For character speed `c`
  and effective speed `s`, the added delay per word is
  `ta = (60c - 37.2s) / (s * c)` seconds. The character gap becomes `3ta/19`
  and the word gap `7ta/19`.

## Interaction model

- One keypress on the mode menu starts a drill. The first prompt follows a
  0.8 s get-ready pause, and each answer schedules the next prompt after a
  configurable pause. The drill has no play button.
- The drill accepts an answer from the prompt's first element onward. An answer
  given before the prompt finishes counts, with a response time of 1 ms.
- Every keypress during a drill goes to the drill. Controls sit on keys that
  are never answers: Esc pauses, Tab replays the prompt. While paused, Enter
  resumes, playing a paused prompt or introduction again, and Esc ends the
  session on its results screen. Group copy
  (milestone 5) adds Enter or Space to submit and Backspace to correct, and
  word copy (milestone 8) uses the same keys. In a phrase Space types a space,
  and Enter alone submits.
- After a wrong answer the screen shows the correct character. Listen mode then
  plays the expected code followed by the code of the key pressed, so the
  learner hears both; the read modes show both patterns. Letters typed for a
  prosign that spell none have no code, so only the expected code plays.
- An answer is right when it sends the prompt's code, so `+` answers AR. A
  Listen prosign takes its letters typed, and the answer goes in once they
  spell a prosign's name or a key with a Morse code continues no name; its
  response time runs to the first key. A keyed pattern reads as a character
  of the course's order first, locked or not, then as any character.
- Response time runs from the end of the prompt's last element to the keypress.
- The drill screen shows the active character set as a grid, in rows of up
  to 78 columns so it fits 80. The answered character lights its cell.
- A course's progress line lists as many of its newest characters as fit 19
  columns (ten single characters, or six prosigns), so it fits 80 columns
  under a menu row. The results screen sets its character bars in up to three
  columns of 14 and its unlocks on one line, so a session over all 42
  characters of the phrases course fits 80 by 24; a failed save adds a line.
- The drill panel holds 42 columns and nine lines inside its border and
  padding, so it keeps its size through every phase, and a pattern too long
  for it draws narrower.
- Reading mode has two presentations: the static pattern (`-.-`), and a timed
  flash that lights a block for each element at the set speed.
- The send drill ends a character after the silence the learned rhythm gives,
  never under three dits, scores the decoded character, and times the
  response from the prompt to the first key press. Its feedback draws the
  character's code above what was sent, on one time scale. For a straight key
  it adds the speed the keyed dits imply, the dah to dit ratio, and each gap
  in dits. A wrong answer plays the code.

## Keying input

| keyer | keys | needs key release |
|---|---|---|
| straight key | one key; press length decides dit or dah, and a silence ends the character | yes |
| iambic paddle | one key for dit, one for dah; Iambic A and B with element memory | yes |
| tap paddle | one key per element; each press queues one element and the keyer sends it at the set speed | no |

The straight key decoder tracks the learner's dit length with a moving average,
so it follows the learner's speed as it changes. A mark of √dah dits or more is
a dah, where dah is the length the rhythm has learned for the learner's dahs,
in dits, and 3 before it learns one. The decoder ends a character after the
silence the rhythm gives, never under three dits, since the send drill asks
for one character at a time. A paddle's elements keep the kind the keyer sent.

The database keeps the estimate apart from any course. Send characters saves
it after each answer, the other Send materials move it part of the way toward
each right item's dit, and the next Send session reads the straight key from
it. With no saved estimate the session starts from the character speed, so a
learner who keys slower than that has the first marks read against a short
dit. The Send characters course opens with K and M, which both start with a
dah: a slow dah still reads as a dah against a short dit, and moves the
estimate toward the learner's speed.

Release events by input source:

| input source | release events |
|---|---|
| Windows Terminal, conhost | only through the kitty protocol query; see below |
| kitty keyboard protocol terminals: kitty, foot, Ghostty, WezTerm, Alacritty, iTerm2 | yes |
| VTE terminals (GNOME Terminal, Terminator, Tilix), Konsole, macOS Terminal.app | no |

Terminal support changes between releases, so the program checks at runtime.
Bubble Tea v2 requests the kitty protocol and reports the result through
`KeyboardEnhancementsMsg`; the app also counts any release event it receives as
support. The menu's Send row names the keyer and its keys; the settings
screen chooses the keyer. Without release events the drill uses the tap paddle
in place of the chosen keyer, the menu says straight key and iambic need
release events the terminal has not sent, and the saved choice stays for the
next terminal that sends them. `morse keytest` prints each event the
terminal delivers, with its time.

Bubble Tea v2.4.1 reads the Windows console in virtual terminal input mode,
which passes key-down characters and drops key-up records. A Windows terminal
therefore sends releases only if it answers the kitty protocol query. Asking
Windows Terminal for its win32-input-mode (`CSI ? 9001 h`) would deliver key-up
records that Bubble Tea's decoder already parses; that needs testing on
Windows.

Defaults: Space for the straight key, `[` for dit and `]` for dah. The
settings screen rebinds them from the next key pressed, and the flags
`-keyer`, `-straight-key`, `-dit-key` and `-dah-key` override them for one
run, using Bubble Tea key names. A held key repeats: the drill ignores presses
the kitty protocol marks as repeats, and a second press without a release in
between where releases arrive.

The straight key sets the synthesizer's live key state. A paddle keyer runs on
the synthesizer's sample clock: the synthesizer asks it for the next element
on the sample where the previous element's space ends, so element lengths are
exact whatever the key event timing. While idle, the keyer is asked once per
render block. The keyer reports each element it starts to the drill. The
decoder keeps each element as sent and ends characters at the set speed.

The program uses no global keyboard hook. On Linux a hook reads evdev, which
requires root or membership in the `input` group. Under `sudo` the process
loses `XDG_RUNTIME_DIR` and cannot find the user's PulseAudio socket, and the
hook receives keystrokes from every window.

USB paddle adapters appear as keyboards, so their keys bind like any other.
Adapters that send bare modifier keys, such as left and right Ctrl, need the
kitty protocol's report-all-keys mode, which the program does not request.

## Audio

- One output stream opens at startup and stays open. A stream opened per prompt
  adds startup delay that clips the first element.
- The stream reports whether it has stopped without asking the sound
  server, so the trainer checks it on every message. A stream has stopped
  once the server closes it, as when the server restarts, or once it has
  asked for no samples for three seconds, as when PulseAudio drops it
  because its sink went away. The trainer then stops the synthesizer and
  drops the sound: Listen and paddle Send end on the results screen with
  the error, and Read, Flash and the straight key carry on silently. Each
  wait on a timeline also ends at a deadline: the time the scheduled
  sound, the output latency and any pause after it take, plus one second.
  A stream that stops mid-timeline therefore still sends a message that
  finds it stopped. Before each Listen and Send prompt the trainer asks the
  server for the output latency, and keeps the last answer when a query
  fails.
- A panic in the render function would end the program from the backend's
  goroutine with the terminal still in raw mode. The stream recovers it,
  plays silence from then on, and reports the panic as the error that
  stopped it.
- The synthesizer renders a 48 kHz mono sine from a phase accumulator and
  shapes every key-down and key-up with a raised-cosine ramp (default 5 ms) to
  suppress key clicks.
- Three sources key the tone: scheduled timelines for prompts, live key state
  for straight key sidetone, and a paddle keyer.
- Under the tone it can mix a hiss: random noise through two band-pass stages
  around the tone, 500 Hz wide together, as a receiver's CW filter passes it.
  The noise level is the hiss's RMS level over the held tone's, from 0 to 2.
  Tone and hiss are scaled down together so that their peak is the volume,
  which leaves the tone 9.9 dB quieter at a level of 1. A change of level
  glides, and stopping the timelines leaves the hiss playing.
- Listen alone plays the hiss, from "Get ready" to the end of the session with
  its introductions, gaps and feedback. A pause is quiet.
- Target: 30 ms or less from key press to sidetone. On the Linux development
  machine (PipeWire, default 20 ms request) a key press reaches the sound
  server's mix 16.2 ms later (median; M4 result), and the sink adds 2.7 ms.

| platform | backend | linkage |
|---|---|---|
| Linux | `github.com/jfreymuth/pulse`: the PulseAudio native protocol in pure Go; PipeWire serves it through pipewire-pulse | static |
| Windows | `github.com/ebitengine/oto/v3`: WASAPI through `syscall` | system DLLs |
| macOS | `github.com/ebitengine/oto/v3`: AudioToolbox through purego | libSystem |

oto stays out of Linux builds. Its Linux ALSA fallback loads libasound through
purego, and a `CGO_ENABLED=0` build that links oto v3.5.1 comes out dynamically
linked with `/lib64/ld-linux-x86-64.so.2` as its interpreter. A probe linking
only `jfreymuth/pulse` v0.1.3 built static and reached the default sink. A
later backend writes to ALSA through kernel ioctls in pure Go for systems with
no sound server.

## Settings and progress

`internal/store` keeps everything morse saves in `morse.db`, a SQLite
database in `morse/` under the user config directory that `os.UserConfigDir`
returns: the progress, every answer, the settings and the last update check.
It carries a format version. Before v1 no build migrates a database, and a
build reads only its own format. `-data PATH` names another file.

`train` opens `morse.db` for its whole run, through `modernc.org/sqlite`,
which needs no cgo, and loads the courses and the keying into a
`store.Progress` that the drills read and change. After each answer it saves,
in one transaction, the prompt, what was sent and answered, the answers the
unlock rule counts, a result for each character, the course's level and the
learner's keying on the keyer in use. It saves an answer once: the last 50
answers and each character's last 10 results are queries. `schema.sql` in
`internal/store` describes the tables. The write-ahead log
(`journal_mode=WAL`, `synchronous=NORMAL`) keeps a typical save under 1 ms on
the update loop. A crash of morse loses no saved answer; a power failure can
lose the newest ones and leaves the file whole. The user alone can read the
file.

A file that is no morse database, is damaged or has another format fails to
open, and the message names `morse reset all`, which renames that file to
`morse.db.bak` and starts over, settings included. From a database it can
read, `morse reset all` first copies to `morse.db.bak`, answers still in the
log included, and keeps the settings. `train` also names the reset for
progress it cannot use, as a course the build lacks (`store.ErrProgress`), and
for no other failure.

`train` locks `morse.db` for its whole run, and `morse reset` while it
clears, through `store.Lock`: an advisory lock with `github.com/gofrs/flock`
on a `.lock` file beside it, with links followed first. `train` opens the
database only once it holds the lock. A second trainer, or a reset, exits
naming the file. On a system or filesystem without locks morse runs without
them; when a lock fails for any other reason, it warns and runs without it.
`train` shows its warnings on the first menu, through `tui.Config.Notice`,
since the menu covers a line written to the terminal before it, and on stderr
when it stops before the menu. `morse play` takes no lock: it opens the
database read-only, beside a running trainer too, and creates no file.

The settings are the character and Farnsworth speed, tone frequency and
volume, the noise level in Listen, answers per session, the pause after a
correct answer, the keyer, the three key bindings, each menu row's material,
the learner's callsign and their contacts', and whether to check for
updates. The `setting` table holds each under a name, and `contact` holds
the contacts in order. A name the table lacks takes its default, and one the
build does not know stays unread. When a value fails its check,
`store.ErrSettings` comes with the defaults and the saved callsigns: `train`
and `morse play` run on them with a warning, and the next change to a
setting or a menu row's material saves them. The command-line flags of
`morse train` and `morse play` override the saved settings for one run.

The settings screen, opened with O from the menu, changes each setting with
left and right and saves it at once. A change made there applies to the
current run and to the database; a flag given for the run stays out of it. A
tone or volume change plays a sample of the new tone, and a noise change one
of the hiss with a tone in it. Binding rows take the next key pressed, and
the program refuses Esc, Tab, Enter, Ctrl+C and a dit key equal to the dah
key. The Callsigns row opens an editor: a text input for the learner's
callsign and a text area for their contacts', one per line, from
`charm.land/bubbles/v2`. Esc checks both against the callsign rules and
saves them.

With the update check on, the trainer asks GitHub's latest-release endpoint
for morse's newest release at start, from a command off the update loop, and
the menu names a newer release. `internal/update` compares versions with
`golang.org/x/mod/semver` and keeps a successful answer in the
database for a day; a failure gives no notice and
asks again at the next start. `make` links a version into a build only at
a tag on a clean tree; elsewhere Go's pseudo-version stamp names it, which
sorts after the tag before it.

Progress resets by skill: listen, read, flash, send, or all, and within a
skill by material. The settings screen opens a reset screen with a row for
each skill and one for all, confirmed with Y; left and right on a row choose
all of the skill's courses or one material's. `morse reset [MODE...]` does
the same from the command line, where a mode is a skill alone or a skill and
material such as `listen:groups`. Both take their materials from the menu
rows, so the command refuses a material its skill never plays, such as
`read:words`. It asks before clearing, and takes `-y` to skip the question.
Resetting all of send also clears the learned keying, the straight key dit
length and each keyer's rhythm (the gap lengths and, on a straight key, the
dah length, in dits); resetting one send material keeps it. Resetting all
from the command line keeps a copy as `morse.db.bak`. A reset leaves the
settings alone.

## Frontend

The frontend is a TUI on Bubble Tea v2: listening and reading in any terminal,
keying as the keyer table describes.

A graphical frontend would use a native toolkit such as Gio, Fyne or
Ebitengine. On Linux each of them needs cgo or loads system libraries at
runtime, so a GUI waits on a change to the static-binary constraint. The drill
engine, keyers and store carry no frontend code, so a GUI would reuse them
unchanged: `store.Progress` starts a course's session, says when a course opens,
and gives its progress for the menu.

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
internal/store/             the database and its lock; starts sessions, says when a course opens
internal/store/storetest/   test helpers for code that uses store
internal/update/            update check against GitHub's latest release
internal/tui/               terminal frontend
internal/testutil/          test setup several packages' tests share
```

The drill engine and the decoder take timestamps as input and never read the
clock, and a paddle keyer advances only when asked for its next element, so
tests drive them with exact times. `keyer.Keying` holds a Send session's
keying the same way: it takes key and paddle times, reads characters and
items, and learns the dit and rhythm into a `keyer.Profile`, which the
database keeps beside the courses. Frontends turn key events and timers
into engine calls and render what the engine returns.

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
| mode | Listen, Read, Flash or Send | `drill.Kind` |
| course | a mode and a material, which the learner works through by the Koch method | `drill.Course` |
| standing | where a course stands in its order: the order, how many of its characters are unlocked, and the answers since the last unlock | `koch.Standing` |
| sitting | one run of a course, as the database keeps it: when it began, its speeds, its noise level and its keyer | `store.Sitting`, the `sitting` table |
| record | a course's saved state: its standing and the statistics of its characters | `drill.Record` |
| progress | the learner's saved training state, for one course or for all: one course's progress is its record, and all progress is every course and the Send keying profile | `drill.Record` for one course; `store.Progress`, the course tables of `morse.db` for all; `morse reset` clears either |

## Local CI

| target | runs |
|---|---|
| `make ci` | verify, release-check, dist |
| `make verify` | fmt-check, test, lint, vuln, deps-check |
| `make fmt-check`, `make fmt` | `gofmt -d`, `gofmt -w` |
| `make test` | `github.com/rakyll/gotest` |
| `make lint` | golangci-lint, installed to `bin/` and rebuilt for each Go version, once for each GOOS in `.goreleaser.yaml`. `.golangci.yml` enables errcheck, errorlint, govet, ineffassign, staticcheck, unused, gosec, funcorder, modernize with every analyzer, and testifylint with every checker |
| `make vuln` | govulncheck |
| `make deps-check` | fails when the Linux dependency graph contains purego |
| `make build` | `go build ./...`, outside `make ci` |
| `make dist` | `goreleaser build --snapshot`: the six release binaries, `CGO_ENABLED=0` on linux, darwin and windows for amd64 and arm64, written to `dist/` with each platform's license files. `make static-check` runs on each binary and fails the build |
| `make licenses` | `go-licenses save` for one platform, `LICENSE_OS` and `LICENSE_ARCH` (the host's by default), into `dist/licenses/OS_ARCH/`, plus Go's own `LICENSE` in `go/` and the word list's `NOTICE` in `words/` |
| `make static-check` | fails unless `go version -m` finds `CGO_ENABLED=0` in the build info of the binary at `STATIC_PATH` and, when `STATIC_OS` is linux, `file` reports it statically linked |
| `make release-check` | `goreleaser check` on `.goreleaser.yaml` |
| `make release-snapshot` | the release archives for HEAD, written to `dist/` without publishing |
| `make release` | publishes the GitHub release for the tag at HEAD; the release workflow runs it |

The Makefile pins each tool's version. `make help` lists every target.

Tests use `github.com/stretchr/testify`.

## Release

`.github/workflows/ci.yml` runs `make ci` on every branch push and pull
request. Pushing a tag that starts with `v` runs only
`.github/workflows/release.yml`: `make verify release-check`, then `make
release`. `make release` runs GoReleaser through `go run`, which
builds the six `make dist` targets with `CGO_ENABLED=0` and `-trimpath`.
Before each build GoReleaser runs `make licenses` for that target, and after
it `make static-check` on the binary. It then publishes a GitHub
release with:

- one archive per platform, tar.gz for Linux and macOS and zip for Windows,
  named `morse_VERSION_OS_ARCH` with `macos` in place of Go's `darwin`. Each
  holds a folder with the binary, `README.md`, `LICENSE`, and a `licenses/`
  folder with the license files of every module that platform's binary links
  and of Go itself, as the MIT, BSD and Apache licenses require for binary
  copies.
- `checksums.txt`, the SHA-256 of each archive.
- release notes that list the commits since the previous tag.

GoReleaser's version drops the tag's leading `v`, so the build links
`v{{ .Version }}`, and `morse version` prints the tag as `go install` does.
A snapshot, from `make dist` or `make release-snapshot`, links the next
patch version's prerelease, such as `v0.4.2-SNAPSHOT-abc1234` after
`v0.4.1`, which the update check sorts after the last release.
The workflow then attests the archives listed in `checksums.txt` with
`actions/attest-build-provenance`, which `gh attestation verify` checks.

go-licenses reads GOOS and GOARCH to choose the dependency graph, so each
platform gets its own `make licenses`: Linux links pulse, while macOS and
Windows link oto, and macOS also links purego. go-licenses leaves out the
standard library, so the recipe copies `$(go env GOROOT)/LICENSE` beside the
modules' files. GoReleaser runs the license hooks in parallel, so the recipe
that installs go-licenses renames its own copy into `bin/`.

## Milestones

### Milestone 0: Repository and CI ✓

**Goal:** a repository where `make ci` gates every change.

**Deliverables:**
- Makefile with the targets above and `.gitignore`
- GitHub workflow that runs `make ci`
- `cmd/morse` stub that prints its version

**Done when:**
- `make ci` passes.
- `make dist` writes six binaries.
- `make ci` passes on the stub and fails on a Linux build that links oto.

**Result:** `make ci` passes. The Linux binaries are 1.6 MB and statically
linked. `make static-check` rejects a `CGO_ENABLED=0` Linux build that links
oto v3.5.1, which `file` reports dynamically linked with the interpreter
`/lib64/ld-linux-x86-64.so.2`, and that build's dependency graph contains
`github.com/ebitengine/purego`.

### Milestone 1: Code and timing ✓

**Goal:** text in, exact element timelines out.

**Deliverables:**
- Character table: letters, digits, 18 punctuation marks, 11 prosigns
- Text to elements, with prosigns written as `<AR>`
- PARIS and Farnsworth timelines

**Done when:**
- Table tests cover every character.
- `PARIS` plus one word gap spans 50 dits: 3.000 s at 20 WPM.
- With Farnsworth spacing, `PARIS` plus one word gap lasts 60/FWPM seconds.

**Result:** `internal/code` checks letters against the Morse binary tree,
digits against their dit-count rule, and punctuation and prosigns against
explicit lists. The only prosigns that share a pattern with a character are
AR (+), AS (&), BT (=) and KN ((). `internal/timing` passes the PARIS checks at
eight speed pairs from 5 to 35 WPM. Changing K's pattern or the formula's 37.2
constant fails the tests.

### Milestone 2: Audio ✓

**Goal:** clean, clickless tone from a static binary.

**Deliverables:**
- Synthesizer with raised-cosine shaping and timeline playback
- Pulse backend for Linux, oto backend for Windows and macOS
- `morse play [-wpm N] [-fwpm N] [-tone HZ] [-volume V] [-latency D] [-v] TEXT`

**Done when:**
- Synthesizer tests confirm sample counts against the timeline at 48 kHz and
  bound the largest step between adjacent samples.
- `morse play "CQ CQ DE"` from the static Linux binary plays every element in
  full, the first included, without clicks.
- Backend latency is measured and recorded here.
- Windows and macOS binaries build; a run on real hardware is recorded when
  one is available.

**Result:** measured on the Linux development machine (PipeWire, built-in
audio) by recording the default sink's monitor while the static binary played:

- `CQ CQ DE` at 20 WPM: all 20 marks and every gap land within 0.1 ms of the
  timeline, and the first mark arrives complete after the 100 ms lead-in. The
  peak amplitude measures the requested 0.25.
- Output latency, as `morse play -v` reports it from the PulseAudio latency
  query: 10.7 ms for a 5 or 10 ms request, 17.7 ms for 20 ms (the default),
  32.7 ms for 40 ms. At each setting, `PARIS PARIS` at 30 WPM came through
  with all 28 marks within 0.5 ms of length.
- The synthesizer tests bound every sample-to-sample step by the sine's slope
  plus the steepest ramp step, including after `Stop` cuts a mark short.
- Windows and macOS binaries build and lint clean. Neither has run on real
  hardware yet.

### Milestone 3: Koch listening and reading drills ✓

**Goal:** a full Koch session without touching the mouse.

**Deliverables:**
- Drill engine and Koch course state
- TUI mode menu, listen drill, read drill (pattern and flash), results screen
- Koch level persisted under `os.UserConfigDir`

**Done when:**
- A session runs from menu to results on the keyboard alone.
- An answer given during playback scores.
- A learner who reaches 90% gets the next character.
- The level survives a restart.

**Result:** `morse` with no arguments opens the menu: L listen, R read
(pattern), F flash. Progress saves after every answer to `morse/morse.db`
under the user config directory.

- The TUI tests drive the app with key presses and timer messages against a
  fake sound player and clock. They cover a session from menu to results,
  answers during playback, unlocking U at 90% over 50 answers with its
  introduction, and the level reloading from the saved file.
- In a pseudo-terminal, the static binary ran a read session to its results
  screen, saved the answers, and exited on `q` and on ctrl+c with status 0.
- With the monitor recorded, listen mode played the K and M introductions
  (three times each, 400 ms apart) and the first prompt, every mark within
  0.1 ms of its length.

### Milestone 4: Keying ✓

**Goal:** keyed characters decode correctly with live sidetone.

**Deliverables:**
- `morse keytest`
- Straight key decoder, Iambic A and B keyer, tap paddle
- Sidetone from live key state
- TUI key drill with timing strip

**Done when:**
- Decoder tests built from generated timestamp sequences pass at 15, 20 and
  25 WPM.
- On a kitty protocol terminal, straight key and iambic decode keyed characters
  correctly.
- On a VTE terminal the TUI offers tap paddle and states why straight key and
  iambic are unavailable.
- Key-to-sidetone latency is measured and recorded here.

**Result:** the menu's S starts the send drill, with its own Koch course.

- `internal/keyer` holds the straight key decoder, the iambic A and B keyer
  with element memory, and the tap paddle. The decoder reads marks as
  "Keying input" describes, and moves a straight key's dit estimate a quarter
  of the way toward each mark.
- A decoder test keys the whole Koch set on a straight key at 15, 20 and
  25 WPM, 100 times at each speed, with random timing from a seeded
  generator: marks 0.85 to 1.2 dits for a dit and 2.7 to 3.5 for a dah,
  element gaps 0.7 to 1.5 dits, character gaps 4.5 to 6 dits, word gaps 6
  to 9 dits, and a 10 percent speed drift. The decoder reads every run from a
  20 WPM start. A test keys K and M with 100 ms dits, then R with a 135 ms
  first dit: a decoder started at 20 WPM reads that dit as a dah and the R as
  G, and one started from the dit estimate K and M left reads R.
- In a pseudo-terminal that answers the kitty protocol query, the static
  binary decoded 6 of 6 prompts with each of straight key, iambic A, iambic B
  and tap paddle, keyed from timed press and release sequences. In a
  pseudo-terminal that does not answer, the menu offered the tap paddle with
  the release note, and the tap paddle decoded 6 of 6.
- Key-to-sidetone: twelve Space presses written to the pseudo-terminal at
  logged times, against tone onsets (half amplitude) recorded from the sink
  monitor and corrected by the 2.3 ms capture latency the server reported.
  Press to onset measured 14.8 to 18.7 ms, median 16.2 ms. The sink reported
  2.7 ms more to the speaker. The measurement excludes the terminal emulator's
  own handling of the key.

### Milestone 5: Group copy ✓

**Goal:** copy five-character groups by ear, typed as they play, with the
Farnsworth spacing between characters.

Group copy plays groups of five characters drawn from the unlocked set. The
learner types each group while it plays, and each character in the group
counts as one answer.

**Course.** Groups keep a Koch course of their own (milestone 7). Each sent
character adds one answer to its window: ten groups fill the 50-answer
window, and the unlock rule applies once a whole group is scored. The new
character joins from the next group, after its introduction.

Group answers record each character's accuracy and no response time. A
character typed during a group trails its sound by the learner's copy-behind
delay, which a single-character response does not include.

**Groups.** The drill draws each character of a group with the weights that
single characters use: missed and slow characters come up more often, and the
newest character keeps its share of the draws until it has its 8 right
answers. No character comes up three times in a row, inside a group or across
two groups. A session holds the fewest groups that reach the answers per
session setting, so the default of 50 answers makes ten groups. Groups are
five characters long.

**Playback.** Each group plays as one word on the PARIS timeline, so the gaps
between its characters follow the Farnsworth speed. Group copy is the first
drill where the Farnsworth setting changes what plays. The next group starts
after the pause setting.

**Input.**
- The drill takes typing from the group's first element. Each key with a Morse
  character adds that character to the answer, which shows under the prompt as
  typed. The answer holds at most five characters, and the drill refuses keys
  past that.
- Backspace removes the last character.
- Enter or Space submits once the group has played through. Before that they
  do nothing, so an early press cannot cut a group short. An empty answer
  scores five misses.
- Tab replays the group and keeps the typed answer. Enter and Space submit
  during a replay of a group that has played through.
- Esc pauses. Resuming plays the group again from the start with an empty
  answer.

**Scoring.** The drill aligns the answer with the sent group by edit distance,
with a cost of one for a wrong character, a missed character and an extra
character. Among the alignments with the fewest edits it takes one with the
most matches. A sent character aligned with the same typed character is right.
One aligned with a different character, or with none, is wrong. Extra typed
characters add no answers; the five-character limit means an extra character
only appears beside a missed one. A position-by-position comparison would mark
every character after a missed one wrong, and the alignment marks only the
missed one.

| sent | typed | scored |
|---|---|---|
| `KMRSU` | `KMRSU` | 5 right |
| `KMRSU` | `KMSU` | R missed, 4 right |
| `KMRSU` | `KMRXU` | S wrong (X typed), 4 right |
| `KMRSU` | `KMSRU` | R missed, R extra after S, 4 right |
| `KMRSU` | `KXMRS` | X extra, U missed, 4 right |
| `KMRSU` | nothing | 5 missed |

**Feedback.** After a submit the panel shows the sent group above the answer,
aligned column by column, with a gap mark where a character was missed or an
extra one typed. Matches show in the right-answer color. Each mismatch in the
answer, a wrong character or a missed character's gap mark, shows in the
wrong-answer color and underlined, so it stands out without color too. A
group with an error plays once more while the comparison shows. The next
group follows after the pause.

**Results.** The results screen shows each character's accuracy, as the other
drills do, and the number of groups copied without an error. It leaves out the
mean response time, which group copy does not measure.

**Menu.** Groups is the Listen row's second material (milestone 6).

**Deliverables:**
- Group drawing, alignment and scoring, and a count of groups copied in full,
  in `internal/drill`
- TUI group copy drill on G, with the typed answer, the comparison panel and
  the results
- README section on group copy

**Done when:**
- Alignment tests pass for each row of the table above, a full answer with one
  wrong character, and the swap and extra-character cases with their
  tie-break.
- Session tests show that every group character comes from the unlocked set,
  that no character comes up three times in a row across a group boundary,
  that each sent character records one answer in the groups course and leaves
  response times unchanged, that a character a group unlocks gets its
  introduction before the next group, and that a 50-answer session runs ten
  groups.
- TUI tests cover typing during playback, Enter and Space ignored until the
  group ends, Backspace, the five-character limit, Tab replay keeping the
  answer, pause and resume, a group's character gaps at the Farnsworth length,
  and a session from menu to results.
- A group session runs by hand from menu to results.

**Result:** Groups on the Listen row starts group copy.

- `internal/drill` scores groups with `align`. Its tests pass for each row of
  the scoring table and both tie-breaks. The session tests draw 100 groups at
  level 6 with no character three times in a row, keep a saved response time
  through a group answer, unlock U at the end of a group with an empty next
  window, and run 5, 12 and 50 answer sessions
  as 1, 3 and 10 groups.
- The TUI tests cover the items listed above. Breaking each rule in turn (the
  submit wait, the five-character limit, the answer cleared on pause, the
  replay after a miss, the shared course) fails at least one of them.
- In a pseudo-terminal, the binary ran a two-group session at 20 WPM with
  Farnsworth 10 WPM. `KMKMK` typed for `MMKMK` scored 4 of 5, an empty answer
  scored 5 misses, the results screen read "10 answers, 4 correct (40%)" and
  "2 groups, 0 copied without an error", and the saved progress held the 10
  group answers.
- A group session ran by hand from menu to results.

### Milestone 6: Skills and materials ✓

**Goal:** a menu with one row per skill, where each row chooses its material,
so new materials add no rows.

The menu lists the four skills: Listen, Read, Flash and Send. Each row shows
its course and the material it plays, and left and right change the
highlighted row's material. L, R, F and S start their skill with its
material, and Enter starts the highlighted row, so the usual drill still
takes one key.

```
> L  Listen  ‹ Groups ›      hear groups of five characters, type them
       level 12 of 41  … U R E S N A P T L W  (last 50: 88%)
  R  Read      Characters    see a character's pattern, press its key
       level 5 of 41  K M U R E  (last 12: 92%)
  F  Flash     Characters    watch a lamp key a character, press its key
       level 5 of 41  K M U R E  (last 12: 92%)
  S  Send      Characters    see a character, key it
       level 3 of 41  K M U  (last 30: 75%)
       keyer: straight key on Space

  L R F S start   up/down select   left/right material   O settings   Q quit
```

- Materials in this milestone: Characters on every row, and Groups on Listen,
  which plays the group copy drill of milestone 5.
- The settings keep each row's material. A missing entry means characters, a
  row shows characters for a material it does not offer, and an unknown
  material name is an error, as other invalid settings are. No flag overrides
  it, so the menu saves a change at once.
- The drill header and the results title add the material when it is not
  characters: `Listen · Groups`.
- A material that is locked (see Materials) will show in the cycle, dimmed,
  with what it needs, and will not start. Milestone 8 adds the first such
  material.

**Deliverables:**
- Material selector on the menu, saved with the settings
- Drill screen and results chosen by skill and material
- README on choosing materials

**Done when:**
- TUI tests show left and right cycling Listen's material and saving it,
  rows with one material ignoring them, L starting Listen with the chosen
  material, and a saved material shown on the next start.
- Settings tests cover the materials: round trip, missing entries,
  and an unknown material rejected.
- A Listen groups session runs by hand from the menu.

**Result:** the menu has four rows, and Listen offers Characters and Groups.

- `drill.Material` names the materials, and `store.Settings` keeps one per
  row in `Materials`; the settings tests cover the round trip, a missing
  entry, and an unknown material.
- The TUI tests cycle Listen's material both ways with a save each time,
  leave a one-material row and the saved settings alone on left and right,
  start Listen with a saved Groups choice, and start Read with characters
  when the settings name a material Read lacks. Breaking the save, the saved
  copy, the one-material guard or the start choice in turn fails at least one
  of them.
- The group copy tests from milestone 5 pass with Groups reached through the
  Listen row.
- A Listen groups session ran by hand from the menu.

### Milestone 7: A course per material ✓

**Goal:** each material keeps its own Koch course, so finishing one material
never opens another at full difficulty.

- `morse.db` holds a row for each course, named by its skill and material. A
  skill or material the program lacks is an error.
- Groups keep their own level, window and per-character accuracy. A group
  answer counts in the groups course only, and a single-character answer in
  the character course only.
- The groups course introduces each new character by playing it three times,
  unless Listen's character course has answers for it.
- The progress line under each menu row shows the course of the row's
  material and follows left and right.
- The reset screen's Listen row takes left and right to choose All,
  Characters or Groups. `morse reset listen` clears every Listen course, and
  `morse reset listen:groups` or `listen:characters` clears one.

**Deliverables:**
- Courses in `internal/drill` and `internal/store`
- Groups on their own course, with introductions skipped for characters the
  character course introduced
- Menu progress line, reset row and `morse reset` by material
- README and PLAN updates

**Done when:**
- Store tests cover a round trip with a groups course, an unknown course
  rejected, and resets of one course, of a skill, and
  of everything.
- Session tests show introductions skipped for characters another record
  knows, at the start and at an unlock.
- TUI tests show a group answer leaving the character course alone, the
  groups course starting at level 2 with a character course at level 10, the
  menu line following the material, and the reset row's choices.
- `morse reset` tests cover a skill, a skill and material, and an unknown
  material.

**Result:** Listen's groups keep a course of their own.

- `drill.Course` pairs a mode with a material. Store tests round-trip every
  course, reject an unknown mode, an unknown material and a course its mode
  does not offer, and reset one course, every course of a skill, and everything.
- Drill tests skip the introductions of characters the character course has
  answers for, at the start and at an unlock, and introduce everything when
  there is no character course.
- TUI tests answer a group without touching the character course, start
  groups at level 2 with Listen at level 10 and no introductions for K and M,
  show each material's level on the menu without creating a course, and
  reset Listen's groups, characters or both from the reset row, whose
  choice returns to All when the cursor leaves it.
- `morse reset` tests clear `listen:groups`, `listen:characters` and
  `flash:characters`, and reject an unknown material.
- Breaking the separate record, the skipped introductions, the menu's course
  lookup, the reset scope or the key check in turn fails at least one test.
- A groups session ran by hand on its own course.

### Milestone 8: Words and callsigns ✓

**Goal:** Listen and Send offer Words and Callsigns, and Send offers Groups,
each on a course of its own, with Words and Callsigns locked until the
character course has unlocked their first lesson.

- 8.1 Listen words, the material model, and locked materials. Done:
  `internal/content` embeds the 1,770-word list with its CC BY-SA 4.0 notice;
  the drill engine plays groups and words through one item path; a words
  course runs over the letters from level 8; the menu locks Words until Listen
  characters reach level 8.
- 8.2 Send groups and Send words, read against a rhythm the decoder learns for
  each learner and keyer. Done: the keyer learns a log-normal rhythm per keyer
  from every answer whose elements match the prompt and keeps it in the
  database; the character drill ends characters at that rhythm; Send
  offers Groups and Words, which end on their own when they read right and on
  Enter otherwise, and whose feedback stays up until Enter and spells out the
  wrong characters' dots and dashes.
- 8.3 Listen and Send callsigns. Done: `internal/content` generates callsigns
  in real formats from a table of amateur prefixes in 27 countries; a callsigns
  course runs over the order's letters, digits and `/` from level 21; Listen
  and Send offer Callsigns from character level 24, and a Listen callsign's
  feedback waits for Enter.

These claims stay open until learners have run full sessions:

- A learner can reach 90% over the last 50 words at the words course's
  levels, though whole-word scoring is stricter than per-character scoring.
- A learner can reach 90% over the last 50 callsigns. A callsign averages
  about five characters, so 90% of callsigns whole takes about 98% of
  characters.
- Real learners key within the range the generated rhythms cover. A learner
  who reports a misread sends a `morse keytest` recording, kept outside the
  repository, to trace it.
- A learner who reaches Words through the character course starts them with
  few misreads. The prototype misread 0.2% to 7% of the first five words for
  every generated rhythm but the sloppy one.
- At levels 14, 15 and 21 the newest letter has two to seven words, so those
  words repeat often; this stands unless learners find it grates.

### Milestone 9: Your callsigns ✓

**Goal:** a learner enters their own callsign and their contacts' on the
settings screen, and Listen and Send drill them as the My calls material,
open from the first day and outside the Koch progression.

- 9.1 The callsign rules, the settings fields and the callsign editor.
  Done: the settings hold the own callsign and up to 100 contacts,
  checked against the callsign rules; a Callsigns row on the settings
  screen opens an editor of two bubbles fields, saved on Esc.
- 9.2 The My calls material in Listen and Send. Done: Listen and Send
  offer My calls from the first day, drawing the own callsign about one
  time in three, introducing each character just before the first
  callsign that uses it, and showing the recent accuracy on the menu and
  the results screen.

### Milestone 10: Prosigns, Q-codes and abbreviations ✓

**Goal:** Listen and Send offer Prosigns, Q-codes and Abbreviations, each
item shown with its meaning and on a course of its own; Flash offers Groups.

- 10.1 The Prosigns material in Listen and Send. Done: Listen and Send
  offer eleven prosigns on a course of their own, open from the start,
  each shown with its meaning; Listen takes a prosign's letters typed, and
  Send takes it keyed as one character.
- 10.2 The Q-codes and Abbreviations materials in Listen and Send. Done:
  20 Q-codes and 47 abbreviations, each on a course over the characters its
  list uses and shown with its meaning, open at character levels 26 and 10.
- 10.3 Groups on the Flash row. Done: the lamp keys five characters, typed
  as in Listen groups, on a course of their own.

### Consolidation ✓

**Goal:** each fact the code keeps has one home, and each job one way of
doing it: the material facts, the mode type, the settings save path, the
drill screen's repeated pieces, the test helpers, the build and release
definitions, the tone defaults, the audio flags, the moving averages and
the rolling windows.

### Dah ratio learning ✓

**Goal:** one far-off answer moves the learned dah ratio no further than
one far-off gap moves a gap class.

### Optimization ✓

**Goal:** logic that several packages write lives in one place, each job
has one way of doing it, and exported API has a use outside its package:
name parsing, symbol and timing helpers, material facts, config files,
resets and key binding rules, subcommand errors, test setup, the build
files, and keys that carry their help text.

### Architecture ✓

**Goal:** the trainer survives a stopped audio output, a second copy of
itself and a file it cannot read; settings report what they ignore; no
screen relies on color alone; keying and session rules live below the
screens; and each bound and flag has one home.

### Package layout ✓

**Goal:** each package's files are split and named by concern, every file
follows the outline under Layout, and each test sits in the test file of
the source file it tests.

### Test support ✓

**Goal:** a production package exports only what other packages' code
uses, and test helpers that serve one package sit beside it in a
`<package>test` package.

### Vocabulary ✓

**Goal:** course, standing, record and progress each name one thing in
the code.

### One database and the unlock rule ✓

**Goal:** the progress, every answer, the settings and the update check live
in one SQLite database, and a course unlocks its next character once the
newest one passes on its own results.

These stay open:

- 8 of the last 10 for the newest character, and one prompt in five asking for
  it, suit learners as they suit simulated ones: the newest character is known
  by the time the next arrives, and levels do not stall. The saved answers
  settle it, along with the 50 answers, the 90% and the 10 results.
- Whether GORM serves `internal/store` better than SQL through
  `database/sql`, now that the queries exist to compare.

### Milestone 11: Listening through noise ✓

**Goal:** Listen can play its prompts under the steady hiss of a receiver, at
a level the learner sets, so they practice copying through noise.

- 11.1 The hiss in the synthesizer. Done: random noise filtered to a band
  around the tone, mixed so that the volume bounds the peak.
- 11.2 The resets on a screen of their own. Done: one row on the settings
  screen opens it.
- 11.3 The setting, the `-noise` flag, and the hiss through each Listen
  session. Done: levels from 25% to 200%, off by default, and each sitting
  saves its level.

**Result:** a trial by ear passed: 25% is audible, 100% leaves the Morse
clear, 200% is hard, and the tone stays loud enough at the default volume. A
simulated listener at 20 WPM misjudges no dits at 100% and 9% of them at 200%.

This stays open:

- Learners copy at 100% what they copy without noise. The noise level saved
  with each sitting settles it.

Later additions, if learners want them: fading of the signal, static crashes,
and other stations' Morse at nearby pitches.

### Milestone 12: QSO phrases ✓

**Goal:** Listen and Send offer Phrases: lines of a contact drawn from
templates, filled with callsigns, the learner's own among them, and with
reports, names and places, each shown with what it says.

- 12.1 Items made of words. Done: the engine holds, scores and counts items
  of several words, with no change on screen.
- 12.2 Phrases in Listen, on a course of their own that opens at character
  level 32, one word to one answer. Done.
- 12.3 Phrases in Send, keyed with word gaps that the rhythm does not learn
  from. Done: the screen shows the words keyed so far, and the result names
  the gap between words.

**Result:** the hand tests passed for Listen by ear and for Send. In 2,400
generated gaps for each kind of keying, the word breaks shown while keying are
wrong for at most 1% when the learner's letter gaps stay shorter than their
word gaps, and for up to 10% when the two overlap.

These stay open, and learners' sessions settle them:

- A learner reaches 90% of words over 50 at each level.
- A learner's gap between characters settles at the same length from Send
  phrases as from Send words.
- Two to three sessions for a character suit the later levels of the course.

### After milestone 12

- **`keyer` as a module of its own.** Every package is in `internal/`.
  Whether `keyer` leaves it is open.
  `keyer` has the strongest case for a module of its own, since no Go
  library offers iambic keying or an adaptive straight key decoder, and
  the nearest Go project is GPL. Milestone 14 changes it, and that change
  would cross two repositories. One module would hold `keyer`,
  the packages it imports (`code`, `timing` and `enum`, which needs
  `go-humanize`), and `audio`, which plays its paddle.
- **Milestone 13: Statistics.** Screens that show per-character accuracy and
  response time over weeks, from the answers `morse.db` holds. It follows
  milestone 12, whose phrases count an answer for each word. The noise level
  saved with each sitting (milestone 11) explains a dip in accuracy. The
  answers also test the unlock rule's numbers against real sessions.
- **A diagnostic log.** `train` and `play` take `-log FILE`, which appends
  `log/slog` text records to FILE (mode 0600). `tui.Config.Log` carries
  the logger; nil discards. The records: the start (version, platform,
  whether the terminal sends key releases, the audio output's result and
  latency), each latency query and audio error, each Send key event with
  its binding and time, each character the decoder reads with its pattern
  and dit, the profile after each learn, each save error, each session's
  start and end, and the update check's answer or error, which
  `update.Checker` reports through a `Log` field. The log never holds the
  callsign or the contacts.
  - Tests: a session through the harness writes those records, and none
    holds the callsign or a contact.
  - README: `-log`, and `TEA_TRACE`, which makes Bubble Tea record the
    terminal's input and output.
  - Check by hand: a session with `-log` writes the records, without the
    callsign.
  - The drill stamps a paddle element when its message arrives, up to one
    audio render call (5.3 ms on Linux) after the synthesizer started it,
    and the rhythm's spread floor covers that much. If the log shows a
    larger call on macOS or Windows, paddle elements take their times
    from the audio clock.
- **Tests and builds on every platform.** `make test` runs with `-race`;
  the release builds stay `CGO_ENABLED=0`. `ci.yml` gains a job that runs
  `go test ./...` on `macos-latest` and `windows-latest`, which needs no
  audio device since the tests use fakes. A test that checks Unix file
  modes checks them only where the platform has them. `.goreleaser.yaml`
  sets `mod_timestamp` to the commit time, so a rebuild of a tag gives
  the same archives. `release.yml` sets `cache: false` on its Go setup,
  so a release builds from nothing another run saved. Both workflows pin
  each action by commit SHA, with its tag in a comment, and
  `.github/dependabot.yml` asks once a month for updates to the actions
  and to the Go modules, each ecosystem's updates grouped into one pull
  request. The Makefile's tool versions stay manual, since Dependabot
  reads no Makefile.
  - Check: `make ci` passes, and `GOOS=windows go vet ./...` and
    `GOOS=darwin go vet ./...` compile every test. The GitHub runs show
    the new job's result after the next push.
- **Milestone 14: Hardware keying** through serial port control lines,
  given a cgo-free serial library on all three platforms.
- **Milestone 15: A pure Go ALSA backend.** oto's next release adds a
  PulseAudio driver but still links its ALSA fallback through purego on
  Linux, which breaks the static build. A build tag in oto that leaves
  the fallback out would let `audio/output` use oto everywhere.

## Open decisions

- The latency query before each Listen and Send prompt runs on the update
  loop, so a sound server that answers slowly can hold up the screen. A
  measurement against a loaded server decides whether the query moves to a
  command.
- The output reports a stream that takes no samples for three seconds as
  stopped. On Linux the clock it reads stops while the machine sleeps. A
  sleep and wake on Windows shows whether the output there reports a stall.
- A screen reader front end: a linear text mode would suit blind
  operators, and the engine has no screen code in its way. It would be a
  milestone of its own.
- Paddle speed: the paddle keyers send at the character speed, which the
  listening drills share. A learner who keys slower than they copy would need
  a separate keying speed setting.
- `tui`'s `TestSendTapPaddle` flushes 119 ms after the last element,
  which repeats `keyer`'s paddle rule for the end of a character. It is
  also the only test that the screen gives the paddle the speed of the
  settings. Moving it onto the keying's deadline needs a second paddle
  that replays the same keys.
- The name of the mode: code calls it `drill.Kind`, comments and
  `morse reset [MODE...]` call it a mode, and the README, this plan and the
  package comment of `cmd/morse` also call it a skill.
