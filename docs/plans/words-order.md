# An order of its own for Words

Status: built, waiting for its review.

**Goal:** no level of Words plays the same few words over and over.

**Today:** Words takes its letters in the order of the character course. J joins when
only JUST, JAIL and JUMP can hold it, and Z when only SIZE and REALIZE can. A new
letter takes at least a fifth of the draws, so in 50 words one comes up five times or
more at Z.

## The change

A letter joins once ten words hold it and the letters before it. The first letter in
the character order that can, joins next. The eight letters of the first lesson stay.

| | order | words for J, Z, Q |
|---|---|---|
| today | K M U R E S N A P T L W I **J Z** F O Y V G **Q** H B C D X | 3, 2, 7 |
| then | K M U R E S N A P T L W I F O Y **J** V G H B C D X **Z Q** | 11, 7, 9 |

How often the commonest word comes up in 50, from the drill's own draw:

| letter | today | then |
|---|---|---|
| J | 4.2 | 2.4 |
| Z | 5.0 | 2.7 |
| Q | 3.0 | 2.7 |

P, the ninth letter, stays the most repetitive at 3.9: fourteen words hold it.

## Decisions

**D1. The word list decides the order.** Q-codes, abbreviations and phrases already
order themselves by what a letter lets them play. A list that changes moves its letters
without a table to keep in step.

**D2. Z and Q go last.** The list holds seven words with Z and nine with Q, so neither
reaches ten. When no letter left can, the earliest in the character order joins.

**D3. Saved courses keep their level.** A learner at level 14 has F in place of J. The
drill introduces a letter they have not met, as it does any other.

**D4. Words still opens at character level 8.** The first lesson does not change.

## Steps

### Step 1: the order

- `WordList.Order(base string) string`, which `drill.Material.order` already looks for.
  `leastHolding = 10`.
- Tests: the order above, from `koch.Order`; every letter of the base once; at least
  ten words for each letter after the first lesson, but for those the list cannot give
  ten; the start and the opening level stay at 8.
- Run `make fmt` and `make ci`, and commit.

### Step 2: documents

- README: the Words section says H joins at level 22. It joins at level 20 then.
- `PLAN.md`: the Words row of the materials table, and the open question about few
  words for the newest letter goes.
- A review and its fixes, then this file goes.

## Run by hand

A practice database at level 13 of Listen words: F joins next, and no word keeps coming
back.
