# Flash as a signal lamp

Status: built. The hand tests remain.

**Goal:** Flash teaches the skill people use at sea and in the air: reading Morse
from a light, at the speed those lights run, within the limits for flashing
light.

**Today:** the lamp runs at the character speed, 20 WPM by default. No standard
asks anyone to read light that fast. The lamp never shows a new character or a
missed answer, so part of the drill teaches dots and dashes on a screen.

| use | speed | light |
|---|---|---|
| Deck officers' test: single letters and SOS | 4 WPM | white |
| Ship to ship | 8 WPM, about 15 at most | white |
| Airport identification beacons (ICAO Annex 14, 5.3.3) | 6 to 8 WPM, dots of 0.15 to 0.2 s | green on land, yellow on water |

## What the learner sees

| | today | then |
|---|---|---|
| speed | the character speed | a Flash speed, 8 WPM by default, 4 to 15 |
| a new character | its pattern | the lamp sends it twice, with its pattern |
| a missed answer | the two patterns | the lamp sends it again, with the patterns |
| a missed group | a wait as long as the group | the lamp sends it again, and Enter moves on |
| materials | Characters, Groups | Prosigns too, for SOS and the procedure signals |
| the lamp | yellow, faint on a light terminal | white, on a dark ground of its own |

## Decisions

**D1. The speed is a setting of its own, not one that follows the character
speed.** Following would leave a new learner at 20. A learner who has used Flash
drops to 8 at the update and keeps their levels. The release notes say so.

**D2. The range is 4 to 15 WPM.** It covers the slowest test and the fastest lamp,
and holds the light to about six flashes a second. Farnsworth speed applies when
it is slower than the Flash speed, as in Send.

**D3. The lamp stays small enough to be safe at every speed.** WCAG 2.3.1 lets a
light flash at any rate while it covers under a quarter of a 10 degree field, 2.8%
of the screen. Of the 80 by 24 cells the screens need, that is 53 cells. The lamp
has 36, and a test holds it under the limit.

At 8 WPM or slower the lamp also passes the other rule, at most three flashes in
any second, whatever its size. So the default meets both rules, and faster speeds
rest on the size alone.

**D4. The lamp is white, with no setting for its color.** Color carries nothing in
the code, and IMO asks for white in ships' signal lamps (MSC.95(72)). A warm white,
`#FFEBC2`, falls inside the range it gives. Green or yellow would suit beacons
alone. Red stays out in any case: WCAG counts saturated red flashes separately, as
the riskier kind.

**D5. Words and callsigns stay out for now.** They need nothing new from the lamp,
and `PLAN.md` keeps them as a next step for learners who finish Groups.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: the Flash speed

- `store.Settings.FlashWPM`, with `MinFlashWPM` and `MaxFlashWPM`; `SpeedFor`,
  `Validate` and `fields`. A database without the setting reads as 8, and the
  schema does not change.
- The `-flash-wpm` flag, a "Flash speed" row under "Send speed", and the setting in
  the log. The settings screen grows from 22 lines to 23, of 24.
- The menu's Flash row names the speed: "watch a lamp at 8 WPM, press its key".

### Step 2: the lamp

- `lampWidth` and `lampHeight`, with the test of D3 and one that no second holds
  more than three flashes at the default, over every character and prosign.
- `colorLamp` in white, and `colorUnlit` behind the lamp, so lit and dark differ 13
  to 1 on any terminal. The two glyphs still differ under `NO_COLOR`.
- `flash` takes the spans to show. An introduction shows the prompt twice.
- A missed answer shows the prompt again after `compareGap`. The feedback stays up
  that long and the pause after it, and 1.5 seconds at least. Enter moves on from
  any Flash feedback.

### Step 3: Prosigns in Flash

- `drill.Offers` adds it. Typing the letters, the meanings and the wait for Enter
  come from Listen's prosigns.
- The reset help and its tests name the new course.

### Step 4: documents

- README: the Flash speed in the settings and flags, Prosigns in the materials
  table, and a short section on Flash: what it is for and the speeds in use.
- `PLAN.md`: the rules of D2 to D4 under Training. "A speed of its own for Flash"
  and the flashing light part of "Accessibility" leave the list, and Flash words
  and callsigns join it.
- A review and its fixes, then this file goes.

## Results of the prototype

Steps 1 to 3 were built on 8189858. The program ran in an 80 by 24 terminal, and a
script timed the lamp from what it drew.

| run | most full flashes in any second | after a miss |
|---|---|---|
| Characters at 4 WPM | 2 | the lamp sent it again |
| Characters at 8 WPM | 3 | the lamp sent it again |
| Prosigns at 8 WPM | 3 | the lamp sent it again |
| Groups at 8 WPM | 3 | the lamp sent it again, and Enter moved on |
| Groups at 15 WPM | 4, with K and M alone | the lamp sent it again, and Enter moved on |

- Each panel kept its size, with the fullest at its nine lines.
- The tests that failed expect the old speed, or no prosigns in Flash.

## Run by hand

1. Characters at 8 WPM: a new character, a miss, and a right answer. The lamp reads
   as light, and nothing feels rushed or slow.
2. Groups at 8 WPM: miss one, watch it again, then miss another and press Enter.
3. Prosigns: SOS comes last in the course, so use a copy of a finished one.
4. The same in a terminal with a light background.
