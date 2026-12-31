# Easy installation

Status: built. The checks below remain. When they pass, this file goes.

The [README](../../README.md#install) says what a learner does on each system, and
[Packaging](../design.md#packaging) holds the rules and their reasons.

## Checked

| what | on | by |
|---|---|---|
| the script: install, again, update, older version, damaged download, removal | Ubuntu, Alpine, Fedora | `make test-installers` |
| the packages: the same, and beside another `/usr/bin/morse` | Ubuntu, Debian, Fedora, Arch | `make test-installers` |
| the setup program: the same, while morse runs, and with no Path, a normal one and a long one | Wine 10 | by hand |
| the icon: found by search, opens the trainer in 80 by 24, and stays open after an error | GNOME 46 | by hand |
| the whole release, built twice | Linux | `make reproducible` |

## Left for CI

The first push of a change to `packaging/` runs `installers.yml`. It holds the first
runs on macOS and on real Windows:

- **macOS:** the script's cases, then `Morse.app` opens Terminal and a `morse`
  process starts.
- **Windows:** the setup program's cases, in `packaging/test/setup.ps1`.

## Left for a person

CI machines skip some of the checks a learner's computer makes. The run's
`installers` file holds `old` and `new`, two versions to install one over the other.
Its page on GitHub offers it for 7 days.

| check | how |
|---|---|
| **Mac:** `morse` and `Morse.app` open with no warning, Finder shows the icon, Spotlight finds Morse | in the unpacked folder, `MORSE_RELEASE="file://$PWD/new" sh new/install.sh` |
| **Mac:** the window from the icon stays after an error | open the icon twice; the second says that morse is already open |
| **Windows 11:** the warning reads as the README says, and Morse opens from the Start menu with its icon | open `new\morse_setup_amd64.exe` |
| **Windows 11:** that window reports key releases | `morse keytest` in a new terminal |

If macOS refuses `Morse.app`, the script writes the app's files itself, so that the
Mac made them.

## Before the merge

The README links to files that the latest release lacks until the next tag. Merge
the branch and tag the release together.
