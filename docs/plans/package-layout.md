# Package layout

Status: slice 1 done.

Each package gets files split and named by concern, one order inside every
file, and tests that sit in the test file of the source file they test. A
reader who knows what they want picks its file from the file list and finds
it where the file's order predicts.

A slice covers one package. It lands as one commit that moves code and
changes no line of it, after a rename commit when the slice renames a file
(D6).

| slice | package | needs |
|---|---|---|
| 1 ✓ | `internal/tui` | nothing |

Each other package gets a slice once a survey of it has settled its files.
Read the code again before building a slice: a commit that lands first can
move what its lists name.

## Decisions

**D1. A slice moves code and changes none.** It moves declarations between
files and within them, renames, merges and splits files, and fixes the
comments a move makes wrong. Every declaration keeps its text, its doc
comment and its directives. Identifiers, signatures and logic stay as they
are. What a survey finds about them goes under the slice's "Noticed, not
changed" and waits for a change of its own.

**D2. One concern per file, named in the package's own words.** A concern is
a screen, a type with its methods, a feature, or a family of functions with
one job. A small concern joins the concern it serves. A long file with one
concern stays whole. No file collects leftovers under a name such as
`util`, `helpers`, `misc`, `common`, `types` or `constants`.

**D3. `<package>.go` holds the package comment and the package's entry
point.** No other file carries a package comment.

**D4. Every source file follows one outline:**

1. Constants and variables.
2. Types with neither methods nor a constructor: enumerations with their
   constants, messages, interfaces, and plain data such as a menu row.
3. The main type, the one the file's concern centers on, with its
   constructor and methods.
4. Methods of a type declared in another file, as `items.go` and `send.go`
   hold `drillScreen` methods.
5. Other types, each with its constructor and methods.
6. Free functions, each below every function in the file that calls it.
   A helper with one caller sits close under it.

A type's exported methods come first, in the order a caller uses them
(`Init`, `Update`, `View`). A screen's methods follow with `init`, then
`update` and the methods it leads to, then `view` and the methods it leads
to, and last the methods that several others call, other files' methods
among them. A method or function sits below the first one that calls it.
Files carry no section banner comments.

**D5. Tests mirror sources.** `x_test.go` holds the tests of `x.go`, in the
order of the code they test. `<package>_test.go` also holds the tests that
run a whole session, or a material from its start to its results, since
those cross every file. A helper that one test file uses sits in that file.
A helper that several use goes to `harness_test.go`, named for the test
harness it provides. A test file puts its helpers above its tests:
constants, variables, types with their constructors and methods, methods on
types from other files, then functions.

**D6. A renamed file lands in a commit of its own,** with no other change,
ahead of the slice's main commit. Git detects a rename by comparing
contents, and a commit that also moves most of a file's code elsewhere
leaves too little in common for a match. After a rename commit,
`git log --follow` traces the file through it.

## Measured

At 9e732e2, `internal/tui` holds:

| | files | lines |
|---|---|---|
| source | 11 | 2,973 |
| tests | 14 | 5,298 |

The tests hold 245 test functions and 81 helpers. `funcorder` reports 0
issues. No comment in the package names a file or the position of a
declaration in its file. Outside the package, only
`docs/plans/milestone-11.md` names its files: `menu.go`, `items.go`,
`drill.go` and `results.go`, which keep every declaration that plan
changes, and a new `phrases_test.go`.

## Slice 1: internal/tui ✓

The package holds the app shell, the `Config` the screens share, six
screens (menu, drill, results, settings, callsign editor, key test), and
the pieces several screens use: key bindings, styles, timing bars and the
progress lines. At 9e732e2:

- `Config`'s methods sit in `app.go` and `settings.go`.
- Helpers that several screens use sit in the screen that first needed
  them: the progress lines and `keyName` in `menu.go`, `answerText` in
  `app.go`.
- `styles.go` also draws the timing bars and the Flash lamp.
- Constants and variables appear partway down `drill.go`, `keys.go`,
  `menu.go`, `results.go` and `settings.go`.
- Tests sit in files named for materials and skills (`groups_test.go`,
  `prosign_test.go`, `send_items_test.go`).

### Source files

| file | holds | comes from |
|---|---|---|
| `tui.go` | the package comment, `App` and its methods, `screen`, `releaseMsg`, `noteReleases` | `app.go`, renamed |
| `config.go` | `Config` and all its methods, `Sounder`, `Output`, `silent`, `carry`, `toneSample` | `app.go`, `settings.go` |
| `drill.go` | the drill's flow and its single-character panels, `answerText`, `title`, `lamp` | `drill.go`, `app.go`, `menu.go`, `styles.go` |
| `items.go` | the drill's items: typing and submitting them, their panels and timing lines | `items.go` |
| `send.go` | keying in the drill: the key state, elements, character and item checks, the keying panel and its timing line | `send.go` |
| `menu.go` | the menu screen, its rows and materials, `keyerLines`, `keyNames` | `menu.go` |
| `progress.go` | the progress lines: `courseLine`, `progressLine`, `callsLine`, `windowText`, `unlockedLine`, `labels` | `menu.go`, `calls.go` |
| `settings.go` | the settings screen, `settingRow`, each row's value and step functions, `bindingConflict` | `settings.go`, `calls.go` |
| `calls.go` | the callsign editor, `fieldLabel`, `callsSummary` | `calls.go` |
| `results.go` | the results screen, its character columns, `count`, `percent` | `results.go` |
| `keys.go` | the key bindings, `drillKeyMap`, `keyerKeys`, `startKey`, `keyName`, `helpLine` | `keys.go`, `menu.go` |
| `styles.go` | colors, styles, the panel size | `styles.go` |
| `bars.go` | the timing bars and timelines: `bars`, `strip`, `maxTotal`, `draw`, `unitCells` | `styles.go` |
| `keytest.go` | the key test, unchanged | `keytest.go` |

Each list below gives a file's top-level declarations in order. `f()` is a
function and `T.m()` a method. `<- x.go` marks a declaration that comes
from another file; the rest were in this file already.

```
tui.go
  type screen
  type releaseMsg
  type App
  New()
  App.Init()
  App.Update()
  App.View()
  App.checkRelease()
  noteReleases()

config.go
  var toneSample           <- settings.go
  type Sounder             <- app.go
  type Output              <- app.go
  type Config              <- app.go
  Config.sound()           <- app.go
  Config.checkSound()      <- app.go
  Config.measureLatency()  <- app.go
  Config.keyer()           <- app.go
  Config.change()          <- settings.go
  Config.saveProgress()    <- settings.go
  type silent              <- app.go
  silent.Play()            <- app.go
  silent.Stop()            <- app.go
  silent.SetKey()          <- app.go
  silent.SetKeyer()        <- app.go
  silent.SetTone()         <- app.go
  silent.Pending()         <- app.go
  carry()                  <- settings.go

drill.go
  const readyDelay, compareGap, wrongHold, introRepeats, introHold, enterGuard
  const soundSlack
  const gridWidth
  var tick
  type phase
  const phaseReady, phasePrompt, phaseIntro, phaseFeedback, phasePaused
  type nextMsg, endedMsg, lampMsg
  type drillScreen
  newDrill()
  drillScreen.init()
  drillScreen.update()
  drillScreen.key()
  drillScreen.entryKey()
  drillScreen.answer()
  drillScreen.scored()
  drillScreen.next()
  drillScreen.presentPrompt()
  drillScreen.flash()
  drillScreen.intro()
  drillScreen.feedback()
  drillScreen.compare()
  drillScreen.pause()
  drillScreen.resume()
  drillScreen.finish()
  drillScreen.save()
  drillScreen.view()
  drillScreen.panel()
  drillScreen.promptLine()
  drillScreen.feedbackPanel()
  drillScreen.grid()
  drillScreen.help()
  drillScreen.keyingItem()
  drillScreen.waitsForEnter()
  drillScreen.bindings()
  drillScreen.after()
  drillScreen.lostSound()
  morseRune()
  answerText()  <- app.go
  title()       <- menu.go
  lamp()        <- styles.go
  needsSound()

items.go
  const gapMark
  const meaningGap
  const maxWrongLines
  drillScreen.itemKey()
  drillScreen.submitItem()
  drillScreen.showItem()
  drillScreen.typingPanel()
  drillScreen.keyingPanel()
  drillScreen.itemPanel()
  wrongPatterns()
  widest()
  itemTiming()
  answered()
  speedLine()

send.go
  const sendHold
  type elementMsg, flushMsg, itemCheckMsg
  type keyState
  newKeyState()
  keyState.resetPaddle()
  keyState.element()
  drillScreen.keyDown()
  drillScreen.keyUp()
  drillScreen.element()
  drillScreen.checkItem()
  drillScreen.itemCheck()
  drillScreen.enterItem()
  drillScreen.submitKeyed()
  drillScreen.flushAt()
  drillScreen.flush()
  drillScreen.keyed()
  drillScreen.resetKeys()
  drillScreen.closeKeys()
  drillScreen.sendPanel()
  waitElement()
  charSpans()
  keyedTiming()

menu.go
  var materialWidth
  var modeKeys
  var about
  var menuItems
  type menuItem
  type materialChoice
  type menu
  newMenu()
  menu.init()
  menu.update()
  menu.cycle()
  menu.choice()
  menu.start()
  menu.view()
  keyerLines()
  keyNames()

progress.go
  const progressWidth  <- menu.go
  courseLine()         <- menu.go
  progressLine()       <- menu.go
  callsLine()          <- calls.go
  windowText()         <- menu.go
  unlockedLine()       <- menu.go
  labels()             <- menu.go

settings.go
  var settingRows
  const sessionStep, pauseStep, toneStep, volumeSteps
  type settingsScreen
  newSettings()
  settingsScreen.init()
  settingsScreen.update()
  settingsScreen.resetProgress()
  settingsScreen.resetWhat()
  settingsScreen.resetCourse()
  settingsScreen.view()
  settingsScreen.status()
  type settingRow
  keyRow()
  settingRow.isReset()
  settingRow.scopes()
  stepWPM()
  farnsworthValue()
  stepFWPM()
  stepTone()
  stepVolume()
  stepSession()
  stepPause()
  keyerValue()
  stepKeyer()
  callsValue()  <- calls.go
  updateCheckValue()
  toggleUpdateCheck()
  bindingConflict()
  scopeLabel()
  snap()
  clamp()

calls.go
  const contactsWidth, contactLines
  type callsScreen
  newCalls()
  callsScreen.init()
  callsScreen.update()
  callsScreen.save()
  callsScreen.view()
  fieldLabel()
  callsSummary()

results.go
  const charRows
  type results
  newResults()
  results.init()
  results.update()
  results.view()
  responseFrom()
  charColumns()
  charRow()
  count()
  percent()

keys.go
  var interruptKey
  var upKey, downKey
  var menuKeys
  var settingsKeys
  var callsKeys
  var resultsKeys
  var drillKeys
  var helpModel
  type drillKeyMap
  drillKeyMap.help()
  type keyerKeys
  newKeyerKeys()
  startKey()
  keyName()  <- menu.go
  helpLine()

styles.go
  var colorAccent … litCellStyle (14 names)
  const panelWidth, panelHeight, panelInner

bars.go
  const unitCells  <- styles.go
  bars()           <- styles.go
  strip()          <- styles.go
  maxTotal()       <- styles.go
  draw()           <- styles.go

keytest.go
  type Keytest
  NewKeytest()
  Keytest.Init()
  Keytest.Update()
  Keytest.View()
  Keytest.line()
```

### Test files

| test file | tests | helpers | comes from |
|---|---|---|---|
| `harness_test.go` | 0 | 58 | `calls_test.go`, `flash_test.go`, `groups_test.go`, `keys_test.go`, `prosign_test.go`, `send_items_test.go`, `send_test.go`, `settings_test.go`, `tui_test.go`, `vocabulary_test.go`, `words_test.go` |
| `tui_test.go` | 23 | 2 | `callsigns_test.go`, `calls_test.go`, `flash_test.go`, `groups_test.go`, `send_items_test.go`, `send_test.go`, `tui_test.go`, `vocabulary_test.go`, `words_test.go` |
| `config_test.go` | 5 | 3 | `settings_test.go`, `sound_test.go`, `tui_test.go` |
| `drill_test.go` | 50 | 8 | `flash_test.go`, `groups_test.go`, `keys_test.go`, `prosign_test.go`, `send_items_test.go`, `send_test.go`, `sound_test.go`, `tui_test.go` |
| `items_test.go` | 37 | 2 | `callsigns_test.go`, `flash_test.go`, `groups_test.go`, `send_items_test.go`, `tui_test.go`, `vocabulary_test.go`, `words_test.go` |
| `send_test.go` | 37 | 1 | `prosign_test.go`, `send_items_test.go`, `send_test.go` |
| `menu_test.go` | 28 | 2 | `calls_test.go`, `flash_test.go`, `prosign_test.go`, `send_test.go`, `tui_test.go`, `vocabulary_test.go` |
| `settings_test.go` | 26 | 1 | `calls_test.go`, `settings_test.go` |
| `calls_test.go` | 15 | 1 | `calls_test.go` |
| `results_test.go` | 10 | 1 | `calls_test.go`, `send_test.go`, `tui_test.go` |
| `bars_test.go` | 5 | 0 | `send_test.go`, `tui_test.go` |
| `keys_test.go` | 4 | 1 | `keys_test.go` |
| `keytest_test.go` | 3 | 1 | `keytest_test.go` |
| `progress_test.go` | 2 | 0 | `tui_test.go` |

The slice removes `callsigns_test.go`, `flash_test.go`, `groups_test.go`,
`prosign_test.go`, `send_items_test.go`, `sound_test.go`,
`vocabulary_test.go` and `words_test.go`. Each material's runs from start
to results sit together in `tui_test.go`, and its other tests sit beside
the code they test.

The lists below give every test file's declarations in order, in the
notation of the source lists. `harness_test.go` groups its helpers under
comments; every other file lists its helpers, then its tests, with comments
that name the code each run of tests covers. The comments belong to this
plan and stay out of the files. Each of the 245 tests and 81 helpers
appears once.

```
harness_test.go
  # fixtures
  const testLatency                                    <- tui_test.go
  const ms                                             <- send_test.go
  var listenCharacters … sendAbbreviations (18 names)  <- tui_test.go
  var ar, sk                                           <- prosign_test.go
  # the fakes and the schedule the harness is built from
  type play                                            <- tui_test.go
  type fakeSound                                       <- tui_test.go
  fakeSound.SetTone()                                  <- tui_test.go
  fakeSound.SetKey()                                   <- tui_test.go
  fakeSound.SetKeyer()                                 <- tui_test.go
  fakeSound.Play()                                     <- tui_test.go
  fakeSound.Stop()                                     <- tui_test.go
  fakeSound.Pending()                                  <- tui_test.go
  type fakeOutput                                      <- tui_test.go
  fakeOutput.Latency()                                 <- tui_test.go
  fakeOutput.Err()                                     <- tui_test.go
  type scheduled                                       <- tui_test.go
  # the harness
  type harness                                         <- tui_test.go
  newHarness()                                         <- tui_test.go
  harness.start()                                      <- tui_test.go
  harness.mute()                                       <- tui_test.go
  harness.useKeyer()                                   <- tui_test.go
  harness.send()                                       <- tui_test.go
  harness.press()                                      <- tui_test.go
  harness.view()                                       <- tui_test.go
  harness.advance()                                    <- tui_test.go
  harness.other()                                      <- tui_test.go
  harness.typeText()                                   <- groups_test.go
  harness.ended()                                      <- groups_test.go
  harness.release()                                    <- send_test.go
  harness.keyStraight()                                <- send_test.go
  harness.keyStraightAt()                              <- send_test.go
  harness.keyItem()                                    <- send_items_test.go
  harness.keyPattern()                                 <- send_items_test.go
  harness.endItem()                                    <- send_items_test.go
  harness.nextItem()                                   <- send_items_test.go
  harness.selectRow()                                  <- settings_test.go
  harness.lastLine()                                   <- keys_test.go
  # progress and settings to start from
  seen()                                               <- tui_test.go
  seenCourses()                                        <- tui_test.go
  seenWords()                                          <- words_test.go
  answer()                                             <- tui_test.go
  prosigns()                                           <- prosign_test.go
  vocabularyProgress()                                 <- vocabulary_test.go
  withCallsigns()                                      <- calls_test.go
  # opening a screen
  rowKey()                                             <- tui_test.go
  openSettings()                                       <- settings_test.go
  startSendWords()                                     <- send_items_test.go
  startItem()                                          <- vocabulary_test.go
  # key presses
  keyMsg()                                             <- tui_test.go
  held()                                               <- tui_test.go
  wrongPattern()                                       <- send_test.go
  # reading what a screen did
  current()                                            <- tui_test.go
  lastTick()                                           <- tui_test.go
  lampEdges()                                          <- flash_test.go
  withoutColor()                                       <- tui_test.go
  panelBox()                                           <- send_test.go
  lineOf()                                             <- flash_test.go
  rowColumn()                                          <- vocabulary_test.go

tui_test.go
  # helpers
  const callsignAt24                       <- callsigns_test.go
  messagesOf()
  # tui.go: New, Init and checkRelease, Update, noteReleases
  TestTheFirstMenuShowsTheNotice
  TestAppShowsANewerRelease
  TestAppNoNewerRelease
  TestAppSkipsTheCheckWhenOff
  TestAppWithoutAChecker
  TestCtrlCQuitsFromDrill
  TestReleaseEventMarksReleasesSupported   <- send_test.go
  TestNoteReleases
  # flows through several files: a whole session, a material end to end
  TestSessionRunsToResults
  TestLevelSurvivesRestart
  TestGroupsSessionRunsToResults           <- groups_test.go
  TestFlashGroupsRun                       <- flash_test.go
  TestFlashGroupsSessionRunsToResults      <- flash_test.go
  TestWordsSessionRunsToResults            <- words_test.go
  TestListenCallsignsRun                   <- callsigns_test.go
  TestListenCallsignsSessionRunsToResults  <- callsigns_test.go
  TestSendCallsignsRun                     <- callsigns_test.go
  TestListenMyCallsRun                     <- calls_test.go
  TestListenMyCallsIntroducesMidSession    <- calls_test.go
  TestSendMyCallsRun                       <- calls_test.go
  TestListenVocabularyRun                  <- vocabulary_test.go
  TestSendAbbreviationsRun                 <- vocabulary_test.go
  TestSendWordsSessionRunsToResults        <- send_items_test.go

config_test.go
  # helpers
  field()                            <- settings_test.go
  leafFields()                       <- settings_test.go
  changeField()                      <- settings_test.go
  # tests
  TestSilentSoundPlaysNothing        <- tui_test.go
  TestSoundWithNoOutputKeepsPlaying  <- sound_test.go
  TestCarryCopiesCallsigns           <- settings_test.go
  TestChangeAppliesBeforeAToneError  <- settings_test.go
  TestCarryCoversEverySetting        <- settings_test.go

drill_test.go
  # helpers
  var errStreamClosed                                  <- sound_test.go
  harness.typeAnswer()                                 <- prosign_test.go
  harness.promptFor()                                  <- prosign_test.go
  progressOver()                                       <- prosign_test.go
  panelText()                                          <- prosign_test.go
  pause()                                              <- sound_test.go
  resume()                                             <- sound_test.go
  receive()                                            <- sound_test.go
  # key, entryKey
  TestControlKeysAreNotAnswers                         <- tui_test.go
  TestCharactersIgnoreLessThan                         <- prosign_test.go
  TestTabReplaysAndIgnoresStaleEnd                     <- tui_test.go
  TestReadTabKeepsTheResponseClock                     <- tui_test.go
  TestListenTypesAProsign                              <- prosign_test.go
  TestProsignEntryEndsOnAStrayKey                      <- prosign_test.go
  TestProsignEntryIgnoresKeysWithoutMorse              <- prosign_test.go
  TestProsignEntryBackspace                            <- prosign_test.go
  TestTabClearsTheProsignEntry                         <- prosign_test.go
  TestPauseDropsTheProsignEntry                        <- prosign_test.go
  # answer, scored
  TestListenCorrectAnswer                              <- tui_test.go
  TestListenAnswerDuringPlaybackScores                 <- tui_test.go
  # next, presentPrompt, flash, intro
  TestListenIntroducesThenDrills                       <- tui_test.go
  TestSendIntroShowsAndPlaysTheCode                    <- send_test.go
  TestGroupsIntroduceUnseenCharacters                  <- groups_test.go
  TestFlashGroupsIntroduceUnseenCharacters             <- flash_test.go
  TestFlashGroupsKnowFlashCharacters                   <- flash_test.go
  TestFlashKeepsItsOwnCourse                           <- flash_test.go
  TestLatencyIsMeasuredForEachPrompt                   <- sound_test.go
  TestSilentDrillsMeasureNoLatency                     <- sound_test.go
  TestFlashLamp                                        <- tui_test.go
  TestFlashGroupsReplay                                <- flash_test.go
  # feedback, compare
  TestFeedbackHolds                                    <- tui_test.go
  TestSendCharactersMoveOnWithoutEnter                 <- send_test.go
  TestProsignFeedbackWaitsForEnter                     <- prosign_test.go
  TestWrongProsignWaitsForEnter                        <- prosign_test.go
  TestEqualsIsBT                                       <- prosign_test.go
  TestEqualsWaitsInEverySkill                          <- prosign_test.go
  TestLetterFeedbackMovesOn                            <- tui_test.go
  TestSendWordsEnterEndsTheReplay                      <- send_items_test.go
  TestListenWrongAnswerReplaysBoth                     <- tui_test.go
  # pause, resume, finish, save
  TestPauseResumeAndEnd                                <- tui_test.go
  TestPausedIntroPlaysAgain                            <- tui_test.go
  TestFlashGroupsPauseClearsTheAnswerAndResumeFlashes  <- flash_test.go
  TestStoppedOutputEndsWhatNeedsSound                  <- sound_test.go
  TestStoppedOutputKeepsASaveFailure                   <- sound_test.go
  TestStoppedOutputLeavesSilentDrillsRunning           <- sound_test.go
  TestDrillReportsAFailedProgressSave                  <- tui_test.go
  # view, panel, feedbackPanel, grid
  TestDrillHeaderPadsAShortName                        <- tui_test.go
  TestProsignIntroShowsTheMeaning                      <- prosign_test.go
  TestUnlockShowsAndIntroduces                         <- tui_test.go
  TestFeedbackNamesAnUnlockedProsign                   <- prosign_test.go
  TestWrongProsignShowsItsName                         <- prosign_test.go
  TestCorrectFeedbackDrawsThePatternOutsideListen      <- tui_test.go
  TestReadWrongAnswerDrawsOneScale                     <- tui_test.go
  TestDrillGridWraps                                   <- tui_test.go
  TestGridLightsTheAnswerByPattern                     <- tui_test.go
  # help, bindings, after
  TestDrillHelpLines                                   <- keys_test.go
  TestSendGroupsEnterLeavesTheIntroAlone               <- send_items_test.go
  TestAfterDeliversItsMessageOnce                      <- sound_test.go

items_test.go
  # helpers
  var listenItems                                   <- tui_test.go
  meaningUnder()                                    <- vocabulary_test.go
  # the item a Sequence material plays, on its own course
  TestGroupsPlaysAGroupAsOneWord                    <- groups_test.go
  TestGroupsSpaceCharactersAtTheFarnsworthGap       <- groups_test.go
  TestWordsPlayAWordAsOneWord                       <- words_test.go
  TestGroupsStartAtTheBottomOfTheirCourse           <- groups_test.go
  TestWordsSkipIntroductionsTheCharacterCourseGave  <- words_test.go
  TestGroupsLeaveTheCharacterCourseAlone            <- groups_test.go
  # itemKey
  TestGroupsIgnoreTextOfSeveralCharacters           <- groups_test.go
  TestGroupsTypeDuringPlaybackAndSubmitAfter        <- groups_test.go
  TestGroupsBackspaceAndLengthLimit                 <- groups_test.go
  TestWordsAnswerStopsAtMaxTyped                    <- words_test.go
  TestItemTabReplayKeepsTheAnswer                   <- tui_test.go
  TestItemPauseClearsTheAnswerAndResumeReplays      <- tui_test.go
  # showItem
  TestWordsRightCopyCountsOneAnswer                 <- words_test.go
  TestGroupsEmptyAnswerScoresFiveMisses             <- groups_test.go
  TestGroupsMissReplaysTheGroup                     <- groups_test.go
  TestWordsMissReplaysTheWord                       <- words_test.go
  TestFlashGroupsMissHoldsAsLongAsAReplay           <- flash_test.go
  TestFlashGroupsPlayNoSound                        <- flash_test.go
  TestListenWordsMoveOnWithoutEnter                 <- words_test.go
  TestListenCallsignsFeedbackWaitsForEnter          <- callsigns_test.go
  TestListenCallsignsMissWaitsForEnter              <- callsigns_test.go
  TestSendWordsFeedbackWaitsForEnter                <- send_items_test.go
  TestGroupsUnlockShowsAndIntroducesTheCharacter    <- groups_test.go
  TestWordsUnlockShowsAndIntroducesTheLetter        <- words_test.go
  # typingPanel, keyingPanel, itemPanel, wrongPatterns, itemTiming
  TestWordsTypingShowsNoLength                      <- words_test.go
  TestItemPanelsShowThePromptsMeaning               <- vocabulary_test.go
  TestSendItemWithoutMeaning                        <- vocabulary_test.go
  TestEachMismatchDiffersWithoutColor               <- groups_test.go
  TestSendWordsUnreadableShowsHash                  <- send_items_test.go
  TestSendWordsMissShowsThePatterns                 <- send_items_test.go
  TestItemPanelKeepsItsSize                         <- send_items_test.go
  TestVocabularyPanelKeepsItsSize                   <- vocabulary_test.go
  TestListenLongAnswerMovesTheMeaning               <- vocabulary_test.go
  TestSendLongAnswerMovesTheMeaning                 <- vocabulary_test.go
  TestSendWordsMissKeepsThePanelHeight              <- send_items_test.go
  TestWrongPatterns                                 <- send_items_test.go
  TestItemTimingLeavesOutWhatTheItemLacks           <- send_items_test.go

send_test.go
  # helpers
  harness.runPaddle()
  # keyDown, keyUp, element
  TestSendStraightKeyCorrect
  TestSendIgnoresRepeatsAndUnboundKeys
  TestSendPressAfterTheGapEndsTheCharacter
  TestSendStraightKeyWithoutSound
  TestSendStraightKeyResumesTheSavedDit
  TestSendReleaseOutsidePromptStopsSidetone
  TestSendWordsTapPaddleHeldPastTheCheck        <- send_items_test.go
  TestSendTapPaddle
  TestSendIambicKeysOnPaddleReleases
  TestSendIgnoresStaleElements
  TestSendWordsWithAPaddle                      <- send_items_test.go
  TestSendWordsWithATapPaddleAndNoReleases      <- send_items_test.go
  # itemCheck, enterItem, submitKeyed
  TestSendWordsRightEndsOnItsOwn                <- send_items_test.go
  TestSendWordsKeyingOnCancelsTheCheck          <- send_items_test.go
  TestSendWordsCheckFromBeforeTheLastMarkWaits  <- send_items_test.go
  TestSendWordsCheckFromBeforeAPauseWaits       <- send_items_test.go
  TestSendWordsMissWaitsForEnter                <- send_items_test.go
  TestSendWordsEnterWithNothingKeyedWaits       <- send_items_test.go
  TestSendWordsEnterLeavesOutAHeldMark          <- send_items_test.go
  TestSendWordsWithoutSound                     <- send_items_test.go
  TestSendWordsLearnTheRhythm                   <- send_items_test.go
  TestSendWordsReadTheLearnedRhythm             <- send_items_test.go
  TestSendGroupsCountEachCharacter              <- send_items_test.go
  # flush, keyed
  TestSendCharactersWaitTheStandardGap
  TestSendCharactersEndAtTheLearnedGap
  TestSendCharactersLearnTheRhythm
  TestSendKeysAProsign                          <- prosign_test.go
  # resetKeys, closeKeys
  TestSendWordsPauseClearsTheItem               <- send_items_test.go
  TestSendWordsEachItemStartsEmpty              <- send_items_test.go
  TestSendFinishDetachesKeyer
  TestSendWordsEndTheSessionMidItem             <- send_items_test.go
  # sendPanel, keyedTiming
  TestSendStraightKeyWrong
  TestSendPatternWithNoCharacter
  TestPanelKeepsItsSize
  TestKeyedTiming
  TestKeyedTimingUsesTheReadDit
  TestKeyedTimingUsesTheLearnedDahRatio

menu_test.go
  # helpers
  rowProgress()                                   <- flash_test.go
  materialsOf()                                   <- tui_test.go
  # menuItems
  TestEveryMenuRowHasADescription                 <- tui_test.go
  # update, cycle
  TestMenuNavigation                              <- tui_test.go
  TestMenuIgnoresHeldQuitKeys                     <- tui_test.go
  TestMenuCyclesAndSavesListenMaterial            <- tui_test.go
  TestMenuCyclesFlashMaterial                     <- flash_test.go
  TestMenuOffersProsignsOnSend                    <- prosign_test.go
  TestMenuRowWithOneMaterialIgnoresLeftAndRight   <- tui_test.go
  TestMenuCycleKeepsAFlagOverride                 <- tui_test.go
  TestMenuCycleReportsAFailedSave                 <- tui_test.go
  # start
  TestMenuStartsListenDrill                       <- tui_test.go
  TestMenuStartsTheSavedMaterial                  <- tui_test.go
  TestMenuShowsCharactersForAMaterialTheRowLacks  <- tui_test.go
  TestMenuOpensWordsAtTheirLevel                  <- tui_test.go
  TestMenuLocksWordsWithoutACharacterCourse       <- tui_test.go
  TestMenuLocksMaterialsBelowTheirLevel           <- tui_test.go
  TestMenuMyCallsWithoutCallsigns                 <- calls_test.go
  TestListenNeedsSound                            <- tui_test.go
  TestMenuPaddleNeedsSound                        <- send_test.go
  TestMenuDoesNotCreateACourse                    <- tui_test.go
  # view, keyerLines
  TestMenuShowsTheSessionLength                   <- tui_test.go
  TestMenuProgressFollowsTheMaterial              <- tui_test.go
  TestFlashRowShowsItsOwnCourses                  <- flash_test.go
  TestMenuMyCallsProgress                         <- calls_test.go
  TestMenuFitsACompleteCourse                     <- tui_test.go
  TestMenuFitsTheVocabulary                       <- vocabulary_test.go
  TestTheMenuWrapsAWideNotice                     <- tui_test.go
  TestMenuHidesTheReleaseWhenTheCheckIsOff        <- tui_test.go
  TestMenuShowsKeyer                              <- send_test.go

settings_test.go
  # helpers
  harness.selectScope()
  # update: adjust, rebind, reset
  TestSettingsAdjustSavesAtOnce
  TestSettingsKeepFlagOverridesOutOfTheFile
  TestSettingsSaveError
  TestSettingsToneChangePlaysASample
  TestSettingsKeyerOffersEveryKind
  TestSettingsTogglesTheUpdateCheck
  TestSettingsRebind
  TestSettingsResetNeedsConfirmation
  TestSettingsResetReportsAFailedSave
  TestSettingsResetOneListenMaterial
  TestSettingsResetNamesQCodes
  TestSettingsResetListenWords
  TestSettingsResetFlashGroups
  TestSettingsResetFlashScopes
  TestSettingsResetReadKeepsFlash
  TestSettingsResetSendProsigns
  TestSettingsResetOfOneSendCourseKeepsTheKeying
  TestSettingsResetOfAllSendForgetsTheKeying
  TestSettingsResetRowScopeStartsAtAll
  # view, settingRow.scopes, the rows' functions, bindingConflict
  TestSettingsShowsCurrentValues
  TestSettingsFitTheScreen
  TestResetScopesFollowTheMenu
  TestSettingsSteps
  TestFarnsworthShowsOnlyWhenItStretchesTheGaps
  TestCallsignsValue  <- calls_test.go
  TestBindingConflictNamesOnlyReservedKeysAndClashes

calls_test.go
  # helpers
  openCalls()
  # tests
  TestSettingsOpensTheCallsignEditor
  TestCallsEditorShowsTheSavedCallsigns
  TestCallsEditorFollowsTheBackground
  TestCallsEditorTabSwitchesFields
  TestCallsEditorTakesPastes
  TestCallsEditorRunsNoClipboardProgram
  TestCallsEditorTakesAHundredContacts
  TestCallsEditorHeldEscLeavesOnce
  TestCallsEditorSaves
  TestCallsEditorSplitsContacts
  TestCallsEditorClears
  TestCallsEditorRejects
  TestCallsEditorSaveError
  TestCallsEditorFitsTheScreen
  TestTheCallsignEditorMarksItsFieldWithoutColor

results_test.go
  # helpers
  everyCharacter()                    <- tui_test.go
  # tests
  TestResultsFollowTheSummarysMode    <- send_test.go
  TestResultsReadTheirOwnCourse       <- tui_test.go
  TestMyCallsResults                  <- calls_test.go
  TestResultsNameWhereResponseStarts  <- send_test.go
  TestResultsFitEveryCharacter        <- tui_test.go
  TestResultsPadProsigns              <- tui_test.go
  TestResultsBalanceTheColumns        <- tui_test.go
  TestResultsOneColumnKeepsLongBars   <- tui_test.go
  TestPluralsMatchEveryNoun           <- tui_test.go
  TestPercent                         <- tui_test.go

progress_test.go
  TestProgressLineListsTheNewestCharacters   <- tui_test.go
  TestProgressLineShowsAccuracyOnceAnswered  <- tui_test.go

bars_test.go
  TestBars                       <- tui_test.go
  TestBarsFitThePanel            <- tui_test.go
  TestStripAlignsRowsOnOneScale  <- send_test.go
  TestStripNarrowsToFit          <- send_test.go
  TestStripKeepsShortSpans       <- send_test.go

keys_test.go
  # helpers
  ownBindings()
  # tests
  TestEveryKeyOfABindingActs
  TestBindingsRefuseTheDrillsOwnKeys
  TestOwnBindingsListsEveryBinding
  TestHelpLines

keytest_test.go
  # helpers
  assertPrints()
  # tests
  TestKeytestPrintsEvents
  TestKeytestReportsProtocol
  TestKeytestQuitsOnCtrlC
```

### Step 1.1: Rename app.go to tui.go

`git mv internal/tui/app.go internal/tui/tui.go`, with no other change.
`make ci` passes. The commit reads "Rename internal/tui/app.go to tui.go".

### Step 1.2: Move the declarations

1. From `internal/tui`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build each file from the lists. Copy each declaration's lines from its
   old file with its doc comment; never retype one. Two declarations that
   sit next to each other in both the old file and the new one keep the
   spacing between them, so the one-line `silent` methods keep their
   alignment. Any other two declarations get one blank line between them.
3. The opening comment of `keys.go`, which floats above `interruptKey`,
   stays at the top of `keys.go`.
4. `tui.go` keeps the package comment. Every other file starts at
   `package tui`.
5. Each file imports what its declarations use, in three groups: the
   standard library, other modules, then this module.
6. Delete the eight test files the lists leave empty.
7. Run `gofmt -l internal/tui`; it lists nothing.
8. In `docs/plans/milestone-11.md`, each planned test goes to the test
   file of the code it tests, in place of `internal/tui/phrases_test.go`:
   - Step 11.1.3: `TestMenuLocksPhrasesBelowTheirLevel` in
     `menu_test.go`; `TestListenPhrasePlaysWords`,
     `TestPhraseTypingTakesSpaces`, `TestPhraseFeedbackShowsGloss`,
     `TestPhraseFeedbackWaitsForEnter`, `TestPhraseFeedbackFits` and
     `TestPhraseRowsMarkWords` in `items_test.go`;
     `TestResultsCountPhrases` and `TestResultsFitPhrases` in
     `results_test.go`; `TestSettingsResetListenPhrases` in
     `settings_test.go`.
   - Step 11.2.2: `TestSendPhraseSubmitsOnSilence` in `send_test.go`;
     `TestSendPhraseShowsReadText`, `TestSendPhraseFeedbackFits` and
     `TestSendPhraseTimingShowsWords` in `items_test.go`;
     `TestSettingsResetSendPhrases` in `settings_test.go`.

The commit reads "Organize internal/tui by concern and mirror its tests".

### Step 1.3: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package tui`, `import (`, `)`, an import path, or nothing.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/tui` lists 245 tests, as it
  does at 9e732e2.
- **funcorder:** `golangci-lint run --enable-only funcorder ./internal/tui/`
  reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/tui docs/plans`,
  `git diff --cached -M --color-moved=zebra
  --color-moved-ws=allow-indentation-change` shows every changed block of
  Go as moved, apart from package clauses, import blocks and blank lines.
  Git leaves some short lines at the edges of moved blocks uncolored, such
  as a lone `}` or a setup line that many tests repeat. With the lines
  check clean, those lines are moves too.

### Done when

Every check in step 1.3 gives its result. By hand in kitty, the menu, a
Listen drill run to its results, the settings screen and the callsign
editor behave as at 9e732e2.

### Noticed, not changed

- `TestResultsPadProsigns`, `TestResultsBalanceTheColumns` and
  `TestResultsOneColumnKeepsLongBars` each repeat the loop that splits the
  results view into trimmed lines. One helper could serve all three.
- `TestSendWordsSessionRunsToResults` builds a held Enter by hand, which
  `held("enter")` returns.
- The test helpers `pause` and `resume` share their names with
  `drillScreen`'s `pause` and `resume` methods.
- `callsLine` repeats `progressLine`'s "not started" rule for My calls.

## Do not

- Change a line inside a declaration, its doc comment or its directives.
- Rename an identifier or a test.
- Split a `const`, `var` or `type` block, or join two.
- Act on an item under "Noticed, not changed" in a slice's commit.
- Add section banner comments.
- Leave a test in a file named for a material or a skill.
- Add a file named `util`, `helpers`, `misc`, `common`, `types` or
  `constants`.
