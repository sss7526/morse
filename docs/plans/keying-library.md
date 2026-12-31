# Keying as a library

Status: tabled until a program needs it. That program then takes the place of
the chat in step 4, and tests the interface with a real use.

**Goal:** other Go programs can import morse's keying: a CW chat, a translator,
a radio keyer. morse itself keeps working as it does.

**Why:** a search of pkg.go.dev and GitHub found one Go package with iambic
keying, tied to a program of its own, and none that reads a person's keying from
key times.

| package | does | near it |
|---|---|---|
| `G0WCZ/cwc` | iambic keying, modes A and B, and CW over a network, on a Raspberry Pi | the keyer reads the program's own settings and polls; GPL-3; last commit in 2020 |
| `scottmcleodjr/cwkeyer` | sends typed text, through a serial line or a beep | no paddles, no reading |
| `Super-Morse/morse-dsp` | reads Morse from audio samples and estimates the speed | no key input |
| `alwindoss/morse`, `martinlindhe/morse` | text to patterns and back | no timing |

| step | adds | checked by |
|---|---|---|
| 1 | learning split from keying | the tests of today, moved |
| 2 | element times and speed changes on a paddle | `keyer` and `audio` tests |
| 3 | a reader that follows the sender's spacing, and prosigns in `code` | `keyer` and `code` tests |
| 4 | a CW chat for two people | its tests, then a run by hand |
| 5 | the public packages | `make ci`, and a program outside the module |
| 6 | the documents, a review and its fixes | `make ci` |

Each step is one commit on `main`, and step 1 is two: the file moves alone, then
the rest. Before each, run `make fmt` and `make ci`. Everything stays under
`internal` until step 5, so steps 1 to 4 promise nothing to anyone.

## What a program gets

| import | holds |
|---|---|
| `github.com/sss7526/morse/code` | characters, prosigns, text to patterns and back |
| `.../timing` | speeds, Farnsworth spacing, text to key-down and key-up times |
| `.../keyer` | paddles, and a reader of keyed text |
| `.../audio` | the tone, its key and its hiss, as samples |

| program | from the library | its own |
|---|---|---|
| CW chat | all four | the network, the sound output |
| text to Morse | `code`, `timing`, `audio` | the sound output |
| Morse audio to text | `keyer`, `code` | finding the tone in the audio |
| radio keyer | `keyer`, `timing` | the serial port, and a clock that calls `Next` |

## Decisions

**D1. The packages stay in this repository and this module.** A separate
repository, or a second module here, would need its own release before each morse
release that changes both: `go install` refuses a module with a `replace` line,
so morse could build only on a published library. An outside program that
imported `keyer` pulled in one other module, and D3 removes it.

- The cost: an importer needs morse's Go version. The code itself builds with
  the Go 1.23 language.
- The cost: morse v1 freezes these packages too. Until v1 any release may change
  them, and the README says so.

**D2. Learning goes to `internal/keying`.** `Keying`, `Profile`, `Hand`,
`Rhythm` and items read a drill's answer against its prompt. Only a trainer has a
prompt. `keyer` keeps the paddles and gains `Reader`, which needs no profile.
Free keying uses `Reader`, as a chat does.

**D3. `keyer` imports only `code`, `timing` and `internal/measure`.**
`ParseKind` goes, since it brings in `enum` and `go-humanize`. Its two callers use
`enum.Parse("keyer", s, keyer.Kinds)`.

**D4. A paddle's element carries its time, on the clock that calls `Next`.** The
network formats of CWCom, Vail and DECW all send the lengths of marks and
spaces. In a trial on the synthesizer's clock, consecutive elements at 20, 23 and
37 WPM were at most 15 µs from their exact spacing, while a time taken when the
element arrives can be one render call late, 5.3 ms.

- morse's drills keep the arrival time in this work. Moving them to the new
  time changes what they learn, so it waits on what logs from learners show.

**D5. A program that receives marks gives the reader their lengths.** Read from
arrival times at 20 WPM, text survived ±15 ms of network delay, had 3% errors at
±20 ms and 25% at ±25 ms. The sender's own lengths carry no such error.

**D6. `Reader` can follow the sender's spacing.** Farnsworth spacing sent to a
reader set to standard gaps reads as `C Q C Q D E`. With `FollowSpacing`, the
latest 20 gaps after a character divide into two classes, by the method that
already divides dits from dahs, and a word ends at the middle of the two. The
figures are below.

- Free keying leaves it off: it shows how the learner's spacing reads to another
  operator.
- It needs five gaps, so the first word or two can still break up.

**D7. `code.Read` reads prosigns.** `Decode` knows characters alone, so SK reads
as nothing. `Read` returns the character, except that `+`, `&` and `(` read as AR,
AS and KN, and falls back to the prosigns. `=` stays `=`. On all 1,022 patterns of
up to nine elements it returned what free keying shows today.

**D8. The chat proves the interface, and stays an example.** It lives in
`examples/chat`, in this module. No release builds it. It holds no code from
`internal` but the sound output, and a lint rule checks that.

## The spacing rule

Word breaks read wrong, per 100 gaps, over 300 runs of simulated sending. "Hand"
varies each gap by 15% or 25%. "Spelled" is a callsign sent as single letters,
with few gaps inside words.

| sender | set speed's cut | typical gap | **two classes** |
|---|---|---|---|
| chat, standard spacing | 0.0 | 0.0 | **0.0** |
| chat, standard, hand 15% | 0.5 | 0.5 | **0.5** |
| chat, standard, hand 25% | 4.5 | 5.2 | **4.6** |
| chat, Farnsworth 18/8 | 63.6 | 1.7 | **1.7** |
| chat, 18/8, hand 15% | 63.6 | 2.1 | **2.0** |
| spelled, 18/8 | 5.0 | 75.0 | **0.0** |
| spelled, 18/8, hand 15% | 5.0 | 74.3 | **1.8** |
| spelled, 18/8, hand 25% | 5.0 | 67.4 | **18.6** |

"Typical gap" takes the gap 40% of the way up as one between letters, the rule
`Timing` uses. The cut never falls below the set speed's in either rule.

## Step 1: the split

A prototype of steps 1 to 3 gives the files below. With the tests moved and
renamed to follow it, every package passed but for
`TestSentDeliversElementsUntilClose`, which compares the elements on `Sent` and
needs step 2's new type.

| file | holds |
|---|---|
| `internal/keyer/keyer.go`, `element.go` | as today, without `ParseKind` |
| `internal/keyer/char.go` | `Mark`, `Char`, `Gaps`, `NewChar` |
| `internal/keyer/paddle.go` | the paddles, with `NewPaddle` exported |
| `internal/keyer/reader.go` | `Reader`, from `text.go` |
| `internal/keying/` | `keying.go`, `decoder.go`, `item.go`, `rhythm.go`, and their tests |
| `internal/measure/measure.go` | `Split`, `GeoMean`, `ExpMean`, `Mean`, `Positive`, `Toward`, `Follow`, `ClampDit`, `Dit`, `Dah` |

```go
// ReaderOptions sets how a Reader reads.
type ReaderOptions struct {
	// Speed gives the standard gaps, and the dit the reader starts from.
	Speed timing.Durations
	// Dit starts the reader at a sender's known dit. Zero starts at Speed's.
	Dit time.Duration
}

func NewReader(o ReaderOptions) *Reader
func (r *Reader) Down(at time.Time) (Char, bool)
func (r *Reader) Up(at time.Time)
// Add records a whole mark. One with no Element is read by its length.
func (r *Reader) Add(m Mark) (Char, bool)
func (r *Reader) Deadline() (time.Time, bool)
func (r *Reader) Flush(now time.Time) (Char, bool)
func (r *Reader) Partial() string
func (r *Reader) Timing() TextTiming
func (r *Reader) Reset()

// Follow classifies a mark against dit, for dahs of dah dits, and returns the
// dit moved by it.
func Follow(dit, length time.Duration, dah float64) (long bool, next time.Duration)
```

- `Reader` holds its own key state and marks in place of a `decoder`. Both take
  `measure.Follow`, so the rule for a single mark has one home.
- `keying.Keying` loses `ReadText` and `Timing`.
- In `tui`, `keyState` gains `kind` and `paddle`, and its `keying` is nil in free
  keying. `freeScreen` holds a `keyer.Reader`, started from the profile's dit.
- `store` and `tui.Config` import `keying` for `Profile`. The database is
  unchanged.

Tests: today's move with their code. `text_test.go` becomes `reader_test.go` and
keys a `Reader`. `TestTextIgnoresTheLearnedRhythm` goes, since a `Reader` takes no
rhythm. New: `TestReaderAddMatchesDownAndUp`, `TestFollow`.

## Step 2: times and speed

```go
// Sent is an element a paddle sent.
type Sent struct {
	Element Element
	// At is when the element started, on the clock that calls Next.
	At time.Duration
	// Mark and Space are its length and the silence after it.
	Mark, Space time.Duration
}

type Paddle interface {
	Press(Element)
	Release(Element)
	Next(at time.Duration) (mark, space time.Duration, ok bool)
	Sent() <-chan Sent
	// SetSpeed changes the speed from the next element on.
	SetSpeed(timing.Durations)
	Reset()
	Close()
}
```

- `audio.Synth` calls `Next(s.duration(s.pos))`, and `audio.Keyer` takes the same
  argument.
- `Reader.Add` takes its dit from a mark that has an element: its length, or a
  third of a dah's. A speed change then moves the reader's deadlines too. The
  prototype lacks this.
- `tui.waitElement` passes on `Sent.Element` alone.

Tests: `TestSentCarriesTheClocksTime`, `TestSetSpeedStartsAtTheNextElement` for
each paddle, `TestReaderFollowsAPaddlesSpeed`, and in `audio`
`TestKeyerGetsTheSampleTime`.

## Step 3: spacing and prosigns

```go
// FollowSpacing ends words by the sender's own gaps once enough have come.
// It is a field of ReaderOptions.
FollowSpacing bool

// wordCut returns the gap, in dits, that ends a word.
func (r *Reader) wordCut() float64

// Read returns what a keyed pattern reads as in running text (package code).
func Read(pattern string) (Symbol, bool)
```

- `wordCut` uses `measure.Split` with `wordRatio` as its least ratio. It returns
  the set speed's cut until both classes hold a gap.
- `tui.patternLabel` becomes a call to `code.Read`, and `free.go` drops `koch`.
- `drill` keeps `Decode`, so a drill's answers and statistics stay as they are.

Tests: `TestReaderFollowsFarnsworthSpacing` at 12, 8 and 5 WPM,
`TestReaderKeepsStandardSpacing`, `TestReaderFollowsSpelledLetters`,
`TestReaderStartsAtTheSetSpacing`, `TestReadPrefersProsigns`,
`TestReadKeepsTheEqualsSign`.

## Step 4: the chat

`examples/chat` connects two people. One listens and the other connects:

```
go run ./examples/chat -listen 127.0.0.1:7373
go run ./examples/chat 127.0.0.1:7373
```

| part | does |
|---|---|
| typing | Enter sends the line as Morse at the set speed |
| paddle | `[` and `]` key dits and dahs, iambic where the terminal reports releases and tap elsewhere |
| Up and Down | change the speed, 5 to 40 WPM |
| screen | what each side sent, as text, and the speed |
| sound | both sides, through `audio.Synth` |

- **The wire.** TCP, one JSON object a line for each mark, sent when the mark
  ends: `{"at":1240,"mark":180}`, in milliseconds since the sender connected.
- **Playing.** The first mark waits 300 ms, and each later one keeps its distance
  from the one before. A late mark plays at once.
- **Reading.** `Reader.Add` takes the sender's times, with `FollowSpacing` on. A
  tick at `Deadline` calls `Flush`.
- **Safety.** It listens on the address given and defaults to none. It takes one
  peer, lines of up to 200 bytes, marks of 1 ms to 10 s, and times that increase,
  and hangs up on anything else. Only text from `code` reaches the terminal. The
  README of the example says that it neither encrypts nor asks who connects.

Files: `main.go`, `wire.go`, `screen.go`, `sound.go`. Tests, over `net.Pipe`:
`TestTypedTextArrives`, `TestAPaddlesTextArrives`,
`TestASpeedChangeMidLineReads`, `TestWireRefuses` over the bad lines.

**The gate.** Any helper the chat had to write to use the keyer gets a look
before step 5: it goes into the library, or this plan says why not.

## Step 5: the move

- `git mv` in a commit of its own: `internal/code`, `internal/timing`,
  `internal/keyer` and the synthesizer's files of `internal/audio` to the root.
- `internal/audio/output` becomes `internal/output`, and `timing/timingtest`
  becomes `internal/timingtest`, so neither turns public.
- `koch`, `drill`, `keying` and `measure` stay internal.
- `depguard` in `.golangci.yml`: `examples/` may import `internal/output` and no
  other internal package, and the public packages may import only one another,
  `internal/measure` and the standard library.
- Package comments and one `Example` test each for `code`, `timing`, `keyer` and
  `audio`. pkg.go.dev shows both. Comments lose their references to Send
  sessions.
- A throwaway module outside the repository imports the four, reads text with a
  `Reader`, and builds for Linux, macOS, Windows and `js/wasm`.

## Step 6: the documents and the review

- README: a short "Use it from Go" section: the four imports, one example of
  reading keyed marks, the Go version, and that any release before v1 may change
  them.
- CONTRIBUTING.md: the layout. docs/design.md: D1, D2 and D4 with their reasons.
- ROADMAP.md: the entry goes.
- The review, its fixes, and the zen checks.

## Run by hand

1. morse: Send characters, words and free keying, on the straight key and on
   iambic in kitty. Nothing should look or feel different.
2. The chat, twice on one machine: typed text both ways.
3. The chat with a paddle on one side, and a speed change in the middle of a
   word.
4. The chat between two machines on Wi-Fi.
5. morse with a database from before the change: the learned rhythm still reads.

## Open until it runs

| question | settled by |
|---|---|
| 300 ms is enough of a wait over Wi-Fi | hand run 4 |
| Real operators' spacing divides as cleanly as simulated spacing | hand run 3, then users |
| At 5 and 8 WPM the reader, started at 20, got the first letter wrong | whether that bothers anyone; `ReaderOptions.Dit` avoids it for a known sender |

## Left out

| what | why |
|---|---|
| bug and ultimatic modes, swapped paddles, weighting | each fits behind `Paddle` later without changing it; no program here needs one yet |
| finding a tone in audio | `morse-dsp` does it, and it shares no code with keying |
| a serial port | it needs a library and a device to test on |
| the sound output as a public package | its choices, such as no ALSA, are morse's |
| Vail, CWCom or VBand support in the chat | the example shows the library; a client for a service is a program of its own |
