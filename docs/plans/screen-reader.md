# Screen reader mode

Status: steps 1 to 3 are built. Blind operators try them before steps 4 to 6 start.

**Goal:** a blind learner can start morse, practice Listen and Send, hear their results and
change their settings through the screen reader they already use.

**Today:** morse draws whole screens. This is what Orca 46.1 spoke in GNOME Terminal:

| screen | spoken |
|---|---|
| menu, second press of Down | the row left behind and its level, then the new row |
| settings, on opening | every row, the blank lines and the key help, in one piece |
| Read, on starting | the header, the panel's border and empty lines, "Get ready", the grid and the help |
| Read, the prompt | the pattern as block characters |

Plain lines and two small Bubble Tea programs then tested other ways to write:

| output | spoken |
|---|---|
| Bubble Tea without its renderer: a new line, the text, and the cursor left at its end | all five lines once and complete, four of them within 11 ms of their key |
| the text, then a new line | nothing, with no key pressed before it |
| Bubble Tea drawing one line in place, with its cursor at the end | the first two lines complete; the third twice, first in part, because the renderer rewrites only the cells that change |

| step | adds | checked by |
|---|---|---|
| 1 | spoken names for characters and patterns | `code` tests |
| 2 | the mode, its switch, the menu and the settings | `tui` and `cmd/morse` tests, Orca |
| 3 | Listen and Send with characters and prosigns | `tui` tests, Orca, blind operators |
| 4 | the other materials | `tui` tests, Orca |
| 5 | results and progress in words | `tui` tests, Orca |
| 6 | straight and iambic keys | `tui` tests, by hand |
| 7 | the documents, a review and its fixes | `make ci`, the run by hand |

## Decisions

**D1. The screen reader speaks.** morse writes lines of text and holds no voice of its own.
Learners keep their voice, speed, language and braille display.

**D2. Lines come from the same screens.** `Config.Say` takes a line, as `Config.Log` takes a
record, and a nil one writes nothing. The screens call it where something happens: a row is
selected, a prompt comes, an answer is scored. The drill's states, timing and saving stay in
one place.

**D3. Bubble Tea runs without its renderer.** `tea.WithoutRenderer` is its mode for programs
that print plain lines. Each line goes out whole, as a new line followed by the text, with
the cursor left at its end. Bubble Tea sets up the terminal only with a renderer, so
`withRawInput` in `cmd/morse` does it through `term.MakeRaw`, which also turns on the Windows
console's terminal input. Linux is tested. Windows and macOS build and are untested.

**D4. `huh` stays out.** It is the one Charm library with an accessible mode, which asks
questions one line at a time and waits for Enter. A drill needs each key at once, and the
settings already step through rows that can speak. It would add a dependency for one screen.

**D5. Morse and speech never play together.** morse cannot know when a screen reader stops
speaking, so it never starts Morse by itself after a line that speaks:

- A right answer in Listen says nothing, and the next prompt plays after the usual pause.
- A wrong answer, a new character or an unlock says its line and waits. Enter goes on, and
  Tab plays the comparison. A prompt still sounding stops before the line.
- In Send the prompt is a line, and the learner's first key starts the sound.

Screen readers stop speaking at a key press by default, so the key that starts the Morse
also ends the speech. The run by hand checks this in each reader.

**D6. Listen and Send only.** Read shows a pattern and Flash a lamp. The menu leaves both out
in this mode.

**D7. A character speaks as its name and its spelling word**, as in `B, bravo`. B, D, E, G, P
and T sound alike in synthetic speech. Punctuation speaks as a word, since a screen reader
can be set to skip it. A pattern speaks as `dah dit dit dit`.

**D8. No response time in Send.** The time to hear the prompt depends on the learner's speech
rate, which morse cannot see. Send records none in this mode, as groups and words record
none. Listen times as it does now: its prompt is sound.

**D9. Three ways to turn it on.** The flag `-screen-reader` for one run, a setting that stays,
and the environment variable `ACCESSIBLE`, which `huh`'s documentation uses for the same
purpose. The first line morse writes in the mode says how to keep it on. morse does not look
for a running screen reader: each system has its own way to ask, and a wrong guess would take
the screens from a learner who sees them.

**D10. Tap paddle first.** The renderer asks the terminal for key releases, and this mode has
none. Step 6 writes the request itself, through `x/ansi`.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Steps 1 to 3

Built: `code.Spoken`, `internal/tui/speech.go` for the lines, `spokendrill.go` for the drills.
Where the mode stands until the later steps:

- The menu offers Listen and Send with characters and prosigns, and leaves out free keying.
- `P` says that the progress pages have no spoken form. Results say the score, the unlocks and
  the level.
- The settings leave out the Flash speed and the colors.
- `?` says the keys and `.` says the last line again, wherever neither can be an answer or is
  one of the learner's own keys.
- The keyer is the tap paddle, whatever the setting.
- Orca 46.1 in GNOME Terminal speaks each line once and whole, about 10 ms after morse writes
  it: the menu, the settings, a Listen and a Send session and their results. The keys came
  from a script, so whether a key press stops the speech is still to be heard.

### Step 4: the other materials

- The prompt in Send speaks as a word, then spelled: `CQ. Charlie, quebec.`
- Feedback names the wrong characters: `2 of 5 wrong. Third: L, lima, you typed R, romeo.` A
  phrase gives its wrong words.
- While the learner types, Backspace says the letter it removes.
- Tests: the lines for each material, for a missed, an added and a replaced character.

### Step 5: results and progress

- Results: the score, the unlocks, the level, then the characters under 90%, weakest first,
  one for each press of Down.
- Progress: a line for each course, and in a course its level, its score and its weakest
  characters with what the learner answered instead. The charts stay out.
- Tests: the lines for a session with and without mistakes, and for a course with no answers.

### Step 6: straight and iambic keys

- `withRawInput` asks for key releases with `ansi.PushKittyKeyboard` and takes the request
  back at the end. The app reads the terminal's reply as it does now.
- Orca's terminal support speaks "space" for each press of Space, by its source code. The
  straight key's default is Space, so the mode suggests another key if the run by hand
  confirms it.
- Tests: the request and its end are written once each, also after a panic.

### Step 7: documents

- `README.md`: a section near the top, in plain sentences without tables, that says how to
  start the mode and which keys it uses.
- `morse help` names the flag.
- `PLAN.md`: the rules of D2, D3 and D5 under Frontend.
- A review and its fixes, then this file goes.

## Checks with tools

| system | reader | how to record what it speaks |
|---|---|---|
| Linux | Orca | `orca -u DIR --debug-file FILE`, then the `SPEECH OUTPUT` lines of the file |
| Windows | NVDA, in Windows Terminal and conhost | its speech viewer |
| Windows | Narrator | by ear |
| macOS | VoiceOver, in Terminal and iTerm2 | its caption panel |

- `-u` keeps Orca's own settings out of the test. Orca also turns on GNOME's
  `org.gnome.desktop.interface toolkit-accessibility` and leaves it on, so set it back after
  each run.
- Orca learns of keys from the desktop. Keys that a script writes to a pseudo-terminal reach
  morse and stay unknown to Orca, so silence after one proves nothing. Press real keys, or
  test lines that need none.
- Orca speaks from whichever window has the focus. Leave the desktop alone during a run.
- Orca allows one copy for each user, and a GNOME session without a screen (`gnome-shell
  --headless`) did not get it to start.
- `go test` holds the text of every line, so the readers only need to confirm that they speak
  it.

## Run by hand

1. With the display off: start morse, finish a Listen session and a Send session, change the
   speed, and quit.
2. Press Enter while a long line is being spoken. The speech stops and the Morse plays alone.
3. NVDA with audio ducking on: the Morse stays loud enough to copy.
4. The same with a braille display, if a tester has one.

## Open questions

Blind operators answer these:

- Whether the spelling words help, or slow a learner who knows the voice well.
- Whether silence after a right answer is enough, or a short tone should mark it.
- Whether Send should offer its prompts as Morse, so that a session needs no speech.
- Whether the key pressed should be spoken before the verdict.
- Whether the samples that the tone, volume and noise settings play cover the spoken value.
- Whether the hiss of the noise setting, which goes on under the lines, hides them.
- Which systems and readers they use, which sets the order of testing.

Possible testers: Handiham, a program for operators with disabilities, the contacts on the
ARRL's page of resources for the disabled, and the blind operators who work on screen reader
support for WSJT-X.
