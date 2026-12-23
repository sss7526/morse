# Getting help

Questions, bugs and ideas all go to
[GitHub issues](https://github.com/sss7526/morse/issues). Issues are public, and
you need a free GitHub account to open one.

## Before you report

- Look through [Troubleshooting](README.md#troubleshooting).
- [Search the open issues](https://github.com/sss7526/morse/issues) for the same
  problem.
- Try the [latest release](https://github.com/sss7526/morse/releases/latest).

## Where to report

| you have | open |
|---|---|
| a crash, missing sound, a broken screen or a wrong result | [a bug report](https://github.com/sss7526/morse/issues/new?template=bug.yml) |
| good keying that morse reads as something else | [a misread report](https://github.com/sss7526/morse/issues/new?template=misread.yml) |
| a question or an idea | [a blank issue](https://github.com/sss7526/morse/issues/new) |

The forms ask for your version, which `morse version` prints, your system and
your terminal.

## Recording a log

A log shows what morse received, what it did and what failed, with times. It
helps with every report but a question.

1. Run `morse -log morse.log`, or `.\morse.exe -log morse.log` on Windows.
2. Do what went wrong, then quit.
3. Read `morse.log`, and attach it to the report.

| the log holds | the log leaves out |
|---|---|
| your version, system, terminal and settings | your callsign, your contacts and your key bindings |
| each prompt, your answer and when each Morse key went down and up | prompts that hold your callsign or a contact's, and typed answers that do |
| errors, crashes and slow moments | your home folder's path, and which other keys you pressed |

> [!IMPORTANT]
> In Send the log holds what you key, so it shows your callsign if you key it in
> free keying or for some other prompt. An error can show the path you gave to
> `-data`.

morse writes the log only when you ask for one, and sends it nowhere. A second run
adds to the same file.

## Recording your keys

`morse keytest` shows what your terminal sends for each key. It helps when morse
misses a key, or never sees you let one go.

1. Run `morse keytest`.
2. Key what morse misread, two or three times, with the same key or paddle.
3. Press Ctrl+C.
4. Copy the lines from the terminal into the report.

> [!IMPORTANT]
> `morse keytest` prints every key you press. Press only your Morse keys while it
> runs, and read the lines before you post them.

## What to leave out

Leave out `morse.db`. It holds your callsign, your contacts and every answer you
have given.
