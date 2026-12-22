# Milestone 11: Listening through noise

Status: slice 11.1 is built.

Listen gains an optional receiver hiss that plays under its prompts, at a
level the learner sets.

| slice | adds | ends with |
|---|---|---|
| 11.1 | the hiss in the synthesizer, which nothing turns on | `make ci` |
| 11.2 | the resets on a screen of their own | a run by hand |
| 11.3 | the setting, the flag, and the hiss in Listen | a run by hand, by ear |

Each step below is one commit on `main`. Before each commit run `make fmt`,
then `make ci`. A new file follows PLAN.md's "Inside a package", and a new
test sits in the test file of the code it tests.

## Decisions

### The sound

**D1. The hiss is random noise through a band-pass filter centered on the
tone, 500 Hz wide,** as a receiver's CW filter passes it. Two equal
second-order stages give the filter its slopes: one stage alone leaves 8% of
the power above 3 kHz, and two leave 0.7% (M1). The filter follows the tone
when the learner changes it.

**D2. The noise level compares the loudness of the hiss with that of the
tone.** It is the hiss's RMS level over the RMS level of the held tone: 0 is
off and 1 makes the two equal. The screens show it as a percentage.

**D3. Levels run from 0 to 200% in steps of 25%.** A simulated listener makes
no mistake up to 75% and few at 100%, and misjudges 6% to 12% of the dits at
200% (M2). At 300% it misjudges a fifth to a quarter of them, which leaves
little to copy.

**D4. The volume bounds the mix.** With noise on, the tone and the hiss are
scaled down together so that their joint peak is the volume. The tone
therefore gets quieter as the noise rises: by 6.3 dB at 50%, 9.9 dB at 100%
and 14.4 dB at 200% (M3). A receiver's automatic gain control does the same.

- The mix never passes full scale.
- The volume setting works at every noise level and leaves the difficulty
  alone.
- The hiss alone is never louder than the tone is without noise.
- The filter's output is cut off at 3 times its RMS level, which touches 0.3%
  of the samples. The error is 35 dB below the hiss (M1).

**D5. A change of level glides,** at a rate that takes 250 ms from off to
200%, so the hiss starts and stops without a click. D4's scale follows the
gliding level.

### The drill

**D6. The hiss plays in Listen sessions alone.** It starts at "Get ready" and
plays through introductions, prompts, gaps and feedback. A hiss that started
with each prompt would announce it. It stops for a pause and at the end of
the session. `Synth.Stop`, which the drill calls between prompts, leaves it
playing.

**D7. Answers under noise count as any others do,** toward the window, the
unlock rule and the character statistics.

**D8. Each sitting saves its noise level,** 0 outside Listen, so statistics
can tell a noisy session from a quiet one. The database format goes from 2 to
3. No build migrates a database before v1, so a file of format 2 needs
`morse reset all`.

### The controls

**D9. A Noise row follows Volume on the settings screen,** and reads `off` or
a percentage. Changing it plays the new level for 1.5 seconds with a tone in
the middle.

**D10. `morse train` takes `-noise`,** a number from 0 to 2, beside
`-volume`. `morse play` does not: it plays a text to check it.

**D11. The menu shows the noise** in the line that names the speed, as in
`20 WPM   noise 50%   50 answers per session`, and nothing when it is off.

**D12. The resets move to a screen of their own.** The settings screen fills
its 24 lines, and the new row needs one. One `Reset progress` row opens the
new screen, as Callsigns opens its editor. The settings screen then takes 21
lines with the Noise row, which leaves room for later settings.

## Measured

At a7cad75, from Go prototypes at 48 kHz. M3 and M4 ran in a copy of
`internal/audio`, where the existing tests of `audio`, `tui` and `cmd/morse`
pass.

- **M1. The filter,** at a 600 Hz tone.
  - One stage leaves 51% of the noise power within 250 Hz of the tone and 8%
    above 3 kHz. Two leave 65% and 0.7%.
  - The two stages are 3 dB down at 400 and 900 Hz, 7.4 dB at 1200 Hz and
    23.7 dB at 3000 Hz. The band is 500 Hz wide at tones from 100 to 3000 Hz.
  - Filtered uniform noise passes 3 times its RMS level in 0.3% of the
    samples. Cutting it there adds an error 35 dB below the noise. A cut at 2
    times adds one 20 dB below.
- **M2. Difficulty.** The simulated listener has the ear's bandwidth at
  600 Hz (89 Hz), measures the tone in each dit, and takes the best
  threshold. It misjudges this share of dits:

  | speed | up to 75% | 100% | 125% | 150% | 200% | 300% |
  |---|---|---|---|---|---|---|
  | 15 WPM | 0% | 0% | 0.2% | 1.0% | 6.0% | 20% |
  | 20 WPM | 0% | 0% | 0.4% | 2.1% | 9.3% | 24% |
  | 30 WPM | 0% | 0.2% | 1.4% | 4.5% | 12.4% | 26% |

- **M3. Levels.** Over 20 seconds at each level, the hiss alone kept within
  1% of the RMS level D2 and D4 give it, and the peak of a held tone with the
  hiss was the volume.

  | noise | tone, against no noise |
  |---|---|
  | 25% | -3.7 dB |
  | 50% | -6.3 dB |
  | 100% | -9.9 dB |
  | 150% | -12.4 dB |
  | 200% | -14.4 dB |

- **M4. Cost.** A sample takes 9.7 ns without noise and 16.0 ns with it, and
  48 kHz allows 20,800 ns. `SetTone`, which measures the filter again, takes
  0.33 ms.

## Predictions

- **P1.** A learner notices 25% and can still copy at 100% what they copy
  without noise. Trials by ear settle it, and the range or the step changes
  if they disagree.
- **P2.** The quieter tone of D4 stays comfortable at the default volume. If
  the trial finds it too quiet, the scale applies only where the mix would
  pass full scale. The volume setting would then stop working above that
  point.

## Slice 11.1: The hiss

**Goal:** the synthesizer can mix a hiss into what it plays. Nothing turns it
on, so no drill sounds different.

### Step 11.1.1: Noise in the synthesizer

1. `internal/audio/noise.go` holds the source:

   ```go
   const (
       // noiseBand is the width of the hiss, in hertz between the points
       // 3 dB down.
       noiseBand = 500
       // noisePeak is where the hiss is cut off, as a multiple of its RMS
       // level.
       noisePeak = 3
   )

   // noise makes a hiss of RMS level 1 around a frequency.
   type noise struct {
       rng    *rand.Rand
       stages [2]bandpass
       scale  float64
   }

   func newNoise(rate, frequency float64) *noise
   func (n *noise) retune(stage coefficients, scale float64)
   func (n *noise) next() float64
   func tune(rate, frequency float64) (coefficients, float64)
   ```

   - `bandpass` is one second-order stage with a peak gain of 1. Each stage
     is `noiseBand / sqrt(sqrt(2) - 1)` wide, which makes the pair
     `noiseBand` wide.
   - `next` filters a uniform sample from -1 to 1. `scale` brings the result
     to an RMS level of 1: the square root of 3 over the energy of the
     stages' response to a single 1, summed over one second.
   - The generator is a `rand.PCG` with a fixed seed, so a test renders the
     same hiss each time.
2. `internal/audio/audio.go`:
   - `Synth` gains `noise`, the level it glides to and the level it is at.
   - `SetNoise(level float64) error` refuses a level outside 0 to `maxNoise`
     (2), with `errTone`'s wording for the volume.
   - `next` moves the level toward its target by at most
     `maxNoise / (0.25 s × rate)` a sample. With level `r` above 0 and
     `n = r / sqrt(2)`, the sample is
     `volume × (tone + n × hiss) / (1 + noisePeak × n)`. At 0 it is the
     sample `next` gives today, and the noise generator does not run.
   - `SetTone` builds the filter for the new frequency before it takes the
     lock, and puts the new coefficients under the running filter's state, so
     the hiss stays continuous.
   - The package comment and `Synth`'s name the hiss.
3. Tests:
   - `noise_test.go`:
     - `TestNoiseBand`: a sine through the stages keeps its level at the
       tone, loses 3 dB at 400 and 900 Hz for a 600 Hz tone, and more than
       20 dB at 3000 Hz.
     - `TestNoiseHasUnitLevel`: at tones of 100, 600 and 3000 Hz, 20 seconds
       have an RMS level within 3% of 1, and no sample passes `noisePeak`.
   - `audio_test.go`:
     - `TestNoiseLevel`: the hiss alone at 50%, 100% and 200% has the RMS
       level of D2 and D4, within 3%.
     - `TestNoiseStaysWithinTheVolume`: a held tone with the hiss at 200%
       peaks at no more than the volume, at volumes 0.4 and 1.
     - `TestNoiseGlides`: the level is halfway to 200% after 125 ms, there
       after 250 ms, and back at 0 as long after `SetNoise(0)`.
     - `TestStopLeavesTheNoise`.
     - `TestAFadedHissLeavesTheToneAsItWas`: a timeline renders the same samples
       before any `SetNoise` and after the hiss has faded out, given the same
       phase.
     - `TestSetNoiseRefusesALevelOutOfRange`: -0.1, 2.1 and NaN.

The commit reads "Mix a receiver's hiss into the synthesizer".

### Done when

`make ci` passes, and no existing test of `audio` changed.

## Slice 11.2: The reset screen

**Goal:** the resets work as they do today, one screen further in.

### Step 11.2.1: Move the resets

1. `internal/tui/resets.go` holds `resetsScreen`, opened from the settings
   screen and returning to it:
   - Its five rows are today's: listen, read, flash, send and all. Left and
     right choose a material, Enter asks, and Y confirms.
   - `resetProgress`, `resetWhat`, `resetCourse`, `scopes`, `scopeLabel` and
     the `confirm` and `scope` state move there from `settings.go`. A
     `resetRow` holds a label and a mode.
   - The title reads `Reset progress`. The bottom line names the selected
     row's keys, with `Esc settings` last.
2. `internal/tui/settings.go`:
   - The reset rows give way to one `Reset progress` row with `open`, under
     the blank line that sets them apart. Its Enter help reads `open`, where
     Callsigns keeps `edit`.
   - `settingRow` loses `reset`, and `isReset` goes: every row has a value,
     which is empty for this one.
   - Both screens draw the text under their list at `settingsWidth` by
     `statusLines` through one function, so neither moves as it changes.
3. Tests:
   - The reset tests move from `settings_test.go` to `resets_test.go`, opened
     through a harness helper `openResets`. `TestResetScopesFollowTheMenu`
     moves with them.
   - `TestSettingsKeepTheirSize` expects 20 lines, and `TestResetsKeepTheirSize`
     does for the new screen what it does today for the reset rows.
   - `TestResetsReturnToTheirRow`: Esc returns to the settings with
     `Reset progress` selected.
   - `keys_test.go`: `TestHelpLines` gains the new screen.
4. `README.md`, "Resetting progress", and `PLAN.md`, "Settings and progress",
   describe the screen.

The commit reads "Move the resets to a screen of their own".

### Done when

`make ci` passes. By hand: reset one material, cancel a reset, and return to
the menu.

## Slice 11.3: Noise in Listen

**Goal:** the learner sets a noise level and copies through it.

### Step 11.3.1: The setting, the flag and the sitting

1. `internal/store/settings.go`: `Settings.Noise float64`, `MaxNoise` (2)
   beside `MaxVolume`, the name `noise` in `fields`, and a check in
   `Validate` worded as the volume's. The default is 0.
2. `internal/store/schema.sql`: `sitting` gains

   ```sql
   -- The hiss's RMS level over the tone's, 0 outside the Listen mode.
   noise REAL NOT NULL CHECK (noise >= 0),
   ```

   `format` becomes 3.
3. `internal/store/progress.go` and `session.go`: `Sitting.Noise`, which
   `insertSitting` saves. `Progress.Start` sets it from the settings for
   Listen alone.
4. `cmd/morse/settings.go`: the `-noise` flag, among those only `train`
   takes.
5. `internal/tui/config.go`: `carry` copies `Noise`.
6. Tests:
   - `settings_test.go` in `store`: a round trip, and levels of -0.1, 2.1 and
     NaN refused.
   - `TestStartOpensASitting`: the level in a Listen sitting, and 0 in a Send
     one.
   - `TestSaveRecordsTheSitting` reads the column.
   - `store_test.go`: a file of format 2 is refused with `ErrFormat`.
   - `cmd/morse`: `-noise 0.5` applies to the run, `-noise 3` exits 2, and
     `morse play -noise 0.5` is an unknown flag.

The commit reads "Save a noise level in the settings and each sitting".

### Step 11.3.2: Listen plays the hiss

1. `internal/tui/config.go`: `Sounder` gains `SetNoise(level float64) error`,
   and `silent` one that does nothing. `fakeSound` in the harness records the
   levels.
2. `internal/tui/drill.go`: one method turns the hiss on at the settings'
   level or off, and does nothing outside Listen. `init` and `resume` turn it
   on; `pause` and `finish` turn it off.
3. Tests in `drill_test.go`:
   - `TestListenPlaysNoiseThroughTheSession`: on at "Get ready", still on
     after an answer and in the feedback, off in a pause, on after it, and
     off on the results screen.
   - `TestOnlyListenPlaysNoise`: Read, Flash and Send set no level.
   - `TestNoiseOffSetsNoLevelAboveZero`: at the default setting.

The commit reads "Play the hiss through a Listen session".

### Step 11.3.3: The Noise row and the menu

1. `internal/tui/settings.go`:
   - The Noise row, after Volume, with `stepNoise` in steps of 0.25 from 0 to
     `store.MaxNoise`.
   - After a change the screen sets the new level, plays `toneSample` half a
     second later, and schedules a message for 1.5 seconds that turns the
     hiss off. The message carries a token, so a second change restarts the
     time.
   - Leaving the screen, for the menu, the callsigns or the resets, turns the
     hiss off.
2. `internal/tui/menu.go`: the line of D11.
3. Tests:
   - `settings_test.go`:
     - `TestSettingsNoisePlaysASample`: the level, the tone, and off after
       the message; a stale message leaves a newer sample playing.
     - `TestLeavingTheSettingsStopsTheNoise`, for each way out.
     - `TestSettingsSteps` gains the noise's steps and ends.
     - `TestSettingsKeepTheirSize` expects 21 lines.
   - `menu_test.go`: `TestMenuShowsTheNoise`, on and off, and the line fits
     80 columns with a Farnsworth speed.

The commit reads "Set the noise level on the settings screen".

### Step 11.3.4: Documentation

- `README.md`:

  | section | change |
  |---|---|
  | features | practice copying through receiver noise |
  | Settings | a Noise row: off by default, Listen only, relative to the tone, and the tone gets quieter as it rises |
- `PLAN.md`: the hiss in the Audio section's list of sources, `Noise` among
  the settings, `audio`'s line under Layout, the milestone's result with P1
  and P2 as open claims, and the Status line. Delete this file.

The commit reads "Document noise and close milestone 11".

### Done when

`make ci` passes. By hand, with sound:

- The hiss starts with the session, plays through the gaps and stops for a
  pause, with no click.
- 25% is audible. 100% leaves the Morse clear. 200% is hard.
- The tone stays loud enough at the default volume.
- Read, Flash and Send play no hiss.
- Changing the tone moves the hiss with it.

## Do not

- Play noise in Send, or in `morse play`.
- Change the unlock rule or the weights for answers under noise.
- Add fading, static crashes or other stations. They stay listed in PLAN.md.
- Ship a recording of noise.
- Add a setting for the filter's width.
