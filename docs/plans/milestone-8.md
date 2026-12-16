# Milestone 8: Words and callsigns

Status: done. Slices 8.1, 8.2 and 8.3 ran by hand and passed. Predictions
P1 to P4 and P6 stay open until learners have run full sessions.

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
| 8.2 | Send groups and Send words, read against each learner's rhythm | 8.1 |
| 8.3 | Listen and Send callsigns | 8.1 and 8.2 |

Each step below is one commit on `main` that builds and passes `make ci`.
Prosigns, Q-codes and abbreviations belong to milestone 10, and QSO phrases
to milestone 11.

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

**D9. Send items are keyed as one stream and read when they end.** The
learner keys a whole word or group, and the drill reads it once it ends. It
ends at once on Enter, or on its own when it already reads as the item shown
and the silence since its last mark has passed the learner's own end of a
character (D15). A missed item waits for Enter, so silence never cuts off a
learner who is still keying. While the learner keys, the prompt shows the
marks so far.

**D10. A learner's keying stays on the Send character record.** Every Send
material reads and writes the `send` course's record: `StraightDit`, the
straight key's dit length, and `Rhythms`, one learned rhythm per keyer
(D15). A learner's keying follows them across materials, and a straight
key's rhythm never mixes with a paddle's.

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

**D15. The decoder learns each learner's rhythm from what they key right.**
No timing threshold is a fixed number of dits. A rhythm holds the learner's
dah length in dits and four classes of gap: inside a character and between
characters, each after a dit and after a dah. Each class is a running mean
and variance of the gap's natural logarithm in dits, with a count. Learners
differ in all of these, and each learner's values change as they improve.

Reading an item:

1. Marks. Sorted by length, the item's marks divide at the cut that best
   separates their logarithms (Otsu's method). The split stands when the
   long class runs at least √dah times the short class, nearer the
   learner's dah ratio than to one class. Otherwise, as in an item of dits
   alone or dahs alone, each mark is a dah when it reaches √dah times the
   learner's dit. A paddle's marks keep the elements the paddle sent.
2. The item's dit: the geometric mean of its dits, or of its dahs over the
   dah ratio when it has no dit.
3. Gaps. Each gap, in the item's dits, ends a character when it passes the
   point between its context's inside and between classes where their
   log-normal densities are equal. Until the between class has learned a
   gap, a gap ends a character three standard deviations above its inside
   mean, where fewer than 0.2% of a normal class fall.

Learning: after every Send answer, characters included, the rhythm learns
from the answer when its keyed elements match the target's element for
element. The target's characters label each gap inside or between, whatever
the reader made of it, so a learner whose spacing the textbook start
misreads still teaches the model. Each
gap, clipped first to within three standard deviations of its class's mean,
moves the class's mean and variance `keyer.LearnRate` (0.2) of the way
toward itself, so a class follows roughly the last nine gaps of its kind.
The clip keeps a gap measured far off, such as two key events that reached
the drill together, from moving a class further than a gap at its edge; a
learner whose gaps keep landing past the edge still moves it there a step
at a time. The dah ratio learns only from an item whose ratio exceeds 1. An
answer whose elements differ teaches nothing. A swap among characters of
one element kind, such as IS keyed as SI, joins to the same elements and
teaches two gaps under the wrong labels; the clip bounds their pull. A learner starts from the
textbook rhythm: dah 3, inside mean 1 dit, between mean 3 dits, standard
deviations 0.3 in log terms (about ±35%).

The character drill decodes as before, with the dit estimate it already
keeps, and ends a character at `LoneCharEnd`: its rhythm's end of a
character for the last mark's element, but never under the standard 3-dit
gap between characters, counted in the learner's own dits. A lone
character teaches no gap between characters, so its end would otherwise
stay at the tail rule, near 1.5 dits for a steady keyer, and split that
keyer's characters at the first hesitation. With no character after it, a
later end costs the learner only a moment's wait, and correct keying never
leaves 3 dits of silence inside a character.

**D16. Tests generate keying; no learner's recording sets a threshold.**
Step 8.2.1's tests key items with generated timing over the table of
rhythms under Measured, from textbook spacing to a beginner's long gaps
after dahs, short dahs, and spacing whose classes overlap. The generated
fixtures under `internal/keyer/testdata/` keep testing the character
decoder.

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
- A recording of a learner keying K, M, R and S by hand at about 12 WPM,
  not kept in the repository: dits 89 to 134 ms, gaps inside a character
  52 to 165 ms, at most about 1.5 of that learner's dits.
- A `morse keytest` recording of a beginner keying SEE, MAKE and NAME on a
  straight key at about 11 WPM, not kept in the repository: dits 91 to 119
  ms, dahs 277 to 435 ms; gaps inside a character 45 to 113 ms after a dit
  and 179 to 254 ms after a dah; gaps between characters 600 to 960 ms;
  about 2 s between words. At the 2-dit `keyer.CharGap` the character
  decoder reads SEETTATAENAME: the gaps after the dahs of M and K end those
  characters early. The generated rhythm beginner 10 spans the recording.
- The generated rhythms, in dits; every dit runs 0.85 to 1.2 dits:

| rhythm | dit | dah | inside, after a dit | inside, after a dah | between |
|---|---|---|---|---|---|
| textbook 20 | 60 ms | 2.7 to 3.5 | 0.7 to 1.5 | 0.7 to 1.5 | 2.8 to 4.5 |
| textbook 30 | 40 ms | 2.7 to 3.5 | 0.7 to 1.5 | 0.7 to 1.5 | 2.8 to 4.5 |
| farnsworth | 67 ms | 2.8 to 3.3 | 0.8 to 1.2 | 0.8 to 1.2 | 7 to 12 |
| beginner 10 | 120 ms | 2.5 to 4 | 0.4 to 1.2 | 1.5 to 2.6 | 5 to 10 |
| beginner 6 | 200 ms | 2.5 to 4 | 0.4 to 1.2 | 1.5 to 2.6 | 4 to 12 |
| short dahs | 80 ms | 2.0 to 2.5 | 0.7 to 1.3 | 0.7 to 1.3 | 3 to 5 |
| long inside | 150 ms | 2.6 to 3.4 | 1.8 to 3.0 | 1.8 to 3.0 | 7 to 11 |
| sloppy | 100 ms | 2.2 to 4.2 | 0.5 to 2.0 | 0.5 to 2.0 | 3.5 to 9 |

- A prototype of D15, not kept, over 100 simulated sessions per rhythm:
  30 single letters, then 50 words from step 8.2.1's list, starting from
  the textbook rhythm and a 60 ms dit. Words misread:

| rhythm | words 1 to 5, of 500 | words 6 to 50, of 4,500 |
|---|---|---|
| textbook 20 | 7 | 2 |
| textbook 30 | 7 | 2 |
| farnsworth | 5 | 0 |
| beginner 10 | 18 | 7 |
| beginner 6 | 18 | 23 |
| short dahs | 1 | 2 |
| long inside | 34 | 9 |
| sloppy | 53 | 70 |

  With no letters first, as for a learner whose first Send drill is
  groups, words 1 to 5 misread up to 200 of 500 (long inside), and words 6
  to 50 stay within 13 of the table. The same model learning only from
  answers read right never recovers from its first misreads: 3,643 of
  4,500 for long inside. Splitting each item's gaps on its own, with no
  learned rhythm, misreads about 720 of 4,500 for both beginner rhythms,
  whose gaps after a dah form a third cluster. An item of dits alone, such
  as SEE, read from a 60 ms dit at beginner speed reads as dahs; from the
  learner's own dit it reads right.
- `TestLoneCharactersReadNoWorseThanTheStandardGap`: 300 characters keyed
  one at a time into the adaptive decoder from a 60 ms dit, 10 seeds per
  rhythm. Characters misread, first 50 (of 500) and the other 250 (of
  2,500):

| rhythm | 3 dits, fixed | learned, no floor | learned, 3-dit floor |
|---|---|---|---|
| textbook 20 | 0, 0 | 0, 0 | 0, 0 |
| textbook 30 | 1, 0 | 1, 0 | 1, 0 |
| farnsworth | 0, 0 | 0, 1 | 0, 0 |
| beginner 10 | 12, 0 | 18, 0 | 12, 0 |
| beginner 6 | 49, 0 | 62, 0 | 49, 0 |
| short dahs | 8, 578 | 20, 617 | 8, 578 |
| long inside | 74, 117 | 90, 3 | 57, 2 |
| sloppy | 3, 26 | 7, 26 | 3, 26 |

  With no floor, the end of a character for farnsworth and short dahs
  settles near 1.5 dits, and short dahs split 123 characters. The 578
  misreads for short dahs come from the decoder's 2-dit dah cut, which
  reads a dah of 2 dits as a dit.
- Callsigns, computed from step 8.3.1's prefix table and length rules: the
  table holds 102 prefixes, 8 of one letter. At level 21 of the callsign
  order, 72 are usable, 8 of one letter, and a callsign averages 4.9
  characters; from level 22, with `/P` and `/M`, 5.1 to 5.2, up to 102
  usable at level 37. With each character copied right at chance p, a
  whole callsign is right at about 60% for p of 0.90, 78% for 0.95, 90% for
  0.98 and 95% for 0.99.

## Predictions

These are claims no measurement backs yet. Each names what settles it.

**P1. A learner can reach 90% over the last 50 words at the words course's
levels.** Whole-word scoring is stricter than per-character scoring.
A run of a few words cannot measure it, so it settles over a learner's first
full words sessions. If it fails, the finding goes to a follow-up question;
milestone 8 does not change the unit.

**P2. Real learners key within the range the generated rhythms cover.** A
learner outside it may take longer to learn, or stay misread. Settled by
runs by hand and by any misread a learner reports, traced from a `morse
keytest` recording kept outside the repository.

**P3. A learner who reaches Words through the character course starts them
with few misreads.** The prototype misreads 0.2% to 7% of the first
five words for every rhythm but sloppy (Measured). Settled by the first Send
words session by hand. In the runs by hand the learner saw a few reads they
could not tell from their own miskeying; the one they traced was theirs, a K
keyed for a U, and no misread was traced to the reader. One learner's runs
leave this open for others.

**P4. The draw gives the sparse letters enough practice.** At levels 14, 15
and 21 the newest letter has two to seven words, so those words repeat. This
is a property of the list and is accepted; the run by hand reports whether it
grates.

**P5. A right item ending on its own, and Enter for a missed one, read
naturally.** Settled by the run by hand: it held, once the feedback waited for
Enter (step 8.2.6).

**P6. A learner can reach 90% over the last 50 callsigns.** A callsign
averages about five characters (Measured), so a learner who copies 90% of
characters copies about 60% of callsigns whole, and 90% of callsigns takes
about 98% of characters. Words share the rule (P1) but are familiar wholes;
callsigns are not. Settled over a learner's first full callsign sessions. If
it fails, the finding goes to a follow-up question; milestone 8 does not
change the unit.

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

**Goal:** Send offers Groups and Words, keyed as one stream per item and read
against the learner's own rhythm (D9, D15).

### Step 8.2.1: The keyer learns a rhythm and reads items

Files: `internal/keyer/rhythm.go`, `internal/keyer/item.go`, and tests in
`internal/keyer/rhythm_test.go`, `internal/keyer/item_test.go` and
`internal/keyer/gen_test.go`.

1. `rhythm.go`:

   ```go
   // LearnRate is the share of the way each learned gap moves its class.
   const LearnRate = 0.2

   // Spread is a running estimate of one class of gaps: the mean and
   // variance of their natural logarithm in dits, and the gaps learned.
   type Spread struct {
   	Mean float64 `json:"mean"`
   	Var  float64 `json:"var"`
   	N    int     `json:"n"`
   }

   // Rhythm is a learner's keying on one keyer: the dah length in dits, and
   // the gaps inside and between characters after a dit (index 0) and after
   // a dah (index 1).
   type Rhythm struct {
   	Dah     float64   `json:"dah"`
   	Inside  [2]Spread `json:"inside"`
   	Between [2]Spread `json:"between"`
   }

   // Textbook returns the rhythm a learner starts from (D15).
   func Textbook() Rhythm

   // Validate checks that Dah exceeds 1, that every variance is positive and
   // every count at least 0, and that every value is finite.
   func (r Rhythm) Validate() error

   // CharEnd returns the gap, in dits, at which a character ends after a
   // mark of element e (D15, reading step 3).
   func (r Rhythm) CharEnd(e Element) float64

   // Learn moves r toward k when k's elements match target's patterns
   // element for element, labeling each gap inside or between from target.
   // It moves Dah toward k's dah ratio when k has dits and dahs. It reports
   // whether it learned.
   func (r *Rhythm) Learn(k Keyed, target []string) bool

   // Follow returns old moved LearnRate of the way toward measured.
   func Follow(old, measured time.Duration) time.Duration
   ```

   `Spread.add(x)` moves the mean by `LearnRate·(x − Mean)` and the variance
   by `LearnRate·((x − Mean)² − Var)`, with `x − Mean` taken before the
   mean moves, and adds 1 to `N`. The variance stays at least `minVar`
   (0.01, a standard deviation of 0.1 in log terms): key events reach the
   drill a few milliseconds late, about a tenth of a dit at 30 WPM, and a
   paddle's machine-timed gaps would otherwise narrow a class until jitter
   alone crossed its edge. `CharEnd` finds the equal-density point
   by bisection between the two means; when the between mean does not exceed
   the inside mean, it returns the midpoint of the two, in log terms.

2. `item.go`:

   ```go
   // ItemReader collects the marks of one keyed item.
   type ItemReader struct { /* down, downAt, marks */ }

   func (r *ItemReader) Down(at time.Time)
   // Up ends the mark in progress, which has no element until Read
   // classifies it. An Up with no Down changes nothing.
   func (r *ItemReader) Up(at time.Time)
   // Add records a mark whose element is known, from a paddle.
   func (r *ItemReader) Add(m Mark)
   // Marks returns the finished marks, leaving out a mark still held.
   func (r *ItemReader) Marks() []Mark
   func (r *ItemReader) Reset()

   // Keyed is an item read into characters.
   type Keyed struct {
   	Chars []Char
   	// Dit is the item's own dit (D15, reading step 2).
   	Dit  time.Duration
   	gaps []gap // log dits and context of each gap, for Learn
   }

   // Read reads marks against dit and r (D15, reading steps 1 to 3). A mark
   // with no element is classified; a mark with one keeps it.
   func Read(marks []Mark, dit time.Duration, r Rhythm) Keyed

   func (k Keyed) Patterns() []string
   // Dah, Inside and Between return the item's dah length and the geometric
   // mean of its gaps of each kind, in its dits, false when it has none.
   func (k Keyed) Dah() (float64, bool)
   func (k Keyed) Inside() (float64, bool)
   func (k Keyed) Between() (float64, bool)
   // Done returns when the last character ends if no mark follows: the end
   // of the last mark plus CharEnd for its element, in the item's dits. It
   // returns false for an item with no mark.
   func (k Keyed) Done(r Rhythm) (time.Time, bool)
   ```

   The zero `Element` marks a mark not yet classified; `Mark`'s comment
   says so.

3. `gen_test.go`: `type rhythmGen` holds one row of the generated rhythms
   table (Measured), and `func (g rhythmGen) key(text string, start
   time.Time, rng *rand.Rand) []Mark` keys text as straight-key marks with
   no elements, drawing each length uniformly from its range. The word list
   is the 38 items of the prototype: `SEE MAKE NAME TIME LIKE KNOW THINK
   GOOD WANT RIGHT COME BACK JUST WORK HERE WELL DOWN NEED LOOK THANK
   PEOPLE NEVER QUITE ZERO JAZZ FOX VERY HELP SORRY MONEY WATER QUIZ HOUSE
   NIGHT KMRSU EETTE HISS MOM`.

4. Tests:
   - `TestTextbookCharEnd`: `Textbook().CharEnd(Dit)` is e^0.9 (about
     2.46).
   - `TestCharEndBetweenLearnedClasses`: equal variances, inside mean 0,
     between mean ln 3, both learned: `CharEnd` is √3.
   - `TestRhythmValidate`: a table of rhythms, one fault each.
   - `TestReadSplitsMarksWithinTheItem`: K and SAM keyed at 200 ms dits read
     right from a 60 ms dit.
   - `TestReadOneClassOfMarksFromTheDit`: SEE at 120 ms dits reads SEE from a
     120 ms dit, and reads dahs from a 60 ms dit.
   - `TestReadOneClassCutFollowsTheLearnedDah`: marks of 1.6 dits read as
     dits from `Textbook()` and as dahs with a learned dah of 2.25.
   - `TestReadKeepsPaddleElements`.
   - `TestReadItemWithNoInsideGaps`: EETTE at textbook timing.
   - `TestLearnLabelsGapsFromTheTarget`: M with a 2.5-dit gap reads TT from
     `Textbook()`; `Learn` against `--` returns true and adds one gap to
     `Inside[1]`.
   - `TestLearnSkipsOtherElements`: `...` against `-.-` returns false and
     leaves the rhythm unchanged.
   - `TestSpreadClipsAFarGap` and
     `TestLearnFromGapsMeasuredTogetherKeepsCharEndInBounds`: gaps of
     1 µs move a class no further than its edge, and twenty of them leave
     a rhythm that validates with `CharEnd(Dah)` under 3 dits.
   - `TestLearnKeepsTheDahRatioAboveOne`: thirty items with a dah ratio of
     0.88 teach their gaps and leave `Dah` at 3.
   - `TestRhythmLearnsEachRhythm`: for each generated rhythm, 100 sessions
     (seeds 0 to 99) of 30 single letters then 50 words from the list,
     starting from `Textbook()` and a 60 ms dit, learning after each
     answer as the drill does. Words 6 to 50 misread at most 1% for every
     rhythm but sloppy, at most 3% for sloppy; words 1 to 5 at most 10%,
     and 15% for sloppy.
   - `TestRhythmFollowsTheLearner`: 50 words of beginner 10, then 50 of
     textbook 20: at most 1% of the last 25 words misread, and
     `Between[0].Mean` ends nearer textbook 20's than beginner 10's.
   - `TestItemReader`: marks, a held mark left out, `Add`, `Reset`, and an
     Up with no Down.
   - `TestFollow`.

### Step 8.2.2: Keyed items score in the drill package

1. `const Unreadable = utf8.RuneError`, the rune a keyed pattern with no
   character stands for.
2. `func KeyedText(patterns []string) []rune`: each pattern's character
   through `code.Decode`, or `Unreadable`.
3. `func (s *Session) AnswerKeyed(patterns []string) (ItemResult, bool)`
   scores `KeyedText(patterns)` as `AnswerItem` scores typed text, with no
   length limit. `AnswerItem` and `AnswerKeyed` share `answerRunes`.
4. `Record` gains `Rhythms map[keyer.Kind]keyer.Rhythm`, saved under the
   JSON key `rhythms` and left out when empty. `Validate` checks each key
   with `keyer.ParseKind` and each rhythm with `Rhythm.Validate`.
5. Tests: `TestKeyedText`, `TestAnswerKeyedScoresAWord`,
   `TestAnswerKeyedUnreadablePattern` (an unknown pattern scores its sent
   character wrong), `TestAnswerKeyedGroupCountsEachCharacter`,
   `TestRecordValidateRhythms`, and in `internal/store`
   `TestStoreKeepsRhythms`, a save and load round trip.

### Step 8.2.3: The character drill learns the rhythm

1. `func (d *Decoder) SetCharGaps(afterDit, afterDah float64)`: the
   deadline after a mark of element e is the gap for e, in dits.
   `NewDecoder` sets both to its `charGap`. Test:
   `TestDecoderCharGapsByElement`.
2. `newDrill` passes the `send` character record,
   `cfg.Progress.Record(drill.Course{Kind: drill.Send, Material:
   drill.Characters}, koch.LCWO)`, to `newKeyState` for every Send
   material.
3. `keyState` gains `rhythm keyer.Rhythm`: the record's `Rhythms[kind]`, or
   `keyer.Textbook()` when it has none. `newKeyState` sets the decoder's
   character gaps to `rhythm.LoneCharEnd(keyer.Dit)` and
   `rhythm.LoneCharEnd(keyer.Dah)`, which `keyer` gives as `CharEnd` with
   a floor of `keyer.StandardCharGap` (3). `sendCharGap` goes. Tests:
   `TestLoneCharEnd`, and `TestLoneCharactersReadNoWorseThanTheStandardGap`
   (Measured).
4. `keyed`: after `AnswerPattern`, `rhythm.Learn(keyer.Read(c.Marks, c.Dit,
   rhythm), []string{prompt pattern})`. When it learns, the drill stores
   the rhythm in `record.Rhythms[kind]` and sets the decoder's character
   gaps again. `StraightDit` keeps its current update.
5. Tests, `internal/tui/send_test.go`. `keyStraightAt` waits until the
   decoder's deadline in place of `sendCharGap + 1` dits.
   - `TestSendCharactersLearnTheRhythm`: a right straight-key answer adds
     its gaps to the `send` record's `Rhythms[straight]`; a wrong one adds
     none.
   - `TestSendCharactersEndAtTheLearnedGap`: with a rhythm whose
     `CharEnd(Dah)` is 4 dits, a 3.5-dit gap after a dah keeps the
     character open.
   - `TestSendCharactersWaitTheStandardGap`: with no rhythm saved, the
     first deadline falls 3 dits after the last mark, past
     `Textbook().CharEnd`.

### Step 8.2.4: The Send items drill

1. `menuItems`: Send's materials become Characters, Groups
   (`"see five characters, key them"`) and Words (`"see a word, key it"`).
2. `keyState` gains `reader *keyer.ItemReader`, set for a Sequence material,
   and `dit time.Duration`, the dit the drill reads items against: the
   straight key's `StraightDit`, or the speed's dit when it has none, and
   the speed's dit for a paddle. A Sequence drill has no decoder;
   `keyDown`, `keyUp`, `element` and `resetKeys` branch on `reader`.
3. Keying: a straight key's press and release go to `reader.Down` and
   `reader.Up`; a paddle element goes to `reader.Add(keyer.Mark{Element:
   e, Start: now, Length: mark})`. After each, `checkItem` schedules
   `itemCheckMsg{token, n}` at `keyer.Read(...).Done(rhythm)`, with n the
   marks read.
4. `itemCheckMsg`: when its token is current, the phase is the prompt, no
   key is held, and the reader still holds n marks, the drill reads the
   item and submits it when `drill.KeyedText(patterns)` equals the item's
   characters. A paddle release with no key left down schedules a check as
   well, since a check that came while the paddle was held submitted
   nothing.
5. Enter during a Send sequence's prompt phase submits what the reader
   holds, leaving out a mark still held; with no mark it does nothing.
   `key` routes Enter there before `keyDown`. Enter is reserved, so no
   binding holds it.
6. Submitting: `AnswerKeyed(k.Patterns())`, then `rhythm.Learn(k, the
   item's patterns)`. When it learns, the drill stores the rhythm in
   `record.Rhythms[kind]`, and for the straight key sets `dit` to
   `keyer.Follow(dit, k.Dit)` and stores it in `record.StraightDit`. Then
   it saves. A miss plays the item after `compareGap`. The feedback then
   waits for Enter (step 8.2.6).
7. Prompt panel: the item spaced out, under it the marks so far as dots and
   dashes with a space between the characters `Read` finds, then `key the
   word shown` or `key the group shown`.
8. Feedback panel: `itemPanel` with a `keyed` row in place of `typed`, `#`
   for `Unreadable`, and the verdict `keyed right` or `missed` for Words,
   `N of 5 right` for Groups. The straight key adds two timing lines in
   the layout of the character panel's, such as `11 WPM   dah/dit 3.1`
   over `inside 1.2   between 6.7 dits`, leaving out a part the item
   lacks. In `panel`'s feedback phase the Sequence branch comes before the
   Send branch, so `sendPanel` stays the Send characters panel.
9. Results: Send reads `keyed` where Listen reads `copied`: `2 words, 1
   keyed right (50%)` and `3 groups, 1 keyed without an error`.
10. Help reads the key help, then `Enter done   Esc pause`.
11. `nextItem` resets the keys when the drill has them, as `next` does, and
    `pause` clears the reader through `resetKeys`.
12. Tests, `internal/tui/send_items_test.go`. `tick` is a package variable
    the harness replaces to record each timer the drill sets, with when it
    falls due. Harness helpers: `keyItem(text, dit, between)`, which keys
    text on the straight key at exact timing with `between` dits from one
    character to the next, `keyPattern(pattern, dit)`, and `endItem`, which
    checks that the drill's last item check falls at `Done` and delivers
    it then:
    - `TestSendWordsRightEndsOnItsOwn`: a word keyed at textbook timing
      submits once the harness passes `Done`: one true in the send:words
      window and nothing in the send window.
    - `TestSendWordsMissWaitsForEnter`: a wrong word stays open past `Done`;
      Enter submits it, shows `missed`, and plays the word.
    - `TestSendWordsEnterWithNothingKeyedWaits`.
    - `TestSendWordsEnterLeavesOutAHeldMark`.
    - `TestSendWordsUnreadableShowsHash`.
    - `TestSendWordsLearnTheRhythm`: a right word keyed with 6-dit gaps
      between letters moves `Between` on the `send` record's
      `Rhythms[straight]`; the send:words record holds no rhythm.
    - `TestSendWordsReadTheLearnedRhythm`: a saved rhythm with wide gaps
      inside characters reads a word that the textbook rhythm would split.
    - `TestSendGroupsCountEachCharacter`.
    - `TestSendWordsWithAPaddle`: iambic B keys the word drawn, one tap
      per element, and learns its own rhythm.
    - `TestSendWordsWithATapPaddleAndNoReleases`: the word ends on its own
      with no key releases.
    - `TestSendWordsLockBelowLevel8`.
    - `TestSendWordsPauseClearsTheItem`.
    - `TestSendWordsKeyingOnCancelsTheCheck` and
      `TestSendWordsCheckFromBeforeTheLastMarkWaits`: a check scheduled
      before a key held or a later mark submits nothing.
    - `TestSendWordsEachItemStartsEmpty`.
    - `TestSendWordsSessionRunsToResults`: `Send · Words session`, `2 words,
      1 keyed right (50%)`.
    - `TestItemTimingLeavesOutWhatTheItemLacks`.
    - `TestSendWordsTapPaddleHeldPastTheCheck`: a check that falls while
      the last key is held submits nothing; the release checks again.
    - `TestSendWordsCheckFromBeforeAPauseWaits`: after a pause and the word
      keyed again, the check scheduled before the pause submits nothing.
    - `TestSendWordsMoveTheSavedDit`: a word keyed at 100 ms dits moves
      `StraightDit` from 60 ms to `Follow(60 ms, 100 ms)`.
    - `TestSendWordsEndTheSessionMidItem`.

### Step 8.2.5: Documentation

- README: Send's rows; a `### Sending groups and words` section (keying a
  whole item, a right item ending on its own, Enter for the rest, the marks
  shown while keying); a paragraph on how the decoder learns each keyer's
  rhythm from answers whose elements match the prompt's and keeps it per
  keyer; which resets forget it. Grep the
  README for the character drill's fixed 3-dit gap and replace it with the
  learned end and its 3-dit floor.
- PLAN.md: slice 8.2's result; `docs/plans/milestone-8.md`: status.

### Step 8.2.6: Feedback waits for Enter

A Send item's feedback carries more than a character's: the keyed row, the
verdict and two timing lines. A one-second hold is too short to read it, so
a Send sequence's feedback stays up until the learner presses Enter. Send
characters, and the Listen and Read drills, keep advancing on their own: a
character drill is many quick repeats, and Enter after each one would double
the presses. Step 8.3.5 makes Listen callsigns wait as well.

1. `drill.go`: `const enterGuard = 500 * time.Millisecond`. Enter does
   nothing for that long after a Send item's feedback appears, so an Enter
   pressed to finish an item that just ended on its own does not skip the
   feedback.
2. `drillScreen` gains `shown time.Time`, set in `submitKeyed` to when the
   feedback appeared.
3. `submitKeyed` schedules no `nextMsg`. A miss plays the item after
   `compareGap`, as before, and the command it returns is nil.
4. `key`: in `phaseFeedback`, Enter in a Send sequence at least `enterGuard`
   after `shown` stops the sound, when there is one, so the replay of a miss
   ends, and calls `next`. Enter in Get ready or an introduction does
   nothing. Esc still pauses, and resuming moves on to the next item as
   before. The results screen ignores key repeats, since an Enter now opens
   it and the same Enter held would close it.
5. `help`: a Send sequence's feedback reads `Enter next   Esc pause`.
6. `itemPanel`, Send only: under the verdict, one line per wrong column from
   `wrongPatterns(pairs []drill.Pair, keyed []string) []string`, at most
   `maxWrongLines = 2`: the panel holds eight lines, and a straight-key miss
   fills six with the two rows, the blank, the verdict and two timing lines.
   The lines are padded to one width, so the panel centers them as a block.
   `keyed` holds the read patterns in order, one per pair with a typed
   character. The lines read `K -.-   keyed .-.` for a wrong character,
   `K -.-   keyed nothing` for a character left out, and `extra   keyed .-.`
   for one keyed in excess. An unreadable pattern shows as keyed. The lines
   tell a learner whether they keyed a character wrong or the drill read a
   dah of theirs as a dit.
7. Tests, `internal/tui/send_items_test.go`, with a harness helper
   `nextItem` that moves the clock `enterGuard` on and presses Enter. The
   tests that stepped past a Send item's feedback with `advance` use it.
   - `TestSendWordsFeedbackWaitsForEnter`: the right word's end returns
     no command, the help reads `Enter next   Esc pause`, Enter before
     `enterGuard` passes does nothing, and Enter after it shows the next
     word. `TestSendWordsMissWaitsForEnter` checks that the Enter that
     submits a miss returns no command.
   - `TestSendWordsEnterEndsTheReplay`: Enter after a miss stops the sound.
   - `TestSendWordsMissShowsThePatterns`: a word keyed with its first
     letter wrong shows that letter's line.
   - `TestSendWordsMissKeepsThePanelHeight`: a miss with more wrong
     columns than `maxWrongLines` keeps the screen's row count.
   - `TestWrongPatterns`: a wrong character, one left out, one in excess,
     an unreadable pattern, a right item with no lines, five wrong columns
     cut to two, and lines of one width.
   - `TestSendGroupsEnterLeavesTheIntroAlone`: Enter in Get ready and in an
     introduction does nothing.
   - `TestSendWordsWithoutSound`: a miss and Enter with no audio output.
   - `TestSendCharactersMoveOnWithoutEnter`: a character's feedback
     schedules the next character, and Enter does not cut it short.
   - `TestSendWordsSessionRunsToResults`: a repeat of the Enter that opened
     the results leaves them up.
8. README, `### Sending groups and words`: the wrong characters' lines,
   and the feedback waiting for Enter.

### Done when

`make ci` passes, and by hand in kitty on the straight key: a Send words
session runs from the menu to its results, right words end on their own, a
deliberate miss waits for Enter, each word's feedback stays up until Enter,
a miss shows the wrong characters' dots and dashes, and Send characters
still end each character without splitting it.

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
   // spells a prefix, or len(order) when no level does. order holds only
   // runes Uses accepts.
   func (CallsignGen) Start(order string) int

   // Draw returns a callsign spelled only with chars, holding favor when
   // chars hold it. It returns "" when chars hold no digit or spell no
   // prefix.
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
      digits are the digits in chars. With no usable prefix, or no usable
      digit, return "". A favor that chars do not hold counts as no favor.
   2. Choose a prefix uniformly.
   3. The digit is favor when favor is a digit, otherwise uniform.
   4. The suffix length is uniform in {2, 3} after a one-letter prefix or
      when favor is Q, and in {1, 2, 3} otherwise.
   5. Each suffix letter is uniform over the letters in chars; the first is
      never Q, so no suffix reads as a Q-code.
   6. When favor is a letter, it replaces the letter at a uniform position
      of the suffix, never the first when favor is Q.
   7. When chars hold `/`, append `/P` or `/M` when favor is `/`, and with
      chance 1 in 10 otherwise, choosing uniformly between the two whose
      letter chars hold. With neither letter in chars, append nothing. In a
      course both are always there: M and P come before `/`.

4. Tests, `internal/content/callsigns_test.go`:
   - `TestCallsignsMatchTheirFormat`: 10,000 draws at every level from 21 to
     37 of the callsign order match prefix, digit, one to three letters and
     an optional `/P` or `/M`, with the prefix in the table and the suffix
     length rule held.
   - `TestCallsignsUses`.
   - `TestCallsignsUseOnlyChars`, with a favor chars do not hold,
     `TestCallsignsHoldFavor` (a digit, a letter, Q, and `/`),
     `TestCallsignSuffixNeverStartsWithQ`.
   - `TestCallsignsPortableOnlyNowAndThen`: about one draw in ten ends in
     `/P` or `/M`.
   - `TestCallsignsStart`: 21 over the callsign order, 2 over `5K` and 3
     over `5QK`, where the prefix sets the level, and `len(order)` over an
     order with no digit.
   - `TestCallsignsVary`: 5,000 draws over the whole order bring up every
     prefix, every digit, suffixes of one, two and three letters after a
     two-letter prefix, and both `/P` and `/M`.
   - `TestCallsignsWithNoDigit` and `TestCallsignsWithNoPrefix`: "".
   - `TestCallsignsPortableNeedsItsLetter`: with `/` and P but no M in
     chars, every portable callsign ends in `/P`.

5. Extend the package comment in `words.go` to name the callsign generator.

### Step 8.3.2: The Callsigns material

1. `const Callsigns Material = "callsigns"`. `source` returns
   `content.Callsigns`, so `Whole` and `Sequence` include it with no change
   of their own. `Noun` returns `callsign`. `ParseMaterial` accepts it, and
   its error reads `want characters, groups, words or callsigns`. Course
   keys (`listen:callsigns`, `send:callsigns`), `morse reset` and the
   progress file take the new material through `ParseMaterial` with no
   change of their own.
2. Tests, `internal/drill`:
   - `TestMaterialOrder`: the 37-character order.
   - `TestMaterialStartLevel`: 21.
   - `TestMaterialOpens`: 24, since 5 is the 24th character of the base
     order.
   - `TestMaterialShape`: a Callsigns row, a whole sequence with the noun
     `callsign`.
   - `TestParseMaterial`: `callsigns` parses; the unknown name it checks
     becomes `prosigns`.
   - `TestNewCourseRecord`: a callsigns record runs over the 37-character
     order from level 21.
   - `TestCallsignSessionDrawsCallsigns`: a session at level 21 of a
     callsigns course draws items in the callsign format, spelled with the
     course's characters.
3. Tests, `cmd/morse`: `savedProgress` gains a `listen:callsigns` record at
   level 21, `TestResetOneMaterial` a `listen:callsigns` case, and the
   tests that list the modes left after a reset list it too.

### Step 8.3.3: Menu and drill

1. `menuItems`: Listen and Send add Callsigns after Words (`"hear a
   callsign, type it"`, `"see a callsign, key it"`). The prompts read `type
   the callsign you hear` and `key the callsign shown`, and the header and
   results count `callsigns`, all through `Noun` with no change of their
   own. The reset rows' scopes come from `menuItems`, so Reset listen and
   Reset send progress offer Callsigns too.
2. New tests, `internal/tui/callsigns_test.go`:
   - `TestMenuLocksCallsignsBelowTheirLevel`: at Listen level 23 the row
     reads `opens at Listen level 24`, and starting it shows `Callsigns open
     when Listen characters reach level 24.` and creates no record.
   - `TestListenCallsignsRun`: the callsign plays as one word, the typing
     panel shows no slots, and the right copy counts one right answer in
     `listen:callsigns` and nothing in `listen`.
   - `TestSendCallsignsRun`: the callsign keyed at textbook timing on the
     straight key ends on its own, counts one right answer in
     `send:callsigns`, and teaches the rhythm on the `send` record.
3. Tests that change, since left and right now wrap through Callsigns:
   `TestMenuCyclesAndSavesListenMaterial` (right from Words reaches
   Callsigns, then wraps to Characters) and
   `TestSettingsResetOneListenMaterial` (left from All lands on Callsigns).

### Step 8.3.4: Documentation

- README: a `### Callsigns` section after `### Words`: the format, the
  countries the prefixes come from, the course starting at level 21 and
  opening at character level 24, the scoring of a whole callsign, and the
  sentence `morse makes up callsigns in real formats; any match with a
  station's callsign is coincidental.` Then add callsigns to every passage
  that lists the materials: the opening paragraph (which today names only
  copying by ear), How it teaches, the drills table's Listen and Send rows,
  the menu's materials, the course paragraph, the skipped introductions, the
  session summary, the Send rhythm resets, `### Sending groups and words` (its
  heading and text take callsigns), the Farnsworth row, the reset rows, and
  `morse reset`'s materials. Grep the README for `word` to find them.
- PLAN.md: milestone 8's result; `docs/plans/milestone-8.md`: status done.

### Step 8.3.5: Listen callsign feedback waits for Enter

A callsign carries no sense to check a copy against, so a learner reads the
sent and typed rows letter by letter, and the pause after correct is too
short for that. Listen callsigns' feedback waits for Enter, as a Send item's
does (step 8.2.6). Listen groups and words keep advancing on their own.

1. `waitsForEnter` also holds for Listen with the Callsigns material.
2. `submitItem`: when the feedback waits, it sets `shown` and returns no
   command, after playing a miss again as before.
3. `enterGuard` moves from `send.go` to `drill.go`, beside the drill's
   other timings, and also keeps an Enter pressed twice to submit a copy
   from skipping the feedback.
4. Tests, `internal/tui/callsigns_test.go`:
   - `TestListenCallsignsFeedbackWaitsForEnter`: the submit returns no
     command, the help reads `Enter next   Esc pause`, Enter before
     `enterGuard` passes does nothing, and Enter after it plays the next
     callsign.
   - `TestListenCallsignsMissWaitsForEnter`: the submit of a miss returns
     no command and plays the callsign again, and Enter moves on.
   - `TestListenCallsignsSessionRunsToResults`: Esc on the waiting
     feedback pauses, resuming moves on to the next callsign, and Enter on
     the last feedback opens the results.
   - `TestListenWordsMoveOnWithoutEnter`: a word's feedback schedules the
     next word, and Enter does not cut it short.
5. README: `### Callsigns` says the result waits for Enter, and the Pause
   after correct row applies to drills that move on by themselves.

### Done when

`make ci` passes, and Listen and Send callsign sessions run by hand at
character level 24, from a copy of the progress file with both character
courses raised to 24, with each callsign's result up until Enter.

## Do not

- Count a word, callsign or keyed item toward any course but its own.
- Add materials to Read or Flash.
- Add prosigns, Q-codes, abbreviations (milestone 10) or phrases (milestone
  11).
- Store a straight key dit or a rhythm on any record but `send`.
- Set a threshold from one learner's keying, or fix one in dits where the
  learner's rhythm can set it: every gap threshold comes from the learner's
  rhythm (D15). The standard 3-dit gap stays only as the floor under a lone
  character's end, in the learner's own dits.
- Commit a learner's `morse keytest` recording, or set a constant from one.
- Learn from an answer whose keyed elements differ from the target's.
- End an item on silence unless it reads as the item shown.
- Share a rhythm between keyers.
- Show a slot per character while a word or callsign is typed.
- Fetch the word list at build or run time, or embed `exclude.txt`.
- Use a database of real callsigns.
- Change the progress file's format version: the new course keys load in
  the current format.
