# morse

[![Linux CI](https://img.shields.io/github/actions/workflow/status/sss7526/morse/ci.yml?branch=main&label=Linux%20CI&logo=githubactions&logoColor=white)](https://github.com/sss7526/morse/actions/workflows/ci.yml)
[![macOS and Windows tests](https://img.shields.io/github/actions/workflow/status/sss7526/morse/platforms.yml?branch=main&label=macOS%20%7C%20Windows%20tests&logo=githubactions&logoColor=white)](https://github.com/sss7526/morse/actions/workflows/platforms.yml)
[![Latest release](https://img.shields.io/github/v/release/sss7526/morse?label=release&color=blue)](https://github.com/sss7526/morse/releases/latest)
[![Linux, macOS and Windows](https://img.shields.io/badge/runs%20on-Linux%20%7C%20macOS%20%7C%20Windows-8A2BE2)](#install)
[![Go version](https://img.shields.io/github/go-mod/go-version/sss7526/morse?logo=go&logoColor=white)](go.mod)
[![Build provenance: attested](https://img.shields.io/badge/build%20provenance-attested-2ea44f?logo=github)](https://github.com/sss7526/morse/attestations)
[![License: MIT](https://img.shields.io/github/license/sss7526/morse?color=yellow)](LICENSE)

A Morse code trainer for the terminal. It teaches by the Koch method: every
character plays at full speed from the first lesson, and a new character
joins once you know the ones you have.

<p align="center">
  <a href="https://github.com/sss7526/morse/releases/latest"><img src="docs/download.svg" alt="Download morse for Windows, macOS and Linux" width="420"></a>
</p>

![The menu: choosing a material for Listen, then opening a Listen session and returning](docs/menu.gif)

| feature | what you get |
|---|---|
| **Four skills** | Copy by ear, read dot-dash patterns, read a flashing lamp, and send with your keyboard or a USB paddle. |
| **On-air material** | Characters, groups, prosigns, words, callsigns, Q-codes, abbreviations and QSO phrases. |
| **Your weak spots first** | Characters you miss or answer slowly come up more often. |
| **Your own keying** | The Send drill learns your speed and rhythm, and free keying lets you send anything. |
| **Practice through noise** | Listen can play under a receiver's hiss. |
| **Progress pages** | Practice by day, accuracy over time, and the characters you mix up. |
| **Accessibility** | A [screen reader mode](#screen-reader), [colors](#colors) for color blindness, and room for [larger text](#larger-text). |

## Contents

- [Install](#install)
  - [Update or remove](#update-or-remove)
- [Getting started](#getting-started)
- [Materials](#materials)
- [Sending](#sending)
  - [Terminals for iambic and straight keys](#terminals-for-iambic-and-straight-keys)
  - [Using a real paddle](#using-a-real-paddle)
- [Progress](#progress)
- [Settings](#settings)
- [Accessibility](#accessibility)
- [Your files](#your-files)
- [Commands](#commands)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## Install

| system | do this |
|---|---|
| **Windows** | run [morse_setup_amd64.exe](https://github.com/sss7526/morse/releases/latest/download/morse_setup_amd64.exe) |
| **macOS** and **Linux** | paste [this line](#macos-and-linux) into a terminal |
| **Debian, Ubuntu, Fedora, Arch** | the same line, or [a package](#linux-packages) |

Each one adds an icon and the `morse` command.

### Windows

The setup program needs no administrator password. Windows may show "Windows
protected your PC", since the program is unsigned. Click **More info**, then **Run
anyway**.

Morse is then in the Start menu. The same setup program works on ARM, and
[morse_setup_arm64.exe](https://github.com/sss7526/morse/releases/latest/download/morse_setup_arm64.exe) runs faster there.

### macOS and Linux

```sh
curl -fsSL https://github.com/sss7526/morse/releases/latest/download/install.sh | sh
```

It installs for your user and needs no password. Open Morse from your
applications, or run `morse` in a new terminal.

On Linux, sound needs PulseAudio, or PipeWire with pipewire-pulse. Most desktop
distributions run one of them.

### Linux packages

Download the package for your system, then install it from the folder it is in:

| system | on a PC | on ARM | install |
|---|---|---|---|
| **Debian, Ubuntu** | [deb](https://github.com/sss7526/morse/releases/latest/download/morse_linux_amd64.deb) | [deb](https://github.com/sss7526/morse/releases/latest/download/morse_linux_arm64.deb) | `sudo apt install ./morse_linux_*.deb` |
| **Fedora** | [rpm](https://github.com/sss7526/morse/releases/latest/download/morse_linux_amd64.rpm) | [rpm](https://github.com/sss7526/morse/releases/latest/download/morse_linux_arm64.rpm) | `sudo dnf install ./morse_linux_*.rpm` |
| **Arch** | [pkg.tar.zst](https://github.com/sss7526/morse/releases/latest/download/morse_linux_amd64.pkg.tar.zst) | [pkg.tar.zst](https://github.com/sss7526/morse/releases/latest/download/morse_linux_arm64.pkg.tar.zst) | `sudo pacman -U ./morse_linux_*.pkg.tar.zst` |

The package is named `morse-trainer`. Debian and Ubuntu have another program named
`morse`, and `apt` removes it to install this one.

### Update or remove

The menu says when there is a newer version. To update, quit morse and install it
again the same way. [Your progress](#before-you-upgrade) stays, even when you
remove morse.

| you used | to remove morse |
|---|---|
| the Windows setup program | **Settings**, **Apps**, **Installed apps**, **Morse**, **Uninstall** |
| the line for macOS and Linux | `curl -fsSL https://github.com/sss7526/morse/releases/latest/download/install.sh \| sh -s -- --uninstall` |
| a package | `sudo apt remove morse-trainer`, `sudo dnf remove morse-trainer` or `sudo pacman -R morse-trainer` |

> [!TIP]
> To send with an iambic paddle or a straight key, open morse in a
> [terminal that supports them](#terminals-for-iambic-and-straight-keys).
> Everything else works in any terminal.

<details>
<summary><b>Run it without installing</b></summary>

morse is a single program. Download the archive for your computer and unpack it:

| computer | download |
|---|---|
| Windows on a PC | [morse_windows_amd64.zip](https://github.com/sss7526/morse/releases/latest/download/morse_windows_amd64.zip) |
| Windows on ARM | [morse_windows_arm64.zip](https://github.com/sss7526/morse/releases/latest/download/morse_windows_arm64.zip) |
| Mac with Apple silicon (M1 or later) | [morse_macos_arm64.tar.gz](https://github.com/sss7526/morse/releases/latest/download/morse_macos_arm64.tar.gz) |
| Mac with an Intel processor | [morse_macos_amd64.tar.gz](https://github.com/sss7526/morse/releases/latest/download/morse_macos_amd64.tar.gz) |
| Linux on a PC | [morse_linux_amd64.tar.gz](https://github.com/sss7526/morse/releases/latest/download/morse_linux_amd64.tar.gz) |
| Linux on ARM, such as a Raspberry Pi with a 64-bit OS | [morse_linux_arm64.tar.gz](https://github.com/sss7526/morse/releases/latest/download/morse_linux_arm64.tar.gz) |

Then open the unpacked folder in a terminal and start morse:

| system | command |
|---|---|
| Windows | `.\morse.exe` |
| Linux | `./morse` |
| macOS | `xattr -d com.apple.quarantine morse`, once, then `./morse` |

The `xattr` line clears the flag macOS puts on downloads from a browser. Without
it, macOS refuses to open morse.

The [releases page](https://github.com/sss7526/morse/releases) has the older
versions.

</details>

<details>
<summary><b>What the installers put where</b></summary>

| | program | icon |
|---|---|---|
| **Windows** | `%LocalAppData%\Programs\Morse` | the Start menu |
| **macOS** | `~/.local/bin/morse` | `~/Applications/Morse.app` |
| **Linux** | `~/.local/bin/morse` | `~/.local/share/applications` and `~/.local/share/icons` |
| **Linux packages** | `/usr/bin/morse` | `/usr/share/applications` and `/usr/share/icons` |

- **The command.** The Windows setup adds its folder to your Path. The line for
  macOS and Linux adds `~/.local/bin` to your shell's startup file when your PATH
  lacks it, and leaves it there when you remove morse.
- **Another copy.** When your PATH holds another `morse`, the line for macOS and
  Linux names it so that you can remove it. With the package installed, it stops.
- **Before you run the script,** you can
  [read it](https://github.com/sss7526/morse/blob/main/packaging/install.sh). It
  checks what it downloads against the release's checksums.

</details>

<details>
<summary><b>Verify a download</b></summary>

`checksums.txt` on the releases page lists the SHA-256 hash of each file. On
Linux, this checks the downloads in the current folder:

```sh
sha256sum -c checksums.txt --ignore-missing
```

With the GitHub CLI, this confirms that a file came from this repository's
release build:

```sh
gh attestation verify FILE --repo sss7526/morse
```

</details>

<details>
<summary><b>Build from source</b></summary>

You need Go 1.27.5 or later, from [go.dev/dl](https://go.dev/dl/).

```sh
go install github.com/sss7526/morse/cmd/morse@latest
```

Or from a clone:

```sh
git clone https://github.com/sss7526/morse.git
cd morse
make install
```

Both put `morse` in Go's bin folder: `~/go/bin` on Linux and macOS,
`%USERPROFILE%\go\bin` on Windows, or the folder `GOBIN` names if you set it.

</details>

## Getting started

Run `morse`, then press a skill's letter to start it:

| key | skill | what you do |
|---|---|---|
| **L** | Listen | hear Morse and type what you heard |
| **R** | Read | see a dot-dash pattern and type its character |
| **F** | Flash | watch a lamp blink Morse and type what it sent |
| **S** | Send | see text and key it in Morse |

The other keys on the menu:

| key | what it does |
|---|---|
| Up, Down | choose a row |
| Left, Right | change the row's [material](#materials) |
| **P** | open your [progress](#progress) |
| **O** | open the [settings](#settings) |
| **Q** | quit |

Ctrl+C quits from anywhere. Every screen lists its keys along the bottom.

### During a drill

| key | what it does |
|---|---|
| Esc | pause; Esc again ends the session |
| Enter | resume after a pause; check what you typed |
| Space | the same as Enter, except in a phrase, where it types a space |
| Tab | replay the prompt in Listen and Flash; give up on it under a [time to answer](#time-to-answer) |
| Backspace | correct what you typed |

A wrong answer shows the right one. Listen also plays both codes, so you hear
the difference, and Flash sends the prompt on the lamp again. Press Enter to
skip that. Each session ends on a summary, with a bar for each character
and any character you unlocked.

### How the course works

You start with two characters, K and M. The next one joins, always in the same
order, once all three of these are true:

1. **Overall:** 90% of your last 50 answers at this level are right.
2. **Newest character:** at least 8 of its last 10 answers are right. Until
   then, it comes up in about one prompt of five, or more.
3. **Lookalikes:** each character that sounds like the newest, such as K for D,
   is right twice in a row at this level. A character you mix up with the newest
   counts as one too. Until then, they come up more often.

The last 50 answers carry over from one session to the next, and morse checks
after every prompt. A new character can join in the middle of a session, even
one that scores under 90% itself.

The drill introduces each new character before asking for it. Listen plays it
three times, Flash sends it twice on the lamp above its pattern, Read shows the
pattern, and Send shows the pattern and plays it once.

- **Separate courses.** Each skill keeps its own progress, and so does each
  material within a skill.
- **Quit at any time.** Progress saves after every answer.

The line under each menu row shows where you are:

```
level 12 of 41  … U R E S N A P T L W  (last 37: 89%)
```

| part | meaning |
|---|---|
| `level 12 of 41` | your level in this course |
| `U R E S N A P T L W` | the newest characters |
| `(last 37: 89%)` | your score on your last 37 answers at this level, toward the 90% |
| `W: 6 of 8 needed` | appears when your score is high enough, but this character still holds the next one back |
| `(not started)` | the course has no answers yet |

### Reading a lamp

Flash teaches Morse by light, as ships' signal lamps and airport beacons send
it. Light is harder to read than sound, so Flash has a speed of its own and
starts at 8 WPM. Change it with **Flash speed** in the [settings](#settings).

| who sends by light | usual speed |
|---|---|
| a deck officer's signal lamp test | 4 WPM |
| airport beacons, which repeat one or two letters | 6 to 8 WPM |
| ship to ship | 8 WPM, up to about 15 |

Start with characters, then groups. Words open at Flash level 8 and callsigns
at level 24. At 8 WPM a word takes 4 seconds on the lamp on average at the
first level and 8 at the last, and a callsign 8 to 9.

## Materials

A row's material sets what its drill plays. Left and right on the menu change
it, and morse remembers your choice.

| material | Listen | Read | Flash | Send | opens at level | what you drill |
|---|:-:|:-:|:-:|:-:|---|---|
| Characters | ✅ | ✅ | ✅ | ✅ | start | one character at a time |
| [Groups](#groups) | ✅ | | ✅ | ✅ | start | five characters at a time |
| [Prosigns](#prosigns) | ✅ | | ✅ | ✅ | start | 11 procedural signals, such as AR and SK |
| [My calls](#my-calls) | ✅ | | | ✅ | start | your own callsign and your contacts' |
| [Words](#words) | ✅ | | ✅ | ✅ | 8 | 1,770 common English words |
| [Abbreviations](#q-codes-and-abbreviations) | ✅ | | | ✅ | 10 | 47 on-air abbreviations, such as TNX and 73 |
| [Callsigns](#callsigns) | ✅ | | ✅ | ✅ | 24 | made-up amateur radio callsigns |
| [Q-codes](#q-codes-and-abbreviations) | ✅ | | | ✅ | 26 | 20 Q-codes, such as QTH and QRS |
| [Phrases](#phrases) | ✅ | | | ✅ | 32 | lines of a contact (QSO), such as `UR RST 599 599` |

The level is the one your Characters course has reached in the same skill, so
a material never asks for a character you have not met.

**What counts as one answer:**

| material | one answer is |
|---|---|
| Characters, Prosigns | the character or prosign |
| Groups | each character, so ten groups make 50 answers; in Send, a character too many is one more, and wrong |
| Words, Callsigns, My calls, Q-codes, Abbreviations | the whole item, right only when every character is |
| Phrases | each word |

Each character still keeps its own accuracy, so items that hold your weak
characters come up more often.

### Groups

Type the five characters as you hear or see them, then press Enter or Space.

- The check lines your copy up with what was sent, so one missed character
  costs only itself: `KMSU` for `KMRSU` scores R missed and the other four
  right.
- The screen shows what was sent above what you typed, with each wrong
  character underlined, and a group with a mistake plays again.

### Prosigns

A prosign is two or three letters sent as one character, with no gap between
them. AR sounds as `.-.-.`: A (`.-`) and R (`.-.`) run together. Books print a
bar over the letters, and plain text writes `<AR>`.

| prosign | code | meaning |
|---|---|---|
| AR | `.-.-.` | end of message |
| SK | `...-.-` | end of contact |
| KN | `-.--.` | go ahead, named station only |
| BT | `-...-` | new section |
| BK | `-...-.-` | break, back to you |
| AS | `.-...` | wait |
| SN | `...-.` | understood (also VE) |
| CL | `-.-..-..` | closing down |
| HH | `........` | error, sending again |
| CT | `-.-.-` | start of message (also KA) |
| SOS | `...---...` | distress call |

The course starts with AR and SK and adds the next one in the table at each
level.

- **Listen and Flash:** type the prosign's letters, such as `S` `K`, with no Enter. A
  key with the same code also counts if you type it first: `+` for AR, `&` for
  AS, `=` for BT and `(` for KN.
- **Send:** key it as one character. A gap after the A of AR ends the
  character there, and it reads as A.

The result stays up until you press Enter, so you can read the meaning.

### Words

The words are among the most frequent in film and TV subtitles. The course
starts with K M U R E S N A, which spell enough words to drill. H joins at
level 20, so THE, THAT and HAVE wait until then. A letter joins once ten words can
use it. Z and Q come last, because few words have them.

A cursor shows while you type, with no slot per letter, so the screen does not
give the length away. The same goes for callsigns, Q-codes and abbreviations.

### Callsigns

A callsign is a prefix, a digit and one to three letters, now and then ending
in `/P` (portable) or `/M` (mobile). The prefixes come from 27 countries, and
morse makes up the rest.

In Listen, the result stays up until you press Enter.

### Q-codes and abbreviations

The result shows the meaning, as in `sent  Q T H   location`, and in Listen it
stays up until you press Enter. Send shows the meaning under the item to key.

### My calls

Practice your own callsign and those of stations you work often.

1. Enter them on the Callsigns row of the [settings](#your-callsigns).
2. Choose My calls on the Listen or Send row.

My calls has no levels. It introduces each character you have not met right
before the first callsign that uses it. With two or more contacts, your own
callsign comes up in about one prompt of three.

### Phrases

Phrases plays the lines two stations send each other in a contact. The result
shows what the line says, and stays up until you press Enter:

> `GM OM TNX FER CALL`: good morning, old man, thanks for the call
>
> ("Old man" is a friendly name for any operator.)

| | in Listen | in Send |
|---|---|---|
| **Words** | Type spaces if you like; they do not affect the score. | morse shows the characters it has read, with a space after a long pause. Gaps do not affect the score. |
| **Prosigns** | Type the letters as a word of their own, as in `TU 73 SK`. | Key them as one character. |
| **Finishing** | Press Enter to check. | The phrase ends by itself once it reads right, or press Enter. |

<details>
<summary><b>More about phrases</b></summary>

- **What changes.** Names, places, signal reports, power, antennas and weather
  come from lists. morse makes up the callsigns.
- **Your callsign.** Once you [set it](#your-callsigns), the lines you would
  send carry it, and so does a station's answer to you. morse makes one up
  until your Phrases course has reached all its characters, and in a line with
  no room for a long callsign.
- **Extra spaces in Send** can show up until morse has learned your spacing.
- **Session length.** Each word is one answer, so a phrase can finish a
  session a few answers past its length.
- **Characters used.** The course starts with 26 characters and ends with 42:
  the letters, the digits, `/`, `?`, and the prosigns AR, SK, KN and BK.

</details>

## Sending

A dot is also called a dit, and a dash a dah. Send reads your keyboard as a
Morse key, or a [USB paddle](#using-a-real-paddle) that types keys. Choose how
you key in the [settings](#settings):

| keyer | default keys | how it keys | works in |
|---|---|---|---|
| tap paddle (default) | `[` dit, `]` dah | Each press sends one element. | every terminal |
| straight key | Space | The tone sounds while you hold the key. | [some terminals](#terminals-for-iambic-and-straight-keys) |
| iambic A | `[` dit, `]` dah | Hold a paddle to repeat its element, or squeeze both to alternate. Letting go of a squeeze finishes the current element. | [some terminals](#terminals-for-iambic-and-straight-keys) |
| iambic B | `[` dit, `]` dah | As iambic A, but letting go of a squeeze adds one more element of the other kind. | [some terminals](#terminals-for-iambic-and-straight-keys) |

You can choose other keys in the settings, the arrow keys included. Paddles
send at your [Send speed](#settings).

### Terminals for iambic and straight keys

These keyers need a terminal that reports when you release a key.

| system | terminal | iambic and straight key | tested with morse |
|---|---|:-:|:-:|
| **Linux** | kitty | ✅ | ✅ |
| | Ghostty, foot, Alacritty | ✅ | not yet |
| | WezTerm, [with a setting](#wezterm) | ✅ | not yet |
| | GNOME Terminal | ❌ | ✅ |
| | Terminator, Tilix, Konsole | ❌ | not yet |
| **macOS** | iTerm2 | ✅ | ✅ |
| | kitty, Ghostty, Alacritty | ✅ | not yet |
| | WezTerm, [with a setting](#wezterm) | ✅ | not yet |
| | Terminal, the built-in app | ❌ | ✅ |
| **Windows** | Windows Terminal 1.25 or later, on Windows 11 | ✅ | ✅ |
| | Windows Terminal before 1.25 | ❌ | not yet |

Where the table shows ❌, Send uses the tap paddle whichever keyer you chose,
and the menu says so. Your choice stays saved for the next terminal.

**To check any terminal,** run `morse keytest`, then press and release a key.
`key releases: reported` means every keyer works there.

#### WezTerm

WezTerm leaves key releases off. Turn them on in its configuration file,
`~/.wezterm.lua`, above the line `return config`:

```lua
config.enable_kitty_keyboard = true
```

### Using a real paddle

morse reads a USB paddle as a keyboard, so each side has to type a key. Plug it
in and see what it sends:

| the paddle | what to do |
|---|---|
| types ordinary keys | Choose those keys for Dit paddle and Dah paddle in the [settings](#settings). |
| acts as a mouse, or sends Ctrl | Use a key remapping program to turn its two sides into `[` and `]`. On Linux, [input-remapper](https://github.com/sezanzeb/input-remapper) does this. |

Then choose iambic A or iambic B in the settings, and open morse in a
[terminal that supports them](#terminals-for-iambic-and-straight-keys). In any
other terminal, the paddle works as a tap paddle.

Some USB paddles report their keys only every 50 ms or so, which makes iambic
keying harder. A log can [check yours](#is-it-me-or-morse).

### How morse reads your keying

The Send drills adapt to you:

| what | how it adapts |
|---|---|
| **Spacing** | Each keyer learns how long you pause inside and between characters, and ends a character once your pause runs past that. |
| **Speed** | On the straight key, morse learns your speed, so you can send slower than you copy. |
| **Dahs** | On the straight key, a press of about 1.7 dits or more is a dah. The limit moves with the length of the dahs you send. |

morse learns from every answer whose dots and dashes match the prompt's, and
uses what it learned for every Send material. Resetting all Send progress
forgets it; resetting one material does not.

After each answer, the drill draws the correct timing above what you keyed. On
the straight key it also shows your speed, your dah to dit ratio, and each gap
in dits.

### Sending groups, words and phrases

Every material but Characters and Prosigns has you key a whole item in one go,
at your own pace.

- **While you key,** the screen shows your dots and dashes, or the characters
  they read as in a phrase. It rereads them all as each mark arrives, so
  earlier ones can change.
- **To finish,** key the item right and it ends by itself. Otherwise press
  Enter to check it.
- **A character too many** makes a word wrong. In a group it counts as one wrong
  answer, so five right ones after a false start score 5 of 6.
- **After a miss,** morse plays the prompt and shows up to two wrong characters
  beside what you keyed, such as `K -.-   keyed .-.`. A `#` marks a pattern
  that is no character.
- **After a phrase you keyed right** on the straight key, the result shows
  your gaps in dits. Standard timing is 1 inside a character, 3 between
  characters and 7 between words.

### Free keying

Send whatever you like, with no prompts, and see how it reads to someone else.

1. On the menu's Send row, press left once from Characters to reach **Free
   keying**.
2. Press **S** and start keying.
3. Tab clears the text, and Esc returns to the menu.

| on screen | what it shows |
|---|---|
| the panel | the text you sent, with prosigns by name and `#` for a pattern that is no character |
| the line under it | the character you are keying, then what it reads as |
| the timing line | your speed, and your spacing beside the target, such as `letters 4.2 (3)` |

**Your spacing is held to the standard here,** where the drills adapt to it. A
dah is three dits long, letters stand three dits apart and words seven, or
farther with a Farnsworth speed set. If your letters stand too far apart,
spaces appear between them, as another operator would hear it.

**Your speed is up to you on the straight key.** The first letters can read
wrong until you have sent both a dit and a dah, which show morse how fast you
send.

Free keying saves nothing: it does not change your levels, what the drills
learned of your keying, or your practice time.

## Progress

![The progress pages: practice by day, the courses, and one course's trend and characters](docs/progress.gif)

Press **P** on the menu. Left and right turn the page, and Enter on a course
opens it.

| page | what it shows |
|---|---|
| **Activity** | each day of the last 26 weeks; totals for this week, last week and all time; how many days in a row you practiced |
| **Courses** | each course you started: level, last 12 sessions as bars, score, time and last practice |
| **Trend** | a course's accuracy over 10 days, weeks or months, against the 90% that unlocks a character; up and down switch between them |
| **Characters** | a course's characters over their last 100 answers, weakest first, and what you answered instead |

How morse works out the figures:

| figure | how it is counted |
|---|---|
| **Practice time** | the time from one answer to the next, at most a minute each. A break in a session adds one minute. |
| **Response** | your median time from the end of the prompt to your answer, so one long pause does not move it. In Listen and Flash it runs from the first full play, however often you replay. The summary after a session shows the average. Only single characters and prosigns are timed. |
| **Change** | your last 100 answers to a character against the 100 before. It stays empty until you have both, and while the difference is small enough to be chance. |

## Settings

![The settings screen: changing the character speed and the noise](docs/settings.gif)

Press **O** on the menu. Up and down choose a setting; left and right change
it and save it at once.

| setting | default | what it does |
|---|---|---|
| Character speed | 20 WPM | the speed of each character, in words per minute |
| Farnsworth speed | off | a slower overall speed: characters keep theirs, and the gaps between them grow |
| Send speed | same as character speed | the character speed in Send, for the paddles and for what Send plays |
| Flash speed | 8 WPM | the character speed in Flash, from 4 to 15 WPM |
| Tone | 600 Hz | the pitch |
| Volume | 40% | how loud morse plays |
| Noise | off | a receiver's hiss under Listen; see [Noise](#noise) |
| Answers per session | 50 | how long a session runs |
| Pause after correct | 0.5 s | the wait before the next prompt, in drills that move on by themselves |
| Time to answer | off | how long you have to answer in Listen; see [Time to answer](#time-to-answer) |
| Colors | standard | which colors the screens use; see [Colors](#colors) |
| Screen reader | off | from the next start, morse writes lines for a screen reader in place of its screens; see [Screen reader](#screen-reader) |
| Keyer | tap paddle | how you key; see [Sending](#sending) |
| Straight key | Space | press Enter, then the new key |
| Dit paddle | `[` | press Enter, then the new key |
| Dah paddle | `]` | press Enter, then the new key |
| Callsigns | none | see [Your callsigns](#your-callsigns) |
| Check for updates | on | see [Update check](#update-check) |
| Reset progress | | see [Resetting progress](#resetting-progress) |

- **Farnsworth speed** applies to every material but single characters, and to
  `morse play`. In Send and Flash it has no effect unless it is slower than
  their own speed.
- **Keyer keys** cannot be Esc, Tab, Enter or Ctrl+C, which control the drills.

### Noise

The level compares the hiss with the tone, from 25% to 200%. At 100% both are
equally loud. Changing it plays a short sample.

The tone gets quieter as the noise rises, so that the two together stay within
your volume. Your answers count the same with noise as without.

### Time to answer

Without a limit, a prompt waits for you, and a character you had to work out counts
the same as one you knew at once. Set a time from 5 seconds down to 1 to count only
quick answers. The time runs from the end of the Morse, and it applies to the
Characters material of Listen.

| what happens | what it does |
|---|---|
| the time runs out, or you press Tab | counts as a wrong answer, then you see and hear the character again |
| you pause with Esc and go on with Enter | another prompt comes, and the first counts for nothing |

The row shows how fast you usually answer, to help you choose. Your course stays the
same with a limit and without one. For a time between the steps, start with a flag
such as `morse -answer-time 2.5s`.

### Your callsigns

My calls uses your callsign and your contacts'. Phrases uses yours. Press
Enter on the Callsigns row to edit them:

| key | what it does |
|---|---|
| Tab | switch between your callsign and your contacts |
| Esc | check both, save and return |

Put one contact on each line, or separate them with spaces or commas.

<details>
<summary><b>What the editor accepts</b></summary>

- Letters, digits and `/`, with at least one letter and one digit, up to 16
  characters. Each `/` stands between two other characters.
- Up to 100 contacts, none listed twice and none the same as your own
  callsign.

</details>

### Resetting progress

The Reset progress row at the bottom of the settings resets one skill or all
of them, after you confirm. On the Listen, Flash and Send rows, left and right
choose the whole skill or a single material.

A reset deletes the answers too, so the [progress pages](#progress) lose them.

### Update check

When morse starts, it asks GitHub for the newest release, at most once a day.
The menu shows a line when there is a newer one, and
[installing it](#update-or-remove) is up to you. With no network, the check
fails quietly and the trainer works as usual.

<details>
<summary><b>What the update check sends and keeps</b></summary>

- **Sends:** a request to `api.github.com` with the version you run, through
  your proxy if you set `HTTPS_PROXY`. morse sends nothing else and downloads
  nothing.
- **Keeps:** the time of the last answer and the version it named, in
  [`morse.db`](#your-files).
- **After a failed check,** morse asks again at the next start.

</details>

## Accessibility

### Screen reader

morse can write plain lines for your screen reader in place of its screens. Start
it with `morse -screen-reader`. To keep it that way, press O for the settings, go
down to Screen reader and press Right. After that, `morse` alone starts in this
mode. It also does while the environment variable `ACCESSIBLE` is set.

You can practice Listen, where you hear Morse and type it, and Send, where you hear
a character or a word and key it. Every material works, and so do free keying, the
settings and your progress. Read and Flash teach by sight, so this mode leaves them
out.

On the menu, Up and Down choose Listen or Send, Left and Right change the material,
and Enter starts. Press Question mark to hear the keys of the screen you are on, and
Period to hear the last line again. While you type an answer, both count as part of
it. In the settings, Enter plays a sample of the sound you are changing.

Morse and speech take turns. When morse has said something in a drill, it waits for
you: press Enter to go on, or start keying in Send. In Listen, silence after your
answer means that it was right, and the next prompt plays by itself. Tab plays the
Morse again, before your answer and after a mistake. With a
[time to answer](#time-to-answer), Tab before your answer gives up. After Enter or Tab, the Morse
waits a moment, so that your screen reader can name the key first.

The lines were tested with Orca in GNOME Terminal. No other screen reader has been
tried. If you use one, please [say how it works](https://github.com/sss7526/morse/issues).

### Colors

Choose the colors on the Colors row of the [settings](#settings). While it is
selected, a line under the list shows a sample.

| choice | flag | for you if |
|---|---|---|
| standard | `-colors standard` | you see all colors, or your system's color filter already helps |
| protanopia and deuteranopia | `-colors red-green` | red and green look alike to you (red-green color blindness) |
| tritanopia | `-colors blue-yellow` | blue and yellow are hard to tell from other colors (blue-yellow color blindness) |
| terminal default | `-colors terminal` | you want the colors of your terminal's theme; some themes make them faint |

- morse picks dark or light versions to suit your terminal's background.
- Words, bars and underlines say everything the colors say. To turn color off,
  start morse with the environment variable `NO_COLOR` set to 1.
- The colors for color blindness were chosen with a simulator. If you are color
  blind, please [report](https://github.com/sss7526/morse/issues) how they work
  for you.

### Larger text

Your terminal sets the size of the text, in most with Ctrl and + (Cmd and + on a
Mac). morse fits itself to the window:

| window | what you get |
|---|---|
| 80 by 24 or more | everything |
| down to 40 by 12, which is 80 by 24 at twice the text size | every drill and setting, more tightly laid out; the progress pages show a short summary |
| smaller | a note of the size morse needs; a running drill pauses |

The terminal's cursor sits on the selected row, so a screen magnifier that
follows the cursor shows it.

## Your files

morse keeps your settings and progress in one file, `morse.db`, in this folder:

| system | folder |
|---|---|
| Linux | `~/.config/morse`, or `$XDG_CONFIG_HOME/morse` if you set `XDG_CONFIG_HOME` |
| macOS | `~/Library/Application Support/morse` |
| Windows | `%AppData%\morse` |

**It stays on your computer.** It holds:

- your settings and callsigns
- your levels, and what the Send drills learned of your keying
- every answer: what morse sent, what you answered, when, whether it was right,
  and how long a right answer to a single character took

It is a SQLite database.

### Back up and restore

**To back up,** quit morse, then copy `morse.db`. If morse crashed, start and
quit it once first, since the newest answers may still be in a second file
beside it.

**To restore:**

1. Quit morse.
2. Delete `morse.db-wal` and `morse.db-shm` if they are there.
3. Replace `morse.db` with your copy.

### Before you upgrade

> [!IMPORTANT]
> Copy `morse.db` before you upgrade if you may want to go back. Until version
> 1, a new version can refuse the file an older one wrote, and the reverse.

When morse cannot read your file, it says why and names `morse reset all`. That
command starts over, settings included, and keeps the old file as
`morse.db.bak`.

### More than one learner

`morse -data PATH` uses the file at PATH, with settings and progress of its
own, so a second learner on the same account can have one.

<details>
<summary><b>Running two at once, and settings morse cannot use</b></summary>

- **One trainer at a time.** morse locks `morse.db` while it runs. A second
  morse on the same file, or `morse reset`, refuses until you quit the first.
  `morse play` works beside it.
- **The lock** ends when morse exits, even after a crash. If morse cannot take
  it, as on a `.lock` file another user owns, it runs without it and says so.
- **Settings morse cannot use.** morse names the setting at start and runs on
  the default settings, your saved callsigns and your screen reader setting. The
  next setting you change saves them.

</details>

## Commands

| command | what it does |
|---|---|
| `morse` | open the trainer |
| `morse -screen-reader` | open the trainer [for a screen reader](#screen-reader) |
| `morse play "CQ CQ DE"` | play text at your saved speed and tone; write prosigns as `<AR>` |
| `morse reset send` | clear a skill's courses: `listen`, `read`, `flash` or `send` |
| `morse reset listen:groups` | clear one material's course |
| `morse reset all` | clear every course |
| `morse keytest` | show the key events your terminal sends |
| `morse -log morse.log` | open the trainer and [log what it does](#is-it-me-or-morse) |
| `morse version` | print the version |

- **Flags** change a setting for one run without saving it, as in
  `morse -wpm 25`. `morse train -h` and `morse play -h` list them.
- **`morse reset`** asks before it clears anything, and keeps your settings.
  With nothing named, it clears every course, as `all` does.

<details>
<summary><b>Material names for <code>morse reset</code></b></summary>

| skill | materials |
|---|---|
| `listen`, `send` | `characters`, `groups`, `prosigns`, `words`, `callsigns`, `mycalls`, `qcodes`, `abbreviations`, `phrases` |
| `flash` | `characters`, `groups`, `prosigns`, `words`, `callsigns` |
| `read` | `characters` |

</details>

## Troubleshooting

### The straight key or iambic paddle acts like a tap paddle

Your terminal does not report key releases. Use one marked ✅ under
[Terminals for iambic and straight keys](#terminals-for-iambic-and-straight-keys).

### The sound stops mid-session

This happens when the sound server restarts, for example. Listen, and Send on a
paddle, end on the summary, which names the error. Free keying on a paddle goes
back to the menu, which names it too. Read, Flash and the straight key carry on
without sound.

morse tries every two seconds to bring the sound back. Once **No audio** is gone
from the menu, start another session. On macOS and Windows, restart morse if
the line stays.

### Is it me or morse?

When an iambic paddle sends the wrong letter, a log shows why.

1. Run `morse -log morse.log` and drill **Send · Characters** on the paddle.
2. Press Esc twice to end the session, then quit.
3. In `morse.log`, find the `summary` lines at the end of the session.

```
msg=summary char=U asked=9 right=4 sent="F 3, R 2" keyer=0 delay=2 hands=3
```

This learner was asked for U nine times and sent it four times. The last three
numbers count the causes of the misses:

| cause | what went wrong | what to do |
|---|---|---|
| `hands` | a paddle went down or up too soon or too late | practice, or a slower Send speed |
| `delay` | the timing fit what you heard, and the sound came late | use a wired headset or speaker, or a slower Send speed |
| `keyer` | morse chose a dit or dah at the wrong moment | [report it](https://github.com/sss7526/morse/blob/main/SUPPORT.md) |

The time a key press takes to reach morse counts under `hands`, since nothing
reports it.

**Check the paddle too.** Some USB paddles report their keys in coarse steps,
which shifts each press and release and can spoil a letter you keyed well. After
some 25 letters, the log ends the session with a line such as:

```
msg=paddle step=50 gaps=128
```

| `step` | meaning |
|---|---|
| `0` | morse found no coarse steps |
| `20` or more | the paddle rounds its times to steps of about that many milliseconds |

A step near the length of a dit, 60 ms at 20 WPM, makes `hands` and `delay`
unreliable. Practice at a slower Send speed, in iambic A, or with another paddle
or USB adapter.

<details>
<summary><b>The times behind each letter</b></summary>

Every letter keyed has a line with its times, in milliseconds from the moment
you heard its first dit or dah. In free keying it is a `msg=char` line
and names no cause, since morse asked for nothing.

```
msg=answer n=4 right=false text=U answer=F pattern=..-. starts="0 120 240 480" dit_down=-20 dit_up=230 dah_down=160 dah_up=330 iambic_a=U cause=delay
```

(shortened)

| part | meaning |
|---|---|
| `starts` | when morse chose each dit and dah, from the first |
| `dit_down`, `dit_up` | when the dit paddle first went down, and when you let it go |
| `dah_down`, `dah_up` | the same for the dah paddle |
| `iambic_a` or `iambic_b` | what the same presses send in the other iambic mode |

At 20 WPM in iambic B, U goes wrong in three ways:

| you sent | why |
|---|---|
| R | the dah paddle went down before the second dit started |
| V | the dah paddle went down after the dah was due |
| F | you let go of the dit paddle after the dah had started |

</details>

### Something else

[SUPPORT.md](https://github.com/sss7526/morse/blob/main/SUPPORT.md) says where to
ask a question or report a problem.

## License

[MIT](LICENSE). The word list comes from Hermit Dave's
[FrequencyWords](https://github.com/hermitdave/FrequencyWords) under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
