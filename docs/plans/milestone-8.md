# Milestone 8: Words and callsigns

Status: slice 8.1 is done. Slices 8.2 and 8.3 have not started.

Milestone 8 adds two materials, Words and Callsigns, to the Listen and Send
skills, and gives Send the Groups material Listen already has. Each new
material keeps its own Koch course (milestone 7). Words and Callsigns stay
locked on the menu until the skill's character course has unlocked the
characters of their first lesson.

The milestone runs as three slices, each ending in a run by hand before the
next starts:

| slice | adds | needs |
|---|---|---|
| 8.1 | Listen words, the material model, locked materials | nothing |
| 8.2 | Send groups and Send words | a keying recording (step 8.2.0) |
| 8.3 | Listen and Send callsigns | 8.1 and 8.2 |

Each step below is one commit on `main` that builds and passes `make ci`.
Prosigns, Q-codes, abbreviations and QSO phrases belong to milestone 9.

## Decisions

**D1. Every material is its own course.** Answers in a Words or Callsigns
course never count toward another course, as milestone 7 settled for groups.

**D2. A material's course follows the Koch order, filtered to the characters
its items use.** Characters and Groups use the whole order. Words use its 26
letters, `KMURESNAPTLWIJZFOYVGQHBCDX`, since no word holds punctuation or a
digit, and a course over the whole order would unlock `.` at level 14 with no
word to practice it. Callsigns use its letters, digits and `/`:
`KMURESNAPTLWIJZFOYVG5/Q92H38B47C1D60X`, 37 characters.

**D3. A material's course starts at the first level with enough to drill.**
Characters and Groups start at `koch.StartLevel` (2). Words start at the
first level whose letters spell at least `content.MinWords` (30) words of the
list: level 8, `KMURESNA`, which spells 41. Callsigns start at the first level
that holds a digit and spells a prefix: level 21, the letters through G and
the digit 5.

**D4. A material opens when the skill's character course has unlocked its
first lesson.** Words open when the character course reaches level 8 (A);
Callsigns open at level 24 (5). Characters and Groups are always open. The
menu shows a locked material in its row's cycle, dimmed, with the level it
opens at, and refuses to start it. The gate reads the character course every
time, so resetting characters locks the material again and keeps its course.

**D5. A word or a callsign is one answer.** It counts right only when copied
exactly: the 90% rule then runs over the last 50 words or callsigns. A group
keeps one answer per sent character.

**D6. Each item's characters update their accuracy in the material's own
record.** The session aligns the copy with the item (`drill.Align`) and adds
one result per sent character to that character's `CharStats`, with no
response time, as groups do. Those results steer the draw (D7) and fill the
results screen's per-character rows; they never touch the course window.

**D7. A draw picks a character by weight, then an item that holds it.** The
session draws a character with the weights single characters use
(`drill.weights`), without the rule against a third repeat, and asks the
material's source for an item spelled only with unlocked characters that
holds it. When no item holds it, the source returns any item it can spell.
The session draws again, up to three times, when the item equals the
previous one.

**D8. Listen items are typed as they play.** As in group copy: typing starts
with the sound, Enter or Space submits once the item has finished playing,
Backspace corrects, Tab replays and keeps the answer, and Esc pauses and
clears it. A word or callsign shows the typed text and a cursor, with no slot
per character, so the screen does not give away the item's length. The
answer stops at 16 characters (`drill.MaxTyped`), one more than the longest
word.

**D9. Send items are keyed as one stream.** The decoder ends a character
after `sendStreamGap` dits of silence, by default `keyer.CharGap` (2), the
midpoint between the gap inside a character (1) and the gap between
characters (3). The item ends after `sendItemGap` (7) dits of silence, a
full word gap, or at once on Enter. Predictions P2 and P3 cover both
thresholds, and step 8.2.0 settles them before any code changes.

**D10. The straight key's dit estimate stays on the Send character record.**
Every Send material reads and writes `StraightDit` on the `send` course's
record, so a learner's saved keying speed follows them across materials.

**D11. A material's course introduces each character it unlocks, unless the
skill's character course has answers for it.** This is `Session.Know` from
milestone 7, unchanged.

**D12. The word list is the most frequent spoken English words, filtered.**
Source: `content/2018/en/en_50k.txt` from Hermit Dave's FrequencyWords at
commit `525f9b560de45753a5ea01069454e72e9aa541c6`, a frequency list built
from OpenSubtitles, licensed CC BY-SA 4.0 for its content. From the first
2,000 entries, the list keeps those of two or more lowercase letters that the
`wamerican` 2020.12.07-2 dictionary lists in lowercase (which drops names
and contraction fragments such as `didn` and `aren`) and that the exclusion
list in step 8.1.1 does not name, uppercased, in frequency order: 1,770
words. The words file carries CC BY-SA 4.0 and a notice; the code stays MIT.

**D13. Callsigns are generated in real formats.** A callsign is a prefix from
a table of real ITU amateur prefixes, a digit, and one to three letters, with
`/P` or `/M` after it now and then. The table and the rules are in step
8.3.1. Any match with a station's real callsign is coincidental, and the
README says so.

**D14. One package holds the items.** `internal/content` holds the embedded
word list and the callsign generator and imports nothing from this module.
`internal/drill` imports it to draw items and to compute start levels.

## Measured

Each figure below comes from a measurement taken while planning, and names
the command or file that gives it.

- The source file at the pinned commit is 50,000 lines, sha256
  `5351ff405b1126ef555791dd4d9798a48e3e9a501a9fc481a9da957752cfb458`.
- The pipeline in step 8.1.1 gives 1,770 words, sha256
  `8b470988fb09898ead87e533d58a3d8045230ed31723127246fec2a047db9e67`. The
  longest is CONGRATULATIONS (15 letters). By length: 25 of two letters, 151
  of three, 404 of four, 409 of five, 303 of six, 248 of seven, and 230 of
  eight or more.
- Words spelled at each level of the letter order, and those holding the
  level's new letter:

| level | new | words | with new | | level | new | words | with new |
|---|---|---|---|---|---|---|---|---|
| 6 | S | 11 | 9 | | 17 | O | 491 | 162 |
| 7 | N | 18 | 7 | | 18 | Y | 580 | 89 |
| 8 | A | 41 | 23 | | 19 | V | 626 | 46 |
| 9 | P | 55 | 14 | | 20 | G | 793 | 167 |
| 10 | T | 122 | 67 | | 21 | Q | 800 | 7 |
| 11 | L | 165 | 43 | | 22 | H | 1,004 | 204 |
| 12 | W | 194 | 29 | | 23 | B | 1,122 | 118 |
| 13 | I | 276 | 82 | | 24 | C | 1,370 | 248 |
| 14 | J | 279 | 3 | | 25 | D | 1,749 | 379 |
| 15 | Z | 281 | 2 | | 26 | X | 1,770 | 21 |
| 16 | F | 329 | 48 | | | | | |

  J has three words at its level (JUST, JAIL, JUMP), Z two (REALIZE, SIZE)
  and Q seven. H arrives at level 22, so THE, THAT, WHAT and HAVE wait until
  then.
- `internal/keyer/testdata/straight-recorded-kmrs.txt`, keyed by hand at
  about 12 WPM: dits 89 to 134 ms, gaps inside a character 52 to 165 ms,
  at most about 1.5 of that learner's dits.

## Predictions

These are claims no measurement backs yet. Each names what settles it.

**P1. A learner can reach 90% over the last 50 words at the words course's
levels.** Whole-word scoring is stricter than per-character scoring.
A run of a few words cannot measure it, so it settles over a learner's first
full words sessions. If it fails, the finding goes to a follow-up question;
milestone 8 does not change the unit.

**P2. A 2-dit character gap splits a beginner's keyed words into the right
characters.** The recording above supports the inside-a-character half. The
gaps between characters inside a word are unmeasured: a short one merges two
characters. Settled by step 8.2.0.

**P3. A 7-dit silence ends a keyed word without cutting a beginner off
mid-word.** Unmeasured. Settled by step 8.2.0.

**P4. The draw gives the sparse letters enough practice.** At levels 14, 15
and 21 the newest letter has two to seven words, so those words repeat. This
is a property of the list and is accepted; the run by hand reports whether it
grates.

## Slice 8.1: Listen words

**Goal:** Listen offers Words, locked below character level 8, on a course
of its own.

### Step 8.1.1: The word list

Add `internal/content/` with the list, its notice and the code that reads it.

1. Write `internal/content/exclude.txt` for the curation only (it stays out of
   the build). Its content:

   ```
   # filler, interjections and spoken contractions
   ah aw aye eh em gonna gosh gotta ha ho huh kinda la ma mm nope oh ow re uh ugh um wanna whoa wow yeah yep yo
   # fragments of contractions
   don haven
   # subtitle sound tags
   applause beeping bleep cheering chuckles gasps groaning groans grunting grunts indistinct laughs laughter narrator screaming screams shouting sighs yelling
   # swearing
   ass asshole bastard bitch bloody bullshit crap damn dick fuck fucked fucking goddamn hell shit
   # given names
   billy bob bobby ed harry jimmy john lee maria martin matt max mike nick peter smith tom tony
   ```

2. Generate `internal/content/words.txt` from the repository root, on a
   machine with `wamerican` 2020.12.07-2 installed:

   ```
   curl -sL https://raw.githubusercontent.com/hermitdave/FrequencyWords/525f9b560de45753a5ea01069454e72e9aa541c6/content/2018/en/en_50k.txt \
    | head -n 2000 | cut -d' ' -f1 \
    | grep -E '^[a-z]{2,}$' \
    | grep -x -F -f <(grep -E '^[a-z]+$' /usr/share/dict/american-english) \
    | grep -v -x -F -f <(grep -v '^#' internal/content/exclude.txt | tr ' ' '\n' | grep .) \
    | tr a-z A-Z > internal/content/words.txt
   ```

   Check its sha256 against the Measured section before committing.

3. Write `internal/content/NOTICE`:

   ```
   words.txt is adapted from content/2018/en/en_50k.txt in FrequencyWords by
   Hermit Dave, https://github.com/hermitdave/FrequencyWords, at commit
   525f9b560de45753a5ea01069454e72e9aa541c6, licensed under CC BY-SA 4.0,
   https://creativecommons.org/licenses/by-sa/4.0/.

   Changes: from the first 2,000 entries, kept those of two or more lowercase
   letters that appear in lowercase in the wamerican 2020.12.07-2 dictionary
   and are not listed in internal/content/exclude.txt in the morse repository;
   converted them to uppercase. words.txt is licensed under CC BY-SA 4.0.
   ```

4. Write `internal/content/words.go`:

   ```go
   // Package content holds the items the word-like materials play: an
   // embedded word list.
   package content

   // MinWords is the fewest words a level must spell for the words course to
   // start there.
   const MinWords = 30

   //go:embed words.txt
   var wordsFile string

   // WordList is a list of uppercase words, most frequent first.
   type WordList struct{ words []string }

   // Words is the embedded list.
   var Words = WordList{words: strings.Fields(wordsFile)}

   // All returns the list, most frequent first.
   func (l WordList) All() []string

   // Uses reports whether r can appear in a word: an uppercase letter.
   func (WordList) Uses(r rune) bool

   // Start returns the first level n at which order[:n] spells at least
   // MinWords words, or len(order) when no level does. order holds only
   // runes Uses accepts.
   func (l WordList) Start(order string) int

   // Draw returns a word spelled only with chars, chosen uniformly among
   // those holding favor, or among all it can spell when none holds favor.
   // It returns "" when chars spell no word.
   func (l WordList) Draw(chars []rune, favor rune, rng *rand.Rand) string
   ```

5. Makefile: in the `licenses` loop, after the Go license copy, add
   `mkdir -p $$dir/words; cp internal/content/NOTICE $$dir/words/NOTICE;`, so
   every archive carries `licenses/words/NOTICE`. Update the target's `##`
   line to name the word list notice.

6. Tests, `internal/content/words_test.go`:
   - `TestWordsAreUppercaseLetters`: every word is two or more of A to Z.
   - `TestWordsHaveNoDuplicates`.
   - `TestWordsCount`: 1,770 words; the first is YOU and the last is WOODS.
   - `TestWordsStart`: `Start("KMURESNAPTLWIJZFOYVGQHBCDX")` is 8;
     `Start("KMU")` is 3 (no level reaches MinWords).
   - `TestDrawSpellsOnlyWithChars`: 1,000 draws at `KMURESNA` use only those
     letters.
   - `TestDrawHoldsFavor`: 200 draws at level 14 of the letter order with
     favor J return only JUST, JAIL or JUMP, and each appears.
   - `TestDrawFallsBackWithoutFavor`: favor `.` at level 8 returns a word
     spelled with `KMURESNA`.
   - `TestDrawWithNoWord`: chars `KM` returns "".

### Step 8.1.2: Items replace groups in the drill package

A rename and a counting change; group copy behaves as before.

1. `NewSession(c Course, record *Record, length int, rng *rand.Rand)` takes a
   course in place of a kind. A course whose material is "" plays
   characters. Add `func (s *Session) Material() Material`, returning
   Characters for "". `Kind()` returns `c.Kind`.

2. Rename, in `internal/drill`:

   | old | new |
   |---|---|
   | `group.go`, `group_test.go` | `item.go`, `item_test.go` |
   | `GroupPrompt` | `ItemPrompt` |
   | `GroupResult` | `ItemResult` |
   | `NextGroup` | `NextItem` |
   | `AnswerGroup` | `AnswerItem` |
   | `Session.group`, `groups`, `fullGroups` | `item`, `items`, `fullItems` |
   | `Summary.Groups`, `FullGroups` | `Items`, `FullItems` |

   `GroupLength` keeps its name. Test functions named for groups keep their
   names.

3. Counting: add `answered` and `right` to `Session`, the answers that count
   toward the course. `score` adds one to `answered`, and one to `right` when
   the answer is right; `AnswerItem` does the same once per sent character
   for groups. `Done` reads `answered`. Add
   `func (s *Session) Score() (right, answered int)`. `Summary.Answers` and
   `Summary.Correct` come from these counters.

4. Unlocks: add `unlocks []rune` to `Session`, appended wherever the course
   unlocks a character. `Summary.Unlocked` returns it. Add
   `Unlocked []rune` to `ItemResult`, the characters its answers unlocked.

5. `internal/tui`: rename `groups.go` to `items.go`, `nextGroup` to
   `nextItem`, `groupKey` to `itemKey`, `submitGroup` to `submitItem`,
   `groupPanel` to `itemPanel`, and the `drillScreen.group` field to `item`.
   `itemPanel`'s unlock lines read `g.Unlocked`. The drill header takes its
   counts from `session.Score()`. `results.go` reads `Items` and `FullItems`.
   `newDrill` passes `drill.Course{Kind: present.kind(), Material: material}`.

6. Tests: rename call sites (`NewSession(Listen, ...)` becomes
   `NewSession(Course{Kind: Listen}, ...)`; group sessions pass
   `Course{Kind: Listen, Material: Groups}`). Add `TestScoreCountsAnswers`
   (characters: one per answer; groups: five per group) and
   `TestSummaryUnlockedComesFromTheSession`. Every existing test passes
   unchanged otherwise.

### Step 8.1.3: The Words material

1. Move `Material` from `item.go` to a new `internal/drill/material.go` and
   add:

   ```go
   const Words Material = "words"

   // Source draws the items of a material made of whole items.
   type Source interface {
       // Uses reports whether r can appear in an item.
       Uses(r rune) bool
       // Start returns the first level of order, which holds only runes Uses
       // accepts, at which the source has enough items to drill.
       Start(order string) int
       // Draw returns an item spelled only with chars, holding favor when an
       // item can.
       Draw(chars []rune, favor rune, rng *rand.Rand) string
   }

   // MaxTyped is the longest answer a word-like material takes.
   const MaxTyped = 16

   // Sequence reports whether m plays several characters at a time.
   func (m Material) Sequence() bool // Groups, Words

   // Whole reports whether one item is one answer, right only when copied
   // exactly.
   func (m Material) Whole() bool // Words

   // Noun names one item: "word". It returns "" for Characters and Groups.
   func (m Material) Noun() string

   // Order returns the characters of base that m's items use, in base's
   // order.
   func (m Material) Order(base string) string

   // StartLevel returns the level m's course starts at over base, at least
   // koch.StartLevel.
   func (m Material) StartLevel(base string) int

   // Opens returns the level of the skill's character course over base at
   // which m opens: the position in base of the last character of m's first
   // lesson. It returns 0 for a material that is always open.
   func (m Material) Opens(base string) int

   func (m Material) source() Source // content.Words for Words, else nil
   ```

   `ParseMaterial` accepts `words`; its error reads `want characters,
   groups or words`.

2. Add `func NewCourseRecord(c Course, base string) *Record`: a record over
   `c.Material.Order(base)` at `c.Material.StartLevel(base)`.

3. Drawing: split `pick` into `draw(last []rune) rune`; `pick` calls
   `draw(s.last)`, and a new `favor` calls `draw(nil)`. `NextItem` for a
   whole material, after introductions: call `source().Draw(chars, s.favor(),
   s.rng)` up to three times until the item differs from `s.lastItem`, keep it
   in `s.lastItem`, and return its symbols.

4. Scoring: `AnswerItem(typed string)` refuses typed longer than
   `s.MaxTyped()` (the group's length for Groups, `MaxTyped` otherwise), or
   holding a character with no pattern. For a whole material it aligns typed
   with the item, adds one `addResult` per sent character to the record's
   stats and one `Result` per sent character to `s.results`, then records
   one answer in the course: right when every pair matches. It adds one to
   `answered`, one to `right` when right, one to `items`, and one to
   `fullItems` when right. An unlock goes to `ItemResult.Unlocked` and
   `s.unlocks`.

5. Tests, `internal/drill/material_test.go` and `item_test.go`:
   - `TestMaterialOrder`: Words over `koch.LCWO` is the 26-letter order;
     Characters and Groups return the base.
   - `TestMaterialStartLevel`: 8 for Words, 2 for Characters and Groups.
   - `TestMaterialOpens`: 8 for Words over `koch.LCWO`, 0 for Characters and
     Groups.
   - `TestNewCourseRecord`: a Words record has the letter order at level 8.
   - `TestParseMaterial`: accepts words; rejects callsigns until slice 8.3.
   - `TestWordSessionDrawsSpellableWords`: 200 items at level 8 use only
     `KMURESNA` and come from the list.
   - `TestWordSessionRarelyRepeatsAnItem`: at level 15 with a weak Z, whose
     two words (REALIZE, SIZE) the draw then favors, 2,000 items hold fewer
     than 20 repeats. One draw per item gives about 100; the redraw gives
     about 2. At level 10 the pools are large enough that 200 items never
     repeat with or without the redraw.
   - `TestWordAnswerCountsOneAnswer`: a right copy adds one true to
     `Course.Recent`; a wrong one adds one false; `Score` counts one each.
   - `TestWordAnswerUpdatesLetterAccuracy`: copying MAKE as MAKS adds a true
     for M, A, K and a false for E to the stats, and no entry to `Recent`
     beyond the word's.
   - `TestWordAnswerRefusesLongAnswers`: 17 characters are refused.
   - `TestWordUnlockIntroducesTheLetter`: with 49 right words in the window
     at level 8, a right word unlocks P, and the next `NextItem` introduces P
     unless `Know` names a record with stats for P.
   - `TestWordSummaryCountsWords`: two words, one right: `Answers` 2,
     `Correct` 1, `Items` 2, `FullItems` 1, and per-letter rows.

### Step 8.1.4: The store creates each material's record

1. `store.File.Record(c drill.Course, base string)` creates
   `drill.NewCourseRecord(c, base)` when the file has none. Callers already
   pass `koch.LCWO`.
2. Tests: `TestRecordStartsAMaterialAtItsLevel` (listen:words has the
   letter order at level 8); the round trip includes a listen:words record.

### Step 8.1.5: The menu offers Words and locks it

1. `menuItems`: Listen's materials become Characters, Groups and Words
   (`"hear a word, type it"`).
2. Add `func (m *menu) opens(item menuItem, mat drill.Material) (level int,
   open bool)`: `level` is `mat.Opens(koch.LCWO)`; `open` is true when
   `level` is 0 or the skill's character course (found with
   `Progress.Find`) has reached it. A skill with no character course counts
   as level `koch.StartLevel`, the level a new course starts at, and the
   locked row reads `(now 2)`.
3. View: a locked choice renders its label with `dimStyle`, its description
   as `opens at Listen level 8`, and its progress line as
   `locked until characters reach level 8 (now 3)`. An open choice with no
   record shows the course `drill.NewCourseRecord(c, koch.LCWO)` would
   start, so Words reads `level 8 of 26` before its first session.
4. `start`: a locked choice sets the notice `Words open when Listen
   characters reach level 8.` and starts nothing.
5. Tests:
   - `TestMenuLocksWordsBelowTheirLevel`: at character level 7, two rights
     show Words with `opens at Listen level 8`; L leaves the menu open with
     the notice and creates no course.
   - `TestMenuOpensWordsAtTheirLevel`: at level 8 the row reads
     `level 8 of 26`, and L starts a session whose course has the letter
     order at level 8.
   - `TestMenuCyclesAndSavesListenMaterial`: right cycles Characters,
     Groups, Words and wraps; left goes back; one save per change.
   - `TestSettingsResetOneListenMaterial`: left from All now reaches Words.

### Step 8.1.6: The Listen words drill

1. `drillScreen` branches on `d.material.Sequence()` where it now compares
   with `drill.Groups` (in `key`, `next`, `panel` twice and `help`).
2. `itemKey` caps the answer at `d.session.MaxTyped()`.
3. `typingPanel`: Groups keep a slot per character. A whole material shows
   the typed text followed by a dim `_`, and `type the word you hear`.
4. `itemPanel`: a whole material shows the sent and typed rows, then
   `copied right` or `missed`, then any unlock lines. Groups keep
   `N of 5 right`.
5. The drill header names its counts `words` for Words, `answers`
   otherwise.
6. Results: `newResults(cfg, summary, present, material, status)` takes the
   material in place of the title and computes the title with `title`. A
   whole material's first line reads `2 words, 1 copied right (50%)` and
   drops the second line; the per-character rows stay. Groups keep both
   lines.
7. Tests, `internal/tui/words_test.go`, with a helper
   `startWords(t, progress)` that chooses Words and presses L:
   - `TestWordsPlayAWordAsOneWord`: the spans hold one word.
   - `TestWordsTypingShowsNoLength`: the typing panel holds no `gapMark`.
   - `TestWordsRightCopyCountsOneAnswer`: typing the sent word and Enter
     adds one true to the listen:words window and nothing to the listen
     window.
   - `TestWordsMissReplaysTheWord`: a wrong copy plays the word again and
     shows `missed`.
   - `TestWordsAnswerStopsAtMaxTyped`.
   - `TestWordsSkipIntroductionsTheCharacterCourseGave`: with listen at
     level 10, Words starts at level 8 with no introduction.
   - `TestWordsSessionRunsToResults`: `Listen · Words session`,
     `2 words, 1 copied right (50%)`.

### Step 8.1.7: Documentation

- README: the Drills table's Listen row adds words; a `### Words` section
  (the course and its letter order, the level 8 lock, whole-word scoring,
  typing); the License section names the word list's license and the
  `licenses/words` notice; `morse reset listen:words` in the commands
  paragraph.
- PLAN.md: the status line, and slice 8.1's result under milestone 8.
- `docs/plans/milestone-8.md`: the status line.

### Done when

`make ci` passes, and a Listen words session runs by hand from the locked
menu row at level 7 to an open one at level 8, through to its results.

## Slice 8.2: Send groups and Send words

**Goal:** Send offers Groups and Words, keyed as one stream per item.

### Step 8.2.0: Measure keyed words

Before any code: the learner runs `morse keytest` in kitty and keys SEE,
MAKE and NAME on the straight key at their own pace, a pause between words.
Save the output as `internal/keyer/testdata/straight-recorded-words.txt`
with the header `# expect: SEE MAKE NAME`. From it, in dits of the
decoder's estimate at each gap:

- the longest gap inside a character, the shortest and longest gap between
  characters inside a word, and the shortest gap between words.

The defaults stand when the longest inside gap is under 2 dits, the shortest
between-character gap is at least 2, the longest between-character gap is
under 7, and the shortest between-word gap is at least 7. Otherwise set
`sendStreamGap` to the midpoint of the inside and between-character
classes and `sendItemGap` to the midpoint of the between-character and
between-word classes, and record both measurements here before step 8.2.1.

### Step 8.2.1: The decoder reports silence and ends early

1. `func (d *Decoder) LastUp() (time.Time, bool)`: the last key-up since
   `Reset`; false while the key is down or before the first.
2. `func (d *Decoder) End() (Char, bool)`: the character in progress,
   whatever the deadline; false when it has no mark. It ignores a mark still
   held.
3. Tests: `TestLastUp`, `TestEndReturnsThePartialCharacter`,
   `TestEndWithNoMark`, and `TestRecordedWordsDecode`, which decodes the
   step 8.2.0 fixture at `sendStreamGap` to SEE, MAKE and NAME.

### Step 8.2.2: Keyed items score in the drill package

1. `const Unreadable = utf8.RuneError`, the rune a keyed pattern with no
   character stands for.
2. `func (s *Session) AnswerKeyed(patterns []string) (ItemResult, bool)`:
   each pattern becomes its character through `code.Decode`, or `Unreadable`
   when it decodes to nothing or to a prosign with no character. It then
   scores as `AnswerItem` does, with no length limit.
3. Tests: `TestAnswerKeyedScoresAWord`, `TestAnswerKeyedUnreadablePattern`
   (an unknown pattern scores its sent character wrong),
   `TestAnswerKeyedGroupCountsEachCharacter`.

### Step 8.2.3: The straight key's dit stays on the character record

1. `newDrill` passes `cfg.Progress.Record(drill.Course{Kind: drill.Send,
   Material: drill.Characters}, koch.LCWO)` to `newKeyState` for every Send
   material.
2. Test: `TestSendGroupsKeepTheDitOnTheCharacterRecord`: a straight-key
   Send groups item saves `StraightDit` on the `send` record and none on
   `send:groups`.

### Step 8.2.4: The Send items drill

1. `menuItems`: Send's materials become Characters, Groups
   (`"see five characters, key them"`) and Words (`"see a word, key it"`).
2. `newKeyState` takes the character gap: `sendCharGap` for Characters,
   `sendStreamGap` (default `keyer.CharGap`) for a sequence.
3. `keyState` gains `keyed []keyer.Char`. In a Send sequence, `keyed(c)`
   appends `c` and schedules `itemEndMsg{token}` at `LastUp` plus
   `sendItemGap` dits. `itemEndMsg` submits when its token is current, the
   phase is the prompt, no key is down, and the silence has lasted. In
   `key`, Enter during a Send sequence's prompt phase goes to the submit
   before `keyDown` sees it: it appends `End()`'s character, if any, and
   submits at once. Enter is a reserved key, so no binding holds it.
   `resetKeys` clears `keyed`.
4. Submitting calls `AnswerKeyed` with the patterns, saves the dit, and
   shows `itemPanel` with a `keyed` row in place of `typed`, `#` for
   `Unreadable`. A miss plays the item after `compareGap`; a right item holds
   `sendHold`. In `panel`'s feedback phase the sequence branch comes before
   the Send branch, so `sendPanel` stays the Send characters panel.
5. The prompt panel shows the item spaced out, the characters keyed so far
   under it, and `key the word shown` or `key the group shown`. Help reads
   the key help, then `Enter done   Esc pause`.
6. `nextItem` resets the keys when the drill has them, as `next` does.
7. Tests, `internal/tui/send_items_test.go`, with a harness helper
   `keyStraightWord(patterns ...string)` that keys each pattern with
   character gaps:
   - `TestSendWordsRightCountsOneAnswer`.
   - `TestSendWordsEndOnSilence`: no submit before `sendItemGap` dits, a
     submit after.
   - `TestSendWordsEnterEndsAtOnce`, including a character in progress.
   - `TestSendWordsUnreadableShowsHash`.
   - `TestSendGroupsCountEachCharacter`.
   - `TestSendWordsWithAPaddle`: an iambic paddle keys MAKE.
   - `TestSendWordsLockBelowLevel8`.

### Step 8.2.5: Documentation

- README: Send's rows and a `### Sending words and groups` paragraph (the
  stream, the silence that ends an item, Enter); reset names.
- PLAN.md: slice 8.2's result; `docs/plans/milestone-8.md`: status.

### Done when

`make ci` passes, and Send groups and Send words run by hand on the straight
key in kitty, with no character split or merged that the learner keyed with
the step 8.2.0 spacing.

## Slice 8.3: Callsigns

**Goal:** Listen and Send offer Callsigns, open at character level 24.

### Step 8.3.1: The callsign generator

1. `internal/content/callsigns.go`:

   ```go
   // CallsignGen makes callsigns in real formats from a table of real
   // amateur prefixes. Any match with an assigned callsign is coincidental.
   type CallsignGen struct{}

   // Callsigns is the generator.
   var Callsigns CallsignGen

   // Uses reports whether r can appear in a callsign: A to Z, 0 to 9, or /.
   func (CallsignGen) Uses(r rune) bool

   // Start returns the first level n at which order[:n] holds a digit and
   // spells a prefix.
   func (CallsignGen) Start(order string) int

   // Draw returns a callsign spelled only with chars, holding favor when
   // favor is a letter, a digit or /. It returns "" when chars hold no digit
   // or spell no prefix.
   func (CallsignGen) Draw(chars []rune, favor rune, rng *rand.Rand) string
   ```

2. The prefix table, by country:

   | country | prefixes |
   |---|---|
   | United States | K N W AA AB AC AD AE AF AG AI AJ AK KA KB KC KD KE KF KG KI KJ KK WA WB WD |
   | Canada | VA VE VO VY |
   | United Kingdom | G M GM GW GI MM MW |
   | Germany | DA DB DC DD DF DG DH DJ DK DL DM DO |
   | France | F |
   | Italy | I IK IW IZ |
   | Spain | EA EB EC |
   | Portugal | CT |
   | Netherlands | PA PD PE PH |
   | Belgium | ON |
   | Sweden | SA SM |
   | Norway | LA |
   | Finland | OH |
   | Denmark | OZ |
   | Poland | SP SQ |
   | Czech Republic | OK OL |
   | Austria | OE |
   | Russia | R RA UA |
   | Ukraine | UR UT |
   | Japan | JA JE JF JG JH JI JJ JK JL JM JN JO JP JQ JR JS |
   | Australia | VK |
   | New Zealand | ZL |
   | Brazil | PU PY |
   | Argentina | LU |
   | South Africa | ZS |
   | India | VU |
   | Mexico | XE |

3. `Draw`, in order:
   1. Usable prefixes are those spelled with the letters in chars; usable
      digits are the digits in chars. With none of either, return "".
   2. Choose a prefix uniformly.
   3. The digit is favor when favor is a digit, otherwise uniform.
   4. The suffix length is uniform in {2, 3} after a one-letter prefix and in
      {1, 2, 3} after a two-letter one, and at least 2 when favor is Q.
   5. Each suffix letter is uniform over the letters in chars; the first is
      never Q, so no suffix reads as a Q-code.
   6. When favor is a letter, it replaces the suffix letter at a uniform
      position, never the first when it is Q.
   7. When chars hold `/`, append `/P` or `/M` (uniform) when favor is `/`,
      and with chance 1 in 10 otherwise.

4. Tests, `internal/content/callsigns_test.go`:
   - `TestCallsignsMatchTheirFormat`: 10,000 draws at every level from 21 to
     37 of the callsign order match prefix, digit, one to three letters and
     an optional `/P` or `/M`, with the prefix in the table and the suffix
     length rule held.
   - `TestCallsignsUseOnlyChars`, `TestCallsignsHoldFavor` (a digit, a
     letter, Q, and `/`), `TestCallsignSuffixNeverStartsWithQ`.
   - `TestCallsignsStart`: 21 over the callsign order.
   - `TestCallsignsWithNoDigit`: "".

5. Extend the package comment in `words.go` to name the callsign generator.

### Step 8.3.2: The Callsigns material

1. `const Callsigns Material = "callsigns"`; `Sequence` and `Whole` include
   it; `Noun` returns `callsign`; `source` returns `content.Callsigns`;
   `ParseMaterial` accepts it and its error reads `want characters, groups,
   words or callsigns`.
2. Tests: `TestMaterialOrder` (the 37-character order),
   `TestMaterialStartLevel` (21), `TestMaterialOpens` (24),
   `TestCallsignSessionDrawsCallsigns`.

### Step 8.3.3: Menu and drill

1. Listen and Send add Callsigns (`"hear a callsign, type it"`, `"see a
   callsign, key it"`). The prompts read `type the callsign you hear` and
   `key the callsign shown`; the header and results count `callsigns`.
2. Tests: `TestCallsignsLockBelowLevel24`, `TestListenCallsignsRun`,
   `TestSendCallsignsRun`.

### Step 8.3.4: Documentation

- README: the Callsigns rows, a `### Callsigns` section with the format and
  the sentence `morse makes up callsigns in real formats; any match with a
  station's callsign is coincidental.`; reset names.
- PLAN.md: milestone 8's result; `docs/plans/milestone-8.md`: status done.

### Done when

`make ci` passes, and Listen and Send callsign sessions run by hand at
character level 24.

## Do not

- Count a word, callsign or keyed item toward any course but its own.
- Add materials to Read or Flash.
- Add prosigns, Q-codes, abbreviations or phrases (milestone 9).
- Store a straight key dit on any record but `send`.
- Show a slot per character while a word or callsign is typed.
- Fetch the word list at build or run time, or embed `exclude.txt`.
- Use a database of real callsigns.
- Change the progress file's format version: the new course keys load in
  the current format.
