# Milestone 19: A diagnostic log

Status: built. The runs below are left. The reasons for its design are in
[PLAN.md](../../PLAN.md#diagnostic-log).

## Run by hand

1. `morse -keyer iambic-b -log u.log` in kitty, Send characters, a session with U
   in it. Read the summary: which cause leads, and does `iambic_a` read U?
2. The same in iambic A. F should nearly vanish.
3. The straight key and free keying: the marks match what was keyed.
4. A session with the sound server restarted in the middle.
5. A build with a panic put in a screen, and one in the sound code: both stacks
   are in the file.
6. Windows 11 and iTerm2, for the render calls' size and wait.

## Open until it runs

| question | settled by |
|---|---|
| How much a paddle's presses lag behind the hand | nothing in the log; a recording of the paddle's click beside the sidetone would show the total |
| Whether render calls on Windows and macOS are long enough to blur paddle times, which now come from message arrival | hand run 6; if so, milestone 18's element times go into the drills |
| Whether the delay query must leave the update loop | `slow` records from a loaded sound server |
| Whether mode B should overlook a dit paddle let go early in the dah | the summary: many `F` with `dit_up` a few milliseconds past the start of the dah |
