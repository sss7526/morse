# Words and callsigns in Flash

Status: built, waiting for its review.

**Goal:** a learner who reads characters and groups by light goes on to whole words and
callsigns, as signal lamps send them.

**Today:** Flash offers Characters, Groups and Prosigns. Listen and Send offer all nine
materials.

## The change

The Flash row of the menu gains two materials, each with its own course and progress:

| material | opens at Flash Characters level | menu text |
|---|---|---|
| Words | 8 | watch a lamp, type the word |
| Callsigns | 24 | watch a lamp, type the callsign |

The learner watches the lamp, types what it sent and presses Enter, as in Listen. The
typed answer shows under the lamp:

```
            ████████████
            ████████████
            ████████████

              STATIO_

       type the word you see
```

Time on the lamp for one item, from 5,000 draws each:

| | 4 WPM | 8 WPM (default) | 15 WPM |
|---|---|---|---|
| Words, first level | 8 s | 4 s | 2 s |
| Words, last level | 15 s | 8 s | 4 s |
| Callsigns, last level | 18 s | 9 s | 5 s |
| longest word, CONGRATULATIONS | 42 s | 21 s | 11 s |

At 8 WPM, 50 words take 4 to 7 minutes of lamp time, and 50 callsigns 7 to 8.

## Decisions

**D1. The other materials stay out.** Q-codes, abbreviations, phrases and the learner's
own calls belong to radio contacts. Each can join later by the same steps.

**D2. An answer moves on as a group's does.** After a right answer the next item follows
the pause. After a miss the lamp sends the item again above the two rows, and Enter
skips that. Listen keeps every callsign on screen until Enter. Flash does not, since the
second sending already gives time to compare.

**D3. The answer goes in once the lamp has finished,** the rule Listen has. Letters typed
earlier count, and Tab sends the item again.

**D4. The cursor hides the length.** The screen shows no slot for each letter, as in
Listen, so a learner cannot count them.

**D5. No limit on word length.** Long words come only once their letters have joined, and
the Flash speed and the session length already shorten a session.

**D6. The lamp stays as it is.** Its size, color and dark start do not depend on the
item, so the limits for flashing light still hold.

## Steps

### Step 1: the two materials

- `internal/drill/material.go`: `Offers(Flash)` returns Characters, Groups, Prosigns,
  Words, Callsigns. The menu, resets, progress pages, settings and `morse reset` read
  that list.
- `internal/tui/items.go`: `typingPanel` puts the lamp above a whole item and says "you
  see". Its comment and the group branch share the lamp.
- `internal/tui/menu.go`: the two texts in `about`.
- Tests that change: `TestOffers`, `TestParseCourse`,
  `TestSettingsValidateRefusesAMaterialTheSkillLacks`, `TestResetUsage`,
  `TestResetRefusesACourseTheSkillNeverPlays`, `TestCourseListScrolls` (24 courses) and
  `TestMenuCyclesFlashMaterial`.
- New tests:
  - A Flash word shows the lamp, the typed letters and the cursor, and not the word's
    length.
  - Enter does nothing before the lamp finishes.
  - A right word moves on by itself. A missed word and a missed callsign show on the
    lamp again, and Enter ends that.
  - Neither plays a sound.
  - Each opens at its level of Flash Characters, whatever Listen has reached.
  - The longest word and an eight-character callsign fit the panel in 80 by 24.
- Run `make fmt` and `make ci`, and commit.

### Step 2: documents

- README: the materials table, the Flash row of the reset names, and a line under
  "Reading a lamp".
- `PLAN.md`: the item under "What comes next" goes.
- A review and its fixes, then this file goes.

## Run by hand

- Flash Words at 8 WPM, about ten words: the lamp is readable while you type, and one
  missed word shows again.
- Flash Callsigns from a practice database, five callsigns.
