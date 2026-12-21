# Package layout

Status: slices 1 to 15 done; slice 16 planned.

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
| 2 ✓ | `internal/drill` | nothing |
| 3 ✓ | `internal/keyer` | nothing |
| 4 ✓ | `cmd/morse` | nothing |
| 5 ✓ | `internal/content` | nothing |
| 6 ✓ | `internal/store` | nothing |
| 7 ✓ | `internal/audio` | nothing |
| 8 ✓ | `internal/audio/output` | nothing |
| 9 ✓ | `internal/koch` | nothing |
| 10 ✓ | `internal/code` | nothing |
| 11 ✓ | `internal/jsonfile` | nothing |
| 12 ✓ | `internal/enum` | nothing |
| 13 ✓ | `internal/running` | nothing |
| 14 ✓ | `internal/testutil` | nothing |
| 15 ✓ | `internal/timing` | nothing |
| 16 | `internal/update` | nothing |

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
6. Free functions, the exported ones before the unexported, each below
   every function in the file that calls it. A helper with one caller
   sits close under it.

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

Each list below gives a file's top-level declarations in order, as ff70377
built them. `f()` is a function and `T.m()` a method. `<- x.go` marks a
declaration that comes from another file; the rest were in this file
already.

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

The lists below give every test file's declarations in order at ff70377, in
the notation of the source lists. `harness_test.go` groups its helpers
under comments; every other file lists its helpers, then its tests, with
comments that name the code each run of tests covers. The comments belong
to this plan and stay out of the files. Each of the 245 tests and 81
helpers appears once.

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

## Slice 2: internal/drill ✓

The package runs a session over one course: it holds the training mode
(`Kind`), the course key, the materials, the saved record and its
per-character stats, the session's character and item flows, the weighted
draw of characters, the summary, and the alignment of a typed answer with
the item. At 3e6151d it has 6 source files of 1,138 lines and 5 test files
of 1,557 lines, with 90 tests and 15 helpers. `funcorder` reports 0
issues. Also at 3e6151d:

- `drill.go` holds six of those concerns: `Kind`, `Record` and
  `CharStats`, `Prompt` and `Result`, `Session`, the `weights` draw, and
  `Summary`.
- `Kind.Label` sits 500 lines below `Kind`, and `ParseKind` is in
  `course.go`.
- `CharStats.accuracy` sits above `Record`, and `CharStats.add` and
  `addResult` sit 200 lines further down, after `Session`'s answer methods.
- `NewCourseRecord` is in `material.go`, apart from `Record`.
- `item.go` puts its unexported methods and `symbols` above its exported
  methods.
- `align.go` has no test file: its tests sit in `item_test.go`.
- The `Know` tests sit in `course_test.go`, `TestSessionNewest` in
  `calls_test.go`, and `TestVocabularySessionDrawsItsItems` and
  `TestNewCourseRecord` in `material_test.go`.

Outside the package, only `docs/plans/milestone-11.md` names its files:
`material.go`, `item.go` and `drill.go`, which keep every declaration that
plan changes.

### Source files

| file | holds | comes from |
|---|---|---|
| `drill.go` | the package comment, `Prompt`, `Result`, `Session`, `NewSession`, the character answers and the methods the session's files share, `symbol` | `drill.go` |
| `kind.go` | `Kinds`, `Kind` and its constants, `Label`, `ParseKind` | `drill.go`, `course.go` |
| `course.go` | `Course`, `Key`, `Name`, `ParseCourse` | `course.go` |
| `material.go` | `materials`, `itemSource`, `materialInfo`, `Material` and its methods, `Offers`, `CheckOffered`, `ParseMaterial`, `allMaterials` | `material.go` |
| `record.go` | `historyLength`, `responseWeight`, `Record`, `NewRecord`, `NewCourseRecord`, `Validate`, `CharStats` and its methods | `drill.go`, `material.go` |
| `item.go` | `GroupLength`, `MaxTyped`, `ItemResult`, the session's item methods, `symbols` | `item.go`, `material.go` |
| `weights.go` | how a session draws characters: `remember`, `pick`, `favor`, `draw`, `newest`, `weights` | `drill.go` |
| `summary.go` | `Summary`, `CharSummary`, `Session.Summary` | `drill.go` |
| `calls.go` | `NewCallsSession`, unchanged | `calls.go` |
| `align.go` | `Pair`, the alignment and its steps | `align.go` |

`MaxTyped` joins `GroupLength` in `item.go`: its one use is the answer
limit `Session.MaxTyped` returns.

One comment changes, since the move makes it wrong (D1): in
`NewCourseRecord`'s doc, "(see order)" becomes "(see Material.order)". In
`record.go` no method named `order` sits nearby.

Each list below gives a file's top-level declarations in order, as 63e48b7
built them. `f()` is a function and `T.m()` a method. `<- x.go` marks a
declaration that comes from another file; the rest were in this file
already.

```
drill.go
  type Prompt
  type Result
  type Session
  NewSession()
  Session.Know()
  Session.Course()
  Session.Score()
  Session.Length()
  Session.Next()
  Session.Expect()
  Session.Answer()
  Session.AnswerName()
  Session.AnswerPattern()
  Session.done()
  Session.decode()
  Session.intro()
  Session.score()
  Session.stats()
  Session.count()
  Session.knows()
  symbol()

kind.go
  var Kinds                <- drill.go
  type Kind, its constants <- drill.go
  Kind.Label()             <- drill.go
  ParseKind()              <- course.go

course.go
  type Course
  Course.Key()
  Course.Name()
  ParseCourse()

material.go
  var materials
  type itemSource
  type materialInfo
  type Material, its constants
  Material.Label()
  Material.ListenWaits()
  Material.Name()
  Material.Sequence()
  Material.Whole()
  Material.Noun()
  Material.Meaning()
  Material.Opens()
  Material.info()
  Material.order()
  Material.startLevel()
  Material.source()
  Offers()
  CheckOffered()
  ParseMaterial()
  allMaterials()

record.go
  const historyLength      <- drill.go
  const responseWeight     <- drill.go
  type Record              <- drill.go
  NewRecord()              <- drill.go
  NewCourseRecord()        <- material.go
  Record.Validate()        <- drill.go
  type CharStats           <- drill.go
  CharStats.accuracy()     <- drill.go
  CharStats.add()          <- drill.go
  CharStats.addResult()    <- drill.go

item.go
  const GroupLength
  const MaxTyped           <- material.go
  type ItemResult
  ItemResult.Full()
  ItemResult.Correct()
  Session.MaxTyped()
  Session.AnswerItem()
  Session.AnswerKeyed()
  Session.nextItem()
  Session.drawItem()
  Session.unmet()
  Session.answerRunes()
  symbols()

weights.go
  Session.remember()       <- drill.go
  Session.pick()           <- drill.go
  Session.favor()          <- drill.go
  Session.draw()           <- drill.go
  Session.newest()         <- drill.go
  weights()                <- drill.go

summary.go
  type Summary             <- drill.go
  type CharSummary         <- drill.go
  Session.Summary()        <- drill.go

calls.go
  NewCallsSession()

align.go
  type alignStep
  type Pair
  Pair.Match()
  type alignCost
  alignCost.less()
  align()
  alignSteps()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers several test files use | `drill_test.go`, `calls_test.go`, `item_test.go`, `material_test.go` |
| `drill_test.go` | `drill.go`, then `TestAnswersFollowTheMaterial`, which crosses `drill.go` and `item.go` | `drill_test.go`, `course_test.go` |
| `kind_test.go` | `kind.go` | `drill_test.go`, `course_test.go` |
| `course_test.go` | `course.go` | `course_test.go` |
| `material_test.go` | `material.go` | `material_test.go` |
| `record_test.go` | `record.go` | `drill_test.go`, `material_test.go` |
| `item_test.go` | `item.go` | `item_test.go`, `material_test.go` |
| `weights_test.go` | `weights.go` | `drill_test.go`, `calls_test.go` |
| `summary_test.go` | `summary.go` | `drill_test.go` |
| `calls_test.go` | `calls.go` and the sessions it builds | `calls_test.go` |
| `align_test.go` | `align.go` | `item_test.go` |

`TestWordSummaryCountsWords` and `TestAnswerGroupCountsFullGroups` read
their results through `Summary`, and what they check is how `answerRunes`
counts items, so they stay in `item_test.go`. `listenProsigns` goes to the
harness with `listenCharacters`, since the two share one `var` block, and
only `drill_test.go` uses it. The lists below give every test file's
declarations in order at 63e48b7.

```
harness_test.go
  const letterOrder, callsignOrder, qcodeOrder, abbreviationOrder <- material_test.go
  var listenCharacters, listenProsigns  <- drill_test.go
  var listenCalls                       <- calls_test.go
  seen()                                <- drill_test.go
  callsSession()                        <- calls_test.go
  next()                                <- drill_test.go
  columns()                             <- item_test.go

drill_test.go
  ask()
  prosignSession()
  TestIntroducesUnseenCharacters
  TestSessionMaterial
  TestKnowSkipsIntroductionsTheOtherCourseGave       <- course_test.go
  TestKnowWithoutAnotherCourseIntroducesEverything   <- course_test.go
  TestKnowSkipsTheIntroductionOfAnUnlockedCharacter  <- course_test.go
  TestScoreCountsAnswers
  TestIntroTakesNoAnswer
  TestNextDropsAnUnansweredPrompt
  TestNextGivesAProsignsMeaning
  TestAnswerScoresAndTimes
  TestEarlyAnswerHasNegativeResponse
  TestWrongAnswer
  TestAnswerFoldsCaseAndAcceptsLockedCharacters
  TestAnswerIgnoresNonAnswers
  TestAnswerProsign
  TestAnswerName
  TestAnswerNameCountsAMiss
  TestAnswerBT
  TestAnswerPattern
  TestAnswerPatternProsign
  TestSessionEndsAfterLength
  TestUnlockQueuesIntroduction
  TestSessionUnlocksAProsign
  TestAnswersFollowTheMaterial

kind_test.go
  TestLabel                   <- drill_test.go
  TestParseKindReadsEachMode  <- course_test.go

course_test.go
  TestCourseKey
  TestCourseName
  TestParseCourse
  TestParseCourseRejects

material_test.go
  var every
  TestMaterialTableNamesEachMaterialOnce
  TestMaterialShape
  TestListenWaits
  TestMaterialName
  TestMaterialMeaning
  TestMaterialOpens
  TestMaterialOrder
  TestMaterialStartLevel
  TestOffers
  TestCheckOffered
  TestParseMaterial

record_test.go
  TestNewCourseRecord  <- material_test.go
  TestRecordValidate   <- drill_test.go
  TestCharStatsAdd     <- drill_test.go

item_test.go
  var listenWords
  var sendWords
  setGroup()
  TestMaxCallsignFitsTheAnswer                           <- material_test.go
  TestWordAnswerRefusesLongAnswers
  TestIntroGroupTakesNoAnswer
  TestAnswerGroupRefusesBadAnswers
  TestAnswerGroupRecordsEachSentCharacter
  TestAnswerGroupCountsFullGroups
  TestGroupSessionRunsTheFewestGroupsThatReachItsLength
  TestUnlockMidGroupIntroducesBeforeTheNextGroup
  TestWordAnswerCountsOneAnswer
  TestWordAnswerUpdatesLetterAccuracy
  TestWordUnlockIntroducesTheLetter
  TestWordSummaryCountsWords
  TestAnswerKeyedScoresAWord
  TestAnswerKeyedUnreadablePattern
  TestAnswerKeyedTakesAnyLength
  TestAnswerKeyedGroupCountsEachCharacter
  TestNextGroupDrawsFromTheUnlockedSet
  TestNextGroupIntroducesUnseenCharactersFirst
  TestNextGroupFavorsWeakCharacters
  TestVocabularySessionDrawsItsItems                     <- material_test.go
  TestWordSessionDrawsSpellableWords
  TestCallsignSessionDrawsCallsigns
  TestWordSessionRarelyRepeatsAnItem
  TestWordSessionFavorsWeakLetters
  TestWordSessionBelowItsStartLevelPlaysACharacter

weights_test.go
  TestPickFavorsWeakCharacters     <- drill_test.go
  TestSessionNewest                <- calls_test.go
  TestWeights                      <- drill_test.go
  TestWeightsDoubleTrailingNewest  <- drill_test.go
  TestWeightsBlockThirdRepeat      <- drill_test.go

summary_test.go
  indexIn()                               <- drill_test.go
  TestSummary                             <- drill_test.go
  TestSummaryUnlockedComesFromTheSession  <- drill_test.go

calls_test.go
  nextCall()
  TestNewCallsSessionSetsTheCourse
  TestNewCallsSessionTakesTwoCharacters
  TestCallsSessionFollowsAnEditedList
  TestCallsSessionGivesNoNewestBonus
  TestNewCallsSessionRefusesAnEmptyList
  TestCallsSessionIntroducesBeforeFirstUse
  TestCallsSessionIntroducesEachCharacterOnce
  TestCallsSessionSkipsCharactersAnEarlierSessionAnswered
  TestCallsSessionIntroducesOnceWithoutAnAnswer
  TestCallsSessionCountsWholeCallsigns
  TestCallsSessionNeverUnlocks
  TestCallsSessionOwnShare

align_test.go
  TestAlign            <- item_test.go
  TestAlignBreaksTies  <- item_test.go
```

### Step 2.1: Move the declarations

Build each file from line ranges of the files at 3e6151d, in the order the
lists give, then let the compiler settle each file's imports. The commit
reads "Organize internal/drill by concern and mirror its tests".

### Step 2.2: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package drill`, `import (`, `)`, an import path or nothing, and in
  the one comment line above.
- **Declarations:** `go doc -all -u . | sort` differs from the baseline
  only in that comment line.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/drill` lists 90 tests, as it does
  at 3e6151d.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/drill/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** `git diff --cached -M --color-moved=zebra
  --color-moved-ws=allow-indentation-change` shows every changed block of
  Go as moved, apart from package clauses, import blocks, blank lines and
  the one comment line. Git leaves some short lines at the edges of moved
  blocks uncolored, such as a lone `}` or a setup line that many tests
  repeat. With the lines check clean, those lines are moves too.

### Done when

Every check in step 2.2 gives its result.

## Slice 3: internal/keyer ✓

The package turns key and paddle presses into Morse elements and reads
keyed timing: it holds the keyer kinds, the Morse element, the iambic and
tap paddle keyers, the straight key decoder with the marks and characters
it reads, the reading of a whole item, the learned rhythm, and the keying
of a Send session with the profile it learns into. At 239368b it has 6
source files of 1,090 lines and 6 test files of 1,503 lines, with 80 tests
and 35 helpers. `funcorder` reports 0 issues. Also at 239368b:

- `keyer.go` holds four of those concerns: `Kind`, `Element`, the `Paddle`
  interface with `NewPaddle`, and `sender`, the part both paddle keyers
  share.
- `newChar`, the constructor of `Char` in `decoder.go`, sits in `item.go`.
- `item.go` opens with `ItemReader`, and puts its free functions between
  `Read` and the methods of `Keyed`.
- `rhythm.go` puts `Spread` above `Rhythm`, and `keying.go` puts `Profile`
  above `Keying`, though each file centers on the second type.
- `iambic.wants` sits above `choose`, its one caller.
- `keyer.go` has no test file: `TestKinds` sits in `paddle_test.go`.
- `ms`, which every test file uses, and `speed20`, `paddleEvent`, `press`,
  `release`, `sentMark`, `run` and `newPaddle`, which `decoder_test.go`
  uses as well, sit in `paddle_test.go`. `exact` and `spaced`, which
  `decoder_test.go` and `keying_test.go` use as well, sit in
  `item_test.go`.
- `gen_test.go` holds the shared timing generator, and with it `learner`,
  `simWords` and `simLetters`, which only `rhythm_test.go` uses.
- `rhythm_test.go` puts the tests of `Spread` between those of `CharEnd`
  and `Learn`, the tests of `Validate` and the JSON form among those of
  `Learn`, and three helpers among its tests.

Outside the package, only `docs/plans/milestone-11.md` names its files:
`rhythm.go` and `item.go`, which keep `Learn` and `Keyed`, and the
generator in `gen_test.go`, which the rename in step 3.1 makes
`harness_test.go`.

### Source files

| file | holds | comes from |
|---|---|---|
| `keyer.go` | the package comment, `Kinds`, `Kind` and its constants, `Label`, `NeedsReleases`, `ParseKind` | `keyer.go` |
| `element.go` | `Element` and its constants, `other`, `index` | `keyer.go` |
| `paddle.go` | `sentBuffer`, `tapQueue`, `Paddle`, `NewPaddle`, the `iambic` and `tapPaddle` keyers, `sender` | `keyer.go`, `paddle.go` |
| `decoder.go` | the decoder's constants, `Mark`, `Decoder` and its methods, `Char`, `newChar`, `Gaps` | `decoder.go`, `item.go` |
| `item.go` | `gap`, `Keyed`, `Read`, the methods of `Keyed`, `ItemReader`, the statistics `Read` uses | `item.go` |
| `rhythm.go` | the learning constants, `Rhythm`, `Textbook`, the methods of `Rhythm`, `Spread`, `Follow`, `finite` | `rhythm.go` |
| `keying.go` | `Keying`, `NewKeying`, the methods of `Keying`, `Profile`, `Validate` | `keying.go` |

`keyer.go` keeps the package comment and `Kind` (D3): `NewPaddle` and
`NewKeying` each build the keyer a `Kind` names, and `ParseKind` reads the
`keyer` setting. `Element` gets a file of its own (D2). The paddles, the
decoder, items and the rhythm all key or read elements, and none of them
holds the concern.

Within files:

- `Kinds` moves above `Kind`, `Label` above `NeedsReleases`, and
  `ParseKind` below them, so `keyer.Kind` reads in the order of
  `drill.Kind`: the list, the type with its constants, its display name,
  and last the parser.
- `Paddle` is the type `paddle.go` centers on, and `NewPaddle` its
  constructor. `sender` follows the two keyers that embed it.
- `Mark` is plain data and stays at the top of `decoder.go`. `Char` has a
  constructor and a method, so it follows `Decoder` (D4).
- `Read` is the constructor of `Keyed`, as `Textbook` is of `Rhythm`, and
  stays below `Keyed`. `ItemReader` follows the methods of `Keyed`.
- `Spread` follows the methods of `Rhythm`, each of which calls one of its
  methods. `Profile` follows the methods of `Keying`.

No comment changes: no comment in the package names a file or the position
of a declaration in its file.

Each list below gives a file's top-level declarations in order, as 398f2b1
built them. `f()` is a function and `T.m()` a method. `<- x.go` marks a
declaration that comes from another file; the rest were in this file
already.

```
keyer.go
  var Kinds
  type Kind, its constants
  Kind.Label()
  Kind.NeedsReleases()
  ParseKind()

element.go
  type Element, its constants  <- keyer.go
  Element.other()              <- keyer.go
  Element.index()              <- keyer.go

paddle.go
  const sentBuffer             <- keyer.go
  const tapQueue
  type Paddle                  <- keyer.go
  NewPaddle()                  <- keyer.go
  type iambic
  iambic.Press()
  iambic.Release()
  iambic.Next()
  iambic.Reset()
  iambic.choose()
  iambic.wants()
  type tapPaddle
  tapPaddle.Press()
  tapPaddle.Release()
  tapPaddle.Next()
  tapPaddle.Reset()
  type sender                  <- keyer.go
  newSender()                  <- keyer.go
  sender.Sent()                <- keyer.go
  sender.Close()               <- keyer.go
  sender.emit()                <- keyer.go

decoder.go
  const dahUnits, adaptWeight, minDit, maxDit
  type Mark
  type Decoder
  NewDecoder()
  Decoder.SetCharGaps()
  Decoder.Dit()
  Decoder.Down()
  Decoder.Up()
  Decoder.Deadline()
  Decoder.Flush()
  Decoder.Reset()
  type Char
  newChar()                    <- item.go
  Char.Gaps()

item.go
  type gap
  type Keyed
  Read()
  Keyed.Patterns()
  Keyed.Dah()
  Keyed.Inside()
  Keyed.Between()
  Keyed.Done()
  Keyed.gapMean()
  type ItemReader
  ItemReader.Down()
  ItemReader.Up()
  ItemReader.Add()
  ItemReader.Marks()
  ItemReader.Reset()
  itemDit()
  split()
  mean()
  geoMean()
  positive()

rhythm.go
  const learnRate
  const StandardCharGap
  const startSpread, minVar, tail
  type Rhythm
  Textbook()
  Rhythm.Validate()
  Rhythm.LoneCharEnd()
  Rhythm.CharEnd()
  Rhythm.Learn()
  type Spread
  Spread.add()
  Spread.logDensity()
  Spread.validate()
  Follow()
  finite()

keying.go
  type Keying
  NewKeying()
  Keying.Kind()
  Keying.Paddle()
  Keying.Down()
  Keying.Up()
  Keying.Element()
  Keying.Deadline()
  Keying.Flush()
  Keying.Item()
  Keying.Marks()
  Keying.LearnChar()
  Keying.LearnItem()
  Keying.Reset()
  Keying.setCharGaps()
  Keying.learn()
  type Profile
  Profile.Validate()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers several test files use | `gen_test.go`, `paddle_test.go`, `item_test.go` |
| `keyer_test.go` | `keyer.go` | `paddle_test.go` |
| `paddle_test.go` | `paddle.go` | `paddle_test.go` |
| `decoder_test.go` | `decoder.go` | `decoder_test.go` |
| `item_test.go` | `item.go` | `item_test.go` |
| `rhythm_test.go` | `rhythm.go`, then the simulations that learn a rhythm over many answers | `rhythm_test.go`, `gen_test.go` |
| `keying_test.go` | `keying.go` | `keying_test.go` |

`gen_test.go` becomes `harness_test.go` (D6), the name `internal/tui` and
`internal/drill` give their shared helpers (D5). `element.go` gets no test
file: the tests reach `other` and `index` through the paddles and the
decoder.

`TestDecoderReadsPaddleOutput` checks that the decoder reads what an iambic
keyer sent, and stays in `decoder_test.go`. It drives the keyer through
`run` and `newPaddle`, which makes them shared helpers. The three
simulations at the end of `rhythm_test.go` read their answers through
`Read` or the decoder, and check what `Learn` and `LoneCharEnd` make of
many answers, so they stay there, after the tests of `rhythm.go`.

Each test file takes the types it tests in the order the source declares
them. Within one type, tests keep their order, since most drive several
methods. Three tests move within their files:
`TestNewPaddleRejectsStraightKey` and `TestNewKeyingRejectsAnUnknownKeyer`
lead their files, as `NewPaddle` and `NewKeying` lead theirs, and
`TestCharGaps` follows the tests of `Decoder`, as `Char` follows
`Decoder`. `rhythm_test.go` takes its tests in the order of `rhythm.go`:
`Textbook`, `Validate` and the JSON form, `LoneCharEnd`, `CharEnd`,
`Learn`, `Spread`, `Follow`. `press` and `release` build a `paddleEvent`,
and follow it as its constructors.

The lists below give every test file's declarations in order, as 398f2b1
built them.

```
harness_test.go
  const ms               <- paddle_test.go
  var speed20            <- paddle_test.go
  var rhythms
  type paddleEvent       <- paddle_test.go
  press()                <- paddle_test.go
  release()              <- paddle_test.go
  type sentMark          <- paddle_test.go
  type rhythmGen
  rhythmGen.key()
  newPaddle()            <- paddle_test.go
  run()                  <- paddle_test.go
  exact()                <- item_test.go
  spaced()               <- item_test.go
  draw()
  patterns()
  spell()

keyer_test.go
  TestKinds  <- paddle_test.go

paddle_test.go
  pattern()
  TestNewPaddleRejectsStraightKey
  TestIambicSqueezeReleasedDuringElement
  TestIambicHoldRepeats
  TestIambicMemoryKeepsATapDuringAnElement
  TestIambicMemoryKeepsATapDuringTheSpace
  TestIambicSendsBothTapsInPressOrder
  TestIambicTapOrderDoesNotDependOnPollTiming
  TestIambicIgnoresRepeatedPresses
  TestIambicResetStopsAfterTheCurrentElement
  TestTapSendsOneElementPerPress
  TestTapQueueIsCapped
  TestTapReset
  TestNextReturnsElementTiming
  TestSentDeliversElementsUntilClose
  TestSentDropsWhenFull

decoder_test.go
  const streamGap
  const courseText
  decodeAll()
  keyEvents()
  text()
  keyCourse()
  TestDecoderReadsTheWholeCourse
  TestDecoderFollowsSpeed
  TestFixedDecoderKeepsItsDit
  TestDecoderClassifiesAtTwoDits
  TestDecoderDeadline
  TestDecoderEndsCharactersAtItsGap
  TestDecoderCharGapsByElement
  TestDecoderReadsFromTheLearnersDit
  TestDownAfterTheDeadlineReturnsTheCharacter
  TestDecoderIgnoresUpWithoutDown
  TestDecoderReset
  TestDecoderClipsEachSample
  TestDecoderClampsItsEstimate
  TestDecoderReadsPaddleOutput
  TestCharGaps

item_test.go
  TestReadSplitsMarksWithinTheItem
  TestReadOneClassOfMarksFromTheDit
  TestReadOneClassCutFollowsTheLearnedDah
  TestReadUnevenDitsStayOneClass
  TestReadKeepsPaddleElements
  TestReadClassifiesOnlyMarksWithNoElement
  TestReadItemWithNoInsideGaps
  TestReadMeasuresTheItem
  TestReadItemOfDahsAloneTakesItsDitFromTheRhythm
  TestReadNoMarks
  TestDoneWaitsTheLastElementsCharEnd
  TestItemReader

rhythm_test.go
  const simLetters       <- gen_test.go
  var simWords           <- gen_test.go
  type learner           <- gen_test.go
  newLearner()           <- gen_test.go
  learner.answer()       <- gen_test.go
  keyedA()
  session()
  loneChars()
  TestTextbookCharEnd
  TestRhythmValidate
  TestRhythmJSON
  TestLoneCharEnd
  TestCharEndBetweenLearnedClasses
  TestLearnFromGapsMeasuredTogetherKeepsCharEndInBounds
  TestLearnLabelsGapsFromTheTarget
  TestLearnSkipsOtherElements
  TestLearnMovesTheDahRatio
  TestLearnClipsAFarDahRatio
  TestLearnFollowsAFarDahRatio
  TestLearnKeepsTheDahRatioAboveOne
  TestSpreadNeverNarrowsPastItsFloor
  TestSpreadClipsAFarGap
  TestFollow
  TestRhythmLearnsEachRhythm
  TestLoneCharactersReadNoWorseThanTheStandardGap
  TestRhythmFollowsTheLearner

keying_test.go
  newKeying()
  keyMarks()
  keyChar()
  lastUp()
  TestNewKeyingRejectsAnUnknownKeyer
  TestKeyingStartsAStraightKeyFromTheLearnedDit
  TestKeyingKeysAPaddleAtTheSetSpeed
  TestKeyingEndsCharactersAtTheLearnedRhythm
  TestKeyingLearnsFromARightCharacter
  TestKeyingLearnsNothingFromAWrongCharacter
  TestKeyingClipsAGlitchInTheDahRatio
  TestKeyingKeepsNoStraightKeyDitForAPaddle
  TestKeyingLearnsFromARightItem
  TestKeyingLearnsNothingFromAMissedItem
  TestKeyingKeepsNoStraightKeyDitAfterAPaddleItem
  TestKeyingReadsAnItemWithTheLearnedRhythm
  TestKeyingReadsAnItemAgainstTheLearnedDit
  TestKeyingCountsAndForgetsTheMarksOfAnItem
  TestKeyingResetDropsThePaddlesQueue
  TestKeyingOfCharactersHoldsNoItem
  TestKeyingReturnsACharacterTheSilenceEnded
  TestProfileValidate
  TestProfileJSON
```

### Step 3.1: Rename gen_test.go to harness_test.go

`git mv internal/keyer/gen_test.go internal/keyer/harness_test.go`, with
no other change. `make ci` passes. The commit reads "Rename
internal/keyer/gen_test.go to harness_test.go".

### Step 3.2: Move the declarations

1. From `internal/keyer`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build each file from line ranges of the files after step 3.1, in the
   order the lists give. Copy each declaration's lines with its doc
   comment; never retype one. Two declarations that sit next to each other
   in both the old file and the new one keep the spacing between them. Any
   other two declarations get one blank line between them.
3. `keyer.go` keeps the package comment. Every other file starts at
   `package keyer`.
4. Let the compiler settle each file's imports, in the groups the file
   already uses.
5. Run `gofmt -l internal/keyer`; it lists nothing.
6. In `docs/plans/milestone-11.md`, step 11.2.1's test keys its words
   "through the generator in `harness_test.go`".

The commit reads "Organize internal/keyer by concern and mirror its tests".

### Step 3.3: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package keyer`, `import (`, `)`, a one-line import such as
  `import "time"`, an import path or nothing.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/keyer` lists 80 tests, as it does
  at 239368b.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/keyer/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/keyer docs/plans`,
  `git diff --cached -M --color-moved=zebra
  --color-moved-ws=allow-indentation-change` shows every changed block of
  Go as moved, apart from package clauses, import blocks and blank lines.
  Git leaves some short lines at the edges of moved blocks uncolored, such
  as a lone `}` or a setup line that many tests repeat. With the lines
  check clean, those lines are moves too.

### Done when

Every check in step 3.3 gives its result.

## Slice 4: cmd/morse ✓

The package is the `morse` command: it reads the command line, runs the
trainer, plays text, resets progress and runs the key test. At a52b23a it
has 8 source files of 825 lines and 6 test files of 1,196 lines, with 59
tests, `TestMain` and 13 helpers. `funcorder` reports 0 issues. Also at
a52b23a:

- `args.go` holds two concerns: the argument errors (`printed`,
  `usageError`, `parseFlags`, `argFailure`) and the progress file
  (`addProgressFlag`, `lock`, `loadFailure`, `resetAllCommand`,
  `commandArg`).
- `stdin`, which only `reset` reads, sits in `main.go`.
- `args.go` puts `parseFlags` above `printed` and `usageError`.
- `settings.go` puts `override` between `addSettingFlags` and the methods
  of `settingFlags`.
- `play.go` declares `stopPoll` between `parsePlay` and `played`, and puts
  `play` last, below its helper `played`.
- `train.go` puts `train` last, below `sameFile`, a helper of `parseTrain`.
- `fakeStream` and `fakeOutput`, which `play_test.go`, `train_test.go` and
  `reset_test.go` use, sit in `play_test.go`. `fakeProgram`, which
  `train_test.go` and `reset_test.go` use, sits in `train_test.go`.
  `saveProgress`, which `reset_test.go` and `train_test.go` use, sits in
  `reset_test.go`.
- `reset_test.go` holds four tests of the progress file, and `unloadable`,
  the files the first of them loads.
- `TestKeytestCommand` sits in `train_test.go`.
- `main_test.go` puts `TestResolveVersion` above the tests of `run`.
- `play_test.go` declares `stoppedStream` among its tests, and
  `reset_test.go` declares `without` among its tests.

Outside the package, no document names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `main.go` | `version`, `usage`, `helpFlags`, `main`, `run`, `resolveVersion` | `main.go` |
| `args.go` | `printed`, `usageError`, `parseFlags`, `argFailure` | `args.go` |
| `progress.go` | `addProgressFlag`, `lock`, `loadFailure`, `resetAllCommand`, `commandArg` | `args.go` |
| `output.go` | `sampleRate`, `defaultLatency`, `openOutput`, `latencyFlag`, `addLatencyFlag`, `openAudio` | `output.go` |
| `settings.go` | `settingsUsage`, `settingFlags`, `addSettingFlags`, the methods of `settingFlags`, `override` | `settings.go` |
| `play.go` | `stopPoll`, `playConfig`, `parsePlay`, `play`, `played` | `play.go` |
| `train.go` | the update check's hooks, `runProgram`, `trainConfig`, `parseTrain`, `loadSettings`, `train`, `sameFile` | `train.go` |
| `reset.go` | `stdin`, `resetUsage`, `offerNames`, `reset`, `kept`, `resetTargets` | `reset.go`, `main.go` |
| `keytest.go` | `runKeytest`, `keytest` | `keytest.go` |

`progress.go` holds the progress file as `output.go` holds the audio
output and `settings.go` the settings file: each registers the flag that
names or tunes what it holds. `lock` joins the progress file. `reset` locks
the progress file alone, and `train` locks it and the settings file.

The command files `play.go`, `train.go`, `reset.go` and `keytest.go`
share one outline: the command's constants and variables, its config type
with the parser that builds it and the type's methods, the command
function, and last the command's helpers, each below every function that
calls it.

- `stopPoll` moves to the top of `play.go` (D4).
- `parsePlay` builds a `playConfig` and `parseTrain` a `trainConfig`, so
  each follows its type as its constructor, as `Read` follows `Keyed` in
  slice 3.
- `play` moves above `played`, and `train` above `sameFile`, so each
  command function leads its helpers.
- `stdin` moves to the top of `reset.go`, above `resetUsage`, so
  `offerNames` stays under the one variable that calls it.
- `override` moves below the methods of `settingFlags` (D4).
- `printed` and `usageError` move above `parseFlags` (D4).

No comment changes: no comment in the package names a file or the position
of a declaration in its file.

Each list below gives a file's top-level declarations in order, as
56757b2 built them. `<- x.go` marks a declaration that comes from another
file.

```
main.go
  var version
  const usage
  var helpFlags
  main()
  run()
  resolveVersion()

args.go
  type printed
  type usageError
  parseFlags()
  argFailure()

progress.go
  addProgressFlag()  <- args.go
  lock()             <- args.go
  loadFailure()      <- args.go
  resetAllCommand()  <- args.go
  commandArg()       <- args.go

output.go
  const sampleRate, defaultLatency
  var openOutput
  type latencyFlag
  latencyFlag.String()
  latencyFlag.Set()
  addLatencyFlag()
  openAudio()

settings.go
  const settingsUsage
  type settingFlags
  addSettingFlags()
  settingFlags.path()
  settingFlags.load()
  override()

play.go
  const stopPoll
  type playConfig
  parsePlay()
  play()
  played()

train.go
  var latestURL, updateState
  var runProgram
  type trainConfig
  parseTrain()
  trainConfig.loadSettings()
  train()
  sameFile()

reset.go
  var stdin          <- main.go
  var resetUsage
  offerNames()
  reset()
  kept()
  resetTargets()

keytest.go
  var runKeytest
  keytest()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers several test files use | `play_test.go`, `train_test.go`, `reset_test.go` |
| `main_test.go` | `main.go`, then the argument errors of every command | `main_test.go` |
| `progress_test.go` | `progress.go` | `reset_test.go` |
| `output_test.go` | `output.go` | `output_test.go` |
| `settings_test.go` | `settings.go` | `settings_test.go` |
| `play_test.go` | `play.go` | `play_test.go` |
| `train_test.go` | `train.go` | `train_test.go` |
| `reset_test.go` | `reset.go` | `reset_test.go` |
| `keytest_test.go` | `keytest.go` | `train_test.go` |

`harness_test.go` takes the name the other packages give their shared
helpers (D5). `args.go` gets no test file.
`TestSubcommandsReportArgumentErrorsOneWay` runs every command through
`run` and checks that each prints its error and its usage once, so it
stays in `main_test.go`, after the tests of `main.go` (D5). `TestMain`
points the config directory of every test at a temporary one, and stays
in `main_test.go`.

Three of the four tests of the progress file run `train` or `reset`
through `run` and check what `loadFailure` and `resetAllCommand` print,
and `TestCommandArg` calls `commandArg`. They take the order of those
functions in `progress.go`. The tests of
each command keep their order, since nearly all of them drive the whole
command through `run`. `TestResolveVersion` moves below the tests of
`run`, as `resolveVersion` follows `run`. `stoppedStream` and `without`
move up to their files' helpers (D5), and `fakeOutput` follows
`fakeStream` as its constructor.

The lists below give every test file's declarations in order, as 56757b2
built them.

```
harness_test.go
  type fakeStream        <- play_test.go
  fakeOutput()           <- play_test.go
  fakeStream.Latency()   <- play_test.go
  fakeStream.Err()       <- play_test.go
  fakeStream.Close()     <- play_test.go
  fakeProgram()          <- train_test.go
  saveProgress()         <- reset_test.go

main_test.go
  buildInfo()
  noBuildInfo()
  TestMain
  TestRunVersion
  TestRunUsage
  TestResolveVersion
  TestSubcommandsReportArgumentErrorsOneWay

progress_test.go
  var unloadable                              <- reset_test.go
  TestAFileThatFailsToLoadNamesTheWayOut      <- reset_test.go
  TestTrainOffersNoResetForAFileItCannotOpen  <- reset_test.go
  TestTheWayOutOfTheDefaultFileNeedsNoPath    <- reset_test.go
  TestCommandArg                              <- reset_test.go

output_test.go
  TestLatencyFlag

settings_test.go
  TestEverySettingFlagApplies

play_test.go
  type stoppedStream
  stoppedStream.Latency()
  stoppedStream.Err()
  stoppedStream.Close()
  TestParsePlay
  TestParsePlayUsesSavedSettings
  TestParsePlayErrors
  TestParsePlayChecksTheSettingsBeforeTheText
  TestParsePlayWarnsOfAnUnknownSetting
  TestParsePlayWarnsBeforeASettingsError
  TestPlayRendersWholeTimeline
  TestPlayOutputError
  TestPlayEndsWhenTheOutputStops
  TestPlayHelp

train_test.go
  parseAndLoad()
  TestParseTrainDefaults
  TestParseTrainFlags
  TestParseTrainFlagsGoPastTheSettingsScreen
  TestParseTrainReadsSavedSettings
  TestParseTrainRejectsBadSettingsFile
  TestTrainHelpNamesTheKeyers
  TestParseTrainErrors
  TestBareMorseRunsTrainer
  TestTrainChecksForUpdates
  TestTrainFlagsWithoutSubcommand
  TestTrainSavesSettingsToTheSettingsFile
  TestTrainWithoutAudio
  TestTrainLoadsAndSavesProgress
  TestTrainRejectsBadProgress
  TestTrainHoldsItsFilesWhileItRuns
  TestTrainRefusesFilesAnotherMorseHolds
  TestTrainLocksTheSettingsBeforeReadingThem
  TestTrainRefusesOneFileForBoth
  TestTrainWarnsOfALockItCannotTake
  TestTrainPrintsItsWarningsWhenItStopsBeforeTheMenu
  TestTrainShowsItsWarningsOnTheMenu

reset_test.go
  savedProgress()
  withStdin()
  modes()
  without()
  TestResetOneModeAfterConfirmation
  TestResetDeclined
  TestResetAllWithoutAsking
  TestResetAllReplacesAnOlderBackup
  TestResetSeveralModes
  TestResetOneMaterial
  TestResetKeepsTheKeyingUnlessItClearsAllOfSend
  TestResetVocabulary
  TestResetProsigns
  TestResetNamesEachCourseOfAMixedList
  TestResetRefusesADirectory
  TestResetWarnsOfALockItCannotTake
  TestResetRefusesAFileAnotherMorseHolds
  TestResetWithNoFile
  TestResetUsage
  TestResetRefusesACourseTheModeNeverPlays
  TestResetTakesEveryCourseTheMenuPlays

keytest_test.go
  TestKeytestCommand  <- train_test.go
```

### Step 4.1: Move the declarations

1. From `cmd/morse`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -cmd -all -u . | sort`
2. Build each file from line ranges of the files at a52b23a, in the order
   the lists give. Copy each declaration's lines with its doc comment;
   never retype one. Two declarations that sit next to each other in both
   the old file and the new one keep the spacing between them. Any other
   two declarations get one blank line between them.
3. Every file starts at `package main`.
4. Let the compiler settle each file's imports, in the groups the file
   already uses.
5. Run `gofmt -l cmd/morse`; it lists nothing.

The commit reads "Organize cmd/morse by concern and mirror its tests".

### Step 4.2: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package main`, `import (`, `)`, a one-line import such as
  `import "time"`, an import path or nothing.
- **Declarations:** `go doc -cmd -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./cmd/morse` lists 59 tests, as it does at
  a52b23a.
- **funcorder:** `golangci-lint run --enable-only funcorder ./cmd/morse/`
  reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add cmd/morse`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block of Go as moved, apart from package clauses, import
  blocks and blank lines. Git leaves some short lines at the edges of moved
  blocks uncolored, such as a lone `}` or a setup line that many tests
  repeat. With the lines check clean, those lines are moves too.

### Done when

Every check in step 4.2 gives its result.

## Slice 5: internal/content ✓

The package holds the items the word-like materials play: the embedded
word list, the Q-code and abbreviation lists, the learner's own callsigns
and contacts, and generated callsigns. At 51d09c3 it has 4 source files of
438 lines and 4 test files of 484 lines, with 37 tests and 10 helpers.
`funcorder` reports 0 issues. Also at 51d09c3:

- `words.go` carries the package comment, and with the word list it holds
  five functions other lists call: `Usable`, `start`, `draw`, `spelled`
  and `spelledWith`. `vocabulary.go` calls four of them, `callsigns.go`
  calls `spelled`, and `calls.go` calls `spelledWith`.
- `words.go` declares `Words` below `WordList`, `vocabulary.go` declares
  `QCodes` and `Abbreviations` below `Vocabulary`, and `callsigns.go`
  declares `Callsigns` and `prefixes` below `CallsignGen`.
- `calls.go` declares `ownShare` between `CallList` and its methods, and
  puts `ParseCallsign` above `CallList`.
- `usedOrder`, which `words_test.go`, `vocabulary_test.go` and
  `callsigns_test.go` use, sits in `vocabulary_test.go`. `letterOrder`, which `words_test.go` and
  `callsigns_test.go` use, sits in `words_test.go`.
- `TestUsable` sits in `words_test.go`.
- `vocabulary_test.go` declares `uniq` among its tests, and takes them in
  the order `Lists`, `Start`, `Order`, `Uses`, `Draw`, `Meaning`.
- `calls_test.go` declares `testList`, `runesOf` and `draws` among its
  tests, and puts the tests of `ParseCallsign` first.
- `callsigns_test.go` puts `TestCallsignsStart` among the tests of
  `Draw`.

Outside the package, only `docs/plans/milestone-11.md` names its files:
`phrases.go`, `phrases.txt`, `fillers.txt` and `phrases_test.go`, which
step 11.1.1 adds.

### Source files

| file | holds | comes from |
|---|---|---|
| `content.go` | the package comment, `Usable`, `start`, `draw`, `spelled`, `spelledWith` | `words.go` |
| `words.go` | `minWords`, `wordsFile`, `Words`, `WordList` and its methods | `words.go` |
| `vocabulary.go` | `minItems`, the embedded files, `QCodes`, `Abbreviations`, `Vocabulary`, `parseVocabulary`, the methods of `Vocabulary` | `vocabulary.go` |
| `calls.go` | `MaxCallsign`, `ownShare`, `CallList` and its methods, `ParseCallsign` | `calls.go` |
| `callsigns.go` | `Callsigns`, `prefixes`, `CallsignGen` and its methods, `isLetter`, `isDigit` | `callsigns.go` |

`content.go` holds the package comment (D3) and the functions two or more
lists call, as `keyer.go` holds `Kind` in slice 3. `isLetter` and `isDigit`
stay in `callsigns.go`, since only the two callsign files call them.
`calls.go` and `callsigns.go` keep their names: `drill` and `tui` name the
learner's own callsigns and contacts "calls" too.

The material files share one outline: constants, then variables (the
embedded files, the exported lists, then tables), the type, the parser that
builds it, its methods, and last the free functions. Each type's methods
already follow one order: its own query (`All`, `Meaning`, `Empty`), then
`Uses`, `Start`, `Order` where the type has it, and `Draw`. `Uses`, `Start`
and `Draw` follow `drill`'s `itemSource` interface.

- `Words`, the `QCodes` and `Abbreviations` block, `Callsigns` and
  `prefixes` move above their types (D4), as `Kinds` moves above `Kind` in
  slice 3.
- `ownShare` moves to the top of `calls.go` (D4).
- `ParseCallsign` moves below the methods of `CallList` (D4).

No comment changes: no comment in the package names a file or the position
of a declaration in its file.

Each list below gives a file's top-level declarations in order, as
4dd3296 built them. `<- x.go` marks a declaration that comes from another
file.

```
content.go
  Usable()                     <- words.go
  start()                      <- words.go
  draw()                       <- words.go
  spelled()                    <- words.go
  spelledWith()                <- words.go

words.go
  const minWords
  var wordsFile
  var Words
  type WordList
  WordList.All()
  WordList.Uses()
  WordList.Start()
  WordList.Draw()

vocabulary.go
  const minItems
  var qcodesFile, abbreviationsFile
  var QCodes, Abbreviations
  type Vocabulary
  parseVocabulary()
  Vocabulary.Meaning()
  Vocabulary.Uses()
  Vocabulary.Start()
  Vocabulary.Order()
  Vocabulary.Draw()
  Vocabulary.completes()

calls.go
  const MaxCallsign
  const ownShare
  type CallList
  CallList.Empty()
  CallList.Uses()
  CallList.Start()
  CallList.Draw()
  ParseCallsign()

callsigns.go
  var Callsigns
  var prefixes
  type CallsignGen
  CallsignGen.Uses()
  CallsignGen.Start()
  CallsignGen.Draw()
  isLetter()
  isDigit()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers several test files use | `words_test.go`, `vocabulary_test.go` |
| `content_test.go` | `content.go` | `words_test.go` |
| `words_test.go` | `words.go` | `words_test.go` |
| `vocabulary_test.go` | `vocabulary.go` | `vocabulary_test.go` |
| `calls_test.go` | `calls.go` | `calls_test.go` |
| `callsigns_test.go` | `callsigns.go` | `callsigns_test.go` |

`start`, `draw`, `spelled` and `spelledWith` have no tests of their own:
the tests of `Start` and `Draw` reach them through each list.

Each test file takes its tests in the order of the methods they test, and
tests of one method keep their order.
`TestVocabularyLists` checks what `parseVocabulary` makes of the two
embedded lists and leads `vocabulary_test.go`. The six tests of
`CallList.Draw` are `TestCallListDrawsYourCallsignAtItsShare` through
`TestCallListUsesOnlyChars`.

The lists below give every test file's declarations in order, as 4dd3296
built them.

```
harness_test.go
  var letterOrder                          <- words_test.go
  usedOrder()                              <- vocabulary_test.go

content_test.go
  TestUsable                               <- words_test.go

words_test.go
  level()
  TestWordsAreUppercaseLetters
  TestWordsHaveNoDuplicates
  TestWordsCount
  TestWordsUses
  TestWordsStart
  TestWordsDrawSpellsOnlyWithChars
  TestWordsDrawHoldsFavor
  TestWordsDrawFallsBackWithoutFavor
  TestWordsDrawWithNoWord

vocabulary_test.go
  uniq()
  TestVocabularyLists
  TestVocabularyMeaning
  TestVocabularyUses
  TestVocabularyStart
  TestVocabularyOrder
  TestVocabularyDraw

calls_test.go
  var testList
  runesOf()
  draws()
  TestCallListEmpty
  TestCallListUses
  TestCallListStart
  TestCallListDrawsYourCallsignAtItsShare
  TestCallListWithOnlyYourCallsign
  TestCallListWithOnlyContacts
  TestCallListFavorsContactsHoldingFavor
  TestCallListFavorNoContactHolds
  TestCallListUsesOnlyChars
  TestParseCallsign
  TestParseCallsignRejects

callsigns_test.go
  var callsignOrder
  var callsignFormat
  callsignLevel()
  TestCallsignsUses
  TestCallsignsStart
  TestCallsignsMatchTheirFormat
  TestCallsignsUseOnlyChars
  TestCallsignsHoldFavor
  TestCallsignsPortableOnlyNowAndThen
  TestCallsignsPortableNeedsItsLetter
  TestCallsignsWithNoDigit
  TestCallsignsWithNoPrefix
  TestCallsignsVary
```

### Step 5.1: Move the declarations

1. From `internal/content`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build each file from line ranges of the files at 51d09c3, in the order
   the lists give. Copy each declaration's lines with its doc comment and
   its directives, such as `wordsFile`'s `//go:embed`; never retype one.
   Two declarations that sit next to each other in both the old file and
   the new one keep the spacing between them. Any other two declarations
   get one blank line between them.
3. `content.go` takes the package comment. Every other file starts at
   `package content`.
4. Let the compiler settle each file's imports, in the groups the file
   already uses.
5. Run `gofmt -l internal/content`; it lists nothing.

The commit reads "Organize internal/content by concern and mirror its
tests".

### Step 5.2: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package content`, `import (`, `)`, a one-line import such as
  `import "testing"`, an import path or nothing.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/content` lists 37 tests, as it
  does at 51d09c3.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/content/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/content`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block of Go as moved, apart from package clauses, import
  blocks and blank lines. Git leaves some short lines at the edges of moved
  blocks uncolored, such as a lone `}` or a setup line that many tests
  repeat. With the lines check clean, those lines are moves too.

### Done when

Every check in step 5.2 gives its result.

## Slice 6: internal/store ✓

The package saves settings and training progress as JSON, starts drill
sessions from that progress, and says when a course opens. At e7191c9 it
has 3 source files of 508 lines and 3 test files of 800 lines, with 46
tests, a fuzz target and 6 helpers. `funcorder` reports 0 issues. Also at
e7191c9:

- `session.go` holds four `File` methods, and only `Start` makes a
  session. `Course` and `Started` read a course's record, as `Record` in
  `store.go` does, and `Record`'s doc comment names `Course`. `Opens` and
  its `Opening` say when a course opens, a duty the package comment names
  apart from starting sessions.
- `store.go` puts the `check` method between `Load` and `Save`, among the
  free functions.
- `settings.go` declares `reservedKeys` between `BindingError` and
  `Validate`. It puts `Materials` between `Settings` and its methods, and
  `BindingError` among those methods, between `Pause` and `Validate`.
- The course variables (`listen` through `send`) and `writeFile`, which
  other test files use, sit in `store_test.go`. `emptyFile` sits in
  `session_test.go`, and the tests that leave it for `store_test.go` and
  `opening_test.go` use it too.
- `store_test.go` declares the course variables and `everyCourse` among
  its tests, and mixes the tests of `Load` with those of `Record`, `Save`
  and `Clear`.
- `settings_test.go` mixes the tests of `LoadSettings` with those of
  `Validate`, `Materials` and `BindingError`.

Outside the package, only `docs/plans/milestone-11.md` names its files:
`session.go`, for `File.Start`, which stays there.

### Source files

| file | holds | comes from |
|---|---|---|
| `store.go` | the package comment, `Version`, `base`, `File` and its record methods, `DefaultPath`, `Load`, `Save`, `checkVersion` | `store.go`, `session.go` |
| `opening.go` | `Opening`, `Open`, `File.Opens` | `session.go` |
| `session.go` | `File.Start` | `session.go` |
| `settings.go` | the settings constants, `reservedKeys`, `Settings` and its methods, `Materials`, `BindingError`, `DefaultSettingsPath`, `LoadSettings`, `SaveSettings`, `canonical` | `settings.go` |

`store.go` keeps `File` with the methods whose job is to read or change
its records. `Start` and `Opens` read records too, in the service of
their own concerns. `opening.go` holds when a course opens, named for the type the
menu reads. `session.go` keeps `Start`, which milestone 11 extends.

`Load` and `Save` stay at the end of `store.go` as free functions, as
`LoadSettings` and `SaveSettings` do in `settings.go`: both files end with
the default path, the load and the save, then a helper of the checks:
`checkVersion`, which `check` and `LoadSettings` call, and `canonical`,
which `validateCallsigns` calls.

- `Course` and `Started` follow `Record` among the methods of `File`.
- `check` moves up to follow `record`, the other unexported method of
  `File` (D4).
- `reservedKeys` moves to the top of `settings.go` (D4).
- `Materials` and `BindingError` move below the methods of `Settings`
  (D4), which brings `DefaultSettings` up to follow `Settings` as its
  constructor.
- `canonical` moves below `SaveSettings`, with the free functions.

No comment changes: no comment in the package names a file or the position
of a declaration in its file.

Each list below gives a file's top-level declarations in order, as
dbf72fb built them. `<- x.go` marks a declaration that comes from another
file.

```
store.go
  const Version
  const base
  type File
  File.Profile()
  File.Record()
  File.Course()                <- session.go
  File.Started()               <- session.go
  File.Clear()
  File.ClearAll()
  File.record()
  File.check()
  DefaultPath()
  Load()
  Save()
  checkVersion()

opening.go
  type Opening                 <- session.go
  Opening.Open()               <- session.go
  File.Opens()                 <- session.go

session.go
  File.Start()

settings.go
  const SettingsVersion
  const MinTone, MaxTone, MaxVolume, MinWPM, MaxWPM, MinSession,
        MaxSession, MaxPause
  const MaxContacts
  var reservedKeys
  type Settings
  DefaultSettings()
  Settings.Calls()
  Settings.Speed()
  Settings.Pause()
  Settings.Validate()
  Settings.validateCallsigns()
  type Materials
  Materials.For()
  type BindingError
  BindingError.Clash()
  BindingError.Error()
  DefaultSettingsPath()
  LoadSettings()
  SaveSettings()
  canonical()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers several test files use | `store_test.go`, `session_test.go` |
| `store_test.go` | `store.go` | `store_test.go`, `session_test.go` |
| `opening_test.go` | `opening.go` | `session_test.go` |
| `session_test.go` | `session.go` | `session_test.go` |
| `settings_test.go` | `settings.go` | `settings_test.go` |

`TestCourseAddsNoRecord` and `TestStartedNeedsAnAnswer` follow `Course` and
`Started` to `store_test.go`, and the two `TestOpens` tests go to
`opening_test.go`. `emptyFile` and the course variables then serve three
test files, and `writeFile` two.

Each test file takes its tests in the order of the code they test, and
tests of one function keep their order. `TestSaveAndLoadRoundTrip` leads
the tests of `Save`. `FuzzUnknownAgreesWithRead` checks
`jsonfile.Unknown`, from which `LoadSettings` builds its unknown-setting
warning, and stays among the tests of `LoadSettings`.

The lists below give every test file's declarations in order, as dbf72fb
built them.

```
harness_test.go
  var listen, listenGroups, listenWords,
      listenProsigns, read, send                   <- store_test.go
  emptyFile()                                      <- session_test.go
  writeFile()                                      <- store_test.go

store_test.go
  everyCourse()
  TestProfileStartsOnce
  TestRecordCreatesPerCourse
  TestRecordStartsAMaterialAtItsLevel
  TestCourseAddsNoRecord                           <- session_test.go
  TestStartedNeedsAnAnswer                         <- session_test.go
  TestClearAModeClearsEveryCourseInIt
  TestClearACourseClearsItAlone
  TestClearKeepsTheKeyingUnlessItClearsAllOfSend
  TestClearAll
  TestDefaultPath
  TestLoadMissingFile
  TestLoadReadsAFileWithoutMaterials
  TestLoadRefusesACourseItsModeDoesNotOffer
  TestLoadNamesTheFilesOwnKey
  TestLoadRejectsANewerOrMissingFormat
  TestLoadRejectsBadFiles
  TestLoadRefusesARhythmWithoutDahVar
  TestLoadLeavesOutKeyingOnACourseRecord
  TestLoadFillsMissingMaps
  TestSaveAndLoadRoundTrip
  TestSaveRefusesWhatLoadRefuses

opening_test.go
  TestOpensFollowsTheModesCharacterCourse          <- session_test.go
  TestOpensReadsTheCourseOfItsOwnMode              <- session_test.go

session_test.go
  var listenMyCalls, sendGroups
  shortSessions()
  TestStartMakesEachCourseFromTheFile
  TestStartResumesARecord
  TestStartIntroducesWhatTheModesCharacterCourseHasNotMet
  TestStartPlaysTheCallsignsOfTheSettings
  TestStartIntroducesTheCallsignCharactersTheModeHasNotMet
  TestStartRefusesMyCallsWithNoCallsigns

settings_test.go
  TestDefaultSettingsAreValid
  TestSettingsCalls
  TestValidateReturnsABindingError
  TestValidateRefusesAMaterialTheModeLacks
  TestSettingsValidate
  TestSettingsValidateCallsigns
  TestSettingsValidateAcceptsCallsigns
  TestMaterialsFor
  TestBindingErrorText
  TestDefaultSettingsPath
  TestLoadSettingsMissingFile
  TestLoadSettingsFillsMissingFields
  FuzzUnknownAgreesWithRead
  TestLoadSettingsReadsMaterials
  TestLoadSettingsWarnsOfAnUnknownSetting
  TestLoadSettingsWarnsAlongsideAnError
  TestLoadSettingsRejectsBadFiles
  TestSettingsRoundTrip
```

### Step 6.1: Move the declarations

1. From `internal/store`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build each file from line ranges of the files at e7191c9, in the order
   the lists give. Copy each declaration's lines with its doc comment;
   never retype one. Two declarations that sit next to each other in both
   the old file and the new one keep the spacing between them. Any other
   two declarations get one blank line between them.
3. `store.go` keeps the package comment. Every other file starts at
   `package store`.
4. Let the compiler settle each file's imports, in the groups the file
   already uses.
5. Run `gofmt -l internal/store`; it lists nothing.

The commit reads "Organize internal/store by concern and mirror its
tests".

### Step 6.2: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package store`, `import (`, `)`, a one-line import such as
  `import "github.com/sss7526/morse/internal/drill"`, an import path or
  nothing.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/store` lists 46 tests and
  `FuzzUnknownAgreesWithRead`, as it does at e7191c9.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/store/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/store`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block of Go as moved, apart from package clauses, import
  blocks and blank lines. Git leaves some short lines at the edges of moved
  blocks uncolored, such as a lone `}` or a setup line that many tests
  repeat. With the lines check clean, those lines are moves too.

### Done when

Every check in step 6.2 gives its result.

## Slice 7: internal/audio ✓

The package renders Morse tone: `Synth` turns scheduled timelines, a live
key and a keyer into samples, with a ramp on every key edge. At d70a81a it
has 1 source file of 242 lines and 2 test files of 401 lines, with 18
tests and 8 helpers, a constant and a variable among them. `funcorder`
reports 0 issues. Also at d70a81a:

- `synth.go` carries the package comment, and the package has no
  `audio.go` (D3).
- `synth.go` declares `DefaultRamp` and `errTone` below the `Tone` type,
  and the free function `checkTone` between `NewSynth` and `SetTone`.
- `keyer_test.go` holds two tests that drive `Synth` through `SetKeyer`
  with a paddle from `internal/keyer`. The package has no `keyer.go`. Both tests
  use `newSynth`, `testTone` and `render` from `synth_test.go`, and the
  first uses `downRuns` from there too.
- `synth_test.go` declares `scriptKeyer` and `downRuns` among its tests and
  puts `TestSetTone` last. `TestStopFallsWithoutCutting` follows
  `TestPendingCountsDownToTheLastDone`, though `Stop` comes before
  `Pending`.
- Of the tests that check what `Render` writes,
  `TestSilentWithNothingScheduled` sits before the tests of `Play`,
  `TestMarkEnvelope` among them, and `TestFrequency` and `TestNoClicks`
  between `TestLiveKey` and the tests of `SetKeyer`.

No document outside the package names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `audio.go` | the package comment, `DefaultRamp`, `errTone`, `Tone`, `mark`, `waiter`, `Keyer`, `Synth` with `NewSynth` and its methods, `checkTone` | `synth.go` |

The package has one concern, the synthesizer, in 242 lines, so it keeps
one file. Step 7.1 renames that file to `audio.go`, the file that holds
the package comment (D3), and its test file to `audio_test.go`.

- `DefaultRamp` and `errTone` move above the types (D4).
- `checkTone` moves to the end, with the free functions (D4).

The types and the methods of `Synth` keep their order. No comment changes:
no comment in the package names a file or the position of a declaration
in its file.

The list below gives the file's top-level declarations in order, as
e7d33ab built them.

```
audio.go
  const DefaultRamp
  var errTone
  type Tone
  type mark
  type waiter
  type Keyer
  type Synth
  NewSynth()
  Synth.SetTone()
  Synth.Play()
  Synth.Stop()
  Synth.Pending()
  Synth.SetKey()
  Synth.SetKeyer()
  Synth.Render()
  Synth.samples()
  Synth.next()
  checkTone()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `audio_test.go` | `audio.go` | `synth_test.go`, `keyer_test.go` |

The two tests of `keyer_test.go` join the tests of `SetKeyer`, after the
four that use `scriptKeyer`, and `keyer_test.go` goes.
`TestTapPaddleSendsAtSetSpeed` tests `SetKeyer`.
`TestPaddleWithConcurrentRender` tests the paddle, as the first item
under "Noticed, not changed" says, and sits with the tests of `SetKeyer`,
through which it drives the paddle, until a change of its own rewrites it
for `internal/keyer`. `TestMarkEnvelope`
checks the ramp that `next` applies, which keeps each mark its timeline
length as the comment on `Tone.Ramp` says, and joins the other tests of
what `Render` writes. Each test follows the order of the code it tests,
and tests of one function keep their order.

The list below gives the test file's declarations in order, as e7d33ab
built them.

```
audio_test.go
  const rate
  var testTone
  type scriptKeyer
  scriptKeyer.Next()
  newSynth()
  gains()
  render()
  closed()
  downRuns()
  TestNewSynthErrors
  TestSetTone
  TestPlaySchedulesMarksOnSamples
  TestPlayQueuesAfterScheduledTimeline
  TestDoneClosesAfterFinalFall
  TestStopFallsWithoutCutting
  TestPendingCountsDownToTheLastDone
  TestLiveKey
  TestKeyerElementsLandOnSamples
  TestKeyerPollsOncePerRenderWhileIdle
  TestKeyerElementEndingMidBlockContinuesInBlock
  TestSetKeyerNilEndsTheMark
  TestTapPaddleSendsAtSetSpeed                     <- keyer_test.go
  TestPaddleWithConcurrentRender                   <- keyer_test.go
  TestSilentWithNothingScheduled
  TestMarkEnvelope
  TestFrequency
  TestNoClicks
```

### Step 7.1: Rename synth.go and synth_test.go

`git mv internal/audio/synth.go internal/audio/audio.go` and
`git mv internal/audio/synth_test.go internal/audio/audio_test.go`, with no
other change. `make ci` passes. The commit reads "Rename internal/audio's
synth.go and synth_test.go to audio.go and audio_test.go".

### Step 7.2: Move the declarations

1. From `internal/audio`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build each file from line ranges of the files after step 7.1, in the
   order the lists give. Copy each declaration's lines with its doc
   comment; never retype one. Two declarations that sit next to each other
   in both the old file and the new one keep the spacing between them. Any
   other two declarations get one blank line between them.
3. Remove `keyer_test.go`.
4. Let the compiler settle the imports of `audio_test.go`, in the groups
   the file already uses.
5. Run `gofmt -l internal/audio`; it lists nothing.

The commit reads "Order internal/audio by the outline and gather its tests
in audio_test.go".

### Step 7.3: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package audio`, `import (`, `)`, an import path or nothing.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing each file's top-level declarations in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/audio` lists 18 tests, as it does
  at d70a81a.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/audio/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/audio`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block of Go as moved, apart from package clauses, import
  blocks and blank lines. Git leaves some short lines at the edges of moved
  blocks uncolored, such as a lone `}` or a setup line that many tests
  repeat. With the lines check clean, those lines are moves too.

### Done when

Every check in step 7.3 gives its result.

## Slice 8: internal/audio/output ✓

The package opens the platform's audio output and fills it from a render
function: PulseAudio on Linux, and oto on macOS and Windows. At f48259c it
has 5 source files of 311 lines and 4 test files of 126 lines, with 7
tests and 1 helper. The tests build by platform: 5 on Linux, 5 on macOS
and Windows, and 3 elsewhere. `funcorder` reports 0 issues. Also at
f48259c:

- `output.go` holds the package's API (`Options`, `Stream`, `ErrClosed`,
  `Render`) and the guard that both backends wrap their render function
  in: `stallLimit`, `errStalled`, and `guard` with its constructor and
  methods. The guard's tests sit in `guard_test.go`, and the package has
  no `guard.go`.
- `output.go` declares `ErrClosed`, `stallLimit` and `errStalled` below
  the types `Options` and `Stream`, and `Render` below them.
- `output_linux.go` and `output_oto.go` share one outline: the stream
  type, `Open`, then `Latency`, `Err` and `Close` in the order of
  `Stream`. `output_oto.go` ends with `renderReader`, which the oto player
  reads its samples from.

No document outside the package names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `output.go` | the package comment, `ErrClosed`, `Options`, `Stream`, `Render` | `output.go` |
| `guard.go` | `stallLimit`, `errStalled`, `guard` with `newGuard`, `fill` and `failed` | `output.go` |

The guard recovers a panic in the render function and reports a stream
that stops asking for samples. It serves both backends, and only they use
it. Its file still has no build constraint, as `output.go` has none,
because `guard_test.go` has none and runs on every platform: outside
Linux, macOS and Windows the guard builds only for its tests. It takes a
file of its own, the one the name of its test file already gives.
`output.go` keeps the API that callers and the platform files read. D3
places the entry point in `output.go`, but `Open` differs by platform, so
each platform file holds its own, and `output.go` holds the package
comment and the types `Open` takes and returns.

- `ErrClosed` moves above the types of `output.go` (D4).
- `guard.go` keeps its declarations in their order.

`queue.go`, `output_linux.go`, `output_oto.go` and `output_other.go` stay
as they are, and so do the four test files: `guard_test.go` now holds the
tests of `guard.go`. No comment changes: no comment in the package names a
file or the position of a declaration in its file.

The lists below give each changed file's top-level declarations in order,
as 1d41871 built them. `<- x.go` marks a declaration that comes from
another file.

```
output.go
  var ErrClosed
  type Options
  type Stream
  type Render

guard.go
  const stallLimit                 <- output.go
  var errStalled                   <- output.go
  type guard                       <- output.go
  newGuard()                       <- output.go
  guard.fill()                     <- output.go
  guard.failed()                   <- output.go
```

### Step 8.1: Move the declarations

1. From `internal/audio/output`, record the baseline in a directory
   outside the repository:
   - `cat *.go | sort`
   - `GOOS=x go doc -all -u . | sort`, for `x` each of `linux`,
     `darwin`, `windows` and `freebsd`
2. Build `output.go` and `guard.go` from line ranges of `output.go` at
   f48259c, in the order the lists give. Copy each declaration's lines with
   its doc comment; never retype one. Two declarations that sit next to
   each other in both the old file and the new one keep the spacing between
   them. Any other two declarations get one blank line between them.
3. `output.go` keeps the package comment. `guard.go` starts at
   `package output`, with no build constraint.
4. Let the compiler settle each file's imports.
5. Run `gofmt -l internal/audio/output`; it lists nothing.

The commit reads "Give internal/audio/output's render guard a file of its
own".

### Step 8.2: Verify

- **Lines:** `cat *.go | sort` differs from the baseline only in lines that
  read `package output`, `import (`, `)`, an import path or nothing.
- **Declarations:** `GOOS=x go doc -all -u . | sort` matches the baseline
  for each of the four platforms.
- **Order:** listing each changed file's top-level declarations in order
  gives the lists above.
- **Tests:** `go test -list . ./internal/audio/output` lists the same 5
  tests as at f48259c. The test files that `GOOS=x go list -f
  '{{.TestGoFiles}}'` names hold 5 tests for `darwin` and `windows` and 3
  for `freebsd`, as they do at f48259c.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/audio/output/` reports 0 issues.
- **CI:** `make ci` passes. Its lint runs for Linux, macOS and Windows.
- **Diff:** after `git add internal/audio/output`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block of Go as moved, apart from package clauses, import
  blocks and blank lines.

### Done when

Every check in step 8.2 gives its result.

## Slice 9: internal/koch ✓

The package holds the Koch method course: the character and prosign
orders, and `Progress`, a training mode's place in a course with the rule
that promotes it. At f4b4f6c it has 2 source files of 115 lines and 2 test
files of 139 lines, with 10 tests and 1 helper. `funcorder` reports 0
issues. Also at f4b4f6c:

- `order.go` carries the package comment, and the package has no
  `koch.go` (D3).
- `progress_test.go` puts `TestValidate` and `TestAccuracy` after the five
  tests of `Record`, though `Validate` and `Accuracy` come before `Record`
  in `progress.go`.

No document outside the package names its files. The `progress.go`
entries elsewhere in this plan belong to `internal/tui` and `cmd/morse`.

### Source files

| file | holds | comes from |
|---|---|---|
| `koch.go` | the package comment, `Order`, `Prosigns` | `order.go` |
| `progress.go` | `StartLevel`, `Window`, `passPercent`, `ErrProgress`, `Progress` with `NewProgress` and its methods | `progress.go` |

Step 9.1 renames `order.go` to `koch.go`, the file that holds the package
comment (D3), and its test file to `koch_test.go`. The package is named
for the Koch method, whose course is the order `Order` gives, so the file
named for the package holds the orders. `progress.go` names its own
concern, a mode's place in that order, and keeps its name. The package has
no single entry point: its one constructor, `NewProgress`, stays with
`Progress`, as slice 8's `Open` stays in the platform files.

Both source files keep their order. No comment changes: no comment in the
package names a file or the position of a declaration in its file.

### Test files

| test file | tests | comes from |
|---|---|---|
| `koch_test.go` | `koch.go` | `order_test.go` |
| `progress_test.go` | `progress.go` | `progress_test.go` |

`koch_test.go` keeps its order. In `progress_test.go`, `TestValidate` and
`TestAccuracy` move up to follow `TestNewProgress`, which checks a new
course through `Validate`, `Characters`, `Newest` and `Complete`. The five
tests of `Record` keep their order.

The list below gives the declarations of `progress_test.go` in order, as
7fd1fa7 built them.

```
progress_test.go
  record()
  TestNewProgress
  TestValidate
  TestAccuracy
  TestPromotionNeedsAFullWindow
  TestPromotionAtExactlyPassPercent
  TestNoPromotionBelowPassPercent
  TestWindowSlides
  TestCompleteCourseStopsPromoting
```

### Step 9.1: Rename order.go and order_test.go

`git mv internal/koch/order.go internal/koch/koch.go` and
`git mv internal/koch/order_test.go internal/koch/koch_test.go`, with no
other change. `make ci` passes. The commit reads "Rename internal/koch's
order.go and order_test.go to koch.go and koch_test.go".

### Step 9.2: Move the declarations

1. From `internal/koch`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Rebuild `progress_test.go` from line ranges of the file after step 9.1,
   in the order the list gives. Copy each declaration's lines; never
   retype one. Two declarations that sit next to each other in both the
   old file and the new one keep the spacing between them. Any other two
   declarations get one blank line between them.
3. Run `gofmt -l internal/koch`; it lists nothing.

The commit reads "Order internal/koch's progress tests by the code they
test".

### Step 9.3: Verify

- **Lines:** `cat *.go | sort` matches the baseline.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of `progress_test.go` in order gives
  the list above.
- **Tests:** `go test -list . ./internal/koch` lists 10 tests, as it does
  at f4b4f6c.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/koch/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/koch`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block as moved.

### Done when

Every check in step 9.3 gives its result.

## Slice 10: internal/code ✓

The package holds the Morse code table: the characters and prosigns with
their patterns, the symbols and words they make, and the functions that
look them up, encode text and spell patterns. At fb3587b it has 1 source
file of 301 lines and 1 test file of 330 lines, with 21 tests and 5
helpers. `funcorder` reports 0 issues. Also at fb3587b:

- `code.go` declares the tables below the types: `characters`, the
  prosign runes `AR` to `SOS`, `prosigns` and the var block that indexes
  them (`code.go:76` to `:139`) follow `Symbol`, `Word` and `entry`, with
  the type `prosign` between the runes and `prosigns`.
- `Unreadable` (`code.go:179`) sits between `Decode` and `Spell`.
- `prosign`'s `symbol` method (`code.go:148`) sits below `init`, 37 lines
  under its type.
- `index` and `reverse` (`code.go:152`, `:160`) sit above the exported
  functions.
- `code_test.go` declares `patterns` (`:244`) among its tests, and puts
  its tests in an order of their own: `TestSymbolProsign` between
  `TestLabel` and `TestMeaning`, and `TestSpell` last.

No document outside the package names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `code.go` | the package comment and every declaration of the package | `code.go` |

The package has one concern, the code table, in 301 lines, and a long file
with one concern stays whole (D2). A `prosign.go` could take the prosign
runes, the prosign table and the functions that read it, but the var block
at `code.go:134` indexes both tables, so it would sit apart from one of
them. `code.go` holds the package comment and every other declaration
(D3).

- `Unreadable` moves up to follow `Dit` and `Dah`, and the tables and
  their var block follow it, in their order (D4).
- `entry`, the row type of `characters`, comes first of the types: it has
  no methods (D4).
- `prosign` follows `Word`, with its `symbol` method directly below it.
- `init` opens the free functions. It runs before any of them and fills
  `prosignByName` and `prosignByChar`, which the var block declares empty.
- The exported functions keep their order, and the unexported ones
  follow them, so the functions a caller reaches come first: `prosignOf`,
  which `Label` and `Meaning` call, then `index` and `reverse`, which
  build the var block's maps.

No comment changes: no comment in the package names a file or the
position of a declaration in its file.

The list below gives the top-level declarations of `code.go` in order, as
9e28736 built them.

```
code.go
  const Dit, Dah
  const Unreadable
  var characters
  const AR, AS, BK, BT, CL, CT, HH, KN, SK, SN, SOS
  var prosigns
  var characterIndex, patternIndex, prosignByName, prosignByChar
  type entry
  type Symbol
  Symbol.Label()
  Symbol.Prosign()
  Symbol.Rune()
  type Word
  Word.Text()
  Word.Patterns()
  Word.Runes()
  type prosign
  prosign.symbol()
  init()
  Decode()
  Spell()
  Character()
  Prosign()
  ProsignNames()
  Label()
  Meaning()
  Encode()
  prosignOf()
  index()
  reverse()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `code_test.go` | `code.go` | `code_test.go` |

`code_test.go` puts its helpers above its tests, `patterns` among them,
and its tests in the order of the code they test (D5).
`TestPatternsUseOnlyDitsAndDahs` comes first: it checks the promise in the
doc of `Dit` and `Dah`, that the two spell every pattern.
`TestPatternCollisions` joins the tests of `prosigns`: its last check
gives the four patterns that the comment on `prosigns` names as shared
with characters. The list below gives its declarations in order, as
9e28736 built them, each test beside the code it tests.

```
code_test.go
  const morseTree
  allCharacters()
  allProsigns()
  treeLetter()
  patterns()
  TestPatternsUseOnlyDitsAndDahs        Dit, Dah
  TestLettersMatchTree                  characters
  TestDigitsFollowCountRule
  TestPunctuation
  TestProsignRunes                      AR to SOS
  TestProsigns                          prosigns
  TestBTSendsAsEquals
  TestPatternCollisions
  TestSymbolProsign                     Symbol
  TestSymbolRune
  TestWordTextRunesAndPatterns          Word
  TestDecodeInvertsCharacters           Decode
  TestSpell                             Spell
  TestCharacterFoldsCase                Character
  TestProsignFoldsCase                  Prosign
  TestProsignNames                      ProsignNames
  TestProsignNamesArePrefixFree
  TestLabel                             Label
  TestMeaning                           Meaning
  TestEncode                            Encode
  TestEncodeErrors
```

### Step 10.1: Move the declarations

1. From `internal/code`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Rebuild `code.go` and `code_test.go` from line ranges of the files at
   fb3587b, in the order the lists give. Copy each declaration's lines,
   doc comment included; never retype one. Two declarations that sit next
   to each other in both the old file and the new one keep the spacing
   between them. Any other two declarations get one blank line between
   them.
3. Run `gofmt -l internal/code`; it lists nothing.

The commit reads "Order internal/code by the outline, with its tests in
the order of the code".

### Step 10.2: Verify

- **Lines:** `cat *.go | sort` matches the baseline.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of each file in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/code` lists 21 tests, as it does
  at fb3587b.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/code/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/code`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block as moved.

### Done when

Every check in step 10.2 gives its result.

## Slice 11: internal/jsonfile ✓

The package finds, reads and writes the JSON files the trainer keeps
between runs, and locks them. At d7b1580 it has 2 source files of 149
lines and 2 test files of 272 lines, with 14 tests and 1 helper.
`funcorder` reports 0 issues. Also at d7b1580:

- `jsonfile.go` declares `under` (`:23`), which `Path` and `CachePath`
  call, above `Read`, `Unknown` and `Write` (D4). `jsonfile.go` and
  `internal/timing`'s `timing.go` are the two source files in the
  repository that put an unexported free function above an exported one.
- `jsonfile_test.go` declares its helper type `sample` (`:35`) between
  `TestPath` and `TestReadMissing`.

No document outside the package names its files.

The commits this section cites, up to 6f9df88, hold the package as
`internal/configfile`, with `configfile.go` and `configfile_test.go`.
9b4e0f7 and 8d0418e renamed the package and those two files.

### Source files

| file | holds | comes from |
|---|---|---|
| `jsonfile.go` | the package comment, `Path`, `CachePath`, `Read`, `Unknown`, `Write`, `under` | `jsonfile.go` |
| `lock.go` | `ErrLocked`, `Lock`, `lockError` | `lock.go` |

The package has two concerns, each in a file named for it: the files
themselves, found, read and written, in `jsonfile.go`, and their locks
in `lock.go`. `jsonfile.go` holds the package comment (D3).

- `under` moves to the end of `jsonfile.go`, below the exported
  functions (D4).
- `lock.go` keeps its order.

No comment changes: no comment in the package names a file or the
position of a declaration in its file.

### Test files

| test file | tests | comes from |
|---|---|---|
| `jsonfile_test.go` | `jsonfile.go` | `jsonfile_test.go` |
| `lock_test.go` | `lock.go` | `lock_test.go` |

`sample` moves up above `TestPath`, since a test file puts its helpers
above its tests (D5). The tests keep their order, which follows the code
they test. `lock_test.go` stays as it is.

The lists below give each changed file's top-level declarations in order,
as 6f9df88 built them.

```
jsonfile.go
  Path()
  CachePath()
  Read()
  Unknown()
  Write()
  under()

jsonfile_test.go
  type sample
  TestPath
  TestReadMissing
  TestReadBadJSON
  TestReadUnreadable
  TestReadFillsOnlyTheFieldsTheFileHolds
  TestUnknownNamesWhatReadLeavesOut
  TestUnknownFindsNoneInAFileItCannotDecode
  TestWriteRoundTrip
  TestWriteLeavesNoTemporaryFile
  TestWriteRefusesAValueJSONCannotHold
  TestWriteThatFailsToRenameLeavesNoTemporaryFile
```

### Step 11.1: Move the declarations

1. From `internal/jsonfile`, record the baseline in a directory outside
   the repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Rebuild `jsonfile.go` and `jsonfile_test.go` from line ranges of
   the files at d7b1580, in the order the lists give. Copy each
   declaration's lines, doc comment included; never retype one. Two
   declarations that sit next to each other in both the old file and the
   new one keep the spacing between them. Any other two declarations get
   one blank line between them.
3. Run `gofmt -l internal/jsonfile`; it lists nothing.

The commit reads "Order internal/jsonfile's free functions and test
helper by the outline".

### Step 11.2: Verify

- **Lines:** `cat *.go | sort` matches the baseline.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of each changed file in order gives
  the lists above.
- **Tests:** `go test -list . ./internal/jsonfile` lists 14 tests, as it
  does at d7b1580.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/jsonfile/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/jsonfile`, `git diff --cached -M
  --color-moved=zebra --color-moved-ws=allow-indentation-change` shows
  every changed block as moved.

### Done when

Every check in step 11.2 gives its result.

## Slice 12: internal/enum ✓

The package parses the names of choices held as strings, such as the drill
modes and the keyer kinds, and lists them in prose. At 8d0418e it has 1
source file of 34 lines and 1 test file of 41 lines, with 3 tests and 2
helpers. `funcorder` reports 0 issues. Also at 8d0418e:

- `enum_test.go` declares `type color` (`:10`) above `var colors`
  (`:12`). Every other test file puts its helper variables above its
  helper types (D5), and `drill` and `keyer` declare their lists, `Kinds`,
  above their types, `Kind`.

No document outside the package names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `enum.go` | the package comment, `Parse`, `Series`, `Strings` | `enum.go` |

The package has one concern, and `enum.go` holds the package comment
(D3). It keeps its order: `Parse` calls `Series`, which calls `Strings`,
so each function sits below the one that calls it (D4).

### Test files

| test file | tests | comes from |
|---|---|---|
| `enum_test.go` | `enum.go` | `enum_test.go` |

`var colors` moves above `type color` (D5). The tests keep their order,
which follows the code they test.

The list below gives the declarations of `enum_test.go` in order, as
6a55a5c built them.

```
enum_test.go
  var colors
  type color
  TestParse
  TestSeries
  TestStrings
```

### Step 12.1: Move the declarations

1. From `internal/enum`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Rebuild `enum_test.go` from line ranges of the file at 8d0418e, in the
   order the list gives. Copy each declaration's lines; never retype one.
   Two declarations that sit next to each other in both the old file and
   the new one keep the spacing between them. Any other two declarations
   get one blank line between them.
3. Run `gofmt -l internal/enum`; it lists nothing.

The commit reads "Put internal/enum's test list above its type".

### Step 12.2: Verify

- **Lines:** `cat *.go | sort` matches the baseline.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of `enum_test.go` in order gives the
  list above.
- **Tests:** `go test -list . ./internal/enum` lists 3 tests, as it does
  at 8d0418e.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/enum/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/enum`, `git diff --cached -M
  --color-moved=plain` shows every changed line as moved. The moved line,
  `type color string`, is shorter than the 20 characters `zebra` needs to
  mark a block as moved.

### Done when

Every check in step 12.2 gives its result.

## Slice 13: internal/running ✓

The package steps the summaries a caller keeps of a stream of samples: an
exponential moving average, through `Toward`, and a window of the newest
values, through `Append` and `Count`. At 1c6a714 it has 1 source file of
33 lines and 1 test file of 40 lines, with 3 tests and no helpers.
`funcorder` reports 0 issues.

`running.go` holds the package comment and the three functions (D3). None
of them calls another, so D4 sets no order among them, and
`running_test.go` tests them in the order `running.go` declares them (D5).
No other package computes a moving average, a window or a count of right
answers by hand. The slice moves nothing and has no step.

## Slice 14: internal/testutil ✓

The package holds the test setup that several packages' tests share: a
fixed start time, `T0`; a repeatable random source, `Rand`; `Swap`, which
replaces a variable for one test; `Fill`, which sets a course's recent
answers; and `Durations` and `Timeline`, which fail the test where
`timing` would return an error. At c33685d it has 1 source file of 55
lines and 1 test file of 16 lines, with 1 test and no helpers. `funcorder`
reports 0 issues.

`testutil.go` holds the package comment and every declaration (D3): `T0`
first, then the five functions, none of which calls another, so D4 sets no
order among them. `testutil_test.go` holds the one test, of `Swap` (D5).
The slice moves nothing and has no step. Whether `Durations`, `Timeline`
and `Fill` stay in the package is an open decision in
`docs/plans/test-helpers.md`.

## Slice 15: internal/timing ✓

The package turns a speed into the lengths of Morse elements and gaps, by
the PARIS standard and the Farnsworth formula, and lays encoded words out
as key-down and key-up spans at those lengths. At e48fcbf it has 1 source
file of 140 lines and 1 test file of 155 lines, with 11 tests and 5
helpers. `funcorder` reports 0 issues. Also at e48fcbf:

- `timing.go` interleaves its two concerns. `Speed` (`:16`) and its
  method `Durations` (`:52`) sit 36 lines apart, with the type
  `Durations` (`:28`) and `ErrSpeed` (`:45`) between them, and `parisDit`
  (`:76`) sits between `Speed.Durations` and `WPM`.
- `seconds` (`:81`), unexported, sits above `Span`, `Timeline`,
  `TextTimeline` and `Total`. It is the last unexported free function in
  the repository above an exported one in its file (D4).
- `Timeline` (`:94`) sits above `TextTimeline` (`:121`), which calls it
  (D4).
- `timing_test.go` takes its tests in an order of its own, with `down`
  and `up` (`:90`) among them, and its helpers `ms`, `encode` and
  `durations` serve the tests of both concerns.

No document needs a change: outside the package, only this plan's slice
11 section names `timing.go`, in a statement dated d7b1580.

### Source files

| file | holds | comes from |
|---|---|---|
| `timing.go` | the package comment, `Span`, `TextTimeline`, `Timeline`, `Total` | `timing.go` |
| `speed.go` | `ErrSpeed`, `parisDit`, `Speed` with `Farnsworth` and `Durations`, `Durations` with `Mark`, `WPM`, `seconds` | `timing.go` |

The package comment names both concerns: the layout, which it names
first, stays in `timing.go` with the comment (D3), and the lengths a
speed gives move to `speed.go`, named for its main type (D2). Each file
follows D4:

- `speed.go` puts `ErrSpeed` and `parisDit` first, then `Speed` with its
  methods in their order, then the type `Durations` with `Mark`, then
  `WPM` and last `seconds`, below the exported function.
- `timing.go` puts `Span`, a type with no methods, first, then
  `TextTimeline` above `Timeline`, which it calls, then `Total`.

No comment changes: no comment in the package names a file or the
position of a declaration in its file.

The lists below give each source file's top-level declarations in order,
as 4810243 built them.

```
timing.go
  type Span
  TextTimeline()
  Timeline()
  Total()

speed.go
  var ErrSpeed
  const parisDit
  type Speed
  Speed.Farnsworth()
  Speed.Durations()
  type Durations
  Durations.Mark()
  WPM()
  seconds()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `harness_test.go` | the helpers both test files use: `ms`, `encode`, `durations` | `timing_test.go` |
| `speed_test.go` | `speed.go` | `timing_test.go` |
| `timing_test.go` | `timing.go` | `timing_test.go` |

`TestParisWordLength` and `TestParisAt20WPMTakesThreeSeconds` lay out
PARIS with `Timeline` and `Total`, and check the lengths
`Speed.Durations` gives: the reference word takes 50 dits at the
character speed, and 60/FWPM seconds. The 60/FWPM check is the only test
of the Farnsworth constants. The two tests join the tests of
`Speed.Durations`. As the only callers of `encode` in `speed_test.go`,
they take `encode` into `harness_test.go`, and as the only callers of
`Total` in the package, they put its tests in `speed_test.go`. `down`
and `up` serve only the tests of `Timeline` and stay in
`timing_test.go`, above its tests (D5). The lists below give each test
file's declarations in order, as 4810243 built them.

```
harness_test.go
  const ms
  encode()
  durations()

speed_test.go
  TestFarnsworth                               Speed.Farnsworth
  TestDurationsStandard                        Speed.Durations
  TestDurationsFarnsworthKeepsCharacterSpeed
  TestParisWordLength
  TestParisAt20WPMTakesThreeSeconds
  TestDurationsErrors
  TestMark                                     Durations.Mark
  TestWPMInvertsDurations                      WPM

timing_test.go
  down()
  up()
  TestTextTimeline                             TextTimeline
  TestTimeline                                 Timeline
  TestTimelineEmpty
```

### Step 15.1: Move the declarations

1. From `internal/timing`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Build `speed.go`, `harness_test.go` and `speed_test.go`, and rebuild
   `timing.go` and `timing_test.go`, from line ranges of the files at
   e48fcbf, in the order the lists give. Copy each declaration's lines,
   doc comment included; never retype one. Two declarations that sit next
   to each other in both the old file and the new one keep the spacing
   between them. Any other two declarations get one blank line between
   them. Each file imports what its declarations use.
3. Run `gofmt -l internal/timing`; it lists nothing.

The commit reads "Split internal/timing's speed from its layout".

### Step 15.2: Verify

- **Lines:** `cat *.go | sort` matches the baseline but for the package
  clauses, imports and blank lines of the new files.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of each file in order gives the
  lists above.
- **Tests:** `go test -list . ./internal/timing` lists 11 tests, as it does
  at e48fcbf.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/timing/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** after `git add internal/timing`, `git diff --cached -M
  --color-moved=plain` shows every changed line as moved but for the
  package clauses and imports.

### Done when

Every check in step 15.2 gives its result.

## Slice 16: internal/update

The package asks GitHub whether a newer release of morse is out, and keeps
a successful answer for a day. At 23bd4f9 it has 1 source file of 128
lines and 1 test file of 220 lines, with 11 tests and 5 helpers.
`funcorder` reports 0 issues. Also at 23bd4f9:

- `update.go` declares `state` (`:43`), a type with neither methods nor
  a constructor, below `Checker` (`:34`), the file's main type (D4).

No document outside the package names its files.

### Source files

| file | holds | comes from |
|---|---|---|
| `update.go` | the package comment, `LatestURL`, `PageURL`, `interval`, `maxBody`, `timeout`, `state`, `Checker` with `Newer`, `fetch`, `load` and `save`, `DefaultStatePath` | `update.go` |

The file holds one concern: `Checker.Newer` and the methods it calls,
which ask for the latest release and keep the answer (D2). Keeping the
answer is part of how `Newer` works, so `state`, `load`, `save` and
`DefaultStatePath` stay with it. `state` moves above `Checker` (D4).
`fetch`, `load` and `save` sit below `Newer`, which calls each of them,
and `DefaultStatePath`, the one free function, stays last.

No comment changes: no comment in the package names a file or the
position of a declaration in its file.

The list below gives the top-level declarations of `update.go` in order,
as step 16.1 builds them.

```
update.go
  const LatestURL
  const PageURL
  const interval
  const maxBody
  var timeout
  type state
  type Checker
  Checker.Newer()
  Checker.fetch()
  Checker.load()
  Checker.save()
  DefaultStatePath()
```

### Test files

| test file | tests | comes from |
|---|---|---|
| `update_test.go` | `update.go` | `update_test.go`, unchanged |

The five helpers sit above the tests (D5), and the tests of `Newer` come
before `TestDefaultStatePath`, as the code they test does.

### Noticed, not changed

- `maxBody` (`update.go:28`) has no doc comment. It caps the body of
  GitHub's answer at 1 MiB, and every other declaration in the file has
  a comment.
- `cmd/morse/train_test.go:162` and `internal/tui/tui_test.go:63` write
  out the release page's URL, which `PageURL` (`update.go:23`) holds.
  `LatestURL` (`:20`) and `PageURL` both write out the repository path
  `sss7526/morse`.
- `TestNewerIgnoresACorruptState` repeats the two file writes of
  `writeState` (`update_test.go:198`, `:199`) to write content that
  `writeState`, which takes a `state`, cannot.
- `tagged` (`update_test.go:34`) adds `"draft":false` to every answer.
  `fetch` reads no such field, and `LatestURL` leaves drafts out.

### Step 16.1: Move the declaration

1. From `internal/update`, record the baseline in a directory outside the
   repository:
   - `cat *.go | sort`
   - `go doc -all -u . | sort`
2. Rebuild `update.go` from line ranges of the file at 23bd4f9, in the
   order the list gives: `state` (`:43`–`:46`) moves, with its blank line,
   from below `Checker` to above it. Copy its lines; never retype them.
3. Run `gofmt -l internal/update`; it lists nothing.

The commit reads "Put update's state type above Checker".

### Step 16.2: Verify

- **Lines:** `cat *.go | sort` matches the baseline.
- **Declarations:** `go doc -all -u . | sort` matches the baseline.
- **Order:** listing the declarations of `update.go` in order gives the
  list above.
- **Tests:** `go test -list . ./internal/update` lists 11 tests, as it
  does at 23bd4f9.
- **funcorder:** `golangci-lint run --enable-only funcorder
  ./internal/update/` reports 0 issues.
- **CI:** `make ci` passes.
- **Diff:** `git diff -M --color-moved=zebra` shows every changed line as
  moved.

### Done when

Every check in step 16.2 gives its result.

## Do not

- Change a line inside a declaration, its doc comment or its directives.
- Rename an identifier or a test.
- Split a `const`, `var` or `type` block, or join two.
- Act on an item under "Noticed, not changed" in a slice's commit.
- Add section banner comments.
- Leave a test outside the test file of the source file it tests (D5).
- Add a file named `util`, `helpers`, `misc`, `common`, `types` or
  `constants`.
