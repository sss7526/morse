# Milestone 15: Installers

Status: planned. Four decisions are open, under "Decisions to make first".

A learner downloads one file, double-clicks it, and finds morse with its icon
among their other programs. Clicking the icon opens morse in a terminal, and in
one that reports key releases if the computer has one.

| slice | adds | needs | ends with |
|---|---|---|---|
| 15.1 | the icon, `morse launch`, and errors that stay on screen | nothing | `make ci` |
| 15.2 | `.deb` and `.rpm` packages for Linux | 15.1 | a hand test on Ubuntu |
| 15.3 | a setup program for Windows | 15.1 | a hand test on Windows 11 |
| 15.4 | a signed `.pkg` for macOS | 15.1, an Apple Developer account | a hand test on a Mac |
| 15.5 | the README, PLAN.md, a review and its fixes | the slices built | the run by hand |
| later | the Microsoft Store | 15.3 | its own plan |

Each slice can ship in a release of its own. The archives, `go install` and
`make install` stay as they are.

## What the learner sees

| system | downloads | does | then finds |
|---|---|---|---|
| Ubuntu, Debian | `morse_VERSION_linux_amd64.deb` | opens it, presses Install, gives the password | Morse in the app grid, `morse` in a terminal |
| Fedora, openSUSE | `morse_VERSION_linux_x86_64.rpm` | the same | the same |
| Windows | `morse_VERSION_windows_amd64_setup.exe` | runs it; no administrator rights | Morse in the Start menu, an entry in Installed apps |
| macOS | `morse_VERSION_macos.pkg`, one file for both processors | opens it, clicks through, gives the password | Morse in Applications, `morse` in a terminal |

## What GoReleaser covers

| piece | free GoReleaser | GoReleaser Pro | this plan |
|---|---|---|---|
| `.deb`, `.rpm` | yes (`nfpms`) | yes | GoReleaser |
| one macOS binary for both processors | yes (`universal_binaries`) | yes | GoReleaser |
| signed and notarized macOS binaries | yes (`notarize`) | yes | GoReleaser |
| Windows `.exe` or `.msi` setup | no | yes | `makensis`, run from a build hook |
| macOS `.app`, `.pkg`, `.dmg` | no | yes | Apple's tools, run from a build hook |
| upload, checksum, attestation of files made elsewhere | yes (`extra_files`) | yes | GoReleaser |

Pro costs $165 a year for a personal project. It wraps the same tools that the
two hooks run, so the plan uses the free version.

## Decisions to make first

### Q1. An Apple Developer account, $99 a year

Without one, macOS refuses to open a downloaded `.pkg`, and the learner has to
go to System Settings, Privacy & Security, and press Open Anyway. That is no
better than the `xattr` line.

With one, the `.pkg` opens with a double click, and the archives need no
`xattr` line either. The certificate shows the account holder's legal name to
anyone who inspects the package.

**Recommendation:** buy it when Mac learners matter enough to justify the yearly
cost. Slices 15.1 to 15.3 do not depend on it. Without it, skip 15.4.

### Q2. The warning on Windows

An unsigned setup program shows "Windows protected your PC", and the learner
presses More info, then Run anyway. Smart App Control, on some Windows 11
computers, blocks unsigned programs with no way past.

| route | cost | warning | public name |
|---|---|---|---|
| unsigned | none | at every release | none |
| Microsoft Store | none for an individual, after an ID check | none | the publisher name chosen there |
| SignPath Foundation | none for open source, after an application | until the signature earns a reputation | SignPath Foundation |
| Azure Artifact Signing | $9.99 a month, individuals in the US and Canada only | until the signature earns a reputation | the account holder's legal name |

**Recommendation:** ship 15.3 unsigned and say in the README what to press.
Then plan the Store, the one free route with no warning. SignPath asks that
every component carry an OSI-approved license, and the word list is CC BY-SA
4.0, so ask them before relying on it.

### Q3. The package name on Linux

Debian and Ubuntu already have a package named `morse` (Eric Raymond's
trainer), and it installs `/usr/bin/morse` too.

**Recommendation:** name this one `morse-trainer`, keep the command `morse`, and
declare a conflict with `morse`, so the package manager offers to replace the
other one.

### Q4. The icon

**Recommendation:** a rounded dark tile in the menu's background color with K,
`-.-`, in the title's purple: a dash, a dot, a dash. K is the course's first
character, and three marks stay clear at 16 pixels. Slice 15.1 starts with a
drawing to approve, beside `.-` and a straight key as alternatives.

## Design

### D1. `morse launch` opens the terminal

Morse is a terminal program, so an icon has to open a terminal first. The
system's own way picks the wrong one: on Ubuntu 24.04 `Terminal=true` in a
`.desktop` file finds GNOME Terminal and knows nothing of kitty, and macOS
opens Terminal. Neither reports key releases.

`morse launch` runs the first of these it finds, with `morse train -hold` in it:

| system | reports releases | then |
|---|---|---|
| Linux | kitty, Ghostty, foot (on Wayland), Alacritty | `xdg-terminal-exec`, GNOME Terminal, Ptyxis, Konsole, Xfce Terminal, `x-terminal-emulator`, xterm |
| macOS | iTerm2, Ghostty, kitty, Alacritty | Terminal |

WezTerm stays out of the first group, since it reports releases only with a
setting. When morse finds no terminal it prints that and exits 1.

`internal/launch` holds the table and the choice, as a function of the system,
the environment and a lookup, so tests need no terminal. `cmd/morse/launch.go`
starts the process and leaves it running.

### D2. Windows needs no launcher

The Start menu shortcut runs `morse.exe -hold`. Windows opens a console program
in its default terminal, which is Windows Terminal on an up-to-date Windows 11.
On Windows 10 it is the old console, where Send uses the tap paddle.

### D3. `-hold` keeps an error on screen

A window opened from an icon closes when morse exits, taking the message with
it: "another morse is using this file", for one. With `-hold`, `train` prints
the error, then `Press Enter to close.`, and waits. A normal exit closes the
window at once. The flag appears in `morse train -h`.

### D4. The dock shows the icon where the terminal allows it

On Linux kitty, Ghostty and Alacritty take a window class and foot an app ID,
so `launch` passes `io.github.sss7526.morse`, and the `.desktop` file names it
in `StartupWMClass`. In other terminals the dock shows the terminal's own icon,
as macOS and Windows do for the window.

### D5. Linux packages

`nfpms` builds a `.deb` and an `.rpm` for amd64 and arm64:

| file | from |
|---|---|
| `/usr/bin/morse` | the build |
| `/usr/share/applications/io.github.sss7526.morse.desktop` | `packaging/linux/` |
| `/usr/share/icons/hicolor/SIZE/apps/io.github.sss7526.morse.png`, and the `.svg` | `packaging/icon/` |
| `/usr/share/metainfo/io.github.sss7526.morse.metainfo.xml` | `packaging/linux/`; software centers read it |
| `/usr/share/doc/morse-trainer/` | `LICENSE` and the `licenses/` folder |

- The `.desktop` file has `Exec=morse launch` and `Terminal=false`.
- The packages recommend `pipewire-pulse` or `pulseaudio`. Morse runs without
  sound, so they do not require one.
- `mtime` is the commit time, so a rebuild gives the same package.
- There is no apt or dnf repository. The menu's update line tells the learner
  about a new version, and they download it as before.

Flatpak and Snap stay out: their sandboxes keep a program from opening the
learner's own terminal.

### D6. The Windows setup program

NSIS builds it, since `makensis` runs on Linux and macOS. One script,
`packaging/windows/morse.nsi`, makes a setup program for each architecture.

- It installs for the current user in `%LOCALAPPDATA%\Programs\Morse`, which
  needs no administrator rights.
- It writes `morse.exe`, the licenses, `uninstall.exe`, a Start menu shortcut,
  and the entry in Installed apps with its version, size and icon. A page
  offers a desktop shortcut.
- A newer version installs over an older one. While morse runs, it asks the
  learner to quit morse and tries again.
- Uninstalling leaves `%AppData%\morse` and says so, since the learner's
  progress is there.
- It leaves PATH alone. NSIS cuts long strings, and a script that rewrites PATH
  can lose part of it. Command line users have the zip.

`morse.exe` carries the icon and its version. `go-winres`, pinned in the
Makefile, writes the resource files in the Windows build's pre-hook, from
`packaging/windows/winres.json`. Git ignores them.

### D7. The macOS package

`universal_binaries` joins the two builds, and its post-hook runs
`packaging/macos/build.sh`:

1. Build `Morse.app`: the binary, `AppIcon.icns`, `Info.plist` (macOS 13 or
   later, which Go 1.27 requires) and the licenses.
2. Sign it with the hardened runtime.
3. Build a `.pkg` that installs the app in `/Applications` and links
   `/usr/local/bin/morse` to the binary in it. Turn relocation off, or the
   installer follows a copy of the app found elsewhere.
4. Sign the package, have Apple notarize it, and staple the result.

The app's main program is the `morse` binary. With no arguments, no terminal on
its input and a path inside an `.app`, it runs `launch`. A shell script in its
place would keep its signature in extended attributes, which a package can drop.

GoReleaser's `notarize` signs the binaries in the archives with the same
account, which retires the `xattr` line.

### D8. The release runs on a Mac

Apple's tools run only on macOS, and one GoReleaser run has to hold every file
for one `checksums.txt` and one attestation. `release.yml` splits in two:

| job | runner | does |
|---|---|---|
| `verify` | `ubuntu-latest` | `make verify release-check`, as now |
| `release` | `macos-latest`, after `verify` | installs `makensis`, runs `make release`, checks the list of files, attests them |

This change comes with 15.4. Until then the release stays on Ubuntu, with
`makensis` from apt.

- `release.extra_files` and `checksum.extra_files` add `dist/installers/*`. A
  pattern that matches nothing passes without an error, so `make
  installers-check` fails the job when a file is missing.
- The Apple secrets reach only the `release` job. The signing key goes into a
  temporary keychain that the job deletes.
- `make dist` builds no installers, so `make ci` needs no new tools. `make
  installers` builds those the machine can build, and names the ones it skips.

### D9. CI installs each package

`installers.yml` runs when `packaging/`, `.goreleaser.yaml` or `internal/launch`
changes. It builds a snapshot, then on each system installs it without
questions, runs `morse version`, checks the shortcut or `.desktop` file, and
uninstalls. The macOS package in it is unsigned, which the command line
installer accepts.

## Files

```
packaging/icon/morse.svg             the drawing
packaging/icon/                      the PNG sizes, morse.ico and morse.icns made from it
packaging/linux/                     .desktop file and metainfo
packaging/windows/                   morse.nsi, winres.json
packaging/macos/                     build.sh, Info.plist, component.plist, entitlements
internal/launch/                     which terminal to open, and how
cmd/morse/launch.go                  the launch command
.github/workflows/installers.yml     builds and installs a snapshot
```

`make icons` remakes the generated images. They are committed, so a build needs
no drawing tools.

## Check before building

Each takes minutes, and its answer can change the design.

| check | where | if it fails |
|---|---|---|
| **C1.** `open -a iTerm FILE.command` runs the file in iTerm2 | the Mac | `launch` uses AppleScript, which asks the learner for permission once |
| **C2.** `open -na Ghostty --args -e morse` and the same for kitty and Alacritty | the Mac, for those installed | leave that terminal out |
| **C3.** a shortcut to `morse.exe` opens Windows Terminal, and `morse keytest` reports releases there | the Windows 11 computer | the shortcut names `wt.exe` when the setup program finds it |
| **C4.** Smart App Control's answer to an unsigned `morse.exe` | the Windows 11 computer: Windows Security, App & browser control | the README says so, and the Store moves up |

## Steps

### Slice 15.1: the icon and the launcher

1. **The icon.** Draw `morse.svg`; approve it; add `make icons` and the images.
   Check it at 16, 32 and 256 pixels, on light and dark.
2. **`-hold`.** Tests: an error waits for Enter, a normal exit does not, and the
   lock's message shows.
3. **`internal/launch` for Linux.** Tests: each terminal's command line; the
   order; foot only on Wayland; the fallbacks; none found.
4. **`internal/launch` for macOS,** after C1 and C2, and starting from inside an
   `.app`. Tests: the same, and that a terminal on the input runs the trainer.
5. **`morse launch`,** its usage text, and PLAN.md's command table.

### Slice 15.2: Linux

6. **The `.desktop` file and metainfo.** `desktop-file-validate` and
   `appstreamcli validate` pass, in `make installers`.
7. **`nfpms`.** Check the file lists with `dpkg -c` and `rpm -qlp`, and install
   both in containers.
8. **`installers.yml`,** with the Linux job.

### Slice 15.3: Windows

9. **The icon in `morse.exe`.** `make static-check` still passes, and an
   Ubuntu build leaves the tree clean.
10. **`morse.nsi`,** the build hook, `extra_files` and `make installers-check`.
11. **The Windows job:** silent install, `morse version`, install over it,
    silent uninstall, progress still there.

### Slice 15.4: macOS

12. **`Morse.app` and the unsigned `.pkg`,** with the macOS job.
13. **Signing and notarizing,** and the split of `release.yml`. The first signed
    run is a prerelease tag, `v0.9.0-rc.1` for example, that GoReleaser marks as
    a prerelease, so the update check does not offer it.
14. **Notarized archives.** Drop the `xattr` line from the README.

### Slice 15.5: documents and review

15. **README:** an installer table first, archives and Go below it, how to
    uninstall on each system, and what to press on Windows. PLAN.md: the
    release section, the layout, the commands.
16. **The review,** and its fixes.

## The run by hand

1. **Ubuntu:** double-click the `.deb`, install, find Morse in the app grid,
   open it. It opens in kitty with the morse icon in the dock, and an iambic
   keyer works.
2. **Ubuntu:** with a trainer open, click the icon again. The second window says
   that morse is already running and stays until Enter.
3. **Ubuntu:** remove kitty from PATH for one run of `morse launch`. GNOME
   Terminal opens, and Send uses the tap paddle.
4. **Windows 11:** run the setup program, note each warning, open Morse from the
   Start menu, key with an iambic keyer, uninstall, install again. The progress
   is still there.
5. **Mac:** open the `.pkg` from a browser download. No warning appears. Open
   Morse from Applications: iTerm2 opens it. `morse version` works in Terminal.
6. **Mac:** install over the `/usr/local/bin/morse` from the archive. The link
   replaces it.

## Risks

- **An icon promises a windowed app.** A learner without kitty or iTerm2 gets
  the tap paddle, as today. The menu says why.
- **Apple's notary service can be slow or down,** which holds up a release. The
  job can run again on the same tag if nothing was published.
- **A certificate expires.** Packages signed and stapled before then still
  install; new releases need the renewed one.

## Left out

| what | why |
|---|---|
| Microsoft Store | its own plan after 15.3. Its packages keep `%AppData%` private to the app unless the manifest opts out, so progress from the setup program needs a decision, and the update check has to stay off there |
| winget, Scoop, AUR, a Homebrew tap | free GoReleaser publishes to each; add them when someone asks |
| an `.msi` | it serves company deployments |
| updating from inside morse | the menu already names a new release |
