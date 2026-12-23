# Milestone 16: Tests on every platform

Status: built. The first run on GitHub is open.

GitHub runs the tests on macOS and Windows as well as Linux: at every push, and
again before a release publishes. The same milestone hardens the build: the race
detector, pinned actions, monthly dependency updates, and archives that come out
identical when rebuilt.

| step | adds | checked by |
|---|---|---|
| 1 | tests that hold on macOS and Windows | `make ci`, `go vet` for both |
| 2 | the race detector in `make test` | `make ci` |
| 3 | the platform jobs, in CI and before a release | the first push |
| 4 | pinned actions and Dependabot | the first push |
| 5 | reproducible archives | two builds compared |
| 6 | PLAN.md, a review and its fixes | `make ci` |

Each step is one commit on `main`. Before each commit run `make fmt`, then
`make ci`. The order lets the first push carry the test fixes with the jobs that
need them.

## What runs where

| | Linux | macOS | Windows |
|---|---|---|---|
| tests | with the race detector | yes | yes |
| format, lint for all three systems, vulnerabilities, dependencies | yes | | |
| release build of all six binaries | yes | | |

GitHub's standard runners cost nothing for a public repository.

**What it covers:** the database, its lock, backup and reset; paths and links;
the parts written for one system, such as `cmd/morse/tabs_unix.go`; the drills,
decoder, synthesizer and screens.

**What stays a check by hand:** real sound, since the tests use fakes and the
runners need no audio device; how a terminal draws the screen; key releases; and
macOS on Intel and Windows on ARM, which the release builds and nobody runs.

## Step 1: tests that hold on macOS and Windows

`go vet ./...` compiles every test for both systems today. Reading the tests
turned up these, which would fail or leak into each other when run:

| test | problem | fix |
|---|---|---|
| `cmd/morse` `TestParseTrainDefaults` | expects the database under `XDG_CONFIG_HOME`, which only Linux reads | expect it under `os.UserConfigDir()` |
| `cmd/morse` `TestTheDefaultFileMayBeALink` | sets no `AppData`, so on Windows it leaves its link in the directory all the tests share, and `TestTheWayOutOfTheDefaultFileNeedsNoPath` writes through it | `testutil.ConfigDir` |
| `cmd/morse` `TestBareMorseRunsTrainer`, `store` `TestDefaultPath` | set only `XDG_CONFIG_HOME`, so elsewhere they use the shared or the real directory | `testutil.ConfigDir` |
| `cmd/morse` `TestAFileThatFailsToOpenNamesTheWayOut` | expects a POSIX shell's quotes around a path in a hint | `commandArg`, which has its own test |
| five tests that make links | Windows refuses links to a user without Developer Mode. GitHub's runner has the right | `testutil.Symlink` |

Two helpers join `internal/testutil`:

- `ConfigDir(t)` makes a temporary directory, points `XDG_CONFIG_HOME`, `HOME`
  and `AppData` at it for the test, and returns `os.UserConfigDir()`.
- `Symlink(t, target, link)` makes the link. On Windows it skips the test when
  the system refuses for lack of that right, and fails on any other error.

`TestMain` in `cmd/morse` stays, for the tests that set nothing.

A new `.gitattributes` holds `* text=auto eol=lf`. Git on Windows otherwise
checks files out with CRLF, which would put a different `schema.sql` in a binary
built there.

**Checked and sound by reading:**

- `requirePrivate` skips file modes on Windows.
- `flock` closes its file when it does not get the lock, so Windows can delete
  the test's directory.
- `syscall.ENOTSUP` and `ENOSYS` match `errors.ErrUnsupported` on Windows.
- The audio tests for oto open no device.

**Settled only by a run:**

| question | where | if it fails |
|---|---|---|
| `/dev/ptmx` accepts terminal settings before its other end opens | macOS, `TestWithoutTabs` | open the pair, or skip there and leave it to the check by hand |
| SQLite's files close before the test's directory goes | Windows, `store` and `cmd/morse` | close the database in the test, or in morse if morse leaves it open |
| `morse reset all` renames a damaged database on Windows, which refuses to rename an open file | Windows, `aside_test.go`, `reset_test.go`, `data_test.go` | fix `store`: learners would meet it in `morse reset all` |
| the short waits in `drill_test.go` and `store_test.go` hold on a slower runner | both | wait on a signal in place of a time |

A failure that shows a fault in morse gets its own commit with the fix.

## Step 2: the race detector

`make test` becomes:

```make
test:
	@CGO_ENABLED=1 GOTEST_SKIPNOTESTS=true $(GOTEST) -race -v ./...
```

The detector finds two goroutines using the same data at once. morse has such
pairs: the synthesizer and the screens, the update check, the paddle's channel.

- All tests pass under it today. The run takes 13 s in place of 6 s here.
- It needs cgo and a C compiler, so `make test` now does too. The README's build
  steps do not use `make test`. PLAN.md's "Local CI" gains the line.
- Release builds stay `CGO_ENABLED=0`, which GoReleaser sets for itself.
- The macOS and Windows jobs run without it. The code is the same but for a few
  files, and Windows would need a C compiler.

## Step 3: the platform jobs

A new `.github/workflows/platforms.yml`, which both other workflows call:

```yaml
name: platforms

# ci.yml and release.yml call this.
on:
  workflow_call:

permissions:
  contents: read

jobs:
  test:
    strategy:
      # A failure on one system says nothing about the other.
      fail-fast: false
      matrix:
        os: [macos-latest, windows-latest]
    runs-on: ${{ matrix.os }}
    timeout-minutes: 20
    steps:
      - uses: actions/checkout@SHA # v7.0.1
      - uses: actions/setup-go@SHA # v7.1.0
        with:
          go-version-file: go.mod
          cache: ${{ !startsWith(github.ref, 'refs/tags/') }}
      - name: Test
        run: go test ./...
```

`ci.yml` gains:

```yaml
  platforms:
    uses: ./.github/workflows/platforms.yml
```

`release.yml` gains the same job, and its `release` job gains
`needs: platforms`. A push that carries both the commits and the tag starts CI
and the release together, so without this a release could publish while the
Windows tests are still failing.

- The jobs call `go test` directly. The Makefile assumes a Unix shell.
- The release then waits for the slowest of the two before it starts. A failure
  there publishes nothing. The fix is a commit and a new patch tag.
- The `-latest` runners change system versions over time, which matches what
  learners run. Today they are macOS 26 on Apple silicon and Windows Server
  2025.
- `ci.yml` also gains `concurrency`, which cancels a branch's older run when a
  newer push arrives.

## Step 4: pinned actions and Dependabot

An action's tag can move to other code. A commit SHA cannot. Every `uses:` line
takes the SHA, with the version in a comment that Dependabot reads and updates:

| action | version | SHA |
|---|---|---|
| `actions/checkout` | v7.0.1 | `3d3c42e5aac5ba805825da76410c181273ba90b1` |
| `actions/setup-go` | v7.1.0 | `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` |
| `actions/attest-build-provenance` | v4.2.2 | `4d101475d8b20a2381f78447822ac1eab6504dd8` |

Look each up again with `git ls-remote --tags` when building this step.

`.github/dependabot.yml`:

```yaml
version: 2
updates:
  - package-ecosystem: github-actions
    directory: /
    schedule:
      interval: monthly
    groups:
      actions:
        patterns: ["*"]
  - package-ecosystem: gomod
    directory: /
    schedule:
      interval: monthly
    groups:
      modules:
        patterns: ["*"]
```

- That makes at most two pull requests a month, and CI tests each on all three
  systems. Security fixes can come sooner, if the repository has them turned on.
- `make upgrade` still updates the modules by hand at any time. Dependabot then
  closes its own pull request.
- The Makefile's tool versions stay manual, since Dependabot reads no Makefile.

`release.yml` sets `cache: false` on its Go setup, so a release builds from
nothing that another run saved.

## Step 5: reproducible archives

Two clean clones of one commit build archives with different checksums today,
since each file keeps the time it was checked out or built.

| setting in `.goreleaser.yaml` | covers | alone |
|---|---|---|
| `mod_timestamp: '{{ .CommitTimestamp }}'` on the build | the binary's time | all six archives still differ |
| `builds_info` with `mtime: '{{ .CommitDate }}'`, and the same under `info` for each entry of `files` | the binary, `README.md`, `LICENSE` and `licenses/` inside the archive | |
| both | | `checksums.txt` identical |

A trial of each pair on this machine gave those results. The rebuild needs the
same Go version, which `go.mod` names, and the same GoReleaser, which the
Makefile pins.

**Check:** clone the commit twice, a few seconds apart, run `make
release-snapshot` in each, and compare `dist/checksums.txt`.

## Step 6: documents and review

- PLAN.md: "Local CI" and "Release" describe the new jobs; "Tests across
  packages" names the two helpers; the item under "After milestone 14" goes.
- README: no change. Learners see nothing of this.
- The review, and its fixes.

## After the first push

1. The **ci** run on GitHub's Actions tab shows three jobs: `verify`, and
   `platforms` for macOS and for Windows.
2. For a red job, open it, open the Test step, and copy from the first `--- FAIL`
   to the end.
3. Dependabot may open its first pull requests at once. Merge them when their
   checks are green.
4. The next tag's **release** run shows `platforms` finishing before `release`
   starts.

The milestone is done when both platform jobs are green and one release has gone
through them.

## Check by hand, on Windows

Start a Listen session, put the computer to sleep for a minute, wake it, and
carry on. The sound should return.

morse treats a stream that takes no samples for three seconds as stopped. The
clock it reads stops during sleep on Linux, and may run on Windows, where the
wake would look like a stopped stream and end the session. No runner can test
this.

## Left out

| what | why |
|---|---|
| Intel Macs, Windows on ARM | the same code, built for another processor; add a runner if someone reports a fault there |
| lint and format on each system | lint already runs for all three from Linux |
| running the released binary on each system | it comes with milestone 15, which installs it there |
| a coverage threshold | no decision waits on the number |
