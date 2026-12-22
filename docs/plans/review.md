# Review before milestone 11

Status: in progress.

A review of the whole repository found eight bugs, seven design problems and
gaps in the tests. This plan fixes them before milestone 11, whose first
slice changes the same code.

Each step is one commit on `main`, with its tests, after the full local
checks pass. A step that finds its premise wrong records what it found here
in place of the change.

## Slice 1: Keying

| step | problem | fix |
|---|---|---|
| 1.1 | The character decoder divides dits from dahs at a fixed two dits and takes a dah for three, whatever dah length the rhythm has learned. A learner with dahs of 2 to 2.5 dits has 15% of characters misread in a simulation, while items read right. | The decoder reads the learned rhythm: it cuts at √dah dits and divides a dah by the learned length. |
| 1.2 | The decoder classifies a paddle's elements again by length, against a dit held to 20 to 400 ms. Past 60 WPM dahs read as dits, and under 3 WPM dits read as dahs. | A paddle's mark keeps the element the paddle sent, and its dit is the set speed's. |
| 1.3 | `Keying.Deadline` gives a time for a sequence while the key is down, against its comment. | It returns false until the release. |
| 1.4 | `Char` stores a dit that no result depends on. | Delete it. |

## Slice 2: Screens

| step | problem | fix |
|---|---|---|
| 2.1 | Letter keys outside the drills ignore capitals, so Shift or Caps Lock stops them, and Y on a reset cancels it. | Each letter binding takes both cases. |
| 2.2 | A release matches its press by the key's name, which changes with the modifiers held. The tone stays on, and a Send item stops submitting on silence. | Match by the key's code. |
| 2.3 | A held Enter on the results screen starts a drill from the menu. | The menu ignores repeats of every key but the arrows. |
| 2.4 | The menu selects Listen whatever drill it returns from. | It selects the mode of the drill. The callsign editor returns to the settings screen that opened it. |
| 2.5 | A character's introduction in Send ends after 2.5 s, before a slow character's sound does. | It lasts at least as long as the sound. |
| 2.6 | Tab clears the end of the first playing, so a finished answer waits for the whole replay. A phrase can play for 22 s. | An item that has played through once stays open to submit. |

## Slice 3: Commands

| step | problem | fix |
|---|---|---|
| 3.1 | `play -ramp` takes any length and can use all memory. | `NewSynth` refuses a ramp above a limit. |
| 3.2 | `reset` is one function of 90 lines, and three places build the backup's name. | Split it by stage, with one function for the name. |

## Slice 4: Design

| step | problem | fix |
|---|---|---|
| 4.1 | A scored character is a `Result`, a `CharResult` or a `Sent`, and a session keeps every `Result` to total them at the end. | Items and the summary use `Sent`. `Result` stays for the answer to one character, which the screen shows. |
| 4.2 | The drill and results screens hold a mode and a material apart and rebuild the course from them. | `Session`, `Summary` and the screens hold a `Course`. |
| 4.3 | An empty material means characters in settings and sessions, and every material in a reset. | The default settings name characters. Empty means every material. |
| 4.4 | Three places parse a mode and a material and check that the mode offers it. | One function in `drill`. |
| 4.5 | The drill screen assembles the sitting that the store saves. A sitting with the wrong keyer loses the learned rhythm without an error. | `Progress.Start` returns the sitting with the session. |
| 4.6 | `Record.Validate`, `Standing.Validate` and `koch.ErrStanding` serve tests alone. | Delete them. |
| 4.7 | `running` holds a moving average for `keyer` and a window of answers for `koch` and `drill`. | The average moves to `keyer`, and the package becomes `window`. |
| 4.8 | The table of materials has unnamed fields. | Name them. |

## Slice 5: Tests

| step | change |
|---|---|
| 5.1 | Cover what no test covers: `Stop` empties the synthesizer's queue, a reset holds the lock until it ends, an extra letter fails a word, the median and the cap on slow answers in the weights, a squeeze that starts during an element, `play` waiting out the output's latency, a sitting's own speed, and the shape of the ramp. |
| 5.2 | Write expected values as literals where a test reads them from the constant it checks. |
| 5.3 | Read each of 22 tests that repeat a rule tested elsewhere, and delete those that add nothing. |
| 5.4 | Move helpers that serve one test file into it, put `record_test.go` in the order of `record.go`, give the update check's short timeout to the slow server alone, and cut the databases `reset_test.go` builds. |

## Slice 6: Documentation

1. PLAN.md: the decoder's rules, what `keyer` depends on, and who uses the
   exported errors.
2. `milestone-11.md`: the names and code this plan changes.
3. Two questions the review left open move to PLAN.md: whether the latency
   query before a prompt can hold up the screen when the sound server is slow,
   and whether the output reports a stall after Windows sleeps.
4. Delete this plan.

## Do not

- Merge the character decoder and the item reader. A merged reader misread
  0.3% of a beginner's characters, against none for the decoder.
- Split `tui`, or give each answer style a type. The screens share their
  state, and the branches would move without going away.
- Replace `carry` with reflection. A test already fails when it misses a
  setting.
