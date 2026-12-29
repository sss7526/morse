# Lookalike characters

Status: built, waiting for the run by hand.

**Goal:** a new character never costs the learner an old one that sounds like it.

**Today:** the next character unlocks on two checks, 90% of the last 50 answers and 8
of the last 10 for the newest character. An old character gets about one prompt in 40
at the late levels, too few for either check to notice it is lost. D arrives at level
38 and sounds like K, from the first lesson. A simulated learner who answers D for
both passes level 38 in 50 answers, the fewest there are, with one K wrong.

| pair | listeners who took them for the same |
|---|---|
| 9 and 0 | 80% |
| D and K, B and 6 | 77% |
| C and Y | 72% |
| H and 5, G and O | 69% |
| Q and Z | 68% |

(Rothkopf 1957: 598 people with no Morse, 36 signals.)

## What the learner sees

| | today | then |
|---|---|---|
| after D joins | K comes up about once in 40 prompts | K, S, N, Z, G and B come up more until each is right twice in a row |
| D answered for L | nothing more than the correction | L counts as a lookalike of D for this level too |
| D known, K failing | the next character unlocks | the menu says `K: 0 of 2 needed` |
| a long session at level 41 | 29% of the characters never come up | 14% |

## Decisions

**D1. A pattern rule finds the lookalikes.** Two characters are alike when their
patterns have equal length and differ in one mark (D `-..`, K `-.-`), or when one has
a run of equal marks that is one longer (H `....`, 5 `.....`). The rule finds 25 of
the 31 pairs that at least half of Rothkopf's listeners confused. It needs no table,
and it covers punctuation and prosigns, which the study left out.

**D2. The learner's own mistakes add to it.** A character the learner answers for the
newest one, or the newest for it, counts as a lookalike for the rest of the level.

**D3. Each lookalike needs two right answers in a row, given at this level.** Answers
from earlier levels say nothing about the new pair. Until then the lookalikes split
30% of the prompts. The next character waits for them, as it does for the newest.

| rule | learner who lost the old one | whole course at 90% right | at 93% | slowest level at 90% |
|---|---|---|---|---|
| today | passes in 50 answers | 2,075 answers | 1,950 | 54 |
| two in a row, 20% | never passes | 2,303 | 2,066 | 83 |
| **two in a row, 30%** | never passes | 2,214 | 1,993 | 68 |
| **as built** | never passes | 2,096 | 1,957 | 61 |
| three in a row, 30% | never passes | 2,375 | 2,126 | 87 |

As built, the newest keeps its fifth of the prompts beside the lookalikes' 30%. In the
other rows it gives up part of its share to them.

**D4. The rule holds in every skill and material.** All courses share one draw and one
unlock rule. Groups cost 8% more answers at 93% right. Words, Callsigns and Prosigns
cost the same as today.

**D5. A character the session has not asked yet weighs three times as much.** This
needs nothing saved. Five times would leave out 8% in place of 14%, and would bury the
characters the learner gets wrong, whose weight reaches three at most from errors.

**D6. No separate practice page.** It would reach only learners who look for it. This
takes the place of "Practice for mixed-up characters" in `PLAN.md`.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: alike patterns

- `code.Alike(a, b Symbol) bool`, with the rule of D1.
- Tests: the pairs of the table above, E and T, M and N; unlike pairs such as K and
  E; symmetry over every character and prosign.

### Step 2: the draw and the unlock

- `drill.Record` keeps, for the current level, each character's right answers in a row
  and the characters mixed up with the newest. An unlock clears both.
- `Record.lookalikes` and `Record.unsettled`. `Session.add` records each result.
- `weights` gives the unsettled lookalikes `lookalikeShare = 0.3`, split evenly. They
  keep it on the last level too, where nothing waits to unlock.
- `Record.unlock` asks for no unsettled lookalike. A My calls course has no newest
  character, so none.
- `store.loadAnswers` reads both from the `result` rows whose item has an answer at the
  current level. The schema does not change.
- Tests: a lost K holds level 38; two right answers release it; a wrong one starts the
  count again; an own mistake joins and leaves with the level; a course closed and
  opened again draws and holds the same.

### Step 3: characters that fade

- `unaskedFactor = 3` in `weights`, from the characters the session has asked.
- Test: over many sessions at level 41, fewer than 20% of the characters stay out.

### Step 4: what the menu says

- `Held` returns the character that holds the next one, its right answers and how many
  it needs. The newest comes first, then the lookalikes in course order.
- The menu line keeps its form and width. The log's `standing` values name the same
  character.

### Step 5: documents

- README: the third condition under "How the course works", and the menu line's table.
- `PLAN.md`: D1 to D3 and D5 under Training. "Practice for mixed-up characters" leaves
  the list.
- A review and its fixes, then this file goes.

## What the numbers cannot show

The simulated learners keep one accuracy from start to end. Real ones learn from each
correction, so the lost K is the worst case. No study found tests this kind of practice
on sounds. Logs and the learners themselves decide whether two in a row is enough.

## Run by hand

1. A practice database at level 38 of Listen, D not yet met: K, S, N, Z, G and B come
   up often at first, then less.
2. A second one at level 38, everything right but K not yet asked: the menu says
   `K: 0 of 2 needed`. K comes up often, and the next character joins once it is right
   twice in a row. A wrong K starts the count again.
3. Quit after one right K and open it again: the menu says `K: 1 of 2 needed`.

The menu names K only while the last 50 answers pass. A learner who misses every K
soon falls under 90%, since K then fills three prompts in ten.
