# Milestone 9: Your callsigns

Status: done. Slices 9.1 and 9.2 ran by hand and passed.

Milestone 9 lets a learner drill the callsigns they will send and hear most:
their own and those of the stations they work often. The learner enters the
callsigns on the settings screen, and Listen and Send offer them as a
material, My calls, outside the Koch progression: open from the first day,
with no levels to unlock.

The milestone runs as two slices, each ending in a run by hand before the
next starts:

| slice | adds | needs |
|---|---|---|
| 9.1 | the callsign rules, the settings fields, the callsign editor | nothing |
| 9.2 | the My calls material in Listen and Send | 9.1 |

Each step below is one commit on `main` that builds and passes `make ci`.
Prosigns, Q-codes and abbreviations move to milestone 10, and QSO phrases
to milestone 11.

## Decisions

**D1. My calls is a material on the Listen and Send rows, outside the Koch
progression.** Left and right reach it after Callsigns. It is open from the
first day, whatever the character level. Its course never unlocks a
character, and its drill and menu show no level. Every character the
learner's callsigns use is open from the start. Read and Flash do not offer
it. Files and `morse reset` name it `mycalls`, as in `listen:mycalls`.

**D2. The learner's own callsign is a setting of its own.** Contacts form a
list beside it. When the list holds contacts, each draw returns the own
callsign with chance `OwnShare` = 0.4, which makes it about one prompt in
three over a session (M1). With no contacts, every prompt is the own
callsign; with no own callsign, every prompt is a contact. A separate field
also lets milestone 11's phrases use the own callsign, as in `CQ CQ DE`
followed by it.

**D3. A contact draw follows the session's character weights.** The session
draws a favored character by its weights, as it does for words and
generated callsigns, and the draw picks uniformly among the contacts holding
it, or among all contacts when none does. A weak character then comes up in
more prompts. The own callsign's draw ignores the favored character, so its
share stays fixed.

**D4. The callsigns live in `settings.json`.** They are the learner's
configuration, entered by hand, which a progress reset leaves alone. The
file gains two optional fields, `callsign` and `contacts`. A file without
them loads as before, so `SettingsVersion` stays 1.

**D5. A My calls course keeps a record in `progress.json`.** The record sits
under `listen:mycalls` or `send:mycalls` and holds the character statistics
the weights read and the last 50 answers, which the menu shows. Each session
first sets the record's order to the characters the learner's callsigns use,
in course order, all unlocked, and keeps its recent answers. Editing the list
then never leaves the file invalid and never clears the accuracy window. A new
record starts over the whole base order with every character unlocked
(`StartLevel` returns the order's length) until its first session narrows it.

**D6. A callsign is one answer, right only when copied or keyed exactly.**
Each character still counts toward its own accuracy in the My calls record,
as in the Callsigns course. A My calls answer counts toward no other course.

**D7. Each character comes in just before the first callsign that uses it.**
Before playing a callsign, the session introduces each of its characters
that neither this record nor the skill's character record has answers for,
and that this session has not introduced already. Then it plays the
callsign. Introducing every character at the start would queue about 25
introductions before the first callsign for a learner at level 2 with ten
contacts; just in time, the first callsign brings about 4.5 (M2).

**D8. No newest-character bonus.** The weights double the newest
character's while its accuracy trails the others'. In a My calls order the
last character is just the latest in course order, so the session passes no
newest character for My calls.

**D9. Feedback waits for Enter in Listen as in Send,** as it does for
generated callsigns (step 8.3.5). A learner checks a callsign letter by
letter.

**D10. The callsign rules.** A callsign holds only A to Z, 0 to 9 and `/`,
at least one letter and one digit, and at most `MaxCallsign` = 16
characters. A `/` stands between two other characters: never first, never
last, never doubled. Saving turns letters into capitals, and the file holds
capitals only. Contacts are unique, none equals the own callsign,
and the list holds at most `MaxContacts` = 100. Sixteen matches
`drill.MaxTyped`, the longest typed answer, and a 16-character callsign's
sent and typed rows fill 37 of the drill panel's 38 columns (M3).

**D11. Input is an editor screen with two fields.** A Callsigns row on the
settings screen opens it with Enter. One field holds the own callsign; the
other holds the contacts, one per line, with spaces and commas also
separating them. Tab moves between the fields. Esc checks both, saves them
and returns to the settings screen; a callsign that fails the rules keeps
the editor open with the error. A failed write of the file leaves the
editor too, with the error on the settings screen, and the callsigns take
effect for the run. No flag or subcommand sets the callsigns.

**D12. The fields are Charm's `textinput` and `textarea`** from
`charm.land/bubbles/v2`, the component library for Bubble Tea. They bring
the cursor, editing within the line, scrolling and paste, so the editor adds
only the Tab, the Esc and the check on saving. The two packages link
`github.com/atotto/clipboard`, whose paste and copy keys run `xclip`,
`xsel` or `wl-paste` on Linux. The editor turns those keys off, and the
terminal's own paste works without them. `make licenses` collects the new
modules' licenses with no change.

**D13. My calls plays only the learner's callsigns.** It mixes in no
generated look-alikes; the Callsigns material drills unfamiliar callsigns.

## Measured

**M1. The own callsign's share of prompts.** A model of D2 and the session's
rule against repeats: each draw returns the own callsign with chance p and
otherwise a uniform contact, and the session draws up to three times to
differ from the last item. Source: a Python simulation of 200,000 items for
each cell, kept outside the repository. "rep" is the share of items that
repeat the one before.

| p | 1 contact | 2 contacts | 5 contacts | 10 contacts | 20 contacts |
|---|---|---|---|---|---|
| 1/3 | own 42%, rep 18.6% | own 33%, rep 3.7% | own 28%, rep 1.3% | own 27%, rep 1.1% | own 26%, rep 1.0% |
| 0.4 | own 46%, rep 14.7% | own 37%, rep 4.1% | own 33%, rep 2.2% | own 31%, rep 2.1% | own 31%, rep 2.0% |
| 0.5 | own 50%, rep 12.5% | own 43%, rep 6.3% | own 39%, rep 4.9% | own 38%, rep 4.7% | own 37%, rep 4.6% |

At p = 0.4 the own callsign takes 31% to 37% of prompts with two to twenty
contacts. The model leaves out D3's character weights (P1).

**M2. Introductions a list brings.** The callsign generator stood in for a
learner's list: 2,000 lists of each size, drawn over every character, with
the learner's character course at level 2 (K and M answered). Source: a
throwaway test in `internal/content`, run once and deleted.

| callsigns | characters beyond K and M | in the first callsign | mean length |
|---|---|---|---|
| 1 | 4.5 | 4.5 | 5.1 |
| 3 | 11.6 | 4.5 | 5.2 |
| 5 | 17.0 | 4.5 | 5.2 |
| 10 | 25.2 | 4.5 | 5.2 |
| 20 | 31.9 | 4.5 | 5.2 |

Listen plays each introduction three times (`introRepeats`), so 25
introductions up front would come to 75 plays before the first callsign.

**M3. The drill panel's width.** `panelStyle` renders 38 characters on one
line and wraps the 39th: a width of 44 less the border and two columns of
padding each side. Source: a throwaway test in `internal/tui`, run once and
deleted. A feedback row of n characters takes
`6 + 2n - 1` columns, 37 for 16. The keyed-patterns line of a Send item
wraps past about seven characters, as it already does for long words.

**M4. Screen heights.** The settings screen draws 21 lines today: title,
blank, ten setting rows, a blank, four reset rows, a blank, the status line,
a blank and the help line (`settingsScreen.view`). The Callsigns row and the
blank before it bring that to 23. The editor draws 20 lines with a contacts
field ten lines tall (step 9.1.3). Both fit a 24-line terminal.

## Predictions

**P1. With D3's weights, the own callsign still takes 28% to 40% of a
session's prompts** with five contacts. Settled: `TestCallsSessionOwnShare`
measures 32.6% with every answer right and 33.2% with one contact always
missed, over 5,000 callsigns each from the drill tests' seed.

## Slice 9.1: Enter your callsigns

**Goal:** the settings screen opens an editor that sets the learner's own
callsign and their contacts', checks them, and saves them to
`settings.json`.

### Step 9.1.1: The callsign rules

1. `internal/content/calls.go`:

   ```go
   // MaxCallsign is the longest callsign a learner can enter. It equals
   // drill.MaxTyped, the longest answer a drill takes.
   const MaxCallsign = 16

   // ParseCallsign returns s with surrounding spaces removed and its
   // letters in capitals, or an error when the result is not a callsign:
   // empty, longer than MaxCallsign, holding a character other than a
   // letter, a digit or /, missing a letter or a digit, or with a / first,
   // last or beside another /.
   func ParseCallsign(s string) (string, error)
   ```

   The errors read, for the input after trimming and capitals:
   - `callsign is empty`
   - `K2ABCDEFGHIJKLMNO has 17 characters, at most 16 fit`
   - `W1-XYZ: "-" is not a letter, a digit or /`
   - `ABCDE has no digit`, `12345 has no letter`
   - `W1XYZ/: a / needs a letter or digit on each side`

   They are plain `errors.New` and `fmt.Errorf` values; no caller tells
   them apart.

2. Tests, `internal/content/calls_test.go`:
   - `TestParseCallsign`: `" w1xyz "` reads `W1XYZ`; `VE3/W1XYZ/P`, `9A5XQ`
     and a 16-character callsign parse unchanged.
   - `TestParseCallsignRejects`: each error above, and `W1 XYZ` (an inner
     space), `/W1XYZ` and `W1//P`.
   - `TestMaxCallsignFitsTheAnswer` in `internal/drill`:
     `content.MaxCallsign <= MaxTyped`.

### Step 9.1.2: The settings fields

1. `internal/store/settings.go`:

   ```go
   // MaxContacts is the most contacts the settings hold.
   const MaxContacts = 100
   ```

   `Settings` gains, after `Materials`:

   ```go
   // Callsign is the learner's own callsign, or "" for none.
   Callsign string `json:"callsign,omitempty"`
   // Contacts holds the callsigns of stations the learner works often.
   Contacts []string `json:"contacts,omitempty"`
   ```

   `DefaultSettings` leaves both empty. `Settings` holds a slice from now
   on, so it is no longer comparable with `==`; no code compares it today.

2. `Validate` checks, after the bindings:
   - a non-empty `Callsign` and every contact parse with
     `content.ParseCallsign` and equal the parsed form. Errors read
     `callsign: W1/: a / needs a letter or digit on each side` and
     `contact "k2abc": write it as K2ABC`;
   - `101 contacts, want at most 100`;
   - `contact K2ABC appears twice`;
   - `contact W1XYZ is your own callsign`.

3. `internal/tui/settings.go`: the body of `settingsScreen.change` moves to

   ```go
   // change applies edit to the settings in effect, carries the settings it
   // changed into the saved ones, and saves them. It returns a notice for
   // the screen, or "" when the change saved. A tone or volume change plays
   // a sample of the new tone.
   func (c *Config) change(edit func(*store.Settings)) string
   ```

   `settingsScreen.change` sets its notice from it. `carry` copies
   `Callsign` when it differs, and `Contacts` when `slices.Equal` says it
   differs, as `slices.Clone(after.Contacts)`.

4. Tests:
   - `internal/store`: `TestSettingsValidateCallsigns` checks each error in
     item 2, and `TestSettingsValidateAcceptsCallsigns` a full list;
     `TestSettingsRoundTrip` sets a callsign and two contacts;
     `TestLoadSettingsRejectsBadFiles` refuses a contact in small letters;
     `TestLoadSettingsFillsMissingFields` checks a file without them loads
     with none.
   - `internal/tui`: `TestCarryCopiesCallsigns`: with a flag's speed in
     effect, a change of contacts saves the contacts and keeps the file's
     speed.

### Step 9.1.3: The callsign editor

1. `go get charm.land/bubbles/v2@latest`, then `go mod tidy`.

2. `internal/tui/calls.go`:

   ```go
   // callsScreen edits the learner's own callsign and their contacts'
   // callsigns, one contact per line.
   type callsScreen struct {
       cfg      *Config
       own      textinput.Model
       contacts textarea.Model
       notice   string
   }

   func newCalls(cfg *Config) *callsScreen
   ```

   `newCalls` fills `own` with `Settings.Callsign`, and `contacts` with
   `Settings.Contacts` joined by newlines, ten lines tall, its `MaxHeight`
   set to `store.MaxContacts`. `own` takes no `CharLimit`: the limit would
   cut a pasted callsign short without a word, and `ParseCallsign` reports
   the length. `SetWidth(40)` follows `MaxHeight`, since it sizes the line
   numbers from it. `init` focuses `own` and asks for the terminal's
   background color (`tea.RequestBackgroundColor`); the reply sets both
   fields' light or dark default styles. Every other field keeps the
   components' defaults.

3. `update`:
   - Tab or Shift+Tab blurs the focused field, focuses the other and returns
     its focus command. A held Tab or Esc acts once.
   - Esc saves. The own callsign, trimmed, goes through
     `content.ParseCallsign` unless empty. The contacts split with
     `strings.FieldsFunc` on spaces, newlines and commas, and each goes
     through `ParseCallsign`. The first error becomes the notice and the
     editor stays. Otherwise `Config.change` sets both fields. When the
     change does not take effect, its notice, such as `contact K2ABC
     appears twice`, keeps the editor open. When it does, the settings
     screen opens with the Callsigns row selected and any notice from the
     save. `Config.change` returns `(notice string, applied bool)` for this.
   - Every other message goes to the focused field's `Update`.

4. The view:

   ```
   Callsigns

   Your callsign
   > W1XYZ

   Contacts, one per line
   ┃    1 K2ABC
   ┃    2 N3DEF
     ... ten lines in all ...

   status line

   Tab other field   Esc save and return
   ```

   The status line shows the notice, or `Letters, digits and /. Esc checks
   and saves both.`

5. `internal/tui/settings.go`: `settingRow` gains
   `open func(*Config) screen`. A row `{label: "Callsigns", value:
   callsValue, open: ..., gap: true}` follows Dah paddle. Enter or Space on
   it returns the editor. `callsValue` reads `none`, `W1XYZ`, `W1XYZ and 1
   contact`, `W1XYZ and 4 contacts` or `3 contacts`. The row's hint reads
   `Enter edits your callsign and your contacts'.`, and the help line
   becomes `up/down select   left/right change   Enter rebind, edit or
   reset   Esc menu`.

6. Tests, `internal/tui/calls_test.go`:
   - `TestSettingsOpensTheCallsignEditor`, on Enter and on Space, with the
     row's hint, the help line and the editor's status line, and
     `TestCallsignsValue` for each form of `callsValue`.
   - `TestCallsEditorFitsTheScreen`: 20 lines, and a 34-character contacts
     line wraps whole.
   - `TestCallsEditorFollowsTheBackground`: a light background gives both
     fields the light styles.
   - `TestCallsEditorShowsTheSavedCallsigns`: the own callsign in its
     field, the contacts one per line.
   - `TestCallsEditorSaves`: `w1xyz`, Tab, `k2abc`, Enter, `n3def`, Esc
     sets `W1XYZ` and `K2ABC N3DEF` in effect and in the saved file, and
     returns to the settings screen on the Callsigns row.
   - `TestCallsEditorTabSwitchesFields`: Tab and Shift+Tab move the focus;
     a release and a held Tab do not.
   - `TestCallsEditorTakesPastes`: a pasted 16-character callsign with a
     space before it, and contacts pasted with CRLF line ends.
   - `TestCallsEditorTakesAHundredContacts`, one per line.
   - `TestCallsEditorHeldEscLeavesOnce`: a held Esc leaves the editor and
     stops on the settings screen; `TestMenuIgnoresHeldQuitKeys`.
   - `TestCallsEditorSplitsContacts`: `k2abc, n3def  ve3ghi` saves three.
   - `TestCallsEditorClears`: emptied fields, and an own callsign of
     spaces, save no callsigns.
   - `TestCallsEditorRejects`: `W1/` and a 17-character callsign show the
     `ParseCallsign` error, a duplicate shows `contact K2ABC appears twice`,
     and the own callsign among the contacts shows `contact W1XYZ is your
     own callsign`. Each keeps the editor open and leaves the settings
     alone.
   - `TestCallsEditorSaveError`: a failing `SaveSettings` returns to the
     settings screen with `settings not saved: ...`, and the callsign takes
     effect; `TestChangeAppliesBeforeAToneError`.
7. `make licenses` lists `charm.land/bubbles/v2` and
   `github.com/atotto/clipboard` for every platform.

### Step 9.1.4: Documentation

- README, `## Settings`: a row `Callsigns | none | your callsign and the
  callsigns of stations you work often; Enter opens the editor`, and a
  paragraph on the editor's keys and the callsign rules.
- PLAN.md, `## Settings and progress`: `settings.json` holds the callsigns.

### Done when

`make ci` passes, and by hand: the settings screen opens the editor, which
sets an own callsign, adds, edits and removes contacts, refuses a bad
callsign and a duplicate with a message, takes a callsign pasted in the
terminal, and keeps them after quitting and starting again.

## Slice 9.2: Practice your callsigns

**Goal:** Listen and Send offer My calls, which plays the learner's
callsigns, one per answer, from the first day.

### Step 9.2.1: The call list

1. `internal/content/calls.go`:

   ```go
   // CallList draws from the learner's own callsign and their contacts'.
   type CallList struct {
       Own      string
       Contacts []string
   }

   // OwnShare is the chance that a draw returns the own callsign when the
   // list also holds contacts.
   const OwnShare = 0.4

   // Empty reports whether the list holds no callsign.
   func (l CallList) Empty() bool

   // Uses reports whether r appears in a callsign on the list.
   func (l CallList) Uses(r rune) bool

   // Start returns len(order): every character is open from the start.
   func (l CallList) Start(order string) int

   // Draw returns a callsign on the list spelled only with chars: the own
   // callsign with chance OwnShare, and otherwise a contact holding favor,
   // or any contact when none holds it. With only one of the two spelled
   // with chars, it returns that one; with neither, "".
   func (l CallList) Draw(chars []rune, favor rune, rng *rand.Rand) string
   ```

2. `store.Settings` gains `func (s Settings) Calls() content.CallList`.
3. The `drill.Source` doc comment reads: `Draw returns an item spelled only
   with chars, or "" when chars spell no item. Each source's Draw says how
   it uses favor.` The Words and Callsigns docs already say.
4. Tests, `internal/content/calls_test.go`:
   - `TestCallListDrawsYourCallsignAtItsShare`: with five contacts, 10,000
     draws return the own callsign 40% of the time, within 2 points.
   - `TestCallListWithOnlyYourCallsign`, `TestCallListWithOnlyContacts`,
     `TestCallListEmpty` (`Empty`, and Draw returns "").
   - `TestCallListFavorsContactsHoldingFavor`: every contact drawn holds
     the favor when one does, and each holding it comes up;
     `TestCallListFavorNoContactHolds`: every contact comes up.
   - `TestCallListUsesOnlyChars`: a callsign chars cannot spell never comes
     up.
   - `TestCallListUses`, `TestCallListStart`, and `TestSettingsCalls` in
     `internal/store`.

### Step 9.2.2: The My calls material and session

1. `internal/drill/material.go`:
   - `MyCalls Material = "mycalls"`, documented as the learner's own
     callsigns from the settings, outside the Koch progression.
   - `ParseMaterial` accepts it; the error reads `want characters, groups,
     words, callsigns or mycalls`.
   - `Label` returns `My calls`; `Noun` returns `callsign`; `Whole` holds
     for it, so `Sequence` does too.
   - `Order(base)` returns base for it, and `StartLevel(base)` returns
     `len([]rune(base))`. `Opens` returns 0, as for any material without a
     fixed source.
2. `internal/drill/drill.go` and `item.go`:
   - `Session` gains `src Source`, set by `NewSession` from
     `material.source()`, `pending string`, the callsign waiting behind its
     introductions, and `met map[rune]bool`, the characters introduced this
     session. `NextItem` and `drawItem` use `s.src`.
   - `func (s *Session) newest() rune` returns 0 for My calls and
     `s.record.Course.Newest()` otherwise; `draw` passes it to `weights`.
   - `internal/drill/calls.go`:

     ```go
     // NewCallsSession starts a session of length answers in the My calls
     // course of kind, playing the callsigns of list. It first sets the
     // record's order to the characters of base that list uses, every one
     // unlocked, and keeps the course's recent answers. The session
     // introduces each character just before the first callsign that uses
     // it. NewCallsSession returns an error when list spells fewer than
     // koch.StartLevel characters.
     func NewCallsSession(kind Kind, list content.CallList, record *Record, base string, length int, rng *rand.Rand) (*Session, error)
     ```

     It calls `NewSession` and empties the introductions `NewSession`
     queued.
   - `NextItem`, for My calls, once the introductions run out: it returns
     `pending` when set; otherwise it draws a callsign and, when the
     callsign holds characters with no answers in this record, none in the
     record passed to `Know`, and none introduced this session, queues them
     in callsign order, marks them met, sets `pending`, and returns the
     first introduction.
3. Tests, `internal/drill`:
   - `TestParseMaterial`, `TestMaterialShape` (My calls: whole, sequence,
     noun `callsign`, label `My calls`), `TestMaterialOpens` (0),
     `TestMaterialStartLevel` (41 over `koch.Order`), `TestNewCourseRecord`.
   - `TestNewCallsSessionSetsTheCourse`: a record over the whole order with
     two recent answers ends over the list's characters in course order,
     complete, with the two answers kept.
   - `TestNewCallsSessionRefusesAnEmptyList`.
   - `TestCallsSessionIntroducesBeforeFirstUse`: own `W1XYZ`, with W
     answered in the known record: intros 1, X, Y and Z come first, then
     `W1XYZ`, and the next item brings no intro.
   - `TestCallsSessionIntroducesEachCharacterOnce`: two contacts sharing
     letters, and two sharing none; each character comes in once, and the
     introductions before a callsign all belong to it.
   - `TestCallsSessionSkipsCharactersAnEarlierSessionAnswered`, and
     `TestCallsSessionIntroducesOnceWithoutAnAnswer`: a callsign left
     unanswered brings no introduction again.
   - `TestCallsSessionCountsWholeCallsigns`: a right callsign adds one
     recent answer and one result per character to this record, and
     changes no other record.
   - `TestCallsSessionNeverUnlocks`: 50 right callsigns unlock nothing and
     leave the level.
   - `TestSessionNewest`: 0 for My calls, the course's newest otherwise.
   - `TestCallsSessionOwnShare` (P1): own and five contacts, 5,000 items;
     the own share lies between 28% and 40%. Record the figure under P1.
4. `morse reset` names a material by its label in small letters, so
   `listen:mycalls` reads `Reset listen my calls progress.`, as the
   settings screen words it. Tests, `cmd/morse`: `savedProgress` gains a
   `listen:mycalls` record over `KMW1`, `TestResetOneMaterial` a
   `listen:mycalls` case, and the tests that count the modes left count it
   (`TestResetDeclined` expects 7).

### Step 9.2.3: Menu, drill and results

1. `menuItems`: Listen and Send add My calls after Callsigns (`"hear your
   callsigns, type them"`, `"see your callsigns, key them"`). The reset
   rows' scopes come from `menuItems`, so Reset listen and Reset send
   progress offer My calls too.
2. `internal/tui/calls.go`:

   ```go
   // callsLine summarizes the learner's callsigns and the course's accuracy
   // over its recent answers, or says how to add callsigns.
   func callsLine(list content.CallList, c koch.Progress) string
   ```

   It reads `W1XYZ and 4 contacts  (last 12: 92%)`, `W1XYZ  (no answers
   yet)`, or with an empty list `add your callsign and contacts in settings
   (O)`. The menu shows it under a My calls row in place of
   `progressLine`, and the results screen in place of the course line.
3. `menu.start` refuses My calls with an empty list before any record
   exists: `Add your callsign or a contact in settings first: press O.`
   `newDrill` starts a My calls session with `NewCallsSession` over
   `koch.Order`, then calls `Know` as for any material other than
   characters.
4. The drill header leaves out `level N of M` for My calls.
   `waitsForEnter` holds for Listen with Callsigns or My calls.
5. Tests, `internal/tui/calls_test.go`:
   - `TestMenuMyCallsWithoutCallsigns`: the row reads the hint, and
     starting shows the notice and creates no record.
   - `TestMenuMyCallsProgress`: the Listen and Send rows read `callsLine`,
     each over its own course.
   - `TestListenMyCallsRun`: introductions come first, the callsign plays
     as one item, a right copy counts in `listen:mycalls` alone, the header
     shows no level, and the feedback waits for Enter.
   - `TestSendMyCallsRun`: the callsign keyed at textbook timing on the
     straight key ends on its own, counts in `send:mycalls`, and teaches
     the rhythm on the `send` record.
   - `TestMyCallsResults`: the results show `callsLine` and no level.
6. Tests that change, since left and right now wrap through My calls:
   `TestMenuCyclesAndSavesListenMaterial` and
   `TestSettingsResetOneListenMaterial`.

### Step 9.2.4: Documentation

- README: a `### Your callsigns` section after `### Callsigns`: entering
  them in the settings, the own callsign's share of prompts, My calls open
  from the first day with no levels, characters introduced before the first
  callsign that uses them, the scoring, the wait for Enter, and the menu's
  recent accuracy. Then add My calls where the README lists the materials:
  the drills table's Listen and Send rows, the menu's materials, the
  courses paragraph, the session summary, the reset rows, and `morse
  reset`'s materials (`mycalls`). Grep the README for `callsign` to find
  them.
- PLAN.md: the training model's materials, milestone 9's result and the
  status line; this plan's status: done.

### Done when

`make ci` passes, and by hand: with an own callsign and a few contacts, a
Listen and a Send My calls session run from a fresh progress file,
introducing new characters just before the callsigns that use them, with
each result up until Enter, and the menu then shows the recent accuracy.

## Do not

- Count a My calls answer toward any course but its own.
- Unlock a character, show a level, or lock My calls behind a character
  level.
- Mix generated callsigns into My calls, or offer it on Read or Flash.
- Look callsigns up online, import them from a log, or ship a list of real
  callsigns.
- Add a flag or a subcommand that sets the callsigns.
- Keep the callsigns in `progress.json`, or progress in `settings.json`.
- Change either file's format version.
- Change a `Contacts` slice in place: `Settings` values share it, so each
  edit builds a new slice.
- Use a known station's callsign in tests or documentation.
- Write a text field of our own, or give the editor keys to add, delete or
  move rows: the text area edits the list.
- Check or filter keys as the learner types; the editor checks on Esc.
