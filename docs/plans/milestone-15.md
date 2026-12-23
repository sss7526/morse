# Milestone 15: Easy installation

Status: tabled. This is the direction, to refine before building.

**Goal:** as many people as possible install morse in one easy step.

A route qualifies when it:

- costs the project nothing: no paid signing account, no GoReleaser Pro
- shows the learner no security warning to click past, or no more than the
  archives do today
- asks for no setup afterward

## The routes

| system | the learner | cost | warning |
|---|---|---|---|
| Windows | pastes one line into PowerShell | none | none expected; see C4 |
| Windows | runs a setup program | none | "Windows protected your PC", as for the zip today |
| Windows, later | presses Install in the Microsoft Store | none for an individual developer, after an ID check | none |
| macOS | pastes one line into Terminal | none | none expected; see C1 |
| Ubuntu, Debian, Fedora, openSUSE | opens a `.deb` or `.rpm` and presses Install | none | to check, C2 |
| other Linux | pastes the same line as macOS | none | none |

The archives and `go install` stay for everyone else.

### Windows: an install script and a setup program

```powershell
irm https://raw.githubusercontent.com/sss7526/morse/main/install.ps1 | iex
```

The script does what the macOS one does, and adds a Start menu shortcut. The
mark that sets off the SmartScreen warning comes from browsers, and PowerShell's
downloads normally carry none.

The setup program is for people who would rather click. NSIS builds it on Linux,
from a GoReleaser build hook. It installs for the current user with no
administrator rights, adds the Start menu shortcut and an uninstaller, and
leaves `%AppData%\morse` in place on uninstall. The README shows how to get past
the warning: More info, then Run anyway. Smart App Control, on some Windows 11
computers, can block any unsigned program, the zip's included.

### Windows, later: the Microsoft Store

Microsoft signs Store apps itself, so they show no SmartScreen warning, and the
Store installs updates. GoReleaser's free `nfpms` builds the MSIX package the
Store takes. The learner gets a Start menu entry with the icon.

To settle:

- **Progress.** Windows keeps a Store app's `%AppData%` private and deletes it
  on uninstall unless the manifest opts out, which needs a capability Microsoft
  approves. Learners who move from the zip would start over without it.
- **The update check** has to stay off in the Store build.
- **The command.** An execution alias lets `morse` run from a terminal.
- **The account.** The ID check, and the publisher name the Store shows.

### macOS and other Linux: an install script

```sh
curl -fsSL https://raw.githubusercontent.com/sss7526/morse/main/install.sh | sh
```

macOS puts its quarantine flag on files a browser downloads. `curl` sets none,
so the `xattr` step goes away without a signature.

The script finds the system and processor, downloads the matching archive from
the latest release, checks its SHA-256 against `checksums.txt`, and installs
`morse`. Running it again updates morse.

To settle:

- **Where it installs.** `/usr/local/bin` is on the PATH and asks for the
  password. `~/.local/bin` asks for none, and macOS leaves it off the PATH.
- **An icon on macOS.** The script could also write a small `Morse.app` in
  `~/Applications`. macOS may open it without a warning, since the learner's own
  computer made it.

### Ubuntu, Debian, Fedora and openSUSE: packages

GoReleaser's free `nfpms` builds both formats. The package adds an entry with
the icon to the app grid, and `morse` to the terminal.

Debian and Ubuntu already have another trainer named `morse`, which installs
`/usr/bin/morse` too. This package would be `morse-trainer`, keep the command
`morse`, and declare the conflict.

## Opening from an icon

An icon has to open a terminal, and the system's default is often one without
key releases: GNOME Terminal on Ubuntu, Terminal on macOS. Two pieces cover it:

- **`morse launch`** opens morse in kitty, Ghostty, foot, Alacritty or iTerm2
  when the computer has one, and in the default terminal otherwise. Windows
  needs no launcher: Windows 11 opens Windows Terminal by itself.
- **`-hold`** keeps an error on screen until Enter, since a window opened from
  an icon closes with the program.

The icon's first idea is K, `-.-`, in the menu's purple on a dark tile. K is the
course's first character.

## Check before building

| check | where |
|---|---|
| **C1.** morse downloaded with `curl` opens on a Mac with no `xattr` | the Mac |
| **C2.** what Ubuntu's App Center says about a `.deb` from outside its archive | Ubuntu |
| **C3.** a console program in a Store package opens in Windows Terminal and gets key releases | Windows 11 |
| **C4.** morse from `install.ps1` opens with no warning, also with Smart App Control on | Windows 11 |
| **C5.** the Store accepts a terminal program, and what it asks for | the developer account |

## Order

Each part can ship by itself.

1. **The install scripts.** They are the smallest part and remove the `xattr`
   step.
2. **The Linux packages,** with the icon, `morse launch` and `-hold`.
3. **The Windows setup program,** which uses the same icon and `-hold`.
4. **The Store,** if the warning puts people off.

## Ruled out

| what | why |
|---|---|
| a macOS `.pkg` or `.dmg` | without a $99 a year Apple account, macOS blocks it until the learner approves it in System Settings |
| GoReleaser Pro | $165 a year, for formats this plan does not use |
| Homebrew | it helps only people who already have it; add a tap if they ask |
