# Flash progress

Status: done. The trainer ran by hand on a progress file from v0.4.0: Flash
started at K and M beside Read at level 26, Flash groups kept their level,
and the reset rows and `morse reset` kept the two apart.

Flash keeps its own progress, apart from Read's. Reading a pattern on the
screen and recognizing a lamp's flashes are separate skills: a learner who
reads `-.-` at a glance can still miss it as three blinks of light. Each
Flash material becomes a course of its own, as each Listen, Read and Send
material already is.

## Measurements

- **Progress files from v0.4.0.** v0.4.0 runs Read and Flash under
  `drill.Read`: Flash characters answer into the `read` course and Flash
  groups into `read:groups`. Its Read row offers Characters alone, so only
  Flash plays `read:groups`.
- **What v0.4.0 does with a `flash` key.** Its `drill.ParseKind` accepts
  `listen`, `read` and `send`, and its `store.Load` refuses any key that
  does not parse: `store: PATH: drill: unknown mode "flash", want listen,
  read or send`.
- **The settings screen.** With four reset rows it renders 24 lines, the
  most `TestSettingsFitTheScreen` allows. A fifth reset row makes 25.

## Decisions

**F1. Flash is a mode of its own.** `drill.Flash` (`"flash"`) joins
Listen, Read and Send. Its courses are `flash` for characters and
`flash:groups`. The Flash row's presentation returns `drill.Flash`, so the
menu's progress lines, the drill, its intros and the results all follow
the Flash courses with no other change. Flash groups skip the intros that
Flash characters gave.

**F2. Read keeps the `read` course.** A v0.4.0 `read` course holds answers
from both drills, and nothing records which drill gave each one, so it
stays with Read. Flash characters start at K and M.

**F3. `read:groups` moves to `flash:groups` on load.** Only Flash played
it. `store.Load` checks every key the file holds, so an error names the
file's own key, and then renames `read:groups` when the file has no
`flash:groups`; a file with both keeps both as they are. The next save
writes the new key.

**F4. The format version stays 1.** v0.4.0 and earlier refuse a progress
file that holds a Flash course, with the message in Measurements. The
README says so beside the note on prosigns, Q-codes and abbreviations.

**F5. The settings screen resets Read and Flash apart.** The reset rows
read Reset listen, Reset read, Reset flash, Reset send and Reset all
progress. Reset read has one material and so no scope; Reset flash
chooses All, Characters or Groups. The blank line between Dah paddle and
Callsigns goes, which keeps the screen at 24 lines: the settings form one
group and the reset rows another.

**F6. `morse reset flash` clears Flash alone.** `flash` maps to
`drill.Flash`, and `read` names Read's course alone. `tui.Materials`
already drives the check, so `read:groups` ends with `read has no groups
course; want read:characters`. The usage text drops the sentence on shared
progress. A list that names one material and more than one course names
each course in full, `Reset read progress and flash groups progress.`, since
`read and flash groups progress` would read as two groups courses.

**F7. The menu footer drops "Read and Flash share progress".**

## Steps

1. `internal/drill`: add `Flash Kind = "flash"` after `Read`, with a
   comment: Flash blinks a character's code as light and asks for its key.
   `ParseKind` accepts it; its error reads `want listen, read, flash or
   send`. Tests: `TestParseCourse` round-trips `flash` and `flash:groups`
   and names flash in the error for an unknown mode.
2. `internal/store`: `Load` moves `read:groups` to `flash:groups` after
   its checks (F3), building both keys with `drill.Course.Key`. Tests:
   `TestLoadMovesReadGroupsToFlash` (the record arrives under
   `flash:groups` with its level and stats, `read:groups` is gone, and the
   next save writes the new key); `TestLoadKeepsBothGroupCourses` (a file
   with both loads unchanged); `TestLoadNamesTheFilesOwnKey`.
3. `internal/tui`:
   - `presentation.kind` returns `drill.Flash` for `presentFlash`.
   - `settingRows`: Reset read progress and Reset flash progress in place
     of Reset read and flash progress; Callsigns loses `gap`.
   - The menu footer drops its last clause.
   - Tests: the flash tests run on `flash` and `flash:groups`;
     `TestFlashKeepsItsOwnCourse` (Flash introduces K and M over a Read
     course at 5, and an answer in Flash moves the `flash` record and
     leaves `read` alone); `TestFlashRowShowsItsOwnCourses` (the Flash
     row's progress line for each material, beside Read's);
     `TestFlashGroupsKnowFlashCharacters` (Read's answers skip no Flash
     groups intro, and Flash's do); `TestMaterialsFollowTheMenu` gives Read
     Characters and Flash Characters and Groups; the Reset read progress row
     has no scope; `TestSettingsFitTheScreen` still holds.
4. `cmd/morse`: `resetModes["flash"]` is `drill.Flash`; the reset message
   names `read` and `flash` apart; the usage text drops the shared-progress
   sentence. Tests: `morse reset flash` clears `flash` and `flash:groups`
   and keeps `read`; reset refuses `read:groups`; `TestResetUsage` matches
   the new text; `TestResetNamesEachCourseOfAMixedList`;
   `TestResetAFileWhereFlashGroupsWereRead` (a v0.4.0 file).
5. Docs: the README's courses, Flash groups, settings and commands passages
   and its downgrade note; PLAN.md's training model, reset paragraph and
   milestone 3 entry.

## Do not

- Copy Read's level into Flash.
- Change the progress or settings file format version.
- Add a Flash material beyond Characters and Groups.
