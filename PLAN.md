# Plan

A Morse code trainer for amateur radio operators, built on the Koch method.
Each platform gets one Go binary, built with `CGO_ENABLED=0`, with every asset
embedded.

Status: milestones 0 through 14 and 16 are done, and
[milestone 15](#milestone-15-easy-installation-tabled), easy installation, is
tabled. [Milestones](#milestones) says what each added, and
[What comes next](#what-comes-next) lists the rest.

## Constraints

- `CGO_ENABLED=0` on every target. Linux binaries are statically linked: no ELF
  interpreter and no `DT_NEEDED` entries. macOS binaries link libSystem, as
  every macOS binary does. Windows binaries load system DLLs through `syscall`.
- Assets ship inside the binary through `embed`.
- The keyboard drives every screen. No screen requires a mouse, and no screen
  has a text field that needs focus before it accepts input.
- `make` runs local CI, and the GitHub workflow calls the same targets.

## Training model

Four skills share one content source:

| skill | prompt | answer |
|---|---|---|
| listen | the program plays a character | the learner presses its key |
| read | the program shows the character's code | the learner presses its key |
| flash | the program blinks the character's code as light | the learner presses its key |
| send | the program shows a character | the learner keys it in Morse |

Each skill keeps its own courses: reading a pattern on the screen and
recognizing a lamp's flashes are learned apart, as copying and sending are.
The lit lamp draws full blocks and the dark lamp a light
shade, so the two differ without color.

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
  character with no answers yet, before asking for it: Listen plays it three
  times, Read and Flash show its pattern, and Send shows its pattern and plays
  it once.

### Timing

- PARIS standard: a dit lasts 1200/WPM milliseconds. A dah lasts 3 dits, the
  gap inside a character 1, the gap between characters 3, the gap between
  words 7.
- Farnsworth spacing follows the ARRL formula (KE3Z). For character speed `c`
  and effective speed `s`, the added delay per word is
  `ta = (60c - 37.2s) / (s * c)` seconds. The character gap becomes `3ta/19`
  and the word gap `7ta/19`.

## Interaction model

- P on the menu opens the progress pages, which left and right turn: Activity
  shows 26 weeks of practice, the totals of this week, last week and all time,
  and the run of days in a row; Courses lists each started course. Enter
  on a course opens its trend over 10 days, weeks or months, and its characters
  with the weakest first. They read the database in a command when they open.
- One keypress on the menu starts a drill. The first prompt follows a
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
- After a wrong answer the screen shows the correct character. Listen then plays
  the expected code followed by the code of the key pressed, so the learner
  hears both; Read and Flash show both patterns. Letters typed for a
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
- Read shows the static pattern (`-.-`), and Flash lights a block for each
  element at the set speed.
- The send drill ends a character after the silence the learned rhythm gives,
  never under three dits, scores the decoded character, and times the
  response from the prompt to the first key press. Its feedback draws the
  character's code above what was sent, on one time scale. For a straight key
  it adds the speed the keyed dits imply, the dah to dit ratio, and each gap
  in dits. A wrong answer plays the code.
- Free keying is a choice on the Send row and no course: it has no prompt,
  level or score, and it saves nothing. Its panel keeps the last seven lines
  of 64 columns, and a word that does not fit moves to the next line whole.
  Under it stand the marks being keyed, then the learner's speed, dah and gaps
  beside their targets. Tab clears the text, since the settings refuse Tab as
  a keyer key, and Esc returns to the menu.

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

The paddles send at the character speed and have no speed setting of their own.
A learner who set one lower would practice characters at a speed they later
have to unlearn. The keyer times the elements, so the learner supplies their
order and the spacing, and the decoder follows the learner's spacing.

The database keeps the estimate apart from any course. Send characters saves
it after each answer, the other Send materials move it part of the way toward
each right item's dit, and the next Send session reads the straight key from
it. With no saved estimate the session starts from the character speed, so a
learner who keys slower than that has the first marks read against a short
dit. The Send characters course opens with K and M, which both start with a
dah: a slow dah still reads as a dah against a short dit, and moves the
estimate toward the learner's speed.

Free keying reads by the standard proportions and uses nothing of the learned
rhythm, so the text shows what another operator would hear. A dah is 3 dits. A
character ends at 2 dits, halfway from the gap inside a character to the one
between characters, and a word halfway between the set speed's gaps between
characters and between words: 5 dits, or more at a Farnsworth speed. A paddle
keys at the set speed. On a straight key the reading starts from the saved dit
and takes the speed from the last 12 marks, divided into dits and dahs
together: an estimate that moves a mark at a time never recovers when a learner
doubles their speed, since every dah then falls under its cut. Marks whose two
lengths stand more than 5 apart hold a slip, such as a key that bounced, and
the reading leaves it out of the speed. Marks of one length tell no speed, so
text that starts far from the saved dit reads wrong until it holds both a dit
and a dah. A pattern reads
as a character of the course's order, then as a prosign, then as any other
character, so `-...-` is `=` and `.-.-.` is AR.

The timing line cannot take its letter and word gaps from those cuts, which
count letter gaps of 8 dits as word gaps. Of the last 20 gaps after a
character, sorted, the one 40% of the way up is one between letters, since most
gaps in text fall inside words. Gaps under 1.53 times it are the letters', and
the rest the words', but for pauses of 7 times it or more. Text of one-letter
words alone shows its word gaps as letter gaps.

Release events by input source:

| input source | release events |
|---|---|
| Windows Terminal | through the kitty protocol query, from 1.25; see below |
| conhost | only through the kitty protocol query; untested |
| kitty keyboard protocol terminals: kitty, foot, Ghostty, Alacritty, iTerm2 | yes |
| WezTerm | with `enable_kitty_keyboard = true` in its configuration |
| VTE terminals (GNOME Terminal, Terminator, Tilix), Konsole, macOS Terminal.app | no |

Terminal support changes between releases, so the program checks at runtime.
Bubble Tea v2 requests the kitty protocol and reports the result through
`KeyboardEnhancementsMsg`; the app also counts any release event it receives as
support. The menu's Send row names the keyer and its keys; the settings
screen chooses the keyer. Without release events the drill uses the tap paddle
in place of the chosen keyer, the menu says why when the two differ, and the
saved choice stays for the next terminal that sends them. `morse keytest`
prints each event the terminal delivers, with its time.

Bubble Tea v2.4.1 reads the Windows console in virtual terminal input mode,
which passes key-down characters and drops key-up records. A Windows terminal
therefore sends releases only if it answers the kitty protocol query. Windows
Terminal has the protocol from 1.25, and iambic keying works by hand on Windows
11. For a terminal without the protocol, win32-input-mode (`CSI ? 9001 h`)
would deliver key-up records that Bubble Tea's decoder already parses; that
needs testing on Windows.

Bubble Tea moves the cursor with tab characters unless the terminal's settings
say it expands tabs, and has no option against it. iTerm2 then shows a question
mark beside text drawn over part of a tab, so `cmd/morse` sets TAB3 on Linux and
macOS while the program runs.

The default keyer is the tap paddle, which needs no release events. The default
keys are Space for the straight key, `[` for dit and `]` for dah. The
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
decoder keeps each element as sent and ends a character after the silence the
learned rhythm gives, in dits of the set speed and never under three.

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
learner's keying on the keyer in use. A prompt keeps its time from the start
of its sitting, and a wrong character the one answered in its place. It saves
an answer once: the last 50 answers, each character's last 10 results and the
history on the progress pages are queries. `schema.sql` in `internal/store`
describes the tables. The write-ahead log
(`journal_mode=WAL`, `synchronous=NORMAL`) keeps a typical save under 1 ms on
the update loop. A crash of morse loses no saved answer; a power failure can
lose the newest ones and leaves the file whole. The user alone can read the
file.

The store writes its SQL by hand, through `database/sql`. A port to GORM passed
the same tests and came out no shorter: 1,070 lines against 1,040. GORM's
automatic migration renames no column and changes no existing check, and reports
no error. From v1, a numbered list of SQL migrations, run in one transaction from
the file's `user_version`, will bring an older database up to date.

A file that is no morse database, is damaged or has another format fails to
open, and the message names `morse reset all`, which renames that file to
`morse.db.bak` and starts over, settings included. It renames the file, since a
mistyped `-data` can name one of another program. A database it can read, it
clears, and keeps the settings. `train` also names the reset for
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

Progress resets by skill: listen, read, flash, send, or all, and within a skill
by material. The settings screen opens a reset screen with a row for each skill
and one for all, confirmed with Y; left and right on a row choose all of the
skill's courses or one material's. `morse reset [SKILL...]` does the same from
the command line, where each argument is a skill alone or a skill and material
such as `listen:groups`. Both take their materials from the menu rows, so the
command refuses a material its skill never plays, such as `read:words`. It asks
before clearing, and takes `-y` to skip the question. Resetting all of send
also clears the learned keying, the straight key dit length and each keyer's
rhythm (the gap lengths and, on a straight key, the dah length, in dits);
resetting one send material keeps it. A reset leaves the settings alone.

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
internal/stats/             practice totals, course summaries, trends and character records
internal/update/            update check against GitHub's latest release
internal/tui/               terminal frontend
internal/testutil/          test setup several packages' tests share
docs/                       the README's recordings
docs/demo/                  the recordings' tapes, and the program that writes their database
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

## Local CI

| target | runs |
|---|---|
| `make ci` | verify, release-check, dist |
| `make verify` | fmt-check, test, lint, vuln, deps-check |
| `make fmt-check`, `make fmt` | `gofmt -d`, `gofmt -w` |
| `make test` | `github.com/rakyll/gotest` with the race detector, which needs cgo and a C compiler |
| `make lint` | golangci-lint, installed to `bin/` and rebuilt for each Go version, once for each GOOS in `.goreleaser.yaml`. `.golangci.yml` enables errcheck, errorlint, govet, ineffassign, staticcheck, unparam, unused, gosec, funcorder, modernize with every analyzer, and testifylint with every checker |
| `make vuln` | govulncheck |
| `make deps-check` | fails when the Linux dependency graph contains purego |
| `make build` | `go build ./...`, outside `make ci` |
| `make dist` | `goreleaser build --snapshot`: the six release binaries, `CGO_ENABLED=0` on linux, darwin and windows for amd64 and arm64, written to `dist/` with each platform's license files. `make static-check` runs on each binary and fails the build |
| `make licenses` | `go-licenses save` for one platform, `LICENSE_OS` and `LICENSE_ARCH` (the host's by default), into `dist/licenses/OS_ARCH/`, plus Go's own `LICENSE` in `go/` and the word list's `NOTICE` in `words/` |
| `make static-check` | fails unless `go version -m` finds `CGO_ENABLED=0` in the build info of the binary at `STATIC_PATH` and, when `STATIC_OS` is linux, `file` reports it statically linked |
| `make demo` | VHS in Docker, outside `make ci`: records `docs/*.gif` from the tapes in `docs/demo/`, each on a fresh database that `docs/demo/main.go` writes. The container has no network and plays through the host's PulseAudio socket |
| `make release-check` | `goreleaser check` on `.goreleaser.yaml` |
| `make release-snapshot` | the release archives for HEAD, written to `dist/` without publishing |
| `make release` | publishes the GitHub release for the tag at HEAD; the release workflow runs it |

The Makefile pins each tool's version. `make help` lists every target.

Tests use `github.com/stretchr/testify`.

## Release

| workflow | runs on | does |
|---|---|---|
| `ci.yml` | every branch push and pull request | `make ci` on Linux |
| `platforms.yml` | a branch push or pull request that changes Go code, the modules, `cmd/`, `internal/`, `.gitattributes` or the workflow, and every release | `go test ./...` on macOS (Intel) and Windows |
| `release.yml` | a pushed tag that starts with `v` | `platforms.yml`, then `make verify release-check` and `make release` on Linux |

A newer run of `ci.yml` or `platforms.yml` cancels the branch's older one. GitHub
compares a push with the one before it, so a push that changes only documents
after a failed `platforms.yml` run starts no new one. The README has a badge for
each workflow, and the release repeats the tests.

The workflows name each action by commit, with its version in a comment.
`.github/dependabot.yml` asks once a month for updates to the actions and the Go
modules, one pull request for each kind. The Makefile's tool versions change by
hand. A release build uses no cache from another run.

`make release` runs GoReleaser through `go run`, which builds the six `make
dist` targets with `CGO_ENABLED=0` and `-trimpath`. Before each build GoReleaser
runs `make licenses` for that target, and after it `make static-check` on the
binary. It then publishes a GitHub release with:

- one archive per platform, tar.gz for Linux and macOS and zip for Windows,
  named `morse_OS_ARCH` with `macos` in place of Go's `darwin`. The name has no
  version, so the README links to the latest release's files. Each
  holds a folder with the binary, `README.md`, `LICENSE`, and a `licenses/`
  folder with the license files of every module that platform's binary links
  and of Go itself, as the MIT, BSD and Apache licenses require for binary
  copies.
- `checksums.txt`, the SHA-256 of each archive.
- release notes that link each platform's archive and list the commits since
  the previous tag.

GoReleaser's version drops the tag's leading `v`, so the build links
`v{{ .Version }}`, and `morse version` prints the tag as `go install` does.
A snapshot, from `make dist` or `make release-snapshot`, links the next
patch version's prerelease, such as `v0.4.2-SNAPSHOT-abc1234` after
`v0.4.1`, which the update check sorts after the last release.
Every file in an archive has the commit's time, so two builds of a commit with
the same Go give the same checksums. The workflow then attests the archives
listed in `checksums.txt` with `actions/attest-build-provenance`, which `gh
attestation verify` checks.

go-licenses reads GOOS and GOARCH to choose the dependency graph, so each
platform gets its own `make licenses`: Linux links pulse, while macOS and
Windows link oto, and macOS also links purego. go-licenses leaves out the
standard library, so the recipe copies `$(go env GOROOT)/LICENSE` beside the
modules' files. GoReleaser runs the license hooks in parallel, so the recipe
that installs go-licenses renames its own copy into `bin/`.

## Milestones

### Milestone 0: Repository and CI ✓

**Goal:** a repository where `make ci` gates every change.

**Result:** `make ci` passes, `make dist` writes six binaries, and `make
static-check` rejects a Linux build that links oto, which comes out
dynamically linked even with `CGO_ENABLED=0`.

### Milestone 1: Code and timing ✓

**Goal:** text in, exact element timelines out.

**Result:** the character table holds letters, digits, 18 punctuation marks
and 11 prosigns. Four prosigns share a pattern with a character: AR (`+`), AS
(`&`), BT (`=`) and KN (`(`). `PARIS` with its word gap spans 50 dits, and
60/FWPM seconds with Farnsworth spacing.

### Milestone 2: Audio ✓

**Goal:** clean, clickless tone from a static binary.

**Result:** the synthesizer plays through PulseAudio on Linux and through oto
on macOS and Windows. Both builds run on real machines, with no audio
measurements there. Measured on the Linux development machine (PipeWire, built-in audio)
from a recording of the default sink's monitor:

- `CQ CQ DE` at 20 WPM: all 20 marks and every gap land within 0.1 ms of the
  timeline, and the first mark arrives whole after the 100 ms lead-in.
- Output latency: 10.7 ms for a 5 or 10 ms request, 17.7 ms for 20 ms (the
  default) and 32.7 ms for 40 ms. At each setting `PARIS PARIS` at 30 WPM came
  through with all 28 marks within 0.5 ms of length.

### Milestone 3: Koch listening and reading drills ✓

**Goal:** a full Koch session without touching the mouse.

**Result:** Listen, Read and Flash run from the menu to the results on the
keyboard alone, progress saves after every answer, and a learner who passes
gets the next character. In a recording of Listen every mark came within 0.1
ms of its length.

### Milestone 4: Keying ✓

**Goal:** keyed characters decode correctly with live sidetone.

**Result:** Send takes a straight key, iambic A, iambic B and a tap paddle,
and `morse keytest` shows what the terminal reports.

- The decoder reads the whole Koch set keyed on a straight key at 15, 20 and
  25 WPM, 100 times at each speed, with generated uneven timing and a 10%
  speed drift, each run from a 20 WPM start.
- Key press to sidetone, over twelve presses in a pseudo-terminal: 14.8 to
  18.7 ms, median 16.2 ms, and the sink reported 2.7 ms more to the speaker.
  The terminal emulator's own handling of the key is not included.

### Milestone 5: Group copy ✓

**Goal:** copy five-character groups by ear, typed as they play, with the
Farnsworth spacing between characters.

**Result:** each character of a group counts as one answer, and a session
holds the fewest groups that reach its length.

- The drill aligns the answer with the group by edit distance, with a cost of
  one for a wrong, a missed and an extra character. Among the alignments with
  the fewest edits it takes one with the most matches. A comparison position
  by position would mark every character after a missed one wrong.
- Group answers record no response time: a character typed during a group
  trails its sound by the learner's copy-behind delay.

| sent | typed | scored |
|---|---|---|
| `KMRSU` | `KMSU` | R missed, 4 right |
| `KMRSU` | `KMRXU` | S wrong (X typed), 4 right |
| `KMRSU` | `KMSRU` | R missed, R extra after S, 4 right |
| `KMRSU` | `KXMRS` | X extra, U missed, 4 right |

### Milestone 6: Skills and materials ✓

**Goal:** a menu with one row per skill, where each row chooses its material,
so new materials add no rows.

**Result:** left and right change the highlighted row's material and save it,
and the row's letter or Enter starts it.

### Milestone 7: A course per material ✓

**Goal:** each material keeps its own Koch course, so finishing one material
never opens another at full difficulty.

**Result:** the database holds a course for each skill and material, the menu
row shows the course of its material, and a reset clears one course, a skill's
courses or all of them.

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
doing it: the material facts, the skill type, the settings save path, the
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

This stays open:

- 8 of the last 10 for the newest character, and one prompt in five asking for
  it, suit learners as they suit simulated ones: the newest character is known
  by the time the next arrives, and levels do not stall. The saved answers
  settle it, along with the 50 answers, the 90% and the 10 results.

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

### Milestone 13: Progress statistics ✓

P on the menu opens four pages over the saved answers: Activity, Courses, and
for one course Trend and Characters. `store.Sittings` and `store.CharAnswers`
query, `internal/stats` computes, and `internal/tui` draws.

- **Practice time** adds the time before each answer, a minute at most, so a
  morse left open adds one minute.
- **Days** are the learner's local days, and weeks start on Monday. A sitting
  counts on the day it starts. A run of days lasts through a day without
  practice until that day ends.
- **A trend** covers 10 days, weeks or months. It opens on the shortest of
  them that reaches back to the course's first answer. Speed and noise are
  those of the most answers in a span.
- **Response** is the median of the right answers' times. Items time no
  characters, so their courses leave it out.
- **A character's score** covers its last 100 answers, and the weakest comes
  first by (right + 1) / (answers + 2), so one wrong answer to a new character
  does not put it above one missed 30 times in 100.
- **A change** compares the last 100 answers with the 100 before, and shows
  past 2.5 standard errors. In 40,000 simulated comparisons of an unchanged
  85%, 1.1% passed.
- **The chart** draws its lines with `github.com/NimbleMarkets/ntcharts/v2`
  and its labels itself, since the library's sit up to a row away from the
  values they name.

Two years of heavy practice, 2,920 sittings and 109,500 answers in one course,
take about 0.16 s for each query on the development machine.

### Milestone 14: Free keying ✓

**Goal:** the learner keys whatever they like, with no prompt and no score,
and sees how it reads by standard timing.

- 14.1 Reading running text by the standard proportions. Done.
- 14.2 The screen and its choice on the Send row. Done.
- 14.3 The documents. Done.

**Result:** the run by hand passed. In simulation, textbook keying at 8 to 30
WPM reads clean but for at most one stray space in 1,000 words.

This stays open:

- Learners find the choice at the end of the Send row. The first testers settle
  it.

### Milestone 15: Easy installation (tabled)

**Goal:** as many people as possible install morse in one easy step, at no cost
to the project.

- 15.1 Install scripts for Linux, macOS and Windows.
- 15.2 Linux `.deb` and `.rpm` packages.
- 15.3 A Windows setup program.
- 15.4 The Microsoft Store.

[docs/plans/milestone-15.md](docs/plans/milestone-15.md) holds the direction and
what to settle before building. No work starts until the milestone reopens.

### Milestone 16: Tests on every platform ✓

**Goal:** a change that breaks morse on macOS or Windows shows before a release.

- 16.1 Tests that hold on macOS and Windows. Done.
- 16.2 The race detector in `make test`. Done.
- 16.3 The macOS and Windows tests, on code changes and before a release. Done.
- 16.4 Actions pinned by commit, and monthly dependency updates. Done.
- 16.5 Archives that come out identical when rebuilt. Done.
- 16.6 Download links for each platform in the README and the release notes.
  Done.

**Result:** the tests pass on all three systems, and v0.7.3 went out through
them. Every failure on macOS and Windows came from a test's setup.

These stay open:

- The macOS tests run on Intel, since GitHub's Apple silicon runners were too
  busy to take the job. They can move to `macos-latest` when those free up.
- Nobody has checked that the sound returns on Windows after the computer
  sleeps. morse treats a stream that takes no samples for three seconds as
  stopped, and its clock may run through sleep there, which would end the
  session. Look here first if a learner reports it.

### What comes next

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
- **More ways to connect a paddle, if users ask.** A remapping program covers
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
- **A speed of its own for Flash.** Flash runs at the character speed, 20 WPM by
  default. People read lamps more slowly than they copy by ear:

  | who | speed |
  |---|---|
  | a maritime academy's flashing light test for deck officers | 4 WPM |
  | airport identification beacons, with dits of 150 to 200 ms | 6 to 8 WPM |
  | the US Navy's standard rate for flashing light | 40 letters a minute, 8 WPM |
  | a skilled operator on a Navy signal searchlight | up to 15 WPM |

  - A Flash speed setting, 8 WPM by default. Listen, Read, Send and `morse play`
    keep the character speed.
  - To settle: the setting's range, whether the Farnsworth speed still widens
    the gaps in Flash groups, and whether the time limits and response times that
    Flash shares with Listen hold at 8 WPM.
  - Slow code invites counting dits and dahs, which the Koch method avoids by
    playing characters fast. A light is read at these speeds in use, so Flash
    accepts that.
- **Accessibility.** Learners with low vision, color blindness, photosensitivity
  or no sight can use every skill open to them. It would be a milestone of its
  own, and the first four parts are small:
  - Contrast. The colors are fixed and suit a dark background. WCAG asks for
    4.5:1 for text. The gray of hints and labels has 3.6:1 on a `#1E1E1E`
    background, and on white the green has 2.5:1 and the lit lamp 1.5:1. The
    colors should follow the terminal's background, or its own palette.
  - Color blindness. Underlines, shapes and words mark everything that red and
    green mark. A pair such as blue and orange would also set the two apart by
    color. Check by hand: each screen through a color blindness simulator, and
    under `NO_COLOR`.
  - Flashing light. At 20 WPM the lamp lights about eight times a second in a
    run of dits. WCAG allows three a second, or more when the flashing area is
    small. Flash at a speed of its own, the item above, brings 8 WPM and just
    over three a second.
  - Large text. Each screen should stay readable in the few columns and rows a
    large font leaves, or say what size it needs.
  - A screen reader. A full-screen terminal program redraws lines, which a
    screen reader reads out of order or repeats. A mode that prints one line at
    a time would suit it, for Listen and Send, and the engine has no screen code
    in its way. The reader's speech and the Morse must not overlap. Blind
    operators should try it before the design settles.
- **More statistics, if learners ask.** The straight key's speed and rhythm
  over time, which needs new columns since the database keeps the latest
  rhythm alone; one character's record across a skill's courses; and the
  figures as a file for a spreadsheet.

## Open decisions

- **The most time that counts as practice.** One minute covers the gap between
  answers in ordinary practice, by estimate: the longest phrase plays for 23 s.
  The share of longer gaps in learners' databases decides whether it stays.
- **The latency query.** The query before each Listen and Send prompt runs on
  the update loop, so a sound server that answers slowly can hold up the
  screen. A measurement against a loaded server decides whether the query
  moves to a command.
- **`keyer` as a module of its own.** No Go library offers iambic keying or an
  adaptive straight key decoder, and the nearest Go project is GPL. The module
  would hold `keyer`, the packages it imports (`code`, `timing` and `enum`,
  which needs `go-humanize`), and `audio`, which plays its paddle. A new
  paddle input would change `keyer`, and with a separate module that change
  would cross two repositories.
