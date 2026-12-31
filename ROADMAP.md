# Roadmap

The work ahead, grouped by what it waits for. [docs/design.md](docs/design.md) holds
the rules that new work has to keep.

- [Planned](#planned)
- [Needs testing](#needs-testing)
- [Tabled, with a plan](#tabled-with-a-plan)
- [If users ask](#if-users-ask)
- [Questions for learners](#questions-for-learners)

## Planned

- **[Easy installation](docs/plans/easy-installation.md).** An install script for
  macOS and Linux, a Windows setup program, and packages for apt, dnf and pacman, each
  with an icon. Built and tested in containers and under Wine. The checks on a Mac,
  on Windows 11 and in GNOME remain.

## Needs testing

- **The screen reader mode with other readers.** Orca 46.1 in GNOME Terminal speaks
  the lines of every screen whole, and a key press stops it within a line. NVDA,
  Narrator and VoiceOver are untested.
  - Pressing Enter while a long line is spoken should stop the speech in each of
    them. With NVDA's audio ducking on, the Morse should stay loud enough to copy.
  - Orca speaks "space" for each press of Space, the straight key's default.
- **Sound after sleep on Windows.** Nobody has checked it. morse's clock may run
  through sleep there, so the wake would look like a stopped stream, and morse
  would open another.

## Tabled, with a plan

- **[Keying as a library](docs/plans/keying-library.md),** until a program needs it.
  The character table, the timing, the keyers and the synthesizer become packages
  that other Go programs can import, from this repository.

## If users ask

- **More ways to install.** Each adds updates through the system, and needs an
  account or a key to look after:
  - winget, with a pull request to Microsoft's repository for each release.
  - An apt and dnf repository, with a signing key and a place to host it.
  - The AUR, with an account there and a key in the release workflow.
  - A signed Windows setup program, free for open source from the SignPath
    Foundation. Windows would then keep its trust from one version to the next.
- **More ways to connect a paddle.** A remapping program covers
  paddles that act as a mouse or send Ctrl. None of these may need a setup
  step with `sudo`:
  - Mouse buttons and the Ctrl keys as dit and dah. Mouse releases should reach
    morse in GNOME Terminal too, while the pointer is over its window. Ctrl
    keys need the kitty protocol's report-all-keys mode.
  - MIDI adapters, read directly, for iambic keying in any terminal.
  - Serial port control lines, given a cgo-free serial library on all three
    platforms. Ubuntu opens serial ports only to the `dialout` group, so this
    route fails the rule there.
- **Sound on Linux without a sound server.** oto v3.6.0-alpha.1 adds a PulseAudio
  driver but still links its ALSA fallback through purego on Linux, which breaks
  the static build, and has no build tag that leaves the fallback out. With such a
  tag `audio/output` could use oto everywhere. A backend of morse's own over kernel ioctls would keep
  the binary static too.
- **More statistics.** The straight key's speed over time, which needs new
  columns; one character's record across a skill's courses; and an export for a
  spreadsheet.
- **Practice past the last character.** Nothing changes once a course is
  complete. Steps up in speed, words copied in the head and typed after they end,
  and the learner's own text are the candidates.
- **More noise.** Fading, static crashes and other stations' Morse.

## Questions for learners

Learners' sessions settle these.

**Accessibility**

- Whether the color modes help color-blind learners, whom a simulation cannot
  replace.
- Whether learners who enlarge the text miss the grid of characters in the drills,
  or need a compact form of the progress pages.
- Whether the spelling words help blind learners or slow them, whether silence is
  enough after a right Listen answer, and whether Send should offer its prompts as
  Morse.

**Course and scoring**

- Whether the unlock rule suits real learners: the 90%, the 50 answers, and 8 of
  10 for the newest character.
- Whether a time to answer stalls the course at a new character, on which the learner
  is slowest and needs 8 of the last 10 right. If so, it could have twice the time
  until then.
- Whether 90% is too much to ask with a time to answer. The US Army asked for 85% in
  time.
- Whether learners want a time to answer in Prosigns, Flash and Read.
- Whether two right answers in a row show that a learner tells a lookalike from
  the newest character. A simulated learner who guesses between D and K
  still passes, after a median of 235 answers and with K asked 26 times. No study
  found tests this kind of practice on sounds.
- Whether learners reach 90% on whole words, callsigns and phrases. For callsigns
  that takes about 98% of characters.
- Whether two or three sessions for a character suit the later levels of Phrases.
- Whether learners copy at 100% noise what they copy without it.
- Whether a minute is the right most time before an answer to count as practice.

**Keying and sound**

- Whether real keying stays within the rhythms the decoder was tested on. A
  learner who reports a misread sends a `morse -log` file, kept outside the
  repository.
- Whether the learned gap between characters settles at the same length from Send
  phrases as from Send words.
- Whether learners find free keying at the end of the Send row.
- Whether render calls on Windows and macOS are long enough to blur paddle
  times. The `sound` records of a log from each show their size and the wait
  between them.
- Whether mode B should overlook a dit paddle let go early in the dah. Logs from a
  paddle with `step=0` would show it: many `F` for `U`, with `dit_up` a few
  milliseconds past the start of the dah.
