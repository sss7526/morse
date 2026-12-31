# Time to answer

Status: draft, waiting for approval.

**Goal:** a learner can choose to have only quick recognition count, so that a
character they have to work out does not pass for one they know.

**Today:** a prompt waits for as long as the learner likes, and Tab plays it again
as often as they like. Unlocking counts right and wrong. Response time only brings
slow characters up more often.

| source | time for one character | too slow |
|---|---|---|
| Koch, 1936 | the next one follows, at 60 characters a minute | write a dot and go on, without "even the slightest pondering" |
| Keller, 1943 | about 3 seconds | the instructor names it |
| US Army course, in Kern 1993 | 1.5 seconds | the right key lights up; 85% had to come in time, with at most 7 errors in 250 |

Koch's reason: long pauses let the learner think about each sound, a habit that has
to be unlearned at higher speeds.

The evidence is thin. No study found compares timed with untimed Morse practice, and
in the Army's data the students who finished first were, if anything, slower to
respond. So the limit is the learner's choice, and it starts off.

([The papers](https://github.com/qsantos/morse-papers), transcribed.)

## What the learner sees

A **Time to answer** row in the settings: off, 5, 3, 2, 1.5 or 1 second. With a time
set, Listen's Characters drill changes:

| | off | with a time |
|---|---|---|
| no answer in time | the prompt waits | a miss: the screen shows the character and plays it again, then the next prompt comes |
| Tab | plays the prompt again | gives up on it, a miss at once |
| Esc, then Enter | plays the same prompt again | brings another prompt; the first counts for nothing |
| the summary | the mean response | also how many answers came too late |

Every other drill stays as it is, and so do introductions.

## Decisions

**D1. Listen's Characters only, at first.** It is the drill Koch and the Army timed.
Groups and longer items already press the learner, since each character follows the
last at the speed they set.

**D2. The time runs from the end of the first play,** as the response time does. It
leaves out the sound's delay, and in the screen reader mode the wait for the key's
name.

**D3. A late answer is a miss, under the same unlock rule.** Late and wrong answers
share the five misses that 90% of 50 leaves. The course, its level and its last 50
answers stay the same ones, so turning the limit on or off loses nothing.

**D4. Tab gives up.** A replay would make the limit mean nothing, and waiting out the
clock teaches nothing. This is Koch's dot.

**D5. The learner sets the time.** It includes finding the key, so a slow typist needs
a longer one. While the row is selected, the line under the list gives their own
median, such as `You answer in 1.8 s in Listen`. morse suggests no time.

**D6. No countdown on the screen.** A moving bar would compete with the sound.

**D7. The database keeps its format.** A setting is a row with a name, and a late
answer is a wrong one with nothing in its place, which the tables already hold. A new
format would refuse every learner's file. So the progress pages cannot tell a late
answer from a wrong one, or a timed session from another; the summary and the log can.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: a miss in the drill engine

- `Session.Miss(now)` scores the current prompt as wrong with no answer. It returns
  false when no prompt awaits one.
- Its `Sent.Mistaken` is 0, so no character counts as mixed up with the prompt's.
  `Answered.Text` is empty.
- `Summary.Late` counts the misses.
- Tests: a miss holds the level and lowers the character's score as a wrong answer
  does; it adds no lookalike; a second one changes nothing; the store saves it and
  loads it again.

### Step 2: the setting

- `Settings.AnswerMS`, 0 for no limit, saved as `answer_ms`. `Validate` takes 0, or
  500 and up.
- The flag `-answer-time`, a duration, as `-pause` is.
- The row, after "Pause after correct", steps through `store.AnswerTimes`.
- The row's sample line gives the median of the learner's last 100 right answers in
  Listen Characters, and nothing before the first.
- Tests: the steps and both ends, the flag, a refused value, the sample line with
  and without answers.

### Step 3: the drill

- `Config.answerTime(course)` gives the limit, or 0 in every other drill.
- The first `endedMsg` of a prompt starts a tick for a `lateMsg`, which carries the
  token. An answer advances the token, so a late tick changes nothing.
- `lateMsg` and Tab both call `miss`. The feedback says `too late` or `gave up`
  where a wrong answer has `you pressed`, plays the prompt again, and moves on.
- `resume` draws another prompt.
- The help line has `Tab give up` in place of `Tab replay`.
- Tests: an answer just in time and one just late; an answer before the end; Tab
  before and after the end; pause and resume; a limit changes no other drill;
  40 by 12.

### Step 4: the results, the log and the screen reader mode

- The summary adds `4 too late` to its first line.
- The log records the setting, and `late=true` on a miss.
- Spoken: `Too late. It was K, Kilo.` The start says the time and what Tab does.
- Tests of each, and a run with Orca.

### Step 5: documents

- README: the setting, and what Tab does under "During a drill".
- `docs/design.md`: D2 to D4 and D7 under Training.
- `ROADMAP.md`: what stays open below.
- A review and its fixes, then this file goes.

## Open until it runs

- Whether a new character stalls the course. The learner is slowest on it, and it
  needs 8 of its last 10 right. If it does, it could have twice the time until then.
- Whether 90% is too much to ask with a limit. The Army asked for 85% in time.
- Whether learners want it in Prosigns, Flash and Read.

## Run by hand

1. Listen Characters at 3 seconds: answer, let one pass, give up on one.
2. The same at 1 second, where the next prompt must never cut into an answer.
3. A key pressed as the time runs out counts for that prompt or for none, never for
   the next one.
4. Off again: Tab replays, and a prompt waits.
