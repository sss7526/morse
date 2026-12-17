# Milestone 11: QSO phrases

Status: planned; not yet reviewed. Building waits for the review of the
questions below.

Milestone 11 drills the lines of an ordinary contact: a call, a signal
report, a name, a location, a sign-off. Phrases become a material on the
Listen and Send rows. Each phrase comes from a template with slots that a
draw fills, the learner's own callsign among them, and each shows what it
says in a contact.

The milestone runs as two slices, each ending in a run by hand before the
next starts:

| slice | adds | needs |
|---|---|---|
| 11.1 | phrases in Listen | nothing |
| 11.2 | phrases in Send | 11.1 |

Each step below is one commit on `main` that builds and passes `make ci`.
Read the code again before building a step: refactors that land before
this milestone can move what a step names.

## Questions for review

The plan takes the first answer to each question. Another answer changes
the decisions named.

1. **Course.** Phrases keep a Koch course of their own that opens at
   character level 32 (D4), or sit outside Koch like My calls, open once
   the skill's character course completes.
2. **Scoring.** One word is one answer, and typed spaces and keyed word
   gaps go unscored (D5, D9), or a whole phrase is one answer, right only
   when copied exactly. A phrase averages 11.3 characters (M4), so a whole
   phrase at 90% needs about 99% per character.
3. **Prosigns.** Phrases hold AR, SK, KN and BK, typed as their letters
   (D6), or hold no prosigns.
4. **Own callsign.** The own callsign fills `{MY}` when the phrase course
   has unlocked its characters and the phrase fits the panel; 6 of the 30
   templates hold `{MY}` (D3). The alternative weights those templates up.
5. **Contacts.** `{CALL}` takes a generated callsign, and contacts stay in
   My calls (D3), or `{CALL}` draws a contact half the time.
6. **Content.** The templates, glosses and filler lists in the appendix.

## Decisions

**D1. Phrases is a material on the Listen and Send rows,** after
Abbreviations. Its name is `phrases`, its label Phrases, its noun phrase.
Read and Flash do not offer it. Files and `morse reset` name its courses
`listen:phrases` and `send:phrases`.

**D2. A phrase is one line of a contact.** The list holds 30 templates of
two to six words (appendix A), each with a gloss: what the line says in a
contact, such as "your signal report". A template word is either text,
which may hold a prosign written as `<AR>`, or a slot in braces. Every
filled phrase fits `PhraseWidth`, 32 columns, with prosigns at their label
width (M2).

**D3. Slots.**

- `{CALL}` is the other station's callsign: a draw of `content.Callsigns`
  over the unlocked characters.
- `{MY}` is the learner's own callsign when they have set one, the course
  has unlocked all its characters, and the filled phrase fits
  `PhraseWidth`. Otherwise it is a generated callsign.
- `{RST}`, `{NAME}`, `{QTH}`, `{PWR}`, `{ANT}` and `{WX}` draw from the
  lists in appendix B, among the fillers spelled with unlocked characters.
- A slot named twice in a template takes the same filler both times, as a
  call repeats on the air.
- `{CALL}` and `{MY}` always differ.

**D4. Phrases keep a Koch course of their own.** The course runs over the
42 characters the phrases use: LCWO's course without `.`, `,` and `=`, plus
AR, SK, KN and BK. Its order follows the rule of `content.Vocabulary.Order`
over the base `koch.LCWO + koch.Prosigns`: base order up to the start
level, then at each level the earliest character left that lets another
template draw. The course starts at the first level where `MinItems` (10)
templates can draw: level 29. It opens on the menu once the skill's
character course reaches level 32, where B joins (M1).

**D5. One word is one answer.** A phrase counts as many answers as it has
words, so a session of 50 answers runs about 13 phrases (M4). The session
ends after the phrase that brings its count to the session length, so it
can run up to five words over. Scoring removes the spaces from the sent
phrase and the answer and aligns the two with `Align`. A sent word is right when each of its characters matches and
no extra character belongs to it. An extra character belongs to the word
before it, or to the first word when it comes first. Each sent character's
result adds to its statistics, as for every item.

**D6. A character reads as the course's character with its pattern,** as
`Session.decode` reads a keyed pattern, and as milestone 10's D4 rules for
prosigns. A typed `+`
reads as AR, and a keyed `-.--.` reads as KN. A typed word that spells AR,
SK, KN or BK reads as that prosign. No template word or filler spells a
prosign name, and a callsign always holds a digit.

**D7. Listen plays the phrase and takes it typed.**

- The phrase plays with word gaps: `timing.Timeline` over its words, at the
  Farnsworth spacing the settings give.
- Typing: Space types a space, except first or after another space. Enter
  submits once the phrase has played, Backspace deletes, and Tab replays.
  The answer holds at most `MaxPhraseTyped` (40) runes, spaces included.
- The prompt hides the gloss. The feedback shows it, waits for Enter, and
  plays a missed phrase again.

**D8. Send shows the phrase and its gloss, and takes it keyed.**

- The learner keys the phrase with word gaps, and each prosign as one
  character, as in Send Prosigns.
- The panel shows the characters read so far, without spaces, as the last
  36 columns.
- The phrase submits on silence once it reads as the phrase shown, and
  otherwise on Enter, as Send items do now. The feedback waits for Enter
  and plays a missed phrase.

**D9. Word gaps go unscored, and the rhythm does not learn from them.**

- Learning from a keyed phrase skips each gap at a word boundary, so a
  7-dit word gap never pulls the between-character class toward 7.
- Send feedback on a straight key shows the mean word gap beside the
  inside and between means when the keyed characters match the phrase:
  `inside 1.1   between 3.2   words 7.0 dits`.

**D10. The panel stays 48 by 13.**

- The phrase shows as words with single spaces, one column per character
  at its label width.
- Feedback sets the sent phrase above the answer, one column per aligned
  pair at the wider of its two labels, with a space column where a sent
  word starts.
- Rows wider than the panel's 42 columns drop their `sent`, `typed` and
  `keyed` labels. Rows still too wide end at column 41 with `…`.
- The gloss takes the line under the rows (M5).

**D11. Introductions.** A character the phrase course unlocks gets its
introduction unless the skill's character course or Prosigns course has
answers for it. `Session.Know` takes several records.

**D12. Counts name words.** The drill's header counts `words`. The results
screen reads `52 words, 47 copied right (90%)` over
`13 phrases, 9 copied without an error`.

**D13. The progress file stays at format 1.** v0.4.1 and earlier refuse a
file holding `listen:phrases` or `send:phrases`, and a settings file that
chooses Phrases on a row. The README says so.

**D14. An item's meaning travels with its prompt.** `ItemPrompt.Meaning`
carries a vocabulary item's meaning or a phrase's gloss, and the screens
read it there instead of looking the item up.

## Measured

The figures come from a script that reimplements `Vocabulary.Order`,
`start` and the callsign check of `CallsignGen.Start` over the appendix
lists. The tests in step 11.1.1 pin the Go figures; where they differ, the
Go figure stands, and the plan takes it.

- **M1. The course.**
  - Characters used: 42.
  - Order: `K M U R E S N A P T L W I J Z F O Y V G 5 / Q 9 2 H 3 8 B 7 X C D
    ? AR SK KN BK 4 1 6 0`.
  - Start level: 29, where 11 templates draw. The first lesson ends at B,
    LCWO's 32nd character, so the course opens at character level 32.
  - Templates that draw at each level from 29 to 38: 11, 12, 15, 18, 20,
    21, 24, 28, 29, 30. Every template draws from level 38. 4, 1, 6 and 0
    come last: only fillers and callsigns hold them.
  - The templates with `{MY}` all hold `DE`, so the own callsign first
    appears at level 33, when D joins.
- **M2. Widths.**
  - A generated callsign takes at most 8 columns: a two-letter prefix, a
    digit, three letters and `/P`.
  - The widest template, `{CALL} DE {MY} {MY} <AR>`, takes 32 columns with
    8-column callsigns.
  - The longest gloss takes 36 columns.
  - An own callsign takes up to `MaxCallsign` (16) columns. Beside an
    8-column `{CALL}`, the templates take an own callsign of at most 8
    (`{CALL} DE {MY} {MY} <AR>` and `{MY} DE {CALL} {CALL} <AR>`), 10
    (`CQ CQ DE {MY} {MY} K`), 13, 14 and 22 characters. A longer one gives
    way to a generated callsign in that draw (D3).
- **M3. Play time,** over 2,000 draws with 4- to 8-character callsigns:
  138 dits on average and 355 at most. That is 8.3 s on average and 21.3 s
  at most at 20 WPM, and 13.8 s and 35.5 s at 12 WPM.
- **M4. Size.** A template holds two to six words, 3.8 on average, and a
  filled phrase averages 11.3 characters. 50 answers take about 13
  phrases.
- **M5. Panel lines.** Send feedback on a straight key takes 9 lines: sent,
  keyed, gloss, verdict, two wrong-character lines, two timing lines and
  an unlock. The panel holds 9.

## Predictions

- **P1.** A learner can reach 90% of words over 50 at each level. A
  callsign word of 8 characters is the hardest word. Sessions by learners
  settle it.
- **P2.** A session of Send phrases moves the learned between-character
  gap no further than a session of Send words at the same speed.
  `TestLearnSkipsWordGaps` (step 11.2.1) checks it on generated keying; a
  learner's sessions settle it.

## Slice 11.1: Phrases in Listen

**Goal:** Listen offers Phrases, locked below character level 32, on a
course of its own.

### Step 11.1.1: The phrase list

Add the list and its draw to `internal/content`.

1. `internal/content/phrases.txt` holds appendix A, one template per line:
   the template, a tab, the gloss. `internal/content/fillers.txt` holds
   appendix B, one slot per line: the slot name, a space, its fillers
   separated by spaces.
2. `internal/content/phrases.go`:

   ```go
   // PhraseWidth is the widest a filled phrase may be, in columns, with
   // each prosign at its label width.
   const PhraseWidth = 32

   // Phrase is one drawn line of a contact.
   type Phrase struct {
       Text  string // words joined by single spaces, prosigns as their runes
       Gloss string
   }

   // PhraseList holds the templates of a contact's lines and the fillers
   // of their slots.
   type PhraseList struct { /* templates, fillers, chars */ }

   var Phrases = parsePhrases(phrasesFile, fillersFile)

   func (p PhraseList) Uses(r rune) bool
   func (p PhraseList) Start(order string) int
   func (p PhraseList) Order(base string) string
   func (p PhraseList) Draw(chars []rune, favor rune, own string, rng *rand.Rand) Phrase
   ```

   - `content` imports `internal/code` for prosign runes and label widths;
     `code` imports nothing of this module.
   - A template draws over `chars` when its text uses only `chars` and
     every slot has a filler spelled with them. A callsign slot needs a
     prefix and a digit, as `CallsignGen.Start` checks.
   - `Draw` (D3):
     1. Choose uniformly among the drawable templates whose text holds
        `favor`. With none, choose among those with a slot that can hold
        `favor`. With none of those, choose among all drawable templates.
     2. When the text lacks `favor`, the first slot that can hold it takes
        a filler holding it: a callsign through `CallsignGen.Draw` with
        `favor`, or a list filler that holds it. `{MY}` filled with the own
        callsign holds `favor` only when that callsign does.
     3. Every other slot draws uniformly.
     4. Draw again, up to three times, while the phrase exceeds
        `PhraseWidth`. Then fill `{MY}` with a generated callsign.
     5. With no drawable template, which only a progress file edited below
        the start level can cause, return `favor` alone with no gloss.
3. Tests in `internal/content/phrases_test.go`:
   - `TestPhraseListParses`: 30 templates; every text word spells only
     Morse characters, a `<NAME>` prosign, or a known slot; each gloss
     takes at most 36 columns.
   - `TestPhraseWordsSpellNoProsign`: no template word or filler equals
     AR, SK, KN or BK.
   - `TestPhrasesUse`: the 42 characters of M1.
   - `TestPhrasesOrder` and `TestPhrasesStart`: they pin the order and the
     start level.
   - `TestPhraseDrawHoldsFavor`: at each level from the start to the end,
     for each unlocked favor and 50 seeds, the phrase uses only unlocked
     characters and holds `favor`.
   - `TestPhraseDrawFits`: 10,000 draws at the last level, with an own
     callsign of 16 characters, stay within `PhraseWidth`.
   - `TestPhraseOwnCallsign`:
     - The own callsign fills `{MY}` when unlocked and fitting, and holds
       `favor` only when it spells it.
     - A generated callsign stands in when the own callsign holds a locked
       character.
     - `{MY}` differs from `{CALL}`.
     - A repeated slot repeats its filler.
     - An own callsign of 11 characters always fills
       `HW? {CALL} DE {MY} <KN>` and never `CQ CQ DE {MY} {MY} K`.

### Step 11.1.2: The material and the session

1. `internal/drill/material.go`:
   - `Phrases Material = "phrases"`, listed after Abbreviations, with
     `listenWaits` true.
   - `ParseMaterial` lists nine materials.
   - `Offers` gives Listen the nine. Send keeps the eight until step
     11.2.2.
   - `Label` gives "Phrases" and `Noun` gives "phrase".
   - `Sequence` is true. `Whole` stays false: one phrase is not one answer.
   - `Order(base)` returns `content.Phrases.Order(base + koch.Prosigns)`.
   - `StartLevel` returns `content.Phrases.Start` over that order.
   - `Opens` returns the position in `base` of the first lesson's last
     character, as it does for the whole materials.
2. `internal/drill/item.go`:
   - `ItemPrompt` gains `Words []code.Word`, one word for every material
     but Phrases, and `Meaning string` (D14). `Symbols` keeps every
     character of the item in order, with no word boundary.
   - `ItemResult` gains `Words []bool`, one per sent word, for Phrases.
   - `MaxPhraseTyped = 40`. `Session.MaxTyped` returns it for Phrases.
   - `NewPhraseSession(c Course, own string, record *Record, length int,
     rng *rand.Rand) *Session` keeps `own` for `Draw`. `NextItem` draws a
     phrase, up to three times while it equals the phrase before it, as
     `drawItem` does. It sets `Words` by `code.Encode` of the phrase's text
     and `Meaning` to its gloss. A vocabulary item's `Meaning` comes from
     `Material.Meaning`.
   - `AnswerItem` for Phrases:
     - It splits `typed` at spaces. A word that spells a prosign name
       becomes the prosign (D6).
     - Each character becomes the course's character with its pattern,
       through `decode`.
     - It refuses text longer than `MaxPhraseTyped`, and a character with
       no pattern.
   - `Session.KeyedText(patterns []string) []rune` reads each pattern
     through `decode`, or as `code.Unreadable`. It replaces `code.Spell`
     in `drill` and on the send screen. For every course but Phrases it
     gives the same runes, since no other sequence course holds a
     prosign.
   - `answerRunes` scores Phrases by words (D5): one `count` per sent word,
     `Words` filled, and each character's statistics added.
3. `internal/drill/drill.go`: `Know(others ...*Record)` skips the
   introductions that any of the records has answers for.
4. Tests:
   - `TestPhrasesMaterial`: label, noun, `Sequence` and not `Whole`; the
     order, start level 29 and `Opens` 32 of M1; `ParseMaterial("phrases")`
     works, and the error for an unknown name lists nine materials.
   - `TestPhraseSessionDraws`: `Words` and `Meaning` match the drawn text.
   - `TestAnswerPhraseScoresWords`:
     - an exact copy;
     - one wrong character, which costs one word;
     - a missed word;
     - an extra character, which counts against the word before it;
     - `CQCQ…` typed without spaces, which scores right;
     - `AR` typed as letters, and `+`, each reading as AR.
   - `TestAnswerPhraseCountsEachWord`: `Score` grows by the phrase's word
     count. A phrase that completes the window unlocks the next character.
     A session of 50 at 48 answers takes one more phrase and then reports
     `Done`.
   - `TestAnswerKeyedPhrase`: `-.--.` reads as KN in the phrase course and
     as `(` in the words course.
   - `TestKnowSeveralRecords`.
   - `TestPhraseMaxTyped`: 40 runes pass, and 41 are refused.

### Step 11.1.3: Listen phrases on screen

1. `internal/tui/menu.go`: `about` gains
   `{drill.Listen, drill.Phrases}: "hear a QSO phrase, type it"`. The
   Listen row, the settings reset scopes and `morse reset listen:phrases`
   follow from `drill.Offers`.
2. `internal/tui/drill.go`, `newDrill`:
   - Phrases starts `drill.NewPhraseSession` with `cfg.Settings.Callsign`.
   - It calls `Know` with the skill's characters record and its Prosigns
     record.
3. `internal/tui/items.go`:
   - `nextItem` builds `d.spans` from `p.Words` and keeps `p.Meaning` in a
     new `d.meaning`.
   - `itemKey` for Phrases:
     - Space types a space, except first or after another space.
     - Enter submits once the phrase has played.
     - Typing stops at `MaxPhraseTyped`.
   - `typingPanel` for Phrases shows the typed text, spaces kept, with the
     cursor, over `type the phrase you hear`.
   - `itemPanel` lays Phrases out as D10 says. Its verdict reads
     `copied right`, or `3 of 4 words right`.
   - `keyingPanel` and `itemPanel` read the meaning from `d.meaning`
     (D14).
4. `waitsForEnter` holds for Listen Phrases through `ListenWaits`. The
   header counts `words` (D12).
5. `internal/tui/results.go`: Phrases reads as D12 says.
6. Tests (`internal/tui/phrases_test.go`):
   - `TestMenuLocksPhrasesBelowTheirLevel` (31 locked, 32 open).
   - `TestListenPhrasePlaysWords`: the spans hold word gaps.
   - `TestPhraseTypingTakesSpaces`: Space types a space and no leading or
     double space; Enter before the end does nothing.
   - `TestPhraseFeedbackShowsGloss` and `TestPhraseFeedbackWaitsForEnter`.
   - `TestPhraseFeedbackFits`: a phrase of `PhraseWidth`, answered with 8
     extra characters, renders 48 columns wide and 13 lines high.
   - `TestPhraseRowsMarkWords`: a space column at each word start in both
     rows.
   - `TestResultsCountPhrases`.
   - `TestSettingsResetListenPhrases`.
   - `TestResultsFitPhrases`: 42 characters with prosign labels fit 80
     columns and 24 lines.

### Step 11.1.4: Documentation

- `README.md`:
  - a Phrases section: the slots, the glosses, a word as one answer,
    typing spaces, and prosigns typed as letters;
  - the drills table and the menu paragraph;
  - the course paragraph, with Phrases opening at level 32;
  - the reset rows and commands, which list phrases;
  - the downgrade note (D13).
- `PLAN.md`: the milestone 11 section.

### Done when

`make ci` passes. By hand: Listen offers Phrases at character level 32.
The learner's own callsign turns up in phrases. A phrase typed with or
without spaces scores by words. The gloss shows on the feedback. The
feedback waits for Enter.

## Slice 11.2: Phrases in Send

**Goal:** Send offers Phrases, keyed with word gaps, on the same rules.

### Step 11.2.1: Word gaps in the rhythm

1. `internal/keyer/rhythm.go`: `Learn(k Keyed, target []string)` reads an
   empty string in `target` as a word boundary. The gap across it trains
   neither class. The join that compares patterns skips the empty
   strings. `Read` splits characters as it does now.
2. `internal/keyer/item.go`:
   `func (k Keyed) Spacing(target []string) (inside, between, word float64, ok bool)`
   returns the geometric mean of each class of gap, labeled from
   `target`. `ok` is false when the keyed patterns do not equal
   `target`'s; a mean the item lacks is 0.
3. Tests:
   - `TestLearnSkipsWordGaps`:
     - Key three words with 7-dit word gaps through the generator in
       `gen_test.go`, and learn them as a phrase.
     - Between's count grows by the character gaps alone, and its mean
       stays within 0.1 dits of the same words learned one by one.
   - `TestSpacing`: the three means from a keyed phrase, and `ok` false
     after a wrong character.

### Step 11.2.2: Send phrases on screen

1. `Offers` gives Send Phrases, and `about` gains
   `{drill.Send, drill.Phrases}: "see a QSO phrase, key it"`.
2. `keyingPanel` for Phrases (D8) shows four parts:
   - the phrase;
   - the gloss;
   - the text read so far, from `d.session.KeyedText`, `#` for an
     unreadable pattern, cut to its last 36 columns behind `…`;
   - `key the phrase shown`.
3. `itemCheck` compares `d.session.KeyedText(k.Patterns())` with the sent
   runes. `submitKeyed` passes the sent words' `Patterns` to `learn`, with
   an empty string between words.
4. `itemTiming` for Phrases takes `Spacing` and, when `ok`, prints the
   three means of D9. Otherwise it prints the inside and between means as
   for any item.
5. Tests:
   - `TestSendPhraseSubmitsOnSilence`: keyed with word gaps; KN keyed as
     one character.
   - `TestSendPhraseShowsReadText`.
   - `TestSendPhraseFeedbackFits`: 9 lines with two wrong characters and
     an unlock, at 48 by 13.
   - `TestSendPhraseTimingShowsWords`.
   - `TestSettingsResetSendPhrases`.

### Step 11.2.3: Documentation

- `README.md`: the Phrases section covers Send, word gaps and their
  timing line.
- `PLAN.md`: the milestone 11 section.

### Done when

`make ci` passes. By hand on a straight key in kitty: a phrase keyed with
word gaps submits on silence. A wrong character waits for Enter. The timing
line names the word gaps. A KN keyed as one character scores right.

## Do not

- Score typed spaces or keyed word gaps.
- Teach the rhythm from a gap at a word boundary.
- Put Phrases on the Read or Flash row.
- Draw contacts into `{CALL}`.
- Add a setting.
- Change the settings or progress file format version.
- Grow the panel.
- Show a gloss on a Listen prompt.
- Copy a phrase list from another program or site.
- Use a known station's callsign in tests or documentation.

## Appendix A: the templates

| template | gloss |
|---|---|
| `CQ CQ DE {MY} {MY} K` | calling any station |
| `CQ CQ DE {CALL} {CALL} K` | a station calling any station |
| `{CALL} DE {MY} {MY} <AR>` | answering a call |
| `{MY} DE {CALL} {CALL} <AR>` | a station answering you |
| `QRZ? DE {MY} K` | who is calling me? |
| `GM OM TNX FER CALL` | good morning, thanks for the call |
| `GA TNX FER CALL` | good afternoon, thanks for the call |
| `GE ES TNX FER CALL` | good evening, thanks for the call |
| `UR RST {RST} {RST}` | your signal report |
| `RST {RST} {RST}` | signal report |
| `NAME {NAME} {NAME}` | my name |
| `OP {NAME} {NAME}` | the operator's name |
| `QTH {QTH} {QTH}` | my location |
| `HW CPY? <AR>` | how do you copy? |
| `HW? {CALL} DE {MY} <KN>` | how copy? over to you alone |
| `R R TNX {NAME}` | received, thanks |
| `FB {NAME} UR {RST}` | fine, your report is |
| `PWR HR {PWR}` | my power |
| `ANT {ANT}` | my antenna |
| `WX {WX}` | my weather |
| `TNX FER QSO {NAME}` | thanks for the contact |
| `73 ES GL {NAME}` | best regards and good luck |
| `TNX QSO 73 <SK>` | thanks, best regards, end of contact |
| `{CALL} DE {MY} 73 <SK>` | signing off |
| `CUL 73 <SK>` | see you later, end of contact |
| `TU 73 <SK>` | thank you, best regards, end |
| `PSE QSL VIA BURO` | please confirm by card |
| `QRS PSE` | please send slower |
| `<BK> NAME? <BK>` | break: your name? |
| `PSE RPT RST` | please repeat the report |

## Appendix B: the fillers

| slot | fillers |
|---|---|
| RST | 599 579 589 569 559 549 449 339 |
| NAME | AL ANN BEN BILL BOB CARL DAN DAVE DON ED FRED GARY JACK JIM JOE KEN LEE MARK MIKE PAT PAUL PETE RAY RICK ROB RON SAM STAN SUE TED TIM HANS KARL LUIS IVAN YURI OLGA ANNA RAJ KENJI |
| QTH | ROME OSLO LIMA PARIS TOKYO BERLIN MADRID DENVER BOSTON DALLAS OTTAWA SYDNEY DUBLIN VIENNA PRAGUE WARSAW KYIV MUNICH LYON MILAN OSAKA PERTH CAIRO DELHI QUITO SEOUL |
| PWR | 5W 10W 20W 50W 100W 500W 1KW |
| ANT | DIPOLE VERT YAGI LOOP WIRE BEAM |
| WX | SUNNY CLOUDY RAIN SNOW WARM COLD FOG WINDY |
