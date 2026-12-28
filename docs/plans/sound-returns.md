# Sound that comes back

Status: built. The runs by hand remain.

**Goal:** when the sound stops, morse brings it back by itself, with no restart
and no key to press.

**Today:** once the audio stream stops, or when none opens at start, morse stays
silent until a restart. Listen, and Send on a paddle, cannot start.

| the learner is | sound stops | sound returns |
|---|---|---|
| on the menu | "No audio" shows within 2 seconds, or 5 for a server that hangs | the line goes away |
| in Listen, or Send on a paddle | the session ends on the summary, as today | the next session starts as usual |
| in Read, Flash, or Send on a straight key | the session goes on, as today | the sidetone is back from the next press |
| starting morse with no sound server | the menu shows "No audio", as today | the line goes away once a server runs |

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

| step | adds | checked by |
|---|---|---|
| 1 | `output.Open` with a time limit, able to run again | `output` tests, `make ci`, and vet for macOS and Windows |
| 2 | the app watches the sound and opens it again | `tui` and `cmd/morse` tests |
| 3 | README, PLAN.md, a review and its fixes | `make ci`, then a run by hand |

### Step 1: `internal/audio/output`

- `Open` moves to `output.go`, and each platform file keeps an unexported `open`
  that takes the guard.
- `Open` waits up to 3 seconds for the platform, then returns an error. It closes
  a stream that opens later. `jfreymuth/pulse` waits with no limit for the server
  to start a stream, so a server that hangs then would hold morse up at launch.
- `Open` returns a stream once it has taken its first samples. A device that
  accepts a stream and never plays it would otherwise return and stop again every
  few seconds.
- `output_oto.go` keeps the context oto allows once per process, and gives each
  `open` a new player on it. A context that failed returns its error every time.

Tests: a start that never answers, one that answers late and gets closed, one that
takes no samples, and an error passed through. The time limit is a parameter, so
the tests run in milliseconds.

### Step 2: `internal/tui` and `cmd/morse`

- `Config.OpenSound` opens the output. `cmd/morse` closes the old stream first, so
  two never fill from the synthesizer at once, and uses the same function at
  start.
- Every 2 seconds the app checks the sound. With none, it calls `OpenSound` from a
  command, so a slow server never holds up the screen, and checks again 2 seconds
  after the answer. One attempt runs at a time.
- The current screen sees the check before the app opens anything, so a drill
  that lost its sound ends before the sound can return.
- `checkSound` also lifts the key and ends the hiss. Otherwise a straight key held
  as the sound stops comes back as a tone that never ends.
- The new stream takes the tone and volume the settings have now, since changes
  made without sound never reached the synthesizer.
- The menu keeps the error that ended the sound. The log records `opened=true`
  when the sound returns, and an error from `OpenSound` only when it differs from
  the one before.
- `diag.Meter` starts afresh with the new stream. Otherwise `max_wait` reports the
  silence as one long wait.

Tests: the sound returns on the menu, after a lost Listen session, during Read
and when none opened at start; a real synthesizer comes back with no tone or
hiss, at the volume set meanwhile; failures log once; a nil `OpenSound` schedules
nothing.

### Step 3: documents

- README "The sound stops mid-session": morse brings the sound back within a few
  seconds, and a restart is for macOS and Windows when that fails.
- PLAN.md: the Audio section gains the rules above, "Sound that comes back"
  leaves the list, and this file goes.

## Results of the prototype

Steps 1 and 2 were built on v0.7.5, without the meter change, and run against a
private PipeWire with a dummy output. The existing tests of the four packages
passed.

| case | v0.7.5 | prototype |
|---|---|---|
| server gone for 3 seconds, on the menu | silent for good | back within 2 seconds of the server |
| the same, during Listen | not run | the session ended, and the next one played |
| no server at start | not run | back within 2 seconds of the server |
| server frozen for 6 seconds | not run | back within 2 seconds of the thaw; keys redrew within 1 ms |

- Opening took 4 to 8 ms with a server running, and failed in under 1 ms with
  none.
- Without the change to `checkSound`, the test with a real synthesizer failed: it
  still sounded after the sound returned.

## Limits

- On macOS and Windows oto recovers from a changed or restarted device by itself.
  On Windows it gives up after about ten seconds without one. Its context then
  stays failed, and only a restart of morse brings the sound back.
- macOS and Windows code was vetted and has not run. The CI jobs there and a
  learner on each system would show the rest, sleep on Windows included.
- `morse play` gets the time limit and does not open the sound again.

## Run by hand

On Linux with PipeWire, with morse open:

1. On the menu, run `systemctl --user restart pipewire-pulse` in another
   terminal. The sound works again within a few seconds.
2. Repeat it during Listen. The session ends on the summary. Start another.
3. Repeat it during Send on a straight key with the key held down. No tone stays
   on, and the sidetone returns.
