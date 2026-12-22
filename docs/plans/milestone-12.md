# Milestone 12: QSO phrases

Status: planned.

Milestone 12 drills the lines of an ordinary contact: a call, a signal
report, a name, a location, a sign-off. Phrases become a material on the
Listen and Send rows. Each phrase comes from a template with slots that a
draw fills, the learner's own callsign among them, and each shows what it
says in a contact.

| slice | adds | ends with |
|---|---|---|
| 12.1 | items made of words, with no change on screen | `make ci` |
| 12.2 | phrases in Listen | a run by hand |
| 12.3 | phrases in Send | a run by hand |

Each step below is one commit on `main`. Before each commit run `make fmt`,
then `make ci`. A new file follows PLAN.md's "Inside a package", and a new
test sits in the test file of the code it tests.

## Decisions

### The material

**D1. Phrases is a material on the Listen and Send rows,** after
Abbreviations. Its name is `phrases`, its label Phrases, its noun phrase.
Read and Flash do not offer it. `morse reset` names its courses
`listen:phrases` and `send:phrases`.

**D2. A phrase is one line of a contact.** The list holds 30 templates of
two to six words (appendix A), each with its meaning, such as "your signal
report". A template word is either text, which may be a prosign written as
`<AR>`, or a slot in braces. Four prosigns appear where a contact uses
them: AR and KN end a line, SK ends the contact, and BK breaks in. Every
filled phrase fits `PhraseWidth`, 32 columns, with prosigns at their label
width (M2).

**D3. Slots.**

- `{CALL}` is the other station's callsign, always generated. It draws no
  contacts: a contact on the air brings callsigns the learner has never
  copied, and My calls drills the contacts.
- `{MY}` is the learner's own callsign when they have set one, the course
  has unlocked all its characters, and the template fits `PhraseWidth` with
  it and an 8-column `{CALL}` (M2). Otherwise it is a generated callsign.
- `{RST}`, `{NAME}`, `{QTH}`, `{PWR}`, `{ANT}` and `{WX}` draw from the
  lists in appendix B, among the fillers spelled with unlocked characters.
- A slot named twice in a template takes the same filler both times, as a
  call repeats on the air.
- `{CALL}` and `{MY}` always differ.

**D4. A draw chooses uniformly among the templates that can hold the
favored character,** in their text or in a slot. Own callsigns take their
`{MY}` slots before the choice, so a slot the own callsign fills holds only
that callsign's characters. When the text lacks the favored character, the
first slot that can hold it takes a filler that does.

**D5. Phrases keep a Koch course of their own** over the 42 characters the
phrases use, taken from the base `koch.Order + koch.Prosigns`.

- The first lesson is the shortest stretch of the base that lets `minItems`
  (10) templates draw, less the characters none of those templates can
  hold: `Z`, `/` and `2` (M1). They join later, so the drill can ask every
  unlocked character at every level.
- Each later level takes the earliest character left that lets another
  template draw, or the earliest left when none does.
- The course starts at level 26. It opens on the menu once the skill's
  character course reaches level 32, where B, the last character of the
  first lesson, joins.

### Scoring

**D6. One word is one answer.** A phrase counts as many answers as it has
words. The session ends after the phrase that brings its count to the
session length, so it can run up to five words over.

- Scoring aligns the characters sent with the characters answered, without
  spaces. A word is right when each of its characters matches and no extra
  character follows one of them. Extra characters before the first word
  count against it.
- Words, callsigns, Q-codes and abbreviations score by the same rule, as
  items of one word. Groups still count each character.
- Each sent character's result adds to its statistics, as for every item.

**D7. An answer reads through the course.** A typed character or a keyed
pattern reads as the course's character with that pattern, as
`Session.decode` reads one now, so `+` and `.-.-.` read as AR in the
phrases course. A typed word that spells a prosign of the course reads as
that prosign, or as its letters when those match the phrase with fewer
mistakes, as `AR` typed for part of `CARL` does. No template word or filler
spells a prosign name.

### Listen

**D8. Listen plays the phrase and takes it typed.**

- The phrase plays with word gaps, at the Farnsworth spacing the settings
  give.
- Space types a space, except first or after another space. Enter submits
  once the phrase has played, Backspace deletes, and Tab replays. The
  answer holds at most `maxPhraseTyped` (40) characters, spaces included.
- The prompt hides the meaning. The feedback shows it, waits for Enter, and
  plays a missed phrase again.

### Send

**D9. Send shows the phrase and its meaning, and takes it keyed.**

- The learner keys the phrase with word gaps, and each prosign as one
  character, as in Send Prosigns.
- The panel shows the characters read so far, a space where a pause reaches
  1.5 times the learned gap between characters, in place of the dots and
  dashes other items show, since a phrase's patterns run wider than the
  panel.
- The phrase submits on silence once it reads as the phrase shown, and
  otherwise on Enter, as Send items do.

**D10. Word gaps go unscored, and the rhythm does not learn from them.**
Learned as gaps between characters, they stretch the learned gap and make a
character end sooner, and phrases keyed with steady timing then misread now
and then (M5). Send feedback on a straight key shows the mean
word gap when the keyed characters match the phrase:
`inside 1.1   between 3.2   words 7.0 dits`.

### Screens

**D11. The panel stays 48 by 13.**

- The phrase shows as words with single spaces, one column per character at
  its label width.
- Feedback sets the sent phrase above the answer, one column per aligned
  pair at the wider of its two labels, with a space column where a sent
  word starts. `·` fills the column beside a narrower label.
- Rows wider than the panel's 42 columns drop their `sent`, `typed` and
  `keyed` labels. Rows still too wide end in `…` at column 42.
- The meaning takes the line under the rows (M4).

**D12. Counts name words.** The drill's header counts `words`. The results
screen reads `52 words, 47 copied right (90%)` over
`13 phrases, 9 copied without an error`.

**D13. A character the course unlocks gets its introduction** unless the
skill's character course or Prosigns course has answers for it.

**D14. The database keeps its format version.** A phrase
course is one more course row, and each word of a phrase one more answer row
(`internal/store/schema.sql`).

## Measured

From Go prototypes over the appendix lists: M1, M3 and M5 at 5a5586c, the
others at earlier commits. The tests in step 12.2.1 pin M1 and M2.

- **M1. The course.**
  - Order: `K M U R E S N A P T L W I J F O Y V G 5 Q 9 H 3 8 B 7 X C D AR ?
    Z SK KN BK / 2 4 1 6 0`.
  - Templates that draw at each level from 26 to 36: 11, 12, 15, 18, 20,
    22, 23, 24, 28, 29, 30. All 30 draw from there on.
  - Callsigns first appear at level 30, when D joins, since every template
    that holds one holds `DE`.
- **M2. Widths.** The widest template, `{CALL} DE {MY} {MY} <AR>`, takes 32
  columns with 8-column callsigns, the widest a draw makes. With an
  8-column `{CALL}`, an own callsign fits up to these lengths:

  | template | longest own callsign |
  |---|---|
  | `{CALL} DE {MY} {MY} <AR>`, `{MY} DE {CALL} {CALL} <AR>` | 8 |
  | `CQ CQ DE {MY} {MY} K` | 10 |
  | `HW? {CALL} DE {MY} <KN>` | 13 |
  | `{CALL} DE {MY} 73 <SK>` | 14 |
  | `QRZ? DE {MY} K` | 16, the longest allowed |

  In 86,700 draws over every level and favored character, with no own
  callsign, one of 5 characters and one of 16, each phrase held the favored
  character, used only unlocked ones and took at most 32 columns.
- **M3. Size and play time.**

  | course level | words in a phrase | phrases in 50 answers | average play time at 20 WPM | longest |
  |---|---|---|---|---|
  | 26 | 3.2 | 15 | 7 s | 10 s |
  | 42 | 4.3 | 12 | 10 s | 23 s |

- **M4. Panel lines.** Send feedback on a straight key takes 9 lines: sent,
  keyed, meaning, verdict, two wrong-character lines, two timing lines and
  an unlock. The panel holds 9. The longest meaning takes 42 columns.
- **M5. Word gaps.** Each of the 8 styles of `rhythmGens` keyed 150 sessions
  of 24 phrases, with word gaps 7/3 as long as its gaps between characters.
  Learning the word gaps as gaps between characters raised the learned gap
  between characters by 25% and lowered the gap that ends a character by 8%
  to 33%.

  | styles | phrases | misread, word gaps left out | misread, word gaps learned |
  |---|---|---|---|
  | steady: textbook 20 and 30, farnsworth, short dahs | 14,400 | 0 | 41 |
  | loose: beginner 10 and 6, long inside, sloppy | 14,400 | 525 | 459 |

  Leaving them out keeps steady keying read without an error. It costs the
  loose styles 0.5% more misread phrases.
- **M6. The engine takes the change.** A prototype of steps 12.1.1 and
  12.1.2, with `wordResults` scoring every material but Groups, passes the
  existing tests of `tui`, `store` and `cmd/morse` with `.Word` written
  `.Word()`. It leaves out `KeyedText` on the screen, typed characters read
  through `decode`, and step 12.1.4.
- **M7. Unlocking.** The unlock rule asks for 8 right among the last 10
  results of the newest character, and 50 words are about 12 phrases. A
  simulated learner at 97% on the newest character and 99% on the others
  unlocked in a median of 52 words at level 26, 153 at level 34 and 106 at
  level 41.

## Predictions

- **P1.** A learner can reach 90% of words over 50 at each level. Sessions
  by learners settle it.
- **P2.** A learner's between-character gap settles at the same length from
  Send phrases as from Send words. `TestLearnSkipsWordGaps` (step 12.3.1)
  checks it on generated keying; a learner's sessions settle it.
- **P3.** Two to three sessions for a character suit the later levels of the
  phrases course (M7). Learners' sessions settle it.

## Slice 12.1: Items made of words

**Goal:** the engine holds, scores and counts items of several words. No
drill plays, scores or looks any different.

### Step 12.1.1: Sources return an item with its meaning

1. `internal/content/content.go` gains the type every source's `Draw`
   returns:

   ```go
   // Item is one drawn item of a material.
   type Item struct {
       // Text holds the item's words, joined by single spaces.
       Text string
       // Meaning says what the item stands for, or is "".
       Meaning string
   }
   ```
2. `WordList`, `CallsignGen`, `CallList` and `Vocabulary` return an `Item`
   from `Draw`, and `Vocabulary` fills in `Meaning`. `CallsignGen` keeps its
   generator in an unexported `callsign(chars, favor, rng) string`, which
   step 12.2.1 calls for its slots.
3. In `internal/drill`, `itemSource.Draw` returns a `content.Item`.
   `drawItem`, `Session.lastItem` and `Session.pending` hold one, and the
   prompt takes its meaning from it.
4. Delete `Material.meaning`, `Vocabulary.Meaning` and their tests. The
   list checks in `vocabulary_test.go` read `meanings`, and
   `TestVocabularySessionDrawsItsItems` checks that each item of two or more
   characters carries a meaning.
5. Tests: the existing draw tests compare `Text`, and `TestVocabularyDraw`
   also checks `Meaning`, `""` for a favored character alone included.

The commit reads "Return each drawn item with its meaning".

### Step 12.1.2: Prompts hold words

1. `drill.Prompt`'s `Word` field becomes `Words []code.Word`, and a method
   gives the characters without the word boundaries:

   ```go
   // Word returns every character of the prompt in order, as one word.
   func (p Prompt) Word() code.Word { return slices.Concat(p.Words...) }
   ```
2. `Session.item` becomes `[]code.Word`. `nextItem` splits the drawn text
   at spaces.
3. `drillScreen.next` passes `p.Words` to `timing.Timeline`. Every other use
   of `.Word` becomes `.Word()`: 178 lines of tests hold one. In a
   `Prompt` literal, `Word: code.Word{x}` becomes
   `Words: []code.Word{{x}}`.

The commit reads "Hold a prompt as words".

### Step 12.1.3: Score every item by words

1. `internal/drill/item.go`:
   - `wordResults(pairs []Pair, sent []code.Word) []bool` applies D6.
   - `ItemResult` gains `Words []bool`, one per sent word, nil for Groups.
   - `answerRunes` counts each character for Groups and each of `Words` for
     every other material, in place of its branch on `Whole`. It gives
     `begin` the item's words joined by single spaces, so the database keeps
     a phrase as its text.
   - `ItemResult.Score` keeps counting characters, which Groups shows.
   - `Session.KeyedText(patterns []string) []rune` reads each pattern
     through `decode`, or as `code.Unreadable`. `AnswerKeyed` and
     `drillScreen.itemCheck` use it.
   - `AnswerItem` reads each typed character through `decode` too.
2. Delete `code.Spell` and its test, which leaves `keyer`'s test harness as
   its last caller. The harness's `spell` reads each pattern with
   `code.Decode`.
3. Tests in `item_test.go`:
   - `TestWordResults` over `UR RST 599 599`:

     | answer | words right |
     |---|---|
     | `URRST599599` | all four |
     | `URXRST599559` | second and third |
     | `RST599599` | third and fourth |
     | `XURRST599599` | second, third and fourth |
   - `TestKeyedText`: `-.--.` reads as KN in a course that holds KN and as
     `(` in the words course, and a pattern no character has reads as
     `code.Unreadable`.

The commit reads "Score every item by its words".

### Step 12.1.4: Materials name what they count

1. `materialInfo` gains the field `answer`, what one answer is: `answer` for
   Characters, Groups and Prosigns, and the noun for the others.
   `Material.Counts()` returns it. Groups' noun becomes `group`.
2. `internal/tui`:
   - The drill header counts the plural of `Counts()`.
   - `typingPanel` tests `Whole()` where it tests for a noun, and
     `keyingPanel` drops its fallback to `group`.
   - The results screen reads `N words, N copied right` when `Counts()` is
     not `answer`, and adds the line that counts items, named by `Noun()`,
     when an item holds more than one answer.
3. `TestMaterialShape` checks `Counts` and the new noun, and
   `TestPluralsMatchEveryNoun` takes in `Counts`. The screens' tests pass
   unchanged.

The commit reads "Name what each material counts in its table".

### Done when

`make ci` passes at each commit, and no expected screen text or score in a
test changed.

## Slice 12.2: Phrases in Listen

**Goal:** Listen offers Phrases, locked below character level 32, on a
course of its own.

### Step 12.2.1: The phrase list

1. `internal/content/phrases.go` holds appendix A as a list of templates
   with their meanings, and appendix B as a map from each slot name to its
   fillers. It declares:

   ```go
   // PhraseWidth is the widest a filled phrase may be, in columns, with
   // each prosign at its label width.
   const PhraseWidth = 32

   // Phrases holds the lines of an ordinary contact.
   var Phrases = newPhraseList(/* appendix A */)

   func (l PhraseList) With(own string) PhraseList
   func (l PhraseList) Uses(r rune) bool
   func (l PhraseList) Start(order string) int
   func (l PhraseList) Order(base string) string
   func (l PhraseList) Draw(chars []rune, favor rune, rng *rand.Rand) Item
   ```

   - `newPhraseList` parses each template once, a prosign's name into its
     rune. `content` imports `internal/code` for the runes and the label
     widths; `code` imports nothing of this module.
   - `With` returns the list with the learner's callsign for `{MY}`.
   - A callsign slot can draw when the characters spell a prefix and hold a
     digit, the check `CallsignGen.Start` makes. Both call one function.
   - `Draw` follows D3 and D4. It returns the zero `Item` when no template
     can draw. A loaded course never stands below its start level
     (`Record.Fit`), so `drawItem` falls back to the favored character only
     when a caller builds such a course.
2. `Vocabulary.Order` and `PhraseList.Order` share the loop that adds the
   characters after the first lesson. Each passes its own test of what a
   character completes.
3. Tests in `phrases_test.go`:
   - `TestPhraseList`: 30 templates; every text word spells Morse
     characters, a prosign or a known slot; each meaning takes at most 42
     columns.
   - `TestPhraseWordsSpellNoProsign`: no template word or filler is AR, SK,
     KN or BK.
   - `TestPhrasesOrder` and `TestPhrasesStart` pin M1's order and level 26,
     and check that some template holds each unlocked character at every
     level.
   - `TestPhraseDrawHoldsFavor`: at each level, for each unlocked character
     and 50 draws, with and without an own callsign, the phrase uses only
     unlocked characters, holds the favored one and fits `PhraseWidth`.
   - `TestPhraseOwnCallsign`:
     - The own callsign fills `{MY}` once unlocked, and a generated one
       stands in while it holds a locked character.
     - An own callsign of 11 characters fills `HW? {CALL} DE {MY} <KN>` and
       never `CQ CQ DE {MY} {MY} K`.
     - `{MY}` differs from `{CALL}`, and a repeated slot repeats its filler.

The commit reads "Add the phrases of an ordinary contact".

### Step 12.2.2: The material and its session

1. `internal/drill/material.go`:
   - `Phrases Material = "phrases"` joins the table after Abbreviations,
     with the noun `phrase`, the count `word`, the source `content.Phrases`
     and `listenWaits` true.
   - `Sequence` and `Whole` are true: `Whole` marks items made of words, each
     one answer.
   - `order` asks any source with an `Order` method for its order, in place
     of its check for a `content.Vocabulary`, and passes Phrases the base
     with `koch.Prosigns` after it. `startLevel` and `Opens` then hold for
     Phrases as written.
   - `Offers` leaves Phrases out of both rows until their screens exist, in
     steps 12.2.3 and 12.3.2.
2. `internal/drill/phrases.go`, beside `calls.go`:
   `NewPhraseSession(kind Kind, own string, record *Record, length int, rng
   *rand.Rand) *Session` starts the Phrases course with
   `content.Phrases.With(own)` as its source.
3. `internal/drill/item.go`: `maxPhraseTyped` is 40, and `MaxTyped` returns
   it for Phrases. `AnswerItem` splits typed text at spaces and reads a word
   that names a prosign of the course's order as D7 says.
4. `internal/drill/drill.go`: `Know(others ...*Record)` skips the
   introductions any of the records has answers for, and passes over a nil
   record, which `Progress.Start` gives for a course never started.
5. `internal/store/session.go`: `Progress.Start` starts Phrases through
   `NewPhraseSession` with the settings' `Callsign`, and passes `Know` the
   mode's Prosigns record beside its characters record. The sitting it
   returns needs no change.
6. Existing tests:
   - The lists of materials in the error texts of `TestParseCourse` and
     `TestSettingsValidate` gain `phrases`.
   - `TestMaterialShape` gains Phrases. `every` in `drill`'s
     `harness_test.go` stays as it is until step 12.2.3, since `TestOffers`
     compares it with what Listen and Send offer.
7. New tests:
   - `material_test.go`: the shape, order, start level 26 and `Opens` 32 of
     Phrases.
   - `phrases_test.go`:
     - `TestPhraseSessionDraws`: each prompt holds two to six words and a
       meaning.
     - `TestAnswerPhraseCountsWords`: `Score` grows by the word count; a
       phrase that completes the window, with the newest character passed,
       unlocks the next character; a session at 48 of 50 takes one more
       phrase and then ends.
     - `TestAnswerPhraseReadsProsigns`: `AR` typed as a word, `+` typed,
       and `.-.-.` keyed each read as AR.
     - `TestPhraseMaxTyped`: 40 characters pass and 41 are refused.
   - `drill_test.go`: `TestKnowSeveralRecords`, a nil record among them.
   - `session_test.go` in `store`: a phrase session knows the characters
     both courses have met, and starts with neither course in the file.

The commit reads "Add the phrases course and its session".

### Step 12.2.3: Listen phrases on screen

Two commits. The first moves the columns `itemPanel` draws into
`spacedRows(pairs []drill.Pair) (sent, typed string)` in
`internal/tui/items.go`, with no change on screen, and reads "Draw an item's
rows in a function of their own". The second makes the rest of the step.

1. `Offers` gives Phrases to Listen, and `about` in `menu.go` gains `hear a
   QSO phrase, type it`. The reset screen's scopes and `morse reset
   listen:phrases` follow from `Offers`.
2. `internal/tui/drill.go`, `bindings`: for Phrases, `submit` takes Enter
   alone, so Space reaches `itemKey`.
3. `internal/tui/items.go`:
   - `itemKey` types a space for Phrases as D8 says.
   - `typingPanel` shows the typed text with its spaces and the cursor over
     `type the phrase you hear`.
   - `phraseRows` draws D11's rows, and `itemPanel` takes its two rows from
     it for Phrases and from `spacedRows` for every other material. Phrases
     show each character by its label, since a prosign's rune does not print.
     Their verdict reads `copied right`, or `3 of 4 words right`.
4. Tests:
   - `menu_test.go`: `TestMenuLocksMaterialsBelowTheirLevel` gains Listen
     phrases at character level 31.
   - `items_test.go`:
     - `TestListenPhrasePlaysWordGaps`.
     - `TestPhraseTypingTakesSpaces`: no leading or double space; Space
       never submits; Enter before the phrase has played through does
       nothing.
     - `TestPhraseFeedbackShowsMeaning`: hidden on the prompt, shown on the
       feedback, which waits for Enter.
     - `TestPhraseRowsMarkWords`: a space column at each word start in both
       rows, AR two columns wide.
     - `TestPhraseFeedbackFits`: a phrase of `PhraseWidth` answered with 8
       extra characters keeps the panel 48 by 13.
   - `results_test.go`: `TestResultsCountPhrases`, and
     `TestResultsFitPhrases`: 42 characters with prosign labels fit 80 by
     24.

These tests list what Listen offers, and gain Phrases:

| package | tests |
|---|---|
| `drill` | `every`; `TestOffers`, where Send offers all but Phrases; `TestListenWaits` |
| `store` | `TestOpensFollowsTheModesCharacterCourse`: level 32 |
| `tui` | `TestMenuCyclesAndSavesListenMaterial`, `TestResetOneListenMaterial` |

The tests that loop over `Offers` cover Phrases with no change: the reset
scopes, `morse reset`, the start of a session, and a save and load.

The commit reads "Offer phrases in Listen".

### Step 12.2.4: Documentation

- `README.md`:

  | section | change |
  |---|---|
  | Materials | a Phrases row, open at level 32; a phrase counts each word as one answer |
  | Phrases, a new section after My calls | the slots, the meanings, typing spaces, and a prosign typed as a word of its own |
  | On-air material, at the top | QSO phrases |
  | During a drill | Space types a space in a phrase |
  | Commands | `phrases` among the materials `morse reset` takes |
  | Settings | the callsign serves My calls and Phrases; Farnsworth spacing lengthens word gaps too |
- `internal/content/content.go`: the package comment names the phrases.
- `PLAN.md`: a Phrases paragraph under Materials, Space in the Interaction
  model, `content`'s line under Layout, and slice 12.2's result under the
  milestone.

The commit reads "Document phrases in Listen".

### Done when

`make ci` passes. By hand:

- Listen offers Phrases at character level 32 and shows the lock below it.
- The learner's own callsign turns up in phrases.
- A phrase scores by words. Leaving out its spaces changes no result,
  except that a prosign's letters need to stand as a word.
- The feedback shows the meaning and waits for Enter.

## Slice 12.3: Phrases in Send

**Goal:** Send offers Phrases, keyed with word gaps, on the same rules.

### Step 12.3.1: Word gaps in the rhythm

1. `internal/keyer/rhythm.go`: `learn` takes its target as words, each a
   list of patterns. One function labels each gap of a target: inside a
   character, between characters, or between words. A gap between words
   trains neither class.
2. `Keying.LearnItem(keyed Keyed, words []code.Word)` takes the prompt's
   words. `LearnChar` passes its pattern as a target of one word.
3. `internal/keyer/item.go`:
   - `gap` gains `end bool`, whether the reading ended a character there, in
     place of the parallel slice `Keyed.ends`.
   - `gapMean` takes a function that picks the gaps to average, by index.
     `Inside` and `Between` pick by `end`, and `WordGaps` by the target's
     labels.
   - `func (k Keyed) WordGaps(words []code.Word) (between, word float64, ok bool)`
     returns the geometric mean of the gaps between characters and between
     words, in the item's dits, labeled as `learn` labels them. `ok` is false
     when `k` does not key `words` or `words` holds only one word.
4. Tests:
   - `rhythm_test.go`: `TestLearnSkipsWordGaps`: for each of `rhythmGens`,
     a phrase keyed with word gaps moves `BetweenDit` and `BetweenDah` by its
     character gaps alone, to the same spreads as the same marks with another
     length of word gap.
   - `item_test.go`: `TestWordGaps`: the two means of a phrase keyed with
     exact timing, and `ok` false after a wrong character and for one word.

The commit reads "Keep word gaps out of the learned rhythm".

### Step 12.3.2: Send phrases on screen

1. `Offers` gives Phrases to Send, so `Offers` returns every material for
   both rows, as `TestOffers` then expects, and `about` gains `see a QSO
   phrase, key it`.
2. `submitKeyed` passes `d.prompt.Words` to `LearnItem`.
3. `keyingPanel` for Phrases shows the phrase by its labels, its meaning,
   the text read so far, and `key the phrase shown`. The text read comes
   from `Session.KeyedText`, with `#` for an unreadable pattern, cut to its
   last 41 columns behind `…`.
4. `itemTiming` shows the three means of D10 when `WordGaps` gives them.
   A missed phrase shows the inside mean alone, since a between mean would
   take in the word gaps.
5. Tests:
   - `send_test.go`: `TestSendPhraseSubmitsOnSilence`, keyed with word gaps
     and KN as one character.
   - `items_test.go`:
     - `TestSendPhraseShowsTheTextRead`.
     - `TestSendPhraseTimingShowsWordGaps`.
     - `TestSendPhraseFeedbackFits`: 9 lines with two wrong characters and
       an unlock, in a panel of 48 by 13.

The commit reads "Offer phrases in Send".

### Step 12.3.3: Documentation

- `README.md`: Phrases covers Send and the word gaps in the timing line,
  and "Sending a group, word or callsign" names phrases.
- `PLAN.md`: slice 12.3's result, P1 to P3 as open claims, and the
  milestone marked done. Delete this file.

The commit reads "Document phrases in Send and close milestone 12".

### Done when

`make ci` passes. By hand on a straight key in kitty:

- A phrase keyed with word gaps submits on silence.
- A phrase with a wrong character waits for Enter.
- The timing line names the word gaps.
- KN keyed as one character scores right.

## Do not

- Score typed spaces or keyed word gaps.
- Put Phrases on the Read or Flash row.
- Draw contacts into `{CALL}`.
- Add a setting, or change the settings or database format version.
- Grow the panel.
- Show a meaning on a Listen prompt.
- Copy a phrase list from another program or site.
- Use a known station's callsign in tests or documentation.

## Appendix A: the templates

| template | meaning |
|---|---|
| `CQ CQ DE {MY} {MY} K` | calling any station |
| `CQ CQ DE {CALL} {CALL} K` | a station calling any station |
| `{CALL} DE {MY} {MY} <AR>` | answering a call |
| `{MY} DE {CALL} {CALL} <AR>` | a station answering you |
| `QRZ? DE {MY} K` | who is calling me? |
| `GM OM TNX FER CALL` | good morning, old man, thanks for the call |
| `GA TNX FER CALL` | good afternoon, thanks for the call |
| `GE ES TNX FER CALL` | good evening and thanks for the call |
| `UR RST {RST} {RST}` | your signal report |
| `RST {RST} {RST}` | signal report |
| `NAME {NAME} {NAME}` | my name |
| `OP {NAME} {NAME}` | the operator's name |
| `QTH {QTH} {QTH}` | my location |
| `HW CPY? <AR>` | how do you copy? |
| `HW? {CALL} DE {MY} <KN>` | how copy? over to you alone |
| `R R TNX {NAME}` | received, thanks |
| `FB {NAME} UR {RST}` | excellent, your report is |
| `PWR HR {PWR}` | my power |
| `ANT {ANT}` | my antenna |
| `WX {WX}` | my weather |
| `TNX FER QSO {NAME}` | thanks for the contact |
| `73 ES GL {NAME}` | best regards and good luck |
| `TNX QSO 73 <SK>` | thanks for the contact, best regards, end |
| `{CALL} DE {MY} 73 <SK>` | best regards, signing off |
| `CUL 73 <SK>` | see you later, best regards, end |
| `TU 73 <SK>` | thank you, best regards, end |
| `PSE QSL VIA BURO` | please send your card by the bureau |
| `QRS PSE` | please send slower |
| `<BK> NAME? <BK>` | break: your name? |
| `PSE RPT RST` | please repeat the signal report |

## Appendix B: the fillers

| slot | fillers |
|---|---|
| RST | 599 579 589 569 559 549 449 339 |
| NAME | AL ANN BEN BILL BOB CARL DAN DAVE DON ED FRED GARY JACK JIM JOE KEN LEE MARK MIKE PAT PAUL PETE RAY RICK ROB RON SAM STAN SUE TED TIM HANS KARL LUIS IVAN YURI OLGA ANNA RAJ KENJI |
| QTH | ROME OSLO LIMA PARIS TOKYO BERLIN MADRID DENVER BOSTON DALLAS OTTAWA SYDNEY DUBLIN VIENNA PRAGUE WARSAW KYIV MUNICH LYON MILAN OSAKA PERTH CAIRO DELHI QUITO SEOUL |
| PWR | 5W 10W 20W 50W 100W 500W 1KW |
| ANT | DIPOLE VERT YAGI LOOP WIRE BEAM |
| WX | SUNNY CLOUDY RAIN SNOW WARM COLD FOG WINDY |
