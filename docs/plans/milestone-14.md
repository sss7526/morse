# Milestone 14: Free keying

Status: built. The run by hand is open.

Free keying is a Send choice with no prompts and no score. The learner opens
it and keys whatever they like, and morse shows how it reads by standard
timing. Keying that reads well here reads well to another station.

| slice | adds | ends with |
|---|---|---|
| 14.1 | reading running text in `keyer` | `make ci` |
| 14.2 | the screen and its place on the Send row | `make ci` |
| 14.3 | the README and PLAN.md, a review, and its fixes | the run by hand |

Each step below is one commit on `main`. Before each commit run `make fmt`,
then `make ci`. A new file follows PLAN.md's "Inside a package", and a new
test sits in the test file of the code it tests.

## The screens

The numbers are examples.

### The menu row

```
> S  Send    ‹ Free keying ›     key anything, see how it reads
      no prompts and no score
      keyer: straight key on Space
```

### Free keying

```
                   Send · Free keying   straight key

╭────────────────────────────────────────────────────────────────────╮
│                                                                    │
│  CQ CQ DE W1XYZ W1XYZ K                                            │
│  TU 73 SK                                                          │
│                                                                    │
│                                                                    │
│                                                                    │
│                                                                    │
│                                                                    │
│                                                                    │
╰────────────────────────────────────────────────────────────────────╯

                             ...-.-   SK
      18 WPM (20)  dah 3.1 (3)  inside 1.1 (1)  letters 4.2 (3)  words 9.1 (7)
              dahs and gaps in dits, with the target in brackets

                  Space key   Tab clear   Esc menu
```

The line under the panel shows the marks of the character being keyed, then
the character they read as. Under it stands the learner's timing beside the
target.

## Decisions

### What it is

**D1. Free keying is no course.** A course has a level, an unlock rule, a
reset and statistics, and free keying has none of them. `drill` does not
change, `drill.Offers(Send)` does not list it, and it gets a screen of its own.

**D2. It sits last on the Send row,** after Phrases, so one press of left from
Characters reaches it. It is never locked. S opens it while the row shows it.

**D3. `Settings.FreeKeying` holds the choice,** saved as `free_keying`.
`Materials.Send` keeps the last material. Settings are rows by name and a
missing row takes its default, so the database format stays 5.

**D4. It saves nothing of the keying.** Practice time comes from saved
answers, so free keying does not count on the Activity page.

### Reading by the standard

**D5. The proportions are the standard's, whatever the drills learned.** The
drills read a learner by their own rhythm, so that an answer counts for the
code it keys. Free keying shows what another operator would hear, so long
gaps must show as spaces. The reading uses no part of `Rhythm`.

**D6. The speed is the learner's on a straight key and the set speed on a
paddle.** Only the hand times a straight key, and a listener follows its
speed. The reading starts from the dit the drills saved, or the set speed's.
After each mark it divides the last 12 into dits and dahs, as the word drills
divide an item, and takes the speed from them. The character drills' estimate
moves a mark at a time, and a learner who doubles their speed keys every dah
under its cut, where it stays (M2). Two lengths more than 5 apart hold a
slip, a key that bounced or a hand that rested, and the reading leaves out the
one further from the learner's own (M6). Marks of one length tell no speed, so
text that starts far from the saved dit reads wrong until it holds both a dit
and a dah. Nothing goes back into the profile. Held to 20 WPM, a 12 WPM learner's 100 ms dits would sit 4 ms under
the cut for a dah.

**D7. A gap counts as the standard gap it is nearest.** A character ends at 2
dits, halfway from 1 to 3. A word ends halfway between the set speed's gaps
between characters and between words: 5 dits, or more at a Farnsworth speed.
The cut for a character stays at 2 at any Farnsworth speed, since a gap past
it is too long for the inside of a character.

**D8. Text on screen never changes.** Each character is read once, when it
ends.

**D9. A pattern reads as a character of `koch.Order`, then as a prosign, then
as any other character.** So `-...-` reads as `=`, as the course teaches it,
and `.-.-.` as AR instead of `+`. A pattern with no reading shows as `#`, as in
Phrases, and the line under the panel shows its marks.

### The timing line

**D10. Each figure stands beside its target.** A straight key shows speed, dah
length and three gaps. A paddle shows its speed and the gaps between letters
and words, since its keyer times the rest.

**D11. The letter and word figures come from the learner's own spacing.** By
the cuts of D7, letter gaps of 8 dits are all word gaps, and the line would
never say that the letters stand too far apart. Of the last 20 gaps that ended
a character, sorted, the one 40% of the way up is a gap between letters, since
most gaps in text fall inside words. Gaps under 1.53 times it, the geometric
middle of 3 and 7 over 3, are the letters' and the rest the words', but for pauses
of 7 times it or more, three standard word gaps, which count as neither. The
figures show from the fifth gap on. They change no text.

### The screen

**D12. Tab clears the text.** The settings refuse Tab as a keyer key and
accept Backspace, so a learner may have bound Backspace.

**D13. Esc returns to the menu at once.** There is no session to pause or
sum up.

**D14. The panel keeps 7 lines of 64 columns.** A word that does not fit moves
to the next line whole, and the oldest line drops off. Lines above the last
never rewrap.

## Measured

M1, M3 and M5 come from the built reader, and M2 and M4 from its prototype,
both with the simulated learners of `internal/keyer/harness_test.go`. Each run
keys 60 words with word gaps 7/3 of the learner's gap between letters. The
figures are the share of the text read wrong, spaces included, in percent,
over 40 runs.

- **M1. By learner,** on the straight key from the learner's own dit, and on a
  paddle. Textbook keying reads clean, but for at most one stray space in 1,000
  words. The others show their spacing: a space after nearly every letter
  gives about 62, and letters split apart by pauses inside them give more.

  | learner | gaps inside, between letters | straight key | paddle |
  |---|---|---|---|
  | textbook 20 | 0.7 to 1.5, 2.8 to 4.5 | 0.0 | 0.0 |
  | textbook 30 | 0.7 to 1.5, 2.8 to 4.5 | 0.0 | 0.0 |
  | short dahs | 0.7 to 1.3, 3 to 5 | 1.2 | 0.0 |
  | sloppy | 0.5 to 2, 3.5 to 9 | 46.7 | 45.4 |
  | farnsworth | 0.8 to 1.2, 7 to 12 | 62.3 | 62.3 |
  | beginner 10 | up to 2.6, 5 to 10 | 117.5 | 124.0 |
  | long inside | 1.8 to 3, 7 to 11 | 216.3 | 222.2 |

- **M2. By speed.** Textbook keying at 8 to 30 WPM with 20 WPM set reads clean
  from a saved dit. The first 5 words after a change of speed, by estimate:

  | from, to (WPM) | a mark at a time | the last 12 marks |
  |---|---|---|
  | 12, 25 | 11.9 | 1.4 |
  | 15, 30 | 7.6 | 1.4 |
  | 8, 20 | 18.0 | 1.4 |
  | 20, 12 | 10.3 | 5.6 |
  | 20, 8 | 36.2 | 13.3 |

  The last 12 marks also take short dahs of M1 from 16.3 to 1.3.
- **M3. Farnsworth.** At 18 WPM, text spaced for a set Farnsworth speed of 5,
  7, 9 or 12 reads clean at that setting. Text with standard spacing then
  loses its word spaces.
- **M4. Letter gaps of one length** from 2 to 4.75 dits read clean, and 1.5
  and 5 do not.
- **M5. The timing line's letter figure** differs from the learner's true gap
  by 3% to 4% in the middle run and 8% in the 90th of 100, for textbook and
  farnsworth keying, and by 9% and 21% for sloppy. It runs 33% to 72% low in
  the middle run for learners who pause 1.5 to 3 dits inside letters, since the
  reading takes those pauses for letter gaps.

- **M6. A slip.** One mark of the first 20 replaced by one of 0 to 30 ms, or of
  0.4 s to a minute, costs textbook keying 0.4 to 2 characters. With no limit
  on the ratio, a 5 ms mark costs 16.

## Predictions

- **P1.** Seeing the spacing as others hear it helps more than it
  discourages. The run by hand settles it. If it discourages, D7's cuts can
  move up: in the prototype, 2.46 dits in place of 2 took beginner 10 from 103
  to 57.
- **P2.** Learners find the choice at the end of the Send row. The first
  testers settle it.

## Slice 14.1: reading running text

### Step 1. Name what a Keying reads

`internal/keyer/keying.go`: `type Reading int` with `ReadChars` (one character
at a time) and `ReadItems` (a whole item, which `Item` reads) replaces the
`sequence bool` of `NewKeying`. `newKeyState` takes a `keyer.Reading`, and
`newDrill` passes `ReadItems` for a `Sequence` material. Tests change `false`
to `ReadChars` and `true` to `ReadItems`.

### Step 2. Keep the paddle mark that ends a character

`decoder.Add` drops the mark whose silence ended a character, and
`decoder.Down` keeps it. Running text needs both to keep it. The drills reset
the decoder before the next prompt, so they do not change. `Add` flushes, then
appends the mark, then returns what the flush gave. Correct the comments of
`decoder.Add` and `Keying.Element`. `TestDecoderKeepsAPaddlesElements` and
`TestKeyingReturnsACharacterTheSilenceEnded` now expect a pending deadline.

### Step 3. Read running text

- `internal/timing/speed.go`: export `Durations.CharGap` and `WordGap`, beside
  `ElementGap`.
- `internal/keyer/decoder.go`: `decoder` gains `charEnd func(Element) float64`,
  which `newDecoder` sets to `rhythm.loneCharEnd` and `Deadline` calls. `Char`
  gains `WordStart bool`, which only `ReadText` sets.
- `internal/keyer/text.go`, new: `textReader`, with a decoder of its own over
  an empty `Rhythm`, so a dah is 3 dits, and with `charEnd` fixed at 2 dits.
  - `newTextReader(dit time.Duration, d timing.Durations) *textReader`
  - `Up` takes the speed from the last 12 marks through `divide`.
  - `Down`, `Add` and `Flush` as the decoder's, but each character says
    whether it starts a word. The first one, and the first after `Reset`, does
    not.
  - `Timing() TextTiming` over the last 12 characters and 20 gaps.
- `internal/keyer/keying.go`: `ReadText`, and `text *textReader` on `Keying`.
  `decoder` points at the reader's own, so `Deadline` stays as it is.
  `Down`, `Up`, `Element`, `Flush` and `Reset` go to `text` when it is set.
  - `Partial() string` returns the pattern of the character being keyed.
  - `Timing() TextTiming` returns the reader's.

```go
// TextTiming is the timing of the latest text keyed. The dah and the gaps are
// in dits, and 0 where the text shows none yet.
type TextTiming struct {
	Dit                       time.Duration
	Dah, Inside, Letter, Word float64
}
```

| test in `text_test.go` | checks |
|---|---|
| `TestTextReadsStandardSpacing` | exact gaps of 1, 3 and 7 dits, on the straight key and a paddle |
| `TestTextReadsTextbookKeying` | both textbook generators: at most 6 of 80 runs of 60 words hold a misread |
| `TestTextFollowsTheSpeed` | 8 to 30 WPM read clean from the learner's dit with 20 set, and a session that jumps between speeds recovers within a word |
| `TestTextCutsHalfway` | gaps just under and at 2 and 5 dits |
| `TestTextShowsLongGapsAsSpaces` | letters 8 dits apart each start a word |
| `TestTextFarnsworth` | the word cut moves with the set Farnsworth speed |
| `TestTextIgnoresTheLearnedRhythm` | a profile with long learned gaps reads the same, and stays as it was |
| `TestTextKeepsTheMarkThatEndsACharacter` | with no Flush between them, a late mark returns the character and starts the next |
| `TestTextFirstCharacterStartsNoWord` | the first character, and the first after a Reset |
| `TestTextTiming` | the figures for exact keying, for letters 8 dits apart, and before the fifth gap |

`TestKeyingPartial` goes in `keying_test.go`.

## Slice 14.2: the screen

### Step 4. Share the key handling

`internal/tui/send.go`: what `keyDown`, `keyUp`, `init` and `closeKeys` do for
any keying moves from `drillScreen` to `keyState`, as `hold`, `letGo`, `attach`
and `detach`. `internal/tui/menu.go`: the check for missing sound in
`menu.start` becomes `soundNotice(skill) string`. The drills behave the same,
and their tests pass unchanged.

### Step 5. Save the choice

`internal/store/settings.go`: `Settings.FreeKeying bool`, false by default, and
`"free_keying"` in `fields`. `internal/tui/config.go`: `carry` copies it. The
settings round trip and the test of `carry` cover it.

### Step 6. The screen and the menu

`internal/tui/free.go`, new: `freeScreen`, and `keyedText`, the lines on the
panel.

- `newFree` builds the keying as `newDrill` does, with `keyer.ReadText`.
- When the sound a paddle needs stops, the menu returns and shows the error.
- A repeated key press changes nothing. Esc and Tab act; any other press goes
  to `hold`.
- After each mark, `charEndMsg` comes when the character would end. `Flush`
  returns nothing before the deadline, so a message from before a later mark
  changes nothing and needs no token.
- Every line under the panel keeps its place when empty. The marks line shows
  "start keying" before the first mark.

`internal/tui/keys.go`: `freeKeys` with `clear` (Tab) and `back` (Esc).

`internal/tui/menu.go`: `materialWidth`, `choice`, `cycle`, `start` and `view`
take the extra choice on the Send row. Choosing a material clears
`FreeKeying`.

| test in `free_test.go` | checks |
|---|---|
| `TestFreeKeyingReadsAStraightKey` | text keyed with exact timing shows, and the sidetone follows each press |
| `TestFreeKeyingReadsAPaddle` | the tap paddle, on a terminal with no releases |
| `TestFreeKeyingShowsTheMarks` | the marks while a character is keyed, then its label |
| `TestFreeKeyingNamesProsigns` | SK, AR and KN by name, `=` for `-...-`, and `#` with its marks |
| `TestFreeKeyingClear` | Tab empties the text, and the next character starts no word |
| `TestFreeKeyingEsc` | the menu opens on the Send row, the sidetone is off, and the keyer is detached |
| `TestFreeKeyingSavesNothing` | no answer is stored, and the profile is unchanged |
| `TestFreeKeyingLosesItsSound` | a paddle returns to the menu; a straight key keeps reading |
| `TestFreeKeyingIgnoresStaleElements` | an element of another paddle changes nothing |
| `TestFreeKeyingTiming` | the timing line of a straight key and of a paddle, with a Farnsworth target |
| `TestFreeKeyingFits` | a full panel fits 80 by 24 and is as tall as the empty one |
| `TestKeyedTextWraps` | a word moves whole, a word wider than the line breaks, and old lines drop off |

In `menu_test.go`: the choice is offered and saved, opens on S and Enter,
gives way to a material, and shows the notice when a paddle has no sound.

## Slice 14.3: documents and review

### Step 7. README and PLAN.md

- README: a section "Free keying" under "Sending", and a mention where the
  menu's rows and the practice time are described.
- PLAN.md: "Interaction model" describes the screen, "Keying input" the
  reading of D5 to D9, and "Milestones" gets a short entry.

### Step 8. Review

Review all of the milestone's commits, fix what the review finds, and run
`make ci`.

### The run by hand

1. In kitty with the straight key, at your own speed, key `CQ CQ DE`, your
   callsign and `K`. Compare the text and the timing line with how it felt.
2. Key the same with long gaps between letters. Spaces appear between them,
   and the letters figure rises over its target.
3. Key a few words much faster, then much slower. The reading catches up
   within a few characters once you have sent both a dit and a dah.
4. Key eight dits in a row. HH shows.
5. Repeat 1 with an iambic paddle in kitty and with the tap paddle in GNOME
   Terminal.
6. Press Tab in the middle of a letter, then key on.
7. Fill the panel past seven lines.
8. Leave, run a Send Characters session, and check that it reads your keying as
   it did before.

Then mark the milestone done in PLAN.md, move P1 and P2 there if they are
still open, and delete this file with its pointer.

## Do not

- Do not add a `drill.Material` for free keying, or a course, a record or a
  sitting.
- Do not read or teach a `Rhythm` in free keying.
- Do not change when a character or an item ends in the drills.
- Do not raise the database format.
- Do not add a recording, a target text or a score.
