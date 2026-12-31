# Working on morse

[docs/design.md](docs/design.md) holds the rules morse keeps and their reasons, and
[ROADMAP.md](ROADMAP.md) the work ahead. For a question or a bug, see
[SUPPORT.md](SUPPORT.md).

- [Build and check](#build-and-check)
- [Layout](#layout)
  - [Inside a package](#inside-a-package)
  - [Tests across packages](#tests-across-packages)
  - [Words](#words)
- [Testing with a screen reader](#testing-with-a-screen-reader)
- [Workflows and releases](#workflows-and-releases)

## Build and check

`make help` lists the targets, and the Makefile pins each tool's version.
`make ci` runs the format check, tests with the race detector (which needs a C
compiler), lint for all three systems, govulncheck, a check that Linux links no
purego, the GoReleaser check, the six release binaries and the Windows setup
programs.

| tool | needed by |
|---|---|
| Docker | `make lint` and so `make ci`, for ShellCheck, and `make test-installers` |
| NSIS (`sudo apt install nsis`) | `make ci`, for the Windows setup programs |
| Inkscape and ImageMagick | `make icons`, after a change to `packaging/icon/morse.svg` |

`make installers` then `make test-installers` installs, updates and removes morse
in containers of each Linux system.

## Layout

```
cmd/morse/                  entry point and subcommands
internal/code/              character table, prosigns, text to elements, patterns to characters
internal/timing/            PARIS and Farnsworth timing, element timelines
internal/timing/timingtest/ test helpers for code that uses timing
internal/window/            window of the newest values of a stream
internal/enum/              parsing and listing names chosen from a list
internal/koch/              course order, level, promotion rule
internal/koch/kochtest/     test helpers for code that uses koch
internal/drill/             drill engine: prompt selection, scoring, response time, item alignment
internal/content/           word, Q-code, abbreviation and phrase lists; callsign generator, rules and call list
internal/keyer/             decoder, iambic and tap keyers, Send keying and learning
internal/audio/             synthesizer: the tone and the hiss under it
internal/audio/output/      platform output: pulse on Linux, oto on Windows and macOS
internal/diag/              diagnostic log, sound call times, and the cause of a misread paddle character
internal/store/             the database and its lock; starts sessions, says when a course opens
internal/store/storetest/   test helpers for code that uses store
internal/stats/             practice totals, course summaries, trends and character records
internal/update/            update check against GitHub's latest release
internal/tui/               terminal frontend
internal/testutil/          test setup several packages' tests share
docs/                       the README's recordings, and the design
docs/demo/                  the recordings' tapes, and the program that writes their database
docs/plans/                 plans for work on the roadmap
packaging/install.sh        the install script for macOS and Linux
packaging/desktop/          what opens morse from an icon on Linux and macOS
packaging/icon/             the icon's drawing, and its Windows form
packaging/windows/          the Windows setup program
packaging/test/             tests that install, update and remove morse
```

The drill engine, decoder, keyers and statistics take times as input and never
read the clock, so tests drive them with exact times.

### Inside a package

Each file holds one concern, named in the package's own words: a screen, a
type with its methods, a feature, or a family of functions with one job. A
small concern joins the concern it serves, and no file collects leftovers
under a name such as `util`, `helpers`, `misc`, `common`, `types` or
`constants`. `<package>.go` holds the package comment and the package's
entry point.

Every source file follows one outline:

1. Constants and variables.
2. Types with neither methods nor a constructor: enumerations with their
   constants, messages, interfaces, and plain data such as a menu row.
3. The main type, the one the file's concern centers on, with its
   constructor and methods.
4. Methods of a type declared in another file, as `items.go` and `send.go`
   hold `drillScreen` methods.
5. Other types, each with its constructor and methods.
6. Free functions, the exported ones before the unexported.

A type's exported methods come first, in the order a caller uses them
(`Init`, `Update`, `View`). A screen's methods follow with `init`, then
`update` and the methods it leads to, then `view` and the methods it leads
to, and last the methods that several others call. A method or function
sits below the first one that calls it, and a helper with one caller sits
close under it. Files carry no section banner comments.

`x_test.go` holds the tests of `x.go`, in the order of the code they test.
`<package>_test.go` also holds the tests that run a whole session, which
cross every file. A helper that one test file uses sits in that file, and
one that several use goes to `harness_test.go`. A test file puts its
helpers above its tests: constants, variables, types, then functions.

A renamed file lands in a commit of its own, with no other change, so git
detects the rename and `git log --follow` traces the file through it.

### Tests across packages

- A test checks its own package. It takes expected values from its own
  inputs, or from what its package's code receives from a dependency, such
  as a prompt or a keying's deadline. The dependency's own tests cover the
  dependency's rules.
- A test gets a dependency's value the way its package's code does, when
  that path is short: `tui`'s tests get a paddle from a `keyer.Keying`, and
  a keyed item from `Keying.Item`.
- Setup that several packages' tests share sits beside the package whose
  values it builds, in a `<package>test` package that uses only exported
  names, as `net/http/httptest` sits beside `net/http`. `testutil` holds
  the shared setup that imports no package of this module.
- The tests also run on macOS and Windows. A test takes the user config
  directory from `testutil.ConfigDir`, which sets it on each system, and makes
  links with `testutil.Symlink`, which skips where Windows refuses them.
- A test imports the module packages its package's code imports, their
  `<package>test` packages, and `testutil`. A test may also import `koch`
  to check its package's lists or fixtures against the course order.

A package exports the names other packages' code uses. A name that only
other packages' tests use stays exported when those tests cannot build or
check a value without it:

| case | example |
|---|---|
| the only constructor of a type whose zero value is invalid | `koch.NewStanding`, `store.NewProgress` |
| a parameter of a rule that tests need to build a state at the rule's edge | `koch.Window` |
| the type of an exported field, or a value such a field holds | `keyer.Rhythm`, `keyer.Mark`, `keyer.IambicB`, `store.Materials` |
| an error that another package's tests return or match with `errors.Is` | `timing.ErrSpeed`, `output.ErrClosed` |

### Words

| word | means | in code |
|---|---|---|
| skill | Listen, Read, Flash or Send | `drill.Skill` |
| course | a skill and a material, which the learner works through by the Koch method | `drill.Course` |
| standing | where a course stands in its order: the order, how many of its characters are unlocked, and the answers since the last unlock | `koch.Standing` |
| sitting | one run of a course, as the database keeps it: when it began, its speeds, its noise level and its keyer | `store.Sitting`, the `sitting` table |
| record | a course's saved state: its standing and the statistics of its characters | `drill.Record` |
| progress | the learner's saved training state, for one course or for all: one course's progress is its record, and all progress is every course and the Send keying profile | `drill.Record` for one course; `store.Progress`, the course tables of `morse.db` for all; `morse reset` clears either |

## Testing with a screen reader

- `orca -u DIR --debug-file FILE` records what Orca speaks, with its settings kept
  out of the way. It turns on GNOME's `toolkit-accessibility` and leaves it on.
- `gnome-shell --headless` on a message bus of its own keeps the test off the
  desktop, and Mutter's `RemoteDesktop` interface presses the keys.

## Workflows and releases

| workflow | runs on | does |
|---|---|---|
| `ci.yml` | every branch push and pull request | `make ci` on Linux |
| `platforms.yml` | a branch push or pull request that changes Go code, the modules, `cmd/`, `internal/`, `.gitattributes` or the workflow, and every release | `go test ./...` on macOS (Intel) and Windows |
| `installers.yml` | a branch push or pull request that changes `packaging/`, `.goreleaser.yaml`, the Makefile or the workflow, and every release | builds two versions, then installs, updates and removes them on Linux, macOS and Windows; keeps the files for 7 days |
| `release.yml` | a pushed tag that starts with `v` | `platforms.yml` and `installers.yml`, then `make verify release-check` and `make release` on Linux |

- GitHub compares a push with the one before it, so a push that changes only
  documents after a failed `platforms.yml` run starts no new one. The release
  repeats the tests.
- The macOS tests run on Intel, since jobs for GitHub's Apple silicon runners
  timed out waiting for a machine. They can move to `macos-latest` when those
  free up.
- The workflows name each action by commit. Dependabot asks monthly for updates
  to the actions and the Go modules. The Makefile's tool versions change by hand.
- Archive names hold no version, so the README links to the latest release's
  files.
- Two builds of a commit with the same Go give identical files, which
  `make reproducible` checks. The workflow attests them.
- Each archive holds the licenses of every module its binary links and of Go
  itself, as the MIT, BSD and Apache licenses require for binary copies. The
  modules differ by platform, so each has its own `make licenses`.
