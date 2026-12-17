# Dah ratio learning

Status: done. The trainer ran by hand on a progress file whose straight
key rhythm lacked `dah_var`: it loaded, Send characters read as before,
and the file saved `dah_var` beside `dah`.

At 1bdaa59, `keyer.Rhythm.Learn` moved `Dah`, the learned dah length in
dits, a fifth of the way toward each right answer's dah ratio, with no
limit on the step. The Send characters drill reads each answer from marks
the decoder has already named dit or dah, so a right answer survives a
dit that the clock measured near zero: a press and a release that the
program handles together. That answer's dah ratio runs into the
thousands, or past 100,000 when both events carry the same instant, and
`Dah` followed it. Every later reading uses `Dah`: `Read` sets its dit and
dah boundary at √`Dah` dits, and a character keyed with dahs alone takes
its dit from the dahs over `Dah`.

The gap classes of a rhythm guard against such a measurement.
`Spread.add` clips each gap to `tail` standard deviations of the learned
mean before it moves the class, and the variance it learns sets that
width for each learner. This plan learns `Dah` the same way.

## Measurements

The figures below come from a scratch test in `internal/keyer` at
1bdaa59 that runs both rules side by side: the rule at 1bdaa59 (`Dah +=
LearnRate * (ratio - Dah)`) and the clipped rule of D1 (a `Spread` over the
logarithm, starting at `Dah` 3 and variance `startSpread²`). Each
simulated answer keys one to three dits and one to three dahs, each mark
with log-normal jitter of the standard deviation named.

**M1. One glitch at 1bdaa59.** A right A keyed as a 50 µs dit and a 180 ms dah
moves `Dah` from 3 to 722. Coming back within 5% of its value before the
glitch takes 29 to 39 right answers, across learners with true ratios
2.2, 3.0, 3.2 and 4.0.

**M2. One glitch under D1.** The same answer moves `Dah` from 3.06 to 3.25
for a steady learner (jitter 0.08), from 4.15 to 4.58 (ratio 4.0, jitter
0.15), from 2.28 to 2.52 (ratio 2.2, jitter 0.15) and from 3.45 to 4.19
(ratio 3.2, jitter 0.3). It comes back within 5% in 1 to 3 answers.

**M3. Clean keying.** With no glitch, the two rules stay within 0.8%
(jitter 0.08), 2.9% (jitter 0.15) and 11% (jitter 0.3) of each other over
answers 50 to 150. The rule at 1bdaa59 follows the arithmetic mean of the
ratios, which a noisy ratio pulls upward; D1 follows the geometric mean,
the average that `Read` uses for the item's dit and for `Keyed.Dah`.

**M4. A learner far from 3.** Starting from 3, answers until `Dah` comes
within 5% of the learner's true ratio (one simulated learner per ratio,
jitter 0.12): ratio 2.0 takes 9 under both rules; 4.0 takes 8 under the
old rule and 10 under D1; 6.0 takes 11 under both; 8.0 takes 11 under the
old rule and 15 under D1, whose first steps clip until the learned
variance widens. The medians over 50 learners per ratio run 10 and 10,
7 and 8, 10 and 11, 11 and 12.

**M5. Reading.** `TestRhythmLearnsEachRhythm` logs how many generated
words each learner misreads, and
`TestLoneCharactersReadNoWorseThanTheStandardGap` how many lone
characters. At 1bdaa59 they read:

| test | logged misreads |
|---|---|
| `TestRhythmLearnsEachRhythm`, words 1 to 5 of 500 | 8, 8, 4, 19, 19, 2, 40, 54 |
| `TestRhythmLearnsEachRhythm`, words 6 to 50 of 4,500 | 1, 1, 0, 7, 21, 0, 7, 71 |
| `TestLoneCharactersReadNoWorseThanTheStandardGap`, learned, of 500 and 2,500 | [0 0], [1 0], [0 0], [12 0], [49 0], [8 578], [57 3], [3 26] |

After step 1 every count is the same but one: the last learner of
`TestRhythmLearnsEachRhythm` misreads 55 of its first 500 words, where it
misread 54.

## Decisions

**D1. `Dah` learns as a gap class does.** `Learn` builds a `Spread` whose
mean is the logarithm of `Dah` and whose variance is `DahVar`, adds the
logarithm of the answer's ratio with `Spread.add`, and keeps the new mean
and variance. The step size stays `LearnRate`, and the clip stays `tail`
standard deviations, so a steady keyer's clip narrows toward `minVar`
and a shaky keyer's widens.

**D2. `Rhythm` gains `DahVar`,** the variance of the logarithm of the dah
ratios learned, saved as `dah_var`. `Textbook` sets it to
`startSpread * startSpread`. `Dah` keeps its meaning and its JSON name.

**D3. A rhythm without `dah_var` loads with the starting variance.**
`Rhythm.UnmarshalJSON` sets `DahVar` to `startSpread²` before decoding,
so a progress file that holds a learned rhythm keeps loading and keeps
its `Dah`. `store.Version` stays 1: an older morse ignores `dah_var`.

**D4. `Validate` rejects a `DahVar` that is not finite and positive,** as
`Spread.validate` rejects a variance.

**D5. The `dah > 1` guard in `Learn` stays.** A ratio of 1 or less still
comes from marks the decoder named against a dit that changed within the
item.

**D6. Nothing else changes.** `Read`, `itemDit`, `Keyed.Dah`, gap learning,
the decoder (which already clips each dit sample to between half and
twice its estimate) and the TUI stay as they are.

## Step 1: Clip the dah ratio

- `internal/keyer/rhythm.go`:
  - `Rhythm` gains ``DahVar float64 `json:"dah_var"` `` after `Dah`, with a
    comment naming it the variance of the logarithm of the dah ratios
    learned, which sets how far one ratio can move `Dah`.
  - `Textbook` sets `DahVar: startSpread * startSpread`.
  - `func (r *Rhythm) UnmarshalJSON(data []byte) error` decodes into a
    local type `rhythm` with `Rhythm`'s fields whose `DahVar` starts at
    `startSpread * startSpread`. A decoding error then names `rhythm.dah`
    where it named the field's path from the file's root.
  - `Validate` returns `keyer: rhythm dah variance %v, want a finite
    positive number` for a `DahVar` that is not finite or not above 0,
    after the `Dah` check.
  - `Learn`'s dah step becomes:
    ```go
    if dah, ok := k.Dah(); ok && dah > 1 {
        s := Spread{Mean: math.Log(r.Dah), Var: r.DahVar}
        s.add(math.Log(dah))
        r.Dah, r.DahVar = math.Exp(s.Mean), s.Var
    }
    ```
    `Learn`'s comment says it moves `Dah` as `Spread.add` moves a class.
- Tests, `internal/keyer/rhythm_test.go`:
  - `TestLearnClipsAFarDahRatio`: from `Textbook`, learning an A read
    from a 50 µs dit and a 180 ms dah, each named as the decoder names
    it, sets `Dah` to `3·exp(LearnRate·tail·startSpread)`, about 3.59.
    `DahVar` widens to `v + LearnRate·(tail²·v − v)` for the starting
    variance v. Six clean A's at 60 and 180 ms then bring `Dah` within 5%
    of 3.
  - `TestLearnFollowsAFarDahRatio`: forty clean answers keyed at a ratio
    of 8 bring `Dah` within 2% of 8.
  - `TestRhythmJSON`: `Textbook` survives a round trip through
    `encoding/json`; a rhythm whose JSON lacks `dah_var` loads with
    `DahVar` equal to `startSpread²` and keeps its `Dah`.
  - `TestRhythmValidate` gains a `DahVar` of 0, -0.1, NaN and +Inf.
  - `TestLoadRejectsBadFiles` (`internal/store`) gains a rhythm whose
    `dah_var` is 0.
  - `TestLearnMovesTheDahRatio` expects the step in log terms and the
    variance it learns.
- Test, `internal/store/store_test.go`: `TestLoadReadsARhythmWithoutDahVar`
  loads a progress file whose straight rhythm lacks `dah_var`, through
  the record's map of rhythms.
- Test, `internal/tui/send_test.go`: `TestSendCharactersClipAGlitchInTheDahRatio`
  keys a right character that has dits and dahs (K, at level 2) on the
  straight key, its first dit's press and release at the same instant,
  and checks that the straight rhythm saved holds a `Dah` above 3 and
  under 4.

## Check by hand

On a copy of a progress file that holds a learned straight key rhythm,
start Send characters on the straight key: the session loads and the
timing lines read as before. Key a dozen characters, quit, and the copy's
straight rhythm holds `dah_var` next to `dah`.

## Do not

- Change `Read`, `itemDit`, `Keyed.Dah`, gap learning or the decoder.
- Bump `store.Version` or rewrite progress files on load.
- Bound `Dah` with fixed limits, or set any width or rate from recordings
  of one learner's keying.
- Drop the `dah > 1` guard.
