# A speed for Send

Status: planned. A prototype of step 1 passed its tests and lint, and the code
below comes from it.

**Goal:** a learner can listen at 25 WPM and send at 15, and switch between the
two without opening the settings.

**Why:** a paddle can need a slower speed than the ear does. A dit lasts 48 ms at
25 WPM and 80 ms at 15. Some USB paddles report only every 50 ms or so, and a
remapping program and the sound's delay take their share of each dit. The README
advises a slower speed for all of these, and one shared setting slows Listen too.

| step | adds | checked by |
|---|---|---|
| 1 | the setting, its row, its flag and its use | `store`, `tui` and `cmd/morse` tests |
| 2 | the README, PLAN.md, the recording, a review and its fixes | `make ci`, then the run by hand |

Each step is one commit on `main`. Before each, run `make fmt` and `make ci`.

## What the learner sees

In the settings, under the other speeds:

```
Character speed      25 WPM
Farnsworth speed     off
Send speed           same as character speed
```

Left and right step from the character speed, and stepping back onto it follows it
again. Once Send has a speed of its own, the menu's Send row names it:

```
  S  Send      Characters       see a character, key it
      level 12 of 41  … U R E S N A P T L W  (last 37: 89%)
      keyer: iambic B on [ dit   ] dah at 15 WPM
```

The line at the bottom of the menu keeps the character speed.

## Decisions

**D1. The Send speed follows the character speed until the learner sets it.** The
setting is `SendWPM`, and 0 follows. A learner who never touches it notices only
the new row.

**D2. One speed serves all of Send:** every keyer, every material and free keying,
in the paddles' elements and in what Send plays. A speed for each keyer would add
three more rows for people who use one keyer.

**D3. A straight key still follows the learner's hand.** The Send speed sets where
morse starts before it has learned a dit, and the speed of the playback.

**D4. A chosen Send speed stays when the character speed changes.**

**D5. Farnsworth stays one setting.** In Send it applies only when it is slower
than the Send speed. `timing` refuses a Farnsworth speed above the character
speed, so 25 WPM with Farnsworth 18 and Send at 15 would otherwise fail to start.

**D6. The Send speed takes the character speed's range,** 5 to 60 WPM on the
settings screen, and may be the faster of the two.

**D7. `-send-wpm` sets it for one run** of the trainer. `morse play` has no such
flag and keeps the character speed.

**D8. Nothing in the database changes format.** The setting is a new row in a table
of names and values, and a file without it takes the default. Each session already
saves the speed it ran at, so the Trend page shows Send's own.

## Step 1: the setting

`internal/store/settings.go`:

```go
// SpeedFor returns the character and Farnsworth speeds in skill. Farnsworth
// spacing is off in Send at a Send speed that is no faster.
func (s Settings) SpeedFor(skill drill.Skill) timing.Speed {
	speed := s.Speed()
	if skill != drill.Send || s.SendWPM == 0 {
		return speed
	}
	speed.WPM = s.SendWPM
	if speed.FWPM >= speed.WPM {
		speed.FWPM = 0
	}
	return speed
}
```

`internal/tui/settings.go`:

```go
func sendSpeedValue(c *Config) string {
	if c.Settings.SendWPM == 0 {
		return "same as character speed"
	}
	return fmt.Sprintf("%g WPM", c.Settings.SendWPM)
}

// stepSendWPM steps from the character speed while the Send speed follows it,
// and has it follow again on reaching that speed.
func stepSendWPM(s *store.Settings, dir int) {
	from := s.SendWPM
	if from == 0 {
		from = s.WPM
	}
	s.SendWPM = clamp(math.Round(from)+float64(dir), store.MinWPM, store.MaxWPM)
	if s.SendWPM == math.Round(s.WPM) {
		s.SendWPM = 0
	}
}
```

| file | change |
|---|---|
| `store/settings.go` | the field `SendWPM`, its name `send_wpm` in `fields`, and `Validate` over `SpeedFor(drill.Send)`, with `send-wpm:` before its error |
| `store/session.go`, `Start` | the sitting takes `s.SpeedFor(c.Skill)` |
| `tui/drill.go`, `newDrill` | durations from `SpeedFor(course.Skill)` |
| `tui/free.go` | durations, and the speed on the timing line, from `SpeedFor(drill.Send)` |
| `tui/config.go`, `carry` | copies `SendWPM`; without it the change lasts one run |
| `tui/settings.go` | the row Send speed, after Farnsworth speed |
| `tui/menu.go`, `keyerLines` | ` at 15 WPM` after the keys when `SendWPM` is set |
| `tui/log.go`, `settingValues` | `send_wpm` |
| `cmd/morse/settings.go` | `-send-wpm`, among the training flags |

`Speed` stays for the menu's bottom line, the Farnsworth row and `morse play`.

Tests:

- `store`: `TestSpeedFor`: following, its own, and a Farnsworth speed that is
  slower, equal and faster; the other skills keep `Speed`. `TestSaveThenLoadSettings`,
  `TestSettingsValidate` and `TestStartOpensASitting` gain the field.
- `tui`: `TestListenAndSendKeepTheirOwnSpeeds`: Listen at 25 and Send at 15, twice
  in turn, down to the 80 ms element the paddle sends
- `tui`: `TestSendSpeedSteps`, `TestTheSendSpeedIsSaved` and
  `TestTheMenuShowsASendSpeedOfItsOwn`
- `tui`: `TestFreeKeyingFits` with the two speeds apart, and a check that free
  keying's timing line names the Send speed
- `tui`: `TestSettingsKeepTheirSize` at 22 rows of 24,
  `TestSettingsIgnoreHeldKeysButTheArrows` and `TestSettingsShowsCurrentValues`
  with the new row
- `cmd/morse`: `TestParseTrainFlags` with `-send-wpm`

`TestCarryCoversEverySetting` and `TestSettingsNameEveryField` already fail when
`carry` or `fields` lacks a setting.

## Step 2: the documents and the review

| document | change |
|---|---|
| README, Settings | a row: Send speed, same as character speed, the speed of the paddles and of what Send plays |
| README, under the table | Farnsworth has no effect in Send unless it is slower than the Send speed |
| README, Sending | paddles send at your Send speed |
| README, Is it me or morse? | the advice of a slower speed names the Send speed, in three places |
| `.github/ISSUE_TEMPLATE/misread.yml` | the Speed settings hint names the Send row, where the menu shows a Send speed |
| PLAN.md, Keying | in place of the paddles' shared speed: Send has a speed of its own, since a paddle's hardware can need a slower one than the ear, and it follows the character speed until set |
| PLAN.md, Flash's own speed | `Settings.SpeedFor` is its place |
| `docs/demo/settings.tape` | one more Down on the way to Noise, then `make demo-settings` |

Then the review, its fixes, and the layout checks. Delete this file once the run by
hand passes.

## Run by hand

1. Character speed 25, Send speed 15. Listen, then Send on the paddle, then Listen
   again: each at its own speed.
2. Free keying on the paddle: the timing line says 15 WPM.
3. The straight key, with keying already learned: it reads your own speed as before.
4. Restart morse: both speeds are still there. Step the Send speed back to 25: it
   says "same as character speed".

## Left out

| what | why |
|---|---|
| a speed for each keyer | D2 |
| a Farnsworth speed for Send | the drills learn the learner's own spacing; only free keying and playback use the set one |
| Flash's own speed | its range and its time limits are open questions in PLAN.md |
| a warning that slow sending is hard to unlearn | the learner sets the speed, and the default keeps the two together |
