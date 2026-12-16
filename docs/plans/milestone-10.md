# Milestone 10: Prosigns, Q-codes and abbreviations

Status: slices 10.1, 10.2 and 10.3 built; none has run by hand yet.

Milestone 10 teaches the shorthand of a contact. Prosigns join the character
course after its 41 characters, and every skill learns each one as a single
character. Q-codes and abbreviations become two materials on the Listen and Send
rows, each item shown with its meaning. Flash gains groups.

The milestone runs as three slices, each ending in a run by hand before the
next starts:

| slice | adds | needs |
|---|---|---|
| 10.1 | prosigns in the character course | nothing |
| 10.2 | the Q-codes and Abbreviations materials | 10.1 |
| 10.3 | groups on the Flash row | nothing |

10.2 needs 10.1 for the larger panel and the meaning shown beside an item.
Each step below is one commit on `main` that builds and passes `make ci`.
QSO phrases move to milestone 11.

## Decisions

**D1. Prosigns follow X in the character course.** A prosign is two or
three letters sent as one character: their elements run together with the
one-dit gap inside a character, without the three-dit gap between letters.
The course adds ten of them as levels 42 to 51, in this order: AR, SK, KN,
BK, AS, CL, HH, CT, SN, SOS. The prosigns of an ordinary contact come first,
by how often operators send them, then the rest. Every skill's character
course gains them: Listen, Read and Flash (which share one course), and
Send. BT is already in the course as `=` (D3).

**D2. A prosign is one character to the drill engine.** Course orders and
statistics key characters by rune, so each of the ten gets a rune of its own
from the Unicode private use area, in alphabetical order: AR at U+E000, AS,
BK, CL, CT, HH, KN, SK, SN, and SOS at U+E009. The progress file stores
these runes, so the assignment never changes. `code.Character` returns a
prosign's symbol for its rune, with the rune as its `Text`, and every screen
shows a character through `code.Label`, which writes a prosign as `<AR>`.

**D3. `=` is BT.** It keeps its place at level 17, its key and its label.
`code.Prosign("BT")` returns `=`'s symbol, typing `<BT` answers it (D5), its
meaning shows as the prosigns' do (D6), and its feedback waits for Enter
(D7).

**D4. An answer is right when its pattern matches the prompt's.** Typing `+`
for AR, `&` for AS or `(` for KN scores right, since each sends the same
signal, and so does keying a prosign's pattern. No two characters of the
course share a pattern, so every other answer scores as before.

**D5. A typed prosign starts with `<`.** In Listen, Read and Flash, once the
course holds a prosign or `=`, `<` opens a prosign answer. The panel shows
`<` and the letters typed after it. A letter that no prosign name continues
does nothing, Backspace removes the last key, Tab replays the prompt and
closes the entry, and Esc pauses and drops the answer. The answer goes in as
soon as the letters spell a whole name, such as `<SK`: no prosign name
begins another, so none needs Enter. The response time runs to the `<` key
press, so typing three or four keys does not count as slowness in the
weights.

**D6. A prosign's meaning shows wherever the prosign does.** Its
introduction, the Send prompt, and the feedback in every skill show the
label with its meaning beside it, as `<AR>  end of message`. A Listen, Read
or Flash prompt never shows the meaning, since the meaning names the
answer. `=` shows `=  BT, new section`.

**D7. Prosign feedback waits for Enter in every skill,** as Send items and
Listen callsigns do.

**D8. Stored progress takes the longer order.** When `store.Load` reads a
character course whose order is a proper prefix of the new one, as every
course saved over LCWO is, it extends the order and keeps the level, the
statistics and the window. A complete course at level 41 reopens at 41 of
51, and the first answer that leaves a full window at 90% unlocks AR. The
progress file format becomes 2: `Load` reads formats 1 and 2, and `Save`
writes 2. A saved file holds private use runes that v0.3.0 and older cannot
read, and they refuse it with `format version 2, want 1`.

**D9. No other material holds prosigns.** Groups keep the 41 characters of
LCWO. Words, callsigns, My calls, Q-codes and abbreviations draw from the
characters their items use.

**D10. Screens measure characters by label width.**

- The drill grid fills each row up to 78 columns of cells, in place of 26
  cells.
- A progress line lists the newest characters whose labels fit 19 columns
  after the `…`: ten single characters, as now, or the last three prosigns.
- The results screen pads labels to the widest in their column. Bars take 20
  cells in one column; with more columns, the widest bar up to 10 cells that
  keeps the screen within 80 columns, and at least 4 (M4).
- The panel grows from 44 by 12 to 48 by 13, which leaves 42 columns and 9
  lines inside its border and padding. The Send feedback for SOS on a
  straight key, with an unlock, takes all 9 lines, and its gaps line takes
  41 columns (M2).
- A pattern's bars scale down to the panel's 42 inner columns, which SOS
  passes at two cells a dit.
- Item feedback drops the blank line before its unlock line, so a missed
  Send item on a straight key with two wrong characters, a meaning and an
  unlock takes 9 lines (M2).

**D11. Q-codes and abbreviations are two materials on the Listen and Send
rows.** Each runs as the words course does. Its course covers the characters
of LCWO that its list uses, starts at the first level that spells at least
`content.MinItems` = 10 of its items, and opens once the same skill's
character course unlocks that level's last character. Q-codes open at
character level 26, where Q joins, and Abbreviations at level 10 (M1). Past
the start level, each level takes the earliest character left in LCWO's
order that completes an item with the characters before it, so a new
character arrives with an item that asks it; Abbreviations then hold L back
until after G, and Q until after C (M1). A favored character that no item
at the level holds comes alone. One item is one answer, right only when
copied or keyed exactly. Files and
`morse reset` name them `qcodes` and `abbreviations`; the menu labels them
`Q-codes` and `Abbreviations`.

**D12. The lists hold 20 Q-codes and 47 abbreviations with meanings,**
written for morse in `internal/content` (appendix). BK and CL stay out of
the abbreviations, since the course teaches them as prosigns.

**D13. A vocabulary item's meaning shows on the Send prompt and on the
feedback in both skills,** never on a Listen prompt. On the feedback it
ends the sent row, as `sent  Q R M   interference from stations`, which
takes at most 40 columns when the answer is as long as the item (M3). An
answer long enough to push the row past the panel's 42 columns moves the
meaning to the line under the two rows, in place of the blank line, so the
panel keeps its size. Listen feedback for both materials waits for Enter,
as for callsigns.

**D14. Flash offers Groups.** Flash and Read share courses, so Flash groups
keep the `read:groups` course. The lamp keys the group as one timeline, the
learner types the five characters as in Listen groups, Tab replays, and the
feedback moves on by itself as Listen groups' does. A miss plays nothing,
since Flash makes no sound and works without audio, and stays up for as long
as Listen's replay of the group would sound, then the pause after a correct
answer. The Reset read and flash progress row gains the All, Characters and
Groups scopes.

**D15. QSO phrases move to milestone 11,** planned once milestone 10 has
shipped.

## Measured

- **M1. Vocabulary courses**, from a script over the appendix lists and
  LCWO:

  | list | order | start | items there | opens at |
  |---|---|---|---|---|
  | Q-codes | `KMURSNPTLZOYVGQHBX` (18) | 15 | 17 of 20 | 26 |
  | Abbreviations | `KMURESNAPTWIFOGLYV5H8BCQDX37` (28) | 10 | 10 of 47 | 10 |

  Any minimum from 5 to 12 leaves Q-codes where they are. A minimum of 10
  moves Abbreviations from level 7, with 5 items, to level 10. In LCWO's own
  order the abbreviations would unlock L at 11 with no item until YL at 16,
  Q at 20 with none until CQ at 26, and 3 at 22 with none until 73 at 25.
  The order above leaves one such level: 3 and 7 appear only in 73, so 3
  joins at 27 a level before 7. M has no item from level 10 to 13, before O
  brings OM. Every Q-code level brings a character an item uses.
- **M2. The panel,** measured by rendering `panelStyle` with lipgloss
  v2.1.1: at 44 by 12 it holds 38 columns and 8 lines inside, and a ninth
  line grows it by one. Send feedback on a straight key takes 9 lines with
  an unlock (prompt, blank, two strip rows, blank, verdict, speed, gaps,
  unlock), so the panel grows on that answer today. At 48 by 13 it holds 42
  by 9. Pattern widths at two cells a dit: AR 26, AS 22, BK 38, CL 42, CT
  30, HH 30, KN 30, SK 30, SN 22, SOS 46; the widest character now in the
  course, 0, takes 38. SOS's gaps line, `gaps` and eight one-decimal gaps
  and `dits`, takes 41 columns. Send item feedback on a straight key takes
  8 lines with two wrong characters (sent, keyed, blank, verdict, two wrong
  lines, two timing lines), and 10 with a blank line and an unlock.
- **M3. The longest sent row with a meaning,** `sent  Q R M   interference
  from stations`, takes 40 columns; `QRL` and `is this frequency in use?`
  take 39.
- **M4. Results over 51 characters:** four columns of 13 rows. A column of
  letters takes 10 columns plus its bar, the column holding the prosigns 14
  plus its bar, and three gaps take 12, so 56 + 4 × bar ≤ 80 gives bars of 6
  cells. A column of 13 rows is one shorter than the 14 the results hold
  now.
- **M5. The menu with `Abbreviations` as the widest label:** the description
  column moves from 29 to 32, and the longest description, Flash's at 43
  columns, ends at column 75.
- **M6. The drill screen at level 51** with a 13-line panel: header, blank,
  panel, blank, three grid rows, a status line, blank and help make 22
  lines.

## Slice 10.1: Prosigns in the character course

### Step 10.1.1: Prosign runes, labels and meanings

`internal/code`:

1. Each prosign entry gains its rune and its meaning. Export the runes as
   constants, `AR rune = 0xE000` through `SOS`, in the order of D2, with a
   comment that the progress file stores them.
2. `Character(r)` returns a prosign's symbol for its rune, `Text` the rune
   itself. `Prosign(name)` and `Prosigns()` return the same symbols, and
   `Prosign("BT")` returns `=`'s. `Encode` still reads `<AR>` in text, and
   `morse play` reads only the patterns.
3. `Label(text string) string`: `<AR>` for a prosign's rune, the text
   otherwise. `Symbol.Label()` calls it.
4. `Meaning(text string) string`: a prosign's meaning, `BT, new section` for
   `=`, and `""` for any other character.
5. `Decode` keeps returning characters only, so item decoding
   (`KeyedText`) is unchanged.
6. Meanings, in the order of D1:

   | prosign | meaning |
   |---|---|
   | AR | end of message |
   | SK | end of contact |
   | KN | go ahead, named station only |
   | BK | break, back to you |
   | AS | wait |
   | CL | closing down |
   | HH | error, sending again |
   | CT | start of message (also KA) |
   | SN | understood (also VE) |
   | SOS | distress call |
   | BT (`=`) | new section |

7. Tests: `TestProsignRunes` pins AR at U+E000 and SOS at U+E009, and
   checks each rune's `Character` round trip; `TestProsignBTIsEquals`;
   `TestLabel`; `TestMeaning` (every prosign and `=` has one; letters have
   none). Existing tests that expect `<AR>` as a symbol's `Text` expect the
   rune.

### Step 10.1.2: The course order, answers and stored progress

1. `internal/koch`: `Prosigns`, the ten runes in the order of D1, with a
   doc comment. `Progress.Validate` accepts them through `code.Character`.
2. `internal/drill`:
   - `Characters.Order(base)` returns `base + koch.Prosigns`. Groups and My
     calls keep `base`.
   - `score` compares patterns (D4).
   - `Answer` takes a single character or a prosign written `<NAME>`, and
     returns false for an unknown name.
   - `AnswerPattern` reads a pattern as an unlocked character of the
     course, then as any character, so `.-.-.` reads as AR once AR is
     unlocked, and a locked prosign's pattern reads as no character.
   - `(*Record).Extend(order string) bool` sets the order when the stored
     one is a proper prefix of it, and reports whether it did.
3. `internal/store`: `Version` becomes 2. `Load` accepts formats 1 and 2,
   calls `Extend(drill.Characters.Order(koch.LCWO))` on each character
   course after validating it, and sets the file's version to 2, so the
   next `Save` writes format 2.
4. Tests:
   - koch: `TestProsignsFollowLCWO` pins the order; `Validate` accepts the
     51-character order.
   - drill: `TestMaterialOrder` and `TestNewCourseRecord` give characters
     51; `TestAnswerProsign` (`<AR>` and `+` right for AR, `<SK>` wrong
     for AR, `<XX>` refused); `TestAnswerPatternProsign` (SK's and AR's
     patterns right; locked, AR's reads as `+` and SK's as no character);
     `TestSessionUnlocksAProsign` (level 41 with a passing window
     unlocks AR and queues its introduction); `TestRecordExtend` (a prefix
     extends; an equal, longer or different order stays).
   - store: `TestLoadExtendsTheCharacterOrder` (a format 1 file with a
     listen course at level 41 over LCWO loads at 41 of 51 with its stats
     and window; a groups course keeps LCWO; saving writes format 2);
     `TestLoadRejectsANewerFormat` (format 3).

### Step 10.1.3: Labels and layout

`internal/tui`:

1. Every character on screen goes through `code.Label`: the grid, the
   introduction, the prompts, the feedback, `Unlocked` on the feedback and
   the results, the progress lines and the results rows.
2. The grid, the progress line, the results, the panel and the bars follow
   D10. The grid lights the answered character by its pattern, so `+`
   lights `<AR>`, and Read's wrong-answer feedback draws the prompt and the
   answer on one scale.
3. Tests:
   - Expectations of `of 41` for a character course become `of 51`.
   - `TestDrillGridWraps` at level 51: no line over 80 columns, and
     `<SOS>` in the last row.
   - `TestProgressLineListsTheNewestCharacters`: level 51 reads
     `level 51 of 51  … <CT> <SN> <SOS>  (course complete)`; levels 2, 10,
     11 and 41 read as now.
   - `TestResultsFitEveryCharacter` over 51 characters: at most 24 lines
     and 80 columns, 6-cell bars, a `<SOS>` row.
   - `TestBarsFitThePanel`: SOS's bars take at most 42 cells.
   - `TestPanelKeepsItsSize`: Send feedback for SOS on a straight key with
     an unlock renders 13 lines, 48 columns wide, as Get ready does; so
     does a missed Send word on a straight key with two wrong characters
     and an unlock.
   - `TestMenuFitsACompleteCourse` at level 51.

### Step 10.1.4: Typing prosigns, meanings and the wait for Enter

`internal/tui`:

1. Prosign answers (D5) in the Listen, Read and Flash character drills.
   From level 42, the prompt's help line starts `< prosign`, and while an
   entry is open it reads `Backspace delete   Esc pause`.
2. An introduction of a prosign reads `New prosign` over the label and its
   meaning, and the bars outside Listen. The introduction of `=` reads
   `New character` over `=  BT, new section`.
3. The Send prompt for a prosign shows the label and its meaning over
   `key the prosign shown`.
4. Feedback for a prompt with a meaning shows the meaning beside the label,
   on the Send panel too, and `waitsForEnter` holds it until Enter in every
   skill. A wrong typed
   prosign reads `you pressed <SK>`.
5. Tests:
   - `TestListenTypesAProsign`: `<`, `A`, `R` answers an AR prompt right,
     with the response time of the `<` press; `<`, `B`, `T` answers `=`.
   - `TestProsignEntryIgnoresStrayLetters`: `<X` leaves `<` on the panel.
   - `TestProsignEntryBackspace`: Backspace after `<` leaves the entry.
   - `TestPunctuationTwinScoresRight`: `+` for AR.
   - `TestProsignIntroShowsTheMeaning`, in Listen and Read.
   - `TestReadProsignPromptHidesTheMeaning`.
   - `TestSendKeysAProsign`: SK's pattern on the straight key scores
     right; the prompt shows the meaning.
   - `TestProsignFeedbackWaitsForEnter`, in Listen, Read and Send.
   - `TestEqualsIsBT`: the introduction at level 17 shows BT's meaning, and
     its feedback waits for Enter.

### Step 10.1.5: Documentation

- README: "How it teaches" gains the prosigns after the 41 characters; a
  `### Prosigns` section under Drills: what a prosign is, the ten with their
  meanings, typing `<` and the letters or the punctuation twin, `=` as BT,
  keying with no gap, and the wait for Enter; the progress files paragraph
  says that v0.3.0 and older cannot open a file saved by this version, so a
  learner who may go back copies `progress.json` first.
- PLAN.md: the Koch progression bullet gives the 51-character order;
  milestone 10's slice 10.1 entry.

### Done when

`make ci` passes, and by hand, on copies of the learner's files: a Listen
course at level 41 shows `41 of 51` on the menu; a passing window unlocks
`<AR>`, introduced with its meaning; `< A R` and `+` both answer it right;
its feedback waits for Enter; Send keys `<SK>` right and shows its meaning
on the prompt; Read shows a prosign's pattern without its meaning; the menu,
the drill and the results fit 80 by 24 at level 51.

## Slice 10.2: Q-codes and abbreviations

### Step 10.2.1: The lists

`internal/content`:

1. `qcodes.txt` and `abbreviations.txt`: one item per line, the item, a
   space and its meaning, as in the appendix.
2. `vocabulary.go`: `Vocabulary`, with `QCodes` and `Abbreviations` loaded
   from the embedded files; `MinItems = 10`; `Uses` (the characters the
   list's items hold), `Start`, `Order` (D11, M1), `Draw` (the favored
   character alone when no item at the level holds it) and
   `Meaning(item)`. `Start` and `Draw` share their logic with `WordList`'s;
   `Material.Order` asks a vocabulary for its order.
3. Tests: `TestVocabularyLists` (20 and 47 items, uppercase, no repeats, no
   item in both lists, no BK or CL, every item spelled with LCWO's
   characters, every sent row with its meaning within 42 columns);
   `TestVocabularyStart` (15 and 10 over their orders, M1);
   `TestVocabularyOrder` (M1's orders, and an item for each level's new
   character but 3); `TestVocabularyUses`; `TestVocabularyDraw`;
   `TestVocabularyMeaning`.

### Step 10.2.2: The materials

1. `internal/drill`: `QCodes` (`qcodes`) and `Abbreviations`
   (`abbreviations`), parsed, labeled `Q-codes` and `Abbreviations`, with
   nouns `Q-code` and `abbreviation`; `source()` returns the lists;
   `Material.Meaning(item)` asks the source.
2. Tests: `TestMaterialOrder`, `TestMaterialStartLevel` (15, 10),
   `TestMaterialOpens` (26, 10), `TestMaterialShape`, `TestParseMaterial`
   (the message lists all seven materials), `TestNewCourseRecord`,
   `TestMaterialMeaning`, `TestVocabularySessionDrawsItsItems`;
   `TestResetVocabulary` in `cmd/morse` resets `listen:qcodes` and keeps
   `send:abbreviations`.

### Step 10.2.3: Menu, drill and results

`internal/tui`:

1. The Listen row gains `Q-codes` (`hear a Q-code, type it`) and
   `Abbreviations` (`hear an abbreviation, type it`) after My calls; the
   Send row gains them with `see a Q-code, key it` and `see an
   abbreviation, key it`. `materialWidth` becomes `len("Abbreviations")`.
2. The Send prompt shows the item's meaning under it. Item feedback in both
   skills ends the sent row with the meaning (D13), and pads the typed or
   keyed row to the same width, so the centered rows keep their columns.
   `waitsForEnter` adds Listen Q-codes and Abbreviations.
3. Tests: the cycle and reset-scope tests gain both materials; a locked
   Q-codes row reads `opens at Listen level 26`; `TestListenVocabularyRun`
   (for both materials the prompt holds the meaning back, and the feedback
   shows it, keeps the rows' columns and waits for Enter);
   `TestSendAbbreviationsRun` (the prompt and the feedback show the
   meaning); `TestSendItemWithoutMeaning`;
   `TestVocabularyPanelKeepsItsSize` (a missed Send QRM on a straight key
   with two wrong characters and an unlock);
   `TestListenLongAnswerMovesTheMeaning` and
   `TestSendLongAnswerMovesTheMeaning` (D13); `TestSettingsResetNamesQCodes`;
   `TestMenuFitsTheVocabulary` (M5).

### Step 10.2.4: Documentation

README: a `### Q-codes and abbreviations` section, the materials named on
the menu, the courses paragraph, the drills table and `morse reset`'s
materials. PLAN.md: the Materials section; milestone 10's slice 10.2 entry.

### Done when

`make ci` passes, and by hand: Q-codes open on Listen and Send at character
level 26 and Abbreviations at 10; a Listen session shows each item's meaning
on the feedback and waits for Enter; a Send session shows it on the prompt.

## Slice 10.3: Groups on the Flash row

### Step 10.3.1: Flash groups

`internal/tui`:

1. The Flash row gains `Groups` (`watch a lamp key five characters, type
   them`).
2. A Flash item plays the lamp over the group's timeline, and the panel
   shows the lamp above the typed characters. Tab replays; the feedback is
   Listen groups' panel, held as D14 says.
3. The Reset read and flash progress row offers All, Characters and Groups,
   which the reset rows take from the menu rows.
4. Tests: `TestFlashGroupsRun` (the lamp sits above the cells and its
   ticks cover the five characters; a typed group scores into
   `read:groups`; the feedback moves on after the pause);
   `TestFlashGroupsMissHoldsAsLongAsAReplay`; `TestFlashGroupsPlayNoSound`
   (with audio attached); `TestFlashGroupsReplay` (Tab darkens the lamp,
   makes Enter wait and leaves the first flash's edges stale);
   `TestFlashGroupsIntroduceUnseenCharacters`;
   `TestFlashGroupsPauseClearsTheAnswerAndResumeFlashes`;
   `TestFlashGroupsSessionRunsToResults`; `TestMenuCyclesFlashMaterial`;
   `TestSettingsResetReadGroups`; `TestSettingsResetReadScopes`;
   `TestResetFlashGroups` in `cmd/morse`;
   `TestSettingsResetRowScopeStartsAtAll` checks its no-choice case on the
   Reset all progress row.

### Step 10.3.2: Documentation

README: the drills table's Flash row, the menu's materials and a sentence
under Groups. PLAN.md: milestone 10's slice 10.3 entry; milestone 10 done
after its run by hand.

### Done when

`make ci` passes, and by hand: Flash groups flash five characters on the
lamp, take them typed, and keep their own course, which Reset read and flash
progress clears.

## Do not

- Put prosigns in groups, words, callsigns, My calls or the vocabulary
  lists.
- Renumber the prosign runes, or give a private use rune any other meaning.
- Show a meaning on a Listen, Read or Flash prompt.
- Change the settings format version.
- Copy a Q-code or abbreviation list from another program or site.
- Add QSO phrases (milestone 11).
- Use a known station's callsign in tests or documentation.

## Appendix: the lists

Q-codes:

| item | meaning | item | meaning |
|---|---|---|---|
| QRG | exact frequency | QRU | nothing more for you |
| QRK | readability of signals | QRV | ready |
| QRL | is this frequency in use? | QRX | stand by |
| QRM | interference from stations | QRZ | who is calling me? |
| QRN | static, natural noise | QSB | fading signals |
| QRO | high power | QSK | full break-in |
| QRP | low power | QSL | receipt confirmed |
| QRQ | send faster | QSO | a contact |
| QRS | send slower | QSY | change frequency |
| QRT | stopping, closing down | QTH | location |

Abbreviations:

| item | meaning | item | meaning |
|---|---|---|---|
| ABT | about | HW | how do you copy? |
| AGN | again | K | over, go ahead |
| ANT | antenna | NR | number |
| BCNU | be seeing you | NW | now |
| CFM | confirm | OM | old man, an operator |
| CPY | copy | OP | operator |
| CQ | calling any station | PSE | please |
| CUL | see you later | PWR | power |
| DE | from | R | received |
| DR | dear | RIG | radio equipment |
| ES | and | RPT | repeat, report |
| FB | fine business, excellent | RST | signal report |
| FER | for | SIG | signal |
| GA | good afternoon, go ahead | SRI | sorry |
| GE | good evening | TNX | thanks |
| GL | good luck | TU | thank you |
| GM | good morning | UR | your, you are |
| GN | good night | VY | very |
| GUD | good | WKD | worked |
| HI | laughter | WX | weather |
| HPE | hope | XYL | wife |
| HR | here | YL | young lady, an operator |
| 73 | best regards | 88 | love and kisses |
| 5NN | signal report 599 | | |
