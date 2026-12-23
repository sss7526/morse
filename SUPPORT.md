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

## Recording your keying

A recording shows when each key went down and up, which is what morse reads.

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
