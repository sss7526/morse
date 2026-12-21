# Test helpers

Status: undecided. The decision waits until the package layout slices are
done.

`internal/testutil` holds the setup that several packages' tests share.
Three of its six helpers serve one package each and import it, which ties
`testutil` to `koch` and `timing`. This plan sets out where those three
could live and what each choice costs.

## Measured

At 4810243, counting each use in Go code and leaving out comments:

| helper | does | imports | uses | files | packages whose tests use it |
|---|---|---|---|---|---|
| `T0` | the fixed time tests start their clocks at | | 151 | 14 | `audio/output`, `drill`, `keyer`, `store`, `tui`, `update` |
| `Rand` | a random source that repeats its sequence | | 89 | 16 | `content`, `drill`, `keyer`, `store`, `tui` |
| `Swap` | replaces a variable for the rest of one test | | 14 | 8 | `cmd/morse`, `tui`, `update` |
| `Durations` | a speed's durations, failing the test on an error | `timing` | 19 | 7 | `audio`, `cmd/morse`, `keyer`, `tui` |
| `Timeline` | a text's spans at a speed, failing the test on an error | `timing` | 10 | 2 | `audio`, `cmd/morse` |
| `Fill` | sets a course's recent answers to n right ones | `koch` | 17 | 9 | `drill`, `tui` |

- `testutil` imports `koch` and `timing`. `koch` imports `code` and
  `running`, and `timing` imports `code`. A test inside any of the four
  cannot import `testutil` without an import cycle, and the package
  comment says so. No test in the four uses it today.
- A reader looking for a test helper for `timing` finds no exported one
  in `internal/timing`: `Durations` and `Timeline` sit in `testutil`,
  which the reader has to know about first.
- `internal/timing/harness_test.go:21` declares `durations`, with the
  body of `testutil.Durations`, for `timing`'s own tests. Those tests can
  import neither `testutil` nor a `timingtest` that imports `timing`, so
  the copy stays under every option.
- In the Go standard library, `net/http/httptest` and
  `crypto/mlkem/mlkemtest` sit beside the package they serve, named with
  a `test` suffix. `testing/iotest`, `testing/fstest` and
  `testing/slogtest` sit under `testing`.

## Options

| option | `testutil` holds | new packages | uses that change |
|---|---|---|---|
| A. Keep | all six | none | none |
| B. Split both | `T0`, `Rand`, `Swap` | `internal/timing/timingtest` with `Durations` and `Timeline`; `internal/koch/kochtest` with `Fill` | 46, in 16 test files |
| C. Split timing | `T0`, `Rand`, `Swap`, `Fill` | `internal/timing/timingtest` with `Durations` and `Timeline` | 29, in 7 test files |

- **A** keeps one place for every shared helper, at the cost the measured
  list gives.
- **B** leaves `testutil` importing no morse package, so any package's
  tests can use it, and drops the caveat from its package comment. Each
  helper that serves one package sits beside that package. `kochtest`
  holds one function.
- **C** gives `timing` its helper package and keeps `Fill` where it is.
  `testutil` still imports `koch`, so tests inside `code`, `koch` and
  `running` still cannot use it; tests inside `timing` can.

## What would decide it

- Whether a test inside `code`, `koch`, `running` or `timing` comes to
  need `T0`, `Rand` or `Swap`.
- Whether more helpers that serve one package arrive. Milestone 11 adds
  phrase courses, whose tests may need fixtures of their own.
- The vocabulary plan renames `koch.Progress` to `koch.Standing`, which
  changes `Fill`'s parameter, and `drill.Record.Course` to
  `Record.Standing`, which changes most calls of `Fill`. Whichever change
  lands second works from the code the first one leaves.

## Steps for B

Each step is one commit that passes `make ci`. C runs step 1, and its
step 3 rewrites the comment to name `code`, `koch` and `running` alone.

1. Add `internal/timing/timingtest/timingtest.go`, with the comment
   `// Package timingtest holds test helpers for code that uses timing.`,
   and move `Durations` and `Timeline` into it from `testutil.go` with
   their doc comments. Change `testutil.Durations` and
   `testutil.Timeline` to `timingtest.Durations` and
   `timingtest.Timeline` in their 7 files. `gopls imports -w` on each
   changed file settles its imports, `testutil.go`'s import of `timing`
   among them.
2. Add `internal/koch/kochtest/kochtest.go`, with the comment
   `// Package kochtest holds test helpers for code that uses koch.`, and
   move `Fill` into it the same way, across its 9 files. `testutil.go`
   loses its import of `koch`.
3. Drop the sentences of `testutil`'s package comment about the packages
   whose tests cannot import it.

After step 3, `git grep -n 'testutil\.\(Durations\|Timeline\|Fill\)' --
'*.go'` prints nothing.
