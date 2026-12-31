# Easy installation

Status: draft, waiting for approval.

**Goal:** a learner installs morse in one step, finds it by its icon like any other
program, and updates it by doing the same step again.

**Today:** the learner picks an archive, unpacks it, moves the program with `sudo`,
and on macOS clears a flag with `xattr`. There is no icon.

| system | the learner | password | warning |
|---|---|---|---|
| macOS and Linux | pastes one line into a terminal | no | none expected on macOS (H1) |
| Windows | runs a setup program | no | "Windows protected your PC", as for the zip today |
| Debian, Ubuntu | `sudo apt install ./morse_linux_amd64.deb` | yes | none in a terminal |
| Fedora | `sudo dnf install ./morse_linux_amd64.rpm` | yes | a note that the package is unsigned |
| Arch | `sudo pacman -U ./morse_linux_amd64.pkg.tar.zst` | yes | none |

The archives and `go install` stay. Nothing here costs money or needs an account.

- [What each route installs](#what-each-route-installs)
- [Installing again, updating and removing](#installing-again-updating-and-removing)
- [Decisions](#decisions)
- [What the prototypes showed](#what-the-prototypes-showed)
- [Steps](#steps)
- [Run by hand](#run-by-hand)
- [Later, if users ask](#later-if-users-ask)
- [Ruled out](#ruled-out)
- [The install script](#the-install-script)
- [The setup script](#the-setup-script)

## What each route installs

| | program | icon | `morse` in a terminal |
|---|---|---|---|
| script, Linux | `~/.local/bin/morse` | `~/.local/share/applications` and `icons/hicolor` | `~/.local/bin` on the PATH |
| script, macOS | `~/.local/bin/morse` | `~/Applications/Morse.app` | the same |
| setup, Windows | `%LocalAppData%\Programs\Morse` | Start menu, and Installed apps | that folder on the user's Path |
| packages | `/usr/bin/morse` | `/usr/share/applications` and `icons/hicolor` | already there |

No route writes to the folder that holds `morse.db`.

## Installing again, updating and removing

| the learner | script | setup program | packages |
|---|---|---|---|
| installs the same version again | puts every file back, changes nothing else | the same | apt and dnf say it is there; pacman puts it back |
| installs a newer version | replaces the old one | replaces the old one | the package manager replaces it |
| installs an older version | not offered | replaces the newer one | dnf and pacman do; apt and zypper want a flag |
| has morse open | the open one keeps running, the next start is new | asks them to quit morse, then Retry | the open one keeps running |
| loses the connection or gets a damaged file | nothing changes | nothing changes | nothing changes |
| removes it | the same line with `-s -- --uninstall` | Installed apps, Uninstall | `apt remove morse-trainer` and the like |

Removing morse keeps `morse.db`, so a later install goes on where the learner
stopped. Until version 1, a new version can refuse an older file. morse then says so
and names `morse reset all`; D7 keeps that message on the screen.

Two copies of morse on one computer would leave the learner starting the old one:

- **A package is there:** the script stops and says to update that instead. A
  `.desktop` file in the home folder would hide the package's for good.
- **A copy from the archive or `go install` comes first on the PATH:** the script
  installs, then names the other copy's path. It deletes only files it put there.

## Decisions

**D1. The script installs for one user, without `sudo`.** An update then needs no
password either. It refuses to run under `sudo`, which would put morse in root's
home or leave root's files in the learner's.

**D2. The script comes from the release, and so does everything it downloads.**
`releases/latest/download/install.sh` always matches a published release. A copy on
`main` could expect files that no release has yet. The script asks once which
release is the latest and takes both files from that one, checks the SHA-256, and
runs the new program's `version` before it replaces the old one.

**D3. The script adds `~/.local/bin` to the PATH when it is missing,** in one marked
line of the file the learner's shell reads: zsh, bash or fish. A second run adds no
second line. macOS leaves the folder off the PATH, and the line saves the learner a
setup step. Uninstalling leaves the line, since other programs may rely on it by
then.

**D4. The icon opens the system's own terminal.** `Terminal=true` does this on Linux,
and on macOS `Morse.app` is a two-line script that opens Terminal. A launcher that
looks for kitty or iTerm2 would be a program to maintain, and the tap paddle, the
default, works in every terminal. The README's terminal table serves the learners who
key with a paddle.

**D5. The packages are named `morse-trainer`.** Debian and Ubuntu have another trainer
named `morse`, and its program is `/usr/bin/morse` too. Fedora's `bsd-games` also
holds one.

- The packages declare the conflict. apt then says that it will remove the other
  `morse`, and dnf refuses until the learner chooses.
- The command stays `morse` on every system, so one README serves all.

**D6. deb, rpm and Arch packages,** for Intel and ARM. GoReleaser's free `nfpms`
builds the three from one block. openSUSE takes the rpm only with
`--allow-unsigned-rpm`, so the README sends its users to the script.

**D7. A `-hold` flag for the icons.** A window opened from an icon closes with its
program, and takes an error with it. With `-hold`, morse waits for Enter after an
error. The Linux entry and the Windows shortcut pass it. Terminal on macOS keeps its
window open by default.

**D8. One setup program for each processor.** Each is built from its own binary, right
after GoReleaser builds that. The Intel one also runs on Windows 11 for ARM, so the
README's main link suits every PC. The ARM one refuses to install on other PCs.

**D9. The setup program asks no questions.** It installs, then offers to start morse.
There is no folder to choose and no license to accept. `/S` installs silently.

**D10. The setup program leaves a long Path alone.** NSIS cuts text at 1,024
characters, and installers that write a cut Path back destroy it. The setup asks
Windows for the length first, and above 800 characters it changes nothing. The Start
menu entry works without it.

**D11. The program file carries the icon.** Go links any `.syso` file beside
`main.go`, so two small ones, made once by `go-winres`, give `morse.exe` its icon in
the zip as well. They go in the repository, and the release needs no extra tool.

**D12. The icon is K, `-.-`,** the course's first character, in the menu's purple on a
dark tile. It stays readable at 16 pixels, where a longer pattern would blur.

## What the prototypes showed

Built from `v0.9.1` with the pinned GoReleaser 2.20.6 and NSIS 3.11, then run in
containers. "Every case" means install, install again, update, downgrade and remove.

| tried | on | result |
|---|---|---|
| packages, every case | Ubuntu 24.04, Debian 13, Fedora, Arch | pass |
| rpm | openSUSE Tumbleweed | refused as unsigned; with the flag, installs, updates and removes, and ignores an older one |
| deb with Debian's `morse` there | Ubuntu, Debian | apt removes that one and says so |
| rpm with `bsd-games` there | Fedora | dnf refuses and names the conflict |
| script, every case, a wrong checksum, a missing file, `sudo` | Ubuntu, Alpine, Fedora | pass; a second run leaves every file identical |
| script with the package or another `morse` there | Ubuntu | stops for the package, names the other copy |
| setup, every case | Wine 10 | pass, and `morse.db` stays |
| setup and uninstall while morse runs | Wine 10 | both stop, and the old program stays whole |
| the user's Path: none, a normal one, 3,000 characters | Wine 10 | added once, removed cleanly; the long one untouched |
| the icon, GNOME 46 | Ubuntu 24.04 | opens a terminal of 80 by 24, the size the full screens need |
| the whole release, built twice | two fresh clones | all 15 checksums equal |

A full snapshot takes about 10 seconds. The setup programs are 5 MB, the packages
about 6 MB.

The prototypes also found three traps:

- **GoReleaser's `**/*` leaves out files at the top of a folder** and flattens
  `Morse.app`. A plain folder as `src` keeps both.
- **nfpm takes the times of a `tree` from the disk,** so two builds differ. `make
  licenses` has to set them to the commit's time.
- **`File /r` in NSIS** needs the licenses staged under `dist/licenses`, as the
  archives do.

macOS and real Windows are untested. Steps 3 and 5 run there in CI, and
[Run by hand](#run-by-hand) covers what CI cannot see.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`. Nothing reaches
learners before the next tag.

### Step 1: `-hold`

- `parseTrain` gains `-hold`: "wait for Enter after an error, for a window that closes
  with morse".
- `train` prints `Press Enter to close.` to stderr after a non-zero result and reads a
  line from `stdin`, the variable `reset.go` already has.
- Tests in `train_test.go`: `TestHoldWaitsAfterAnError` (a database this version
  cannot read), `TestHoldEndsAtOnceAfterAGoodRun`, `TestNoHoldNeverWaits`.

### Step 2: the icon and the desktop files

```
packaging/icon/morse.svg            the drawing
packaging/icon/morse.ico            16 to 256 pixels, for the setup program
packaging/linux/io.github.sss7526.morse.desktop
packaging/linux/icons/hicolor/{48x48,256x256,scalable}/apps/io.github.sss7526.morse.*
packaging/macos/Morse.app/Contents/{Info.plist,MacOS/Morse,Resources/morse.icns}
cmd/morse/rsrc_windows_{amd64,arm64}.syso
```

- `make icons` makes the others from `morse.svg` with Inkscape, ImageMagick,
  `png2icns` and `go-winres --manifest none`. It runs only when the drawing changes.
- The Linux entry has `Exec=morse -hold`, `Terminal=true` and
  `Categories=Education;HamRadio;`.
- `Contents/MacOS/Morse` is `exec open -a Terminal "$HOME/.local/bin/morse"`.
- `make licenses` also copies `packaging/linux` or `packaging/macos` to
  `dist/desktop/OS` and sets the times under `dist/licenses`. The archives take
  `dist/desktop/{{ .Os }}` as `desktop`.
- Checks: `desktop-file-validate`, and the archive listings by eye.

### Step 3: the install script

- `packaging/install.sh`, [below](#the-install-script).
- `checksum.extra_files` and `release.extra_files` name it, so the release lists,
  hashes and attests it.
- `packaging/test/script.sh` runs every row of the table above on a release folder,
  through `MORSE_RELEASE=file:///...`. `make lint` gains ShellCheck, from its pinned
  image.
- `.github/workflows/installers.yml` builds a snapshot once and hands `dist/` to one
  job per system. This step adds the Ubuntu, Fedora, Alpine and macOS jobs. The macOS
  job also runs `plutil -lint`, opens `Morse.app` and waits for a `morse` process.
- It runs when a push changes `packaging/`, `.goreleaser.yaml`, the Makefile or the
  workflow. `release.yml` waits for it, as it does for `platforms.yml`.

### Step 4: the Linux packages

```yaml
nfpms:
  - package_name: morse-trainer
    file_name_template: "morse_linux_{{ .Arch }}"
    formats: [deb, rpm, archlinux]
    maintainer: sss7526 <142176901+sss7526@users.noreply.github.com>
    homepage: https://github.com/sss7526/morse
    description: Morse code trainer for the terminal
    license: MIT
    section: hamradio
    bindir: /usr/bin
    mtime: "{{ .CommitDate }}"
    contents: # each with file_info.mtime: "{{ .CommitDate }}"
      # the .desktop file, the three icons, LICENSE as copyright, and
      # dist/licenses/linux_{{ .Arch }} with type: tree
    overrides:
      deb:
        conflicts: [morse]
        recommends: ["pipewire-pulse | pulseaudio"]
      rpm:
        conflicts: [bsd-games]
```

- `packaging/test/package.sh` runs every case with apt, dnf or pacman, in the
  containers of `installers.yml`.
- A check builds the release twice and compares `checksums.txt`.

### Step 5: the Windows setup program

- `packaging/windows/morse.nsi`, [below](#the-setup-script).
- `make setup` builds it, from a post hook beside `static-check`, and does nothing for
  other systems. Without `makensis` it stops and names the package to install.
- `extra_files` gains `dist/setup/*.exe`.
- `ci.yml` and `release.yml` install `nsis` from Ubuntu.
- `packaging/test/setup.ps1` runs every case on `windows-latest`, with a normal Path, a
  long one and none, and while morse runs.

### Step 6: the documents

- README, Install: a table of one step per system, then what updating and removing
  take, then the archives in a `details` block. The SmartScreen steps (More info, Run
  anyway) stand beside the Windows link.
- The release header in `.goreleaser.yaml`: the same table.
- `docs/design.md`: a Packaging section with D1 to D11 in short.
- `CONTRIBUTING.md`: `packaging/` in the layout, the new workflow, and `nsis` as a
  tool that `make ci` needs.
- `ROADMAP.md`: the entries under [Later](#later-if-users-ask).
- A review and its fixes, then this file goes.

## Run by hand

CI machines skip some of the checks a learner's computer makes.

| check | where |
|---|---|
| **H1.** The line installs morse on a Mac, and `morse` and `Morse.app` open with no warning; after an error, the window from the icon stays | the Mac |
| **H2.** The Mac shows the icon in Finder and Spotlight finds "Morse" | the Mac |
| **H3.** The setup program's warning reads as the README says, and morse opens from the Start menu in Windows Terminal, with the icon | Windows 11 |
| **H4.** `morse keytest` from that window reports key releases | Windows 11 |
| **H5.** The icon shows in GNOME's app grid after the script, and after the deb | Ubuntu |
| **H6.** What a double click on the deb does | Ubuntu |

**H6** decides one sentence of the README. Reports disagree on whether Ubuntu's App
Center installs a downloaded deb, so the README gives the `apt` line either way.

If **H1** fails for `Morse.app`, the script writes the app's files itself, so that the
Mac made them.

## Later, if users ask

| what | gives | needs |
|---|---|---|
| **SignPath Foundation** | a signed setup program, whose reputation with Windows carries over between versions; unsigned files start again each time | free for open source; an application, a policy section in the README, and a person's approval of each release |
| **winget** | `winget install`, and updates with every other program | a pull request to Microsoft's repository for each release |
| **an apt and dnf repository** | updates with the system's own | a signing key to guard, and a place to host it |
| **the AUR** | `yay -S`, and updates | an account there, and a key in the release workflow |
| **the Microsoft Store** | no warning, and updates | an ID check, and an answer for `%AppData%`, which Store apps lose on uninstall |

## Ruled out

| what | why |
|---|---|
| a macOS `.pkg` or `.dmg` | without a $99 a year Apple account, macOS blocks it until the learner approves it in System Settings |
| GoReleaser Pro | it costs money, and nothing here needs it |
| Homebrew | it helps only people who already have it; a tap can come if they ask |
| a PowerShell one-liner | the setup program covers Windows, and gives an uninstaller |
| Snap and Flatpak | their sandboxes sit between morse and both the terminal and the sound server |
| updating from inside morse | morse would download programs, and the package managers already do it |

## The install script

<details>
<summary><b>packaging/install.sh, as tested</b></summary>

```sh
#!/bin/sh
# Installs morse for the current user, or updates it:
#   curl -fsSL https://github.com/sss7526/morse/releases/latest/download/install.sh | sh
# To remove it, add "-s -- --uninstall" after sh. Progress and settings stay.
set -eu

repo=https://github.com/sss7526/morse
id=io.github.sss7526.morse
bin=$HOME/.local/bin
data=${XDG_DATA_HOME:-$HOME/.local/share}

fail() { printf 'morse: %s\n' "$*" >&2; exit 1; }

platform() {
	case $(uname -s) in
	Linux) os=linux ;;
	Darwin) os=macos ;;
	*) fail "this script installs on Linux and macOS" ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) fail "there is no build for a $(uname -m) processor" ;;
	esac
	# A shell under Rosetta reports an Intel processor.
	if [ "$os" = macos ] && [ "$(sysctl -n hw.optional.arm64 2>/dev/null || :)" = 1 ]; then arch=arm64; fi
}

packaged() {
	{ dpkg-query -W -f '${Status}' morse-trainer 2>/dev/null | grep -q 'ok installed'; } ||
		rpm -q morse-trainer >/dev/null 2>&1 || pacman -Q morse-trainer >/dev/null 2>&1
}

checksum() {
	if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1
}

# put copies a file into place under a temporary name and renames it, so a
# running morse keeps its own copy and a stopped install leaves the old one.
put() {
	mkdir -p "$(dirname "$2")"
	cp "$1" "$2.new"
	chmod "$3" "$2.new"
	mv -f "$2.new" "$2"
}

install_linux() {
	for icon in "$1"/icons/hicolor/*/apps/*; do
		put "$icon" "$data/icons/hicolor/${icon#*/hicolor/}" 644
	done
	sed "s|^Exec=morse|Exec=\"$bin/morse\"|" "$1/$id.desktop" >"$tmp/desktop"
	put "$tmp/desktop" "$data/applications/$id.desktop" 644
	update-desktop-database "$data/applications" 2>/dev/null || :
	gtk-update-icon-cache -q -t -f "$data/icons/hicolor" 2>/dev/null || :
}

install_macos() {
	app=$HOME/Applications/Morse.app
	mkdir -p "$HOME/Applications"
	rm -rf "$app.new"
	cp -R "$1/Morse.app" "$app.new"
	rm -rf "$app"
	mv "$app.new" "$app"
}

on_path() {
	case :$PATH: in *":$bin:"*) return ;; esac
	line='export PATH="$HOME/.local/bin:$PATH" # morse'
	case ${SHELL##*/} in
	zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
	bash) if [ "$os" = macos ]; then rc=$HOME/.bash_profile; else rc=$HOME/.bashrc; fi ;;
	fish) rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/morse.fish line='fish_add_path ~/.local/bin # morse' ;;
	*) printf 'Add %s to your PATH to run morse by name.\n' "$bin"; return ;;
	esac
	if ! grep -qsxF "$line" "$rc"; then
		mkdir -p "$(dirname "$rc")"
		printf '\n%s\n' "$line" >>"$rc"
	fi
	printf 'Open a new terminal to run morse by name.\n'
}

uninstall() {
	rm -f "$bin/morse" "$data/applications/$id.desktop" "$data"/icons/hicolor/*/apps/"$id".*
	rm -rf "$data/doc/morse" "$HOME/Applications/Morse.app"
	printf 'Removed morse. Your progress and settings are still there.\n'
}

main() {
	if [ -n "${SUDO_USER:-}" ]; then fail "run this without sudo: it installs for your user"; fi
	if [ "${1:-}" = --uninstall ]; then uninstall; return; fi
	[ $# = 0 ] || fail "unknown option $1"
	platform
	if packaged; then fail "the morse-trainer package is installed; update it with your package manager, or remove it first"; fi
	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	trap 'exit 1' HUP INT TERM
	from=${MORSE_RELEASE:-}
	if [ -z "$from" ]; then
		tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$repo/releases/latest")
		from=$repo/releases/download/${tag##*/}
	fi
	name=morse_${os}_$arch
	curl -fsSL -o "$tmp/$name.tar.gz" "$from/$name.tar.gz"
	curl -fsSL -o "$tmp/checksums.txt" "$from/checksums.txt"
	want=$(awk -v f="$name.tar.gz" '$2 == f { print $1 }' "$tmp/checksums.txt")
	if [ -z "$want" ] || [ "$(checksum "$tmp/$name.tar.gz")" != "$want" ]; then fail "the download does not match its checksum; nothing changed"; fi
	tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
	new=$("$tmp/$name/morse" version) || fail "the new version does not run on this computer; nothing changed"
	old=$("$bin/morse" version 2>/dev/null) || old=
	"install_$os" "$tmp/$name/desktop"
	put "$tmp/$name/morse" "$bin/morse" 755
	if [ -z "$old" ]; then printf 'Installed %s.\n' "$new"
	elif [ "$old" = "$new" ]; then printf 'Installed %s again.\n' "$new"
	else printf 'Updated %s to %s.\n' "$old" "${new#morse }"; fi
	other=$(command -v morse || :)
	if [ -n "$other" ] && [ "$other" != "$bin/morse" ]; then
		printf 'Another morse at %s runs first. Remove it to use this one.\n' "$other"
	fi
	on_path
}

main "$@"
```

</details>

## The setup script

<details>
<summary><b>packaging/windows/morse.nsi, as tested</b></summary>

`make setup` passes `OUT`, `EXE`, `ARCH`, `ICON`, `LICENSE`, `LICENSES`, `VERSION` and
`VERSION4`, and `SOURCE_DATE_EPOCH` from the commit.

```nsis
Unicode true
ManifestDPIAware true
!include MUI2.nsh
!include x64.nsh
!include FileFunc.nsh
!include LogicLib.nsh
!define KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Morse"
Name "Morse"
OutFile "${OUT}"
RequestExecutionLevel user
SetCompressor /SOLID lzma
InstallDir "$LOCALAPPDATA\Programs\Morse"
InstallDirRegKey HKCU "${KEY}" "InstallLocation"
!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_FINISHPAGE_NOAUTOCLOSE
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION Launch
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
VIProductVersion "${VERSION4}"
VIAddVersionKey ProductName "Morse"
VIAddVersionKey FileDescription "Morse setup"
VIAddVersionKey FileVersion "${VERSION}"
VIAddVersionKey LegalCopyright "MIT License"
!if ${ARCH} == arm64
Function .onInit
  ${IfNot} ${IsNativeARM64}
    MessageBox MB_ICONSTOP "This setup is for Windows on ARM. Download morse_setup_amd64.exe for this PC." /SD IDOK
    SetErrorLevel 2
    Abort
  ${EndIf}
FunctionEnd
!endif
Function Launch
  ExecShell "" "$SMPROGRAMS\Morse.lnk"
FunctionEnd
!macro WaitForExit un
Function ${un}WaitForExit
  retry:
  IfFileExists "$INSTDIR\morse.exe" 0 free
  ClearErrors
  FileOpen $0 "$INSTDIR\morse.exe" a
  IfErrors 0 close
  IfSilent 0 ask
  SetErrorLevel 2
  Abort
  ask:
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "Morse is running. Quit it, then press Retry." IDRETRY retry
  SetErrorLevel 2
  Abort
  close:
  FileClose $0
  free:
FunctionEnd
!macroend
!insertmacro WaitForExit ""
!insertmacro WaitForExit "un."
!include StrFunc.nsh
${Using:StrFunc} StrStr
${Using:StrFunc} UnStrRep
; ReadPath puts the user's Path in $1, or sets $0 to "long" when it does not fit
; an NSIS string: writing a cut one back would lose the rest.
!macro ReadPath
  StrCpy $0 ""
  StrCpy $1 ""
  System::Call 'advapi32::RegOpenKeyExW(p 0x80000001, w "Environment", i 0, i 1, *p .r2) i.r3'
  ${If} $3 = 0
    System::Call 'advapi32::RegQueryValueExW(p r2, w "Path", p 0, p 0, p 0, *i 0 r4) i.r3'
    System::Call 'advapi32::RegCloseKey(p r2)'
    ${If} $3 = 0
      IntOp $4 $4 / 2
      ${If} $4 > 800
        StrCpy $0 "long"
      ${Else}
        ReadRegStr $1 HKCU "Environment" "Path"
      ${EndIf}
    ${EndIf}
  ${EndIf}
!macroend
!macro TellPrograms
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=2000
!macroend
Section
  Call WaitForExit
  SetOutPath "$INSTDIR"
  RMDir /r "$INSTDIR\licenses"
  File "/oname=morse.exe" "${EXE}"
  File "${LICENSE}"
  SetOutPath "$INSTDIR\licenses"
  File /r "${LICENSES}/*"
  SetOutPath "$INSTDIR"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Morse.lnk" "$INSTDIR\morse.exe" "-hold"
  WriteRegStr HKCU "${KEY}" "DisplayName" "Morse"
  WriteRegStr HKCU "${KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${KEY}" "DisplayIcon" "$INSTDIR\morse.exe"
  WriteRegStr HKCU "${KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${KEY}" "NoRepair" 1
  !insertmacro ReadPath
  ${If} $0 == ""
    ${StrStr} $2 ";$1;" ";$INSTDIR;"
    ${If} $2 == ""
      ${If} $1 != ""
        StrCpy $1 "$1;"
      ${EndIf}
      WriteRegExpandStr HKCU "Environment" "Path" "$1$INSTDIR"
      !insertmacro TellPrograms
    ${EndIf}
  ${EndIf}
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  WriteRegDWORD HKCU "${KEY}" "EstimatedSize" $0
SectionEnd
Section Uninstall
  Call un.WaitForExit
  Delete "$INSTDIR\morse.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\uninstall.exe"
  RMDir /r "$INSTDIR\licenses"
  RMDir "$INSTDIR"
  !insertmacro ReadPath
  ${If} $0 == ""
    ${UnStrRep} $2 ";$1;" ";$INSTDIR;" ";"
    StrCpy $2 $2 -1 1
    ${If} $2 != $1
      ${If} $2 == ""
        DeleteRegValue HKCU "Environment" "Path"
      ${Else}
        WriteRegExpandStr HKCU "Environment" "Path" "$2"
      ${EndIf}
      !insertmacro TellPrograms
    ${EndIf}
  ${EndIf}
  Delete "$SMPROGRAMS\Morse.lnk"
  DeleteRegKey HKCU "${KEY}"
SectionEnd
```

</details>
