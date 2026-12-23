# Milestone 19: A diagnostic log

Status: planned. It needs nothing from milestones 17 and 18.

**Goal:** `morse -log FILE` writes a file that shows what morse received, what it
did, when, and what failed. Someone who reads a bug report can work from the file
without asking for more. For a paddle character that came out wrong, it says
whether the hands, the sound delay or the keyer caused it.

**Why:** some failures leave no trace today, and others look alike.

| what happens | what is left today |
|---|---|
| a crash in the sound code | its message, without the place in the code |
| a crash elsewhere | a stack trace on the terminal, gone when the window closes |
| a failed delay query or update check | nothing |
| a screen that freezes for a moment | nothing |
| a misread character | the letter, with no way to tell a late thumb from a late speaker |

| step | adds | checked by |
|---|---|---|
| 1 | the file, the start, crashes and errors | `diag` and `cmd` tests |
| 2 | the terminal, the sound's health and slow moments | `diag` and `tui` tests |
| 3 | sessions, prompts, answers and straight key marks | `tui` tests |
| 4 | paddle times, the replay and the verdict | `keyer`, `diag` and `tui` tests |
| 5 | the README, `SUPPORT.md`, the issue forms, a review and its fixes | `make ci`, then the run by hand |

Each step is one commit on `main`. Before each, run `make fmt` and `make ci`.

## What it records

| record | holds | answers |
|---|---|---|
| `start` | version, system, architecture, Go version, flags given | which build, and how it was started |
| `terminal` | `TERM`, `TERM_PROGRAM`, size, colors, key releases, and whether tmux or SSH sits between | a broken screen, a missing keyer |
| `settings` | speeds, keyer, tone, noise, session length, and each change | what the learner had set |
| `data` | time to open and load, answers held, a lock or format warning | a slow or failed start |
| `sound` | the output, delay asked for and measured, render calls, longest wait | silence, stutter, delay |
| `error` | any failure, those morse passes over included | what failed first |
| `crash` | the message and the stack, from the screens and from the sound code | where it crashed |
| `slow` | what the program was doing, for any step over 50 ms | a freeze, a late lamp or prompt |
| `session`, `end` | the course, level, unlocks, and the learned dit and rhythm before and after | a course that will not move on, a rhythm that went wrong |
| `prompt`, `answer` | the character, the answer, the response time | a wrong score |
| `mark`, `paddle`, `element` | each key's times | a misread |
| `summary` | each character's misses and their causes | hands, delay or keyer |

An hour of paddle practice comes to about 1 MB, at some 700 characters and a
dozen records of 100 bytes for each.

## What the file looks like

```
t=0.0 msg=start time=2026-12-28T19:04:11-05:00 version=v0.8.0 os=linux arch=amd64
t=0.2 msg=terminal term=xterm-kitty size=120x40 releases=true tmux=false ssh=false
t=0.4 msg=settings wpm=20 fwpm=0 keyer=iambic-b tone=600 noise=0
t=8120.6 msg=session course="send characters" level=12
t=9012.3 msg=prompt n=1 char=U delay=18.9
t=9640.2 msg=paddle key=dit down=true
t=9702.8 msg=paddle key=dah down=true
t=9810.1 msg=paddle key=dit down=false
t=10011.7 msg=paddle key=dah down=false
t=10260.4 msg=answer n=1 char=U keyed=R right=false cause=hands dah_down=43.7 dit_up=151.0 iambic_a=A
t=61240.0 msg=summary char=U asked=9 right=4 keyed="R 2, F 2, V 1" hands=3 delay=2 keyer=0
```

`t` is in milliseconds since the start. A record for each element the paddle
sends sits between those shown.

## What makes a U go wrong

In iambic B at 20 WPM a dit lasts 60 ms. For U the learner holds the dit paddle,
adds the dah paddle, and lets the dit paddle go. Times run from the start of the
first dit, as heard. Each came from running morse's keyer a millisecond at a
time.

| slip | comes out as | right at no delay | at 20 ms delay | at 40 ms |
|---|---|---|---|---|
| dah pressed too soon | R | from 121 ms | from 101 ms | from 81 ms |
| dah pressed too late | V | to 240 ms | to 220 ms | to 200 ms |
| dit let go too late, mode B | F | to 240 ms | to 220 ms | to 200 ms |
| dit let go too late, mode A | F | to 480 ms | to 460 ms | to 440 ms |

- The keyer decides each element before the learner hears it, by the sound delay.
  The room stays 120 ms wide and moves earlier.
- Mode B adds a dit when the dit paddle is still down as the dah starts. Mode A
  gives twice the time to let go. A dah pressed too soon comes out as A there.

## Decisions

**D1. The log is a flag, `-log FILE`, on `train`.** It is off otherwise, and
starts no file on its own. The file is created for the learner alone (0600), and a
second run appends.

- morse opens it before the lock and the database, so a start that fails is in the
  file.
- morse refuses to start when it cannot open the file, since a learner who asks
  for a log needs to know. A write that fails later puts a notice on the results
  screen and ends the log.
- `play` gets none: its errors print, and `-v` prints its delay.

**D2. Text records through `log/slog`.** A person can read them and paste them
into an issue. One took 0.8 µs to write in a benchmark, so the update loop
writes them itself, and a crash loses none. Go's logger is enough: a record is a
name and its values, and the table above lists them all. A new record starts as a
row in that table.

**D3. The audio goroutine writes nothing.** A wrapper around the paddle notes the
time of each `Next` that sends an element, and hands it over a channel. A note took
42 ns. A full channel drops notes and counts them, and the count goes in the log.

**D4. The verdict comes from replays.** After each character on an iambic
paddle, `diag` runs the keyer again on the recorded presses:

| replay | reads | verdict |
|---|---|---|
| as recorded | something other than what the keyer sent | `keyer`: a bug in morse |
| each press earlier by the sound delay | the character asked for | `delay` |
| each press earlier by the sound delay | anything else | `hands` |

A third replay, in the other mode, gives `iambic_a` or `iambic_b`: what the same
hands would have sent there.

In simulation, for U in mode B, 4,000 tries each. "Scatter" is the standard
deviation of each press and release.

| scatter | delay | missed | of those, `delay` | `hands` | mode A reads U |
|---|---|---|---|---|---|
| 15 ms | 20 ms | 9% | 92% | 7% | 99% |
| 30 ms | 20 ms | 29% | 47% | 52% | 83% |
| 45 ms | 20 ms | 42% | 26% | 73% | 64% |
| 30 ms | 40 ms | 51% | 69% | 30% | 94% |

**D5. `delay` means the sound delay morse measures, and the log says so.** A key
press also takes time to travel through the keyboard, the system and the
terminal, and nothing reports how much. That time moves the room the same way,
so `hands` can include some of it. A learner also adapts to a delay with
practice, so the verdict on one character proves little. The summary counts
many.

**D6. The verdict covers single characters on an iambic paddle.** A straight key
has no keyer to blame, and its log holds each mark's length, the dit it was read
against and the gap that ended the character. Words log their times without a
verdict.

Free keying has no prompt to judge by. Each character it reads from an iambic
paddle still logs `dah_down`, `dit_up` and what the other mode reads, so someone
who keys one letter over and over can see which slip repeats.

**D7. The log leaves out callsigns, except what someone keys freely.**

- My calls sessions log no prompts, answers or key times. Nor does a phrase that
  holds the learner's callsign or a contact's. The record says `withheld=true`.
- Free keying logs its times, and those spell whatever was keyed. The README and
  `SUPPORT.md` say so.
- The home folder's path reads as `~`, in errors too.
- Only bound keys are logged by name. Any other key is `other`.

**D8. It times the program itself.**

- Around `Synth.Render`, a wrapper counts calls, and keeps the longest call in
  samples and the longest wait between calls. Each prompt logs them and starts
  them again. A stutter and an outsized buffer on Windows or macOS then show.
- Around `App.Update` and `App.View`, a timer logs `slow` past 50 ms, with the
  message's type and the screen. The delay query and each save run there, so the
  file shows whether a loaded sound server holds up the screen, an open question
  in PLAN.md.
- A Flash prompt logs how late its latest lamp edge came.

**D9. A crash goes in the file before it ends the program.** `App.Update` and
`App.View` recover, log `crash` with the stack, and panic again, so Bubble Tea
still restores the terminal. `output.guard` keeps the stack beside the message it
keeps today, and a stopped stream logs it. A panic in a Bubble Tea command stays
on the terminal alone.

**D10. Failures morse passes over are logged.** `update.Checker` and
`Config.measureLatency` drop their errors by design, since the learner can do
nothing about them. Each gets an `error` record and still says nothing on screen.

## Step 1: the file

`internal/diag/log.go`, with `log_test.go`:

```go
// Log writes diagnostic records. A nil Log writes nothing.
type Log struct{ ... }

// Open appends to the file at path, which it creates for the user alone. now
// gives the times.
func Open(path string, now func() time.Time) (*Log, error)

func (l *Log) Record(msg string, args ...any)
// Err returns the error that ended the log, or nil.
func (l *Log) Err() error
func (l *Log) Close() error
```

- A `slog.TextHandler` with `ReplaceAttr` writes `t` in place of the time and
  leaves out the level. It turns the home folder into `~` in every value.
- `cmd/morse/train.go` opens the log first, writes `start`, `data` and
  `settings`, and passes it as `tui.Config.Log`. `settings` never holds the
  callsigns or key bindings.
- `Config.keep` logs each failed save. `Config.checkSound` logs a stream that
  stopped, with the stack `output.guard` kept.
- `update.Checker` gains `Failed func(error)`, which `train` sets to log.
- `tui/log.go` holds the crash recovery of D9.

Tests: `TestLogWritesTheTimeSinceTheStart`, `TestLogAppends`,
`TestLogIsForTheUserAlone` (skipped on Windows), `TestLogHidesTheHomeFolder`,
`TestNilLog`, `TestLogStopsAtAFailedWrite`, `TestTrainRefusesALogItCannotOpen`,
`TestTrainLogsAStartThatFails`, `TestStartHoldsNoCallsign`,
`TestACrashIsLoggedAndPassedOn`, `TestGuardKeepsTheStack`,
`TestCheckerReportsAFailedFetch`.

## Step 2: the program's health

- `internal/diag/meter.go`: `Meter`, which wraps an `output.Render`, and
  `Meter.Take() (calls, maxSamples int, maxWait time.Duration)`, on atomics.
- `tui/log.go` times `Update` and `View`, and logs `terminal` on the first window
  size, on a new size, and when key releases first show.
- `Config.measureLatency` logs `sound` for each query and `error` when one fails.
- `Config.change` logs the settings it changed, callsigns by name alone.

Tests: `TestMeter`, `TestSlowUpdateIsLogged`, `TestQuickUpdateIsNot`,
`TestTerminalIsLoggedOnce`, `TestAFailedDelayQueryIsLogged`,
`TestAChangedCallsignIsNotShown`.

## Step 3: the sessions

- `drill.go` logs `session`, `prompt`, `answer` and `end`. `free.go` logs
  `session` and each `char` read.
- `session` and `end` hold the level, the 90% window, the newest character's
  score, and in Send the learned dit and rhythm.
- An `answer` in Listen, Read and Flash holds the character, the answer and the
  response time.
- A straight key logs `mark` with its length, and `answer` adds `dit`, the
  decoder's estimate, and the gaps in dits.
- `withheld(course, words, calls) bool` in `diag/privacy.go` holds D7's rule.

Tests: one session of each skill against its records,
`TestLogWithholdsCallsigns` over My calls and phrases with the learner's
callsign and a contact's, and `TestAnUnboundKeyHasNoName`. A run through every
course with a callsign set finds it nowhere in the file.

## Step 4: the paddle

`internal/keyer/replay.go`:

```go
// Press is one paddle press or release.
type Press struct {
	At      time.Duration
	Element Element
	Down    bool
}

// Replay returns the elements an iambic keyer of kind sends at the speed of d
// for presses, in order of At. The first starts the keyer.
func Replay(kind Kind, d timing.Durations, presses []Press) []Element
```

`internal/diag/paddle.go`:

```go
// Paddle records the presses a keyer.Paddle takes and the elements it sends.
type Paddle struct{ keyer.Paddle; ... }

// Take returns what the paddle recorded since the last Take.
func (p *Paddle) Take() (presses []keyer.Press, sent []Sent, dropped int)

// Judge names what made a character come out as keyed.
func Judge(kind keyer.Kind, d timing.Durations, want string, sent []Sent, presses []keyer.Press, delay time.Duration) Verdict
```

- `Verdict` holds `Cause`, `DahDown` and `DitUp` in milliseconds from the first
  element as heard, and what the other mode reads.
- `free.go` adds the paddle's times to each `char` record.
- `Replay` stops once nothing is held and nothing is due, or after ten elements.
- A press that lands while the keyer chooses an element can fall on either side in
  a replay. The recorded replay tries both orders for presses within one render
  call of a choice, and calls `keyer` only when neither matches.
- `keyState` wraps its paddle when `Config.Log` is set, before it goes to
  `SetKeyer`. Without a log nothing changes.
- The results screen of a logged session writes `summary` for each character
  asked, with its misses and their causes.

Tests: `TestReplaySendsWhatThePaddleSent` over every character, both modes and
random presses; `TestReplayOfU` over the table in "What makes a U go wrong";
`TestJudge` for each cause, with a keyer that skips an element for `keyer`;
`TestJudgeForgivesAPressAtTheChoice`, `TestFreeKeyingLogsPaddleTimes`; `TestSummaryCountsCauses`.

## Step 5: the documents and the review

- README, "Troubleshooting": "Is it me or morse?", with the command, an example
  answer line and what each cause means. "Commands" gains `-log`.
- `SUPPORT.md`: how to record a log for any problem, and what it holds. `morse keytest` stays as
  the check of a terminal.
- Issue forms: the bug form gains an optional log. The misread form asks for a log
  or a `keytest` recording.
- PLAN.md: D3, D4, D7, D9 and D10 with their reasons. The item under "What comes next"
  goes.
- The review, its fixes, and the zen checks.

## Run by hand

1. `morse -keyer iambic-b -log u.log` in kitty, Send characters, a session with U
   in it. Read the summary: which cause leads, and does `iambic_a` read U?
2. The same in iambic A. F should nearly vanish.
3. The straight key and free keying: the marks match what was keyed.
4. A session with the sound server restarted in the middle.
5. A build with a panic put in a screen, and one in the sound code: both stacks
   are in the file.
6. Windows 11 and iTerm2, for the render calls' size and wait.

## Open until it runs

| question | settled by |
|---|---|
| How much a paddle's presses lag behind the hand | nothing in the log; a recording of the paddle's click beside the sidetone would show the total |
| Whether render calls on Windows and macOS are long enough to blur paddle times, which now come from message arrival | hand run 6; if so, milestone 18's element times go into the drills |
| Whether the delay query must leave the update loop | `slow` records from a loaded sound server |
| Whether mode B should overlook a dit paddle let go early in the dah | the summary: many `F` with `dit_up` a few milliseconds past the start of the dah |

## Left out

| what | why |
|---|---|
| a verdict on the drill screen | the log should first show that it is right on real hands |
| a command that reads the log | the summary is in the file |
| the random seed, to replay a session | the draw also depends on the whole database, which holds callsigns |
| a log that is always on | it would record keying nobody asked it to |
| sending the log anywhere | the person reads it and decides |
| `TEA_TRACE` | it records every key, callsigns included, and `keytest` covers a terminal's events |
