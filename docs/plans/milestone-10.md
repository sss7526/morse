# Milestone 10: Prosigns, Q-codes and abbreviations

Status: done. Slices 10.1, 10.2 and 10.3 ran by hand and passed.

Milestone 10 teaches the shorthand of a contact. Prosigns, Q-codes and
abbreviations become three materials on the Listen and Send rows, each shown
with its meaning. Flash gains groups.

The milestone runs as three slices, each ending in a run by hand before the
next starts:

| slice | adds | needs |
|---|---|---|
| 10.1 | the Prosigns material | nothing |
| 10.2 | the Q-codes and Abbreviations materials | 10.1 |
| 10.3 | groups on the Flash row | nothing |

10.2 needs 10.1 for the larger panel and the meaning shown beside an item.
Each step below is one commit on `main` that builds and passes `make ci`.
QSO phrases move to milestone 11.

## Decisions

**D1. Prosigns are a material of their own.** A prosign is two or three
letters sent as one character: their elements run together with the one-dit
gap inside a character, without the three-dit gap between letters. Books
print a prosign's letters under a bar and plain text writes them in angle
brackets, as `<AR>`; on the air only the missing gap marks one. The Prosigns
material sits on the Listen and Send rows after Groups. Its course holds
eleven prosigns in this order: AR, SK, KN, BT, BK, AS, SN, CL, HH, CT, SOS.
The prosigns of an ordinary contact come first, by how often operators send
them, then the rest. The course is open from the start, begins with two
prosigns and adds one at 90% over the window, as the character course does.
The character course keeps the 41 characters of `koch.Order`.

**D2. A prosign is one character to the drill engine.** Course orders and
statistics key characters by rune, so each prosign gets a rune of its own
from the Unicode private use area, in alphabetical order: AR at U+E000, AS,
BK, BT, CL, CT, HH, KN, SK, SN, and SOS at U+E00A. The progress file stores
these runes, so the assignment never changes. `code.Character` returns a
prosign's symbol for its rune, with the rune as its `Text`, and every screen
shows a character through `code.Label`, which writes a prosign as its
letters, `AR`.

**D3. `=` is BT in the character course.** It keeps its place at level 17
and its key. Its meaning shows as `=  BT, new section` (D6), and its
feedback waits for Enter (D7). The Prosigns material's BT has a rune of its
own with `=`'s pattern.

**D4. An answer is right when its pattern matches the prompt's.** Typing `+`
for AR or `=` for BT scores right, since each sends the same signal, and so
does keying a prosign's pattern. No two characters of the character course
share a pattern, so there only the prompt's own key scores right.

**D5. A Listen prosign takes its letters typed.** A letter that continues a
prosign's name joins the answer, and the panel shows the letters so far
under the `?`. The answer goes in as soon as the letters spell a whole name,
such as `SK`: no prosign name begins another, so none needs Enter. A key
that continues no name ends the answer at once: as that character when it
comes first, scored by its pattern (D4), and otherwise as the letters typed
with it, which score wrong and play nothing after the prompt's replay. A key
with no Morse pattern does nothing. Backspace removes the last letter, Tab
replays the prompt and clears the letters, and Esc pauses and drops them.
The response time runs to the first key, so typing two or three keys does
not count as slowness in the weights.

**D6. A prosign's meaning shows wherever the prosign does.** Its
introduction, the Send prompt and the feedback in both skills show the label
with its meaning beside it, as `AR  end of message`. A Listen prompt never
shows the meaning, since the meaning names the answer. The Send prompt reads
`key it as one character` under the prosign.

**D7. Feedback for a prosign or `=` waits for Enter,** as Send items and
Listen callsigns do.

**D8. The progress file stays at format 1.** Prosign runes appear only in
the prosigns courses, `listen:prosigns` and `send:prosigns`, and v0.3.0
refuses a file holding either key, as it refuses the other new materials'.

**D9. No other material holds prosigns.** Groups keep the 41 characters of
`koch.Order`. Words, callsigns, My calls, Q-codes and abbreviations draw from
the characters their items use.

**D10. Screens measure characters by label width.**

- The drill grid fills each row up to 78 columns of cells.
- A progress line lists the newest characters whose labels fit 19 columns
  after the `…`: ten single characters, or six prosigns (M4).
- The results screen pads labels to the widest in their column. Bars take
  20 cells in one column and 10 in more.
- The panel grows from 44 by 12 to 48 by 13, which leaves 42 columns and 9
  lines inside its border and padding. Send feedback on a straight key with
  an unlock takes all 9 lines, and SOS's gaps line takes 41 columns (M2).
- A pattern's bars scale down to the panel's 42 inner columns, which SOS
  passes at two cells a dit.
- Item feedback drops the blank line before its unlock line, so a missed
  Send item on a straight key with two wrong characters, a meaning and an
  unlock takes 9 lines (M2).

**D11. Q-codes and abbreviations are two materials on the Listen and Send
rows.** Each runs as the words course does. Its course covers the characters
of `koch.Order` that its list uses, starts at the first level that spells at
least `content.MinItems` = 10 of its items, and opens once the same skill's
character course unlocks that level's last character. Q-codes open at
character level 26, where Q joins, and Abbreviations at level 10 (M1). Past
the start level, each level takes the earliest character left in
`koch.Order` that completes an item with the characters before it, so a new
character arrives with an item that asks it; Abbreviations then hold L back
until after G, and Q until after C (M1). A favored character that no item
at the level holds comes alone. One item is one answer, right only when
copied or keyed exactly. Files and
`morse reset` name them `qcodes` and `abbreviations`; the menu labels them
`Q-codes` and `Abbreviations`.

**D12. The lists hold 20 Q-codes and 47 abbreviations with meanings,**
written for morse in `internal/content` (appendix). BK and CL stay out of
the abbreviations, since the Prosigns material teaches them.

**D13. A vocabulary item's meaning shows on the Send prompt and on the
feedback in both skills,** never on a Listen prompt. On the feedback it
ends the sent row, as `sent  Q R M   interference from stations`, which
takes at most 40 columns when the answer is as long as the item (M3). An
answer long enough to push the row past the panel's 42 columns moves the
meaning to the line under the two rows, in place of the blank line, so the
panel keeps its size. Listen feedback for both materials waits for Enter,
as for callsigns.

**D14. Flash offers Groups.** Flash groups keep a course of their own,
`flash:groups` (see `docs/plans/flash-progress.md`). The lamp keys the group
as one timeline, the learner types the five characters as in Listen groups,
Tab replays, and the feedback moves on by itself as Listen groups' does. A
miss plays nothing, since Flash makes no sound and works without audio, and
stays up for as long as Listen's replay of the group would sound, then the
pause after a correct answer. The Reset flash progress row offers the All,
Characters and Groups scopes.

**D15. QSO phrases move to milestone 11,** planned once milestone 10 has
shipped.

## Measured

- **M1. Vocabulary courses**, from a script over the appendix lists and
  `koch.Order`:

  | list | order | start | items there | opens at |
  |---|---|---|---|---|
  | Q-codes | `KMURSNPTLZOYVGQHBX` (18) | 15 | 17 of 20 | 26 |
  | Abbreviations | `KMURESNAPTWIFOGLYV5H8BCQDX37` (28) | 10 | 10 of 47 | 10 |

  Any minimum from 5 to 12 leaves Q-codes where they are. A minimum of 10
  moves Abbreviations from level 7, with 5 items, to level 10. In `koch.Order`
  itself the abbreviations would unlock L at 11 with no item until YL at 16,
  Q at 20 with none until CQ at 26, and 3 at 22 with none until 73 at 25.
  The order above leaves one such level: 3 and 7 appear only in 73, so 3
  joins at 27 a level before 7. M has no item from level 10 to 13, before O
  brings OM. Every Q-code level brings a character an item uses.
- **M2. The panel,** measured by rendering `panelStyle` with lipgloss
  v2.1.1: at 44 by 12 it holds 38 columns and 8 lines inside, and a ninth
  line grows it by one. Send feedback on a straight key takes 9 lines with
  an unlock (prompt, blank, two strip rows, blank, verdict, speed, gaps,
  unlock), so at that size the panel grows on that answer. At 48 by 13 it
  holds 42 by 9. Pattern widths at two cells a dit: AR 26, AS 22, BK 38,
  CL 42, CT 30, HH 30, KN 30, SK 30, SN 22, SOS 46, BT 26; the widest
  character of `koch.Order`, 0, takes 38. SOS's gaps line, `gaps` and eight
  one-decimal gaps and `dits`, takes 41 columns. Send item feedback on a
  straight key takes 8 lines with two wrong characters (sent, keyed, blank,
  verdict, two wrong lines, two timing lines), and 10 with a blank line and
  an unlock.
- **M3. The longest sent row with a meaning,** `sent  Q R M   interference
  from stations`, takes 40 columns; `QRL` and `is this frequency in use?`
  take 39.
- **M4. The prosigns course on screen:** its progress line at level 11
  reads `level 11 of 11  … AS SN CL HH CT SOS`, the six labels taking 18 of
  the 19 columns. Its results take one column of 11 rows, labels padded to
  SOS's 3 columns.
- **M5. The menu with `Abbreviations` as the widest label:** the description
  column moves from 29 to 32, and the longest description, Flash's at 43
  columns, ends at column 75.

## Slice 10.1: The Prosigns material

### Step 10.1.1: Prosign runes, labels and meanings

`internal/code`:

1. Each prosign entry gains its rune and its meaning. Export the runes as
   constants, `AR rune = 0xE000` through `SOS`, in the order of D2, with a
   comment that the progress file stores them.
2. `Character(r)` returns a prosign's symbol for its rune, `Text` the rune
   itself. `Prosign(name)` and `ProsignNames()` cover all eleven, BT with
   its own rune. `Encode` still reads `<AR>` in text, and `morse play` reads
   only the patterns.
3. `Label(text string) string`: a prosign's letters for its rune, the text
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
   | BT | new section |
   | BK | break, back to you |
   | AS | wait |
   | SN | understood (also VE) |
   | CL | closing down |
   | HH | error, sending again |
   | CT | start of message (also KA) |
   | SOS | distress call |

7. Tests: `TestProsignRunes` pins every rune, AR at U+E000 through SOS at
   U+E00A, and checks each rune's `Character` round trip;
   `TestProsignNamesArePrefixFree`; `TestLabel`; `TestMeaning` (every
   prosign and `=` has one; letters have none).

### Step 10.1.2: The material, its course and its answers

1. `internal/koch`: `Prosigns`, the eleven runes in the order of D1, with a
   doc comment. `Progress.Validate` accepts them through `code.Character`.
2. `internal/drill`:
   - `Prosigns` (`prosigns`), labeled `Prosigns`, with no noun: one prosign
     is one answer, as one character is. `Order` returns `koch.Prosigns`
     whatever the base, the course starts at `koch.StartLevel`, and
     `Opens` returns 0. `Characters.Order(base)` returns `base`.
     `ParseMaterial` lists eight materials.
   - `score` compares patterns (D4).
   - `Answer` takes a single character. `AnswerName` takes the
     letters typed for a prosign: a prosign's name scores as that prosign,
     and other letters with Morse patterns score wrong as an answer with no
     pattern. It returns false for empty letters or a rune with no pattern.
   - `AnswerPattern` reads a pattern as a character of the course's order,
     locked or not, then as any character, so `.-.-.` reads as AR in the
     prosigns course and as `+` in any other, and a locked prosign keyed in
     the prosigns course reads by its name.
3. `internal/store`: `Version` stays 1, and `Load` accepts format 1 alone.
4. Tests:
   - koch: `TestProsignsOrder` pins the order; `Validate` accepts it.
   - drill: `TestMaterialOrder` (characters 41, prosigns 11 over any base),
     `TestMaterialStartLevel`, `TestMaterialOpens` (0),
     `TestParseMaterial`, `TestNewCourseRecord`; `TestAnswerProsign` (`+`
     right for AR); `TestAnswerName` (`AR` right, `SK` wrong, `AX` wrong
     with no pattern, `A~` refused); `TestAnswerNameCountsAMiss`;
     `TestAnswerBT` (`BT` and `=`); `TestAnswerPatternProsign` (AR's and
     SK's patterns right in the prosigns course, BT's read as BT while
     locked, S's alone as S; in the character course AR's reads as `+` and
     SK's as no character); `TestSessionUnlocksAProsign`.
   - store: `TestSaveAndLoadRoundTrip` keeps a prosigns course with its
     runes; `TestLoadRejectsANewerOrMissingFormat` names format 2 and a
     missing version in its errors.
   - cmd/morse: `TestResetProsigns`.

### Step 10.1.3: Labels and layout

`internal/tui`:

1. Every character on screen goes through `code.Label`: the grid, the
   introduction, the prompts, the feedback, `Unlocked` on the feedback and
   the results, the progress lines and the results rows.
2. The grid, the progress line, the results, the panel and the bars follow
   D10. The grid lights the answered character by its pattern, so `+`
   lights AR, and Read's wrong-answer feedback draws the prompt and the
   answer on one scale.
3. Tests:
   - `TestDrillGridWraps` at level 41: no line over 80 columns.
   - `TestProgressLineListsTheNewestCharacters`: levels 2, 10, 11 and 41
     of the character course; the prosigns course at levels 2 and 11, as
     M4 says.
   - `TestResultsFitEveryCharacter` over 41 characters, and
     `TestResultsPadProsigns` over the eleven prosigns.
   - `TestBarsFitThePanel`: SOS's bars take at most 42 cells.
   - `TestPanelKeepsItsSize`: Send feedback on a straight key for SOS's
     pattern keyed at prosigns level 10, where it reads as SOS and unlocks
     it, renders 13 lines, 48 columns wide, as Get ready does; so
     does a missed Send word on a straight key with two wrong characters
     and an unlock.

### Step 10.1.4: The menu rows, typed prosigns, meanings and Enter

`internal/tui`:

1. The Listen row gains `Prosigns` (`hear a prosign, type its letters`)
   after Groups, and the Send row gains it with `see a prosign, key it as
   one character`.
2. Listen prosign answers follow D5. The prompt reads `type the prosign
   you hear`, the letters typed so far replace it, and the help line reads
   `Backspace delete   Tab replay   Esc pause` once a letter is in. A wrong
   answer reads `you typed SK`.
3. An introduction of a prosign reads `New prosign` over the label and its
   meaning, and the bars in Send. The introduction of `=` reads `New
   character` over `=  BT, new section`.
4. The Send prompt for a prosign shows the label and its meaning over `key
   it as one character`.
5. Feedback for a prompt with a meaning shows the meaning beside the label,
   on the Send panel too, and `waitsForEnter` holds it until Enter.
6. Tests:
   - `TestListenTypesAProsign`: `A`, `R` answers an AR prompt right with
     the response time of the `A` press, and the panel shows `A` between.
   - `TestProsignEntryEndsOnAStrayKey`: `X` alone answers wrong as X; `S`,
     `Q` answers wrong as `SQ` and plays only the prompt again; `+` answers
     AR right. `TestProsignEntryIgnoresKeysWithoutMorse`.
   - `TestProsignEntryBackspace`, `TestTabClearsTheProsignEntry`,
     `TestPauseDropsTheProsignEntry`.
   - `TestCharactersIgnoreLessThan`: `<`, which has no Morse code, does
     nothing in the character course, and the next key answers.
   - `TestMenuOffersProsignsOnSend`, `TestSettingsResetSendProsigns`.
   - `TestWrongProsignWaitsForEnter`; `TestEqualsWaitsInEverySkill` (Read,
     Flash and Send).
   - `TestProsignIntroShowsTheMeaning`, in Listen and Send.
   - `TestSendKeysAProsign`: SK's pattern on the straight key scores right;
     the prompt shows the meaning; a gap after S's dits scores wrong as S.
   - `TestProsignFeedbackWaitsForEnter`, in Listen and Send.
   - `TestEqualsIsBT`: the introduction at level 17 shows BT's meaning, and
     its feedback waits for Enter.
   - The cycle and reset-scope tests gain Prosigns.

### Step 10.1.5: Documentation

- README: a `### Prosigns` section under Drills: what a prosign is, how
  books and morse write one, the eleven with their meanings, typing the
  letters, keying with no gap, and the wait for Enter; `=` as BT under the
  character course; the menu's materials, the drills table and `morse
  reset`'s materials.
- PLAN.md: the Materials section; milestone 10's slice 10.1 entry.

### Done when

`make ci` passes, and by hand, on copies of the learner's files: Prosigns
sits after Groups on Listen and Send and opens at level 2 of 11; a new
prosign shows `New prosign` with its meaning; `A`, `R` answers AR with no
Enter, and a stray letter answers at once; prosign feedback waits for Enter;
Send keys SK right as one character and scores a gap inside it wrong; the
character course reads `of 41`, and `=` shows BT's meaning.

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
   item in both lists, no BK or CL, every item spelled with the
   characters of `koch.Order`, every sent row with its meaning within 42
   columns);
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
   (the message lists every material), `TestNewCourseRecord`,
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
3. The Reset flash progress row offers All, Characters and Groups,
   which the reset rows take from the menu rows.
4. Tests: `TestFlashGroupsRun` (the lamp sits above the cells and its
   ticks cover the five characters; a typed group scores into
   `flash:groups`; the feedback moves on after the pause);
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
lamp, take them typed, and keep their own course, which Reset flash
progress clears.

## Do not

- Put prosigns in the character course or in any material but Prosigns.
- Renumber the prosign runes, or give a private use rune any other meaning.
- Show a meaning on a Listen, Read or Flash prompt.
- Change the settings or progress file format version.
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
