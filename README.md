# morse

A Morse code trainer for the terminal. It teaches by the Koch method: every
character plays at full speed from the first lesson, and a new character
joins once you know the ones you have.

![The menu: choosing a material for Listen, then opening a Listen session and returning](docs/menu.gif)

- **Four skills.** Copy by ear, read dot-dash patterns, read a flashing lamp,
  and send with your keyboard as a straight key or a paddle.
- **On-air material.** Single characters, groups of five, prosigns, common
  words, callsigns, your own callsign and your contacts', Q-codes,
  abbreviations and QSO phrases.
- **Practice aimed at your weak spots.** Characters you miss or answer slowly
  come up more often, and the Send drill learns your speed and rhythm.
- **Copying through noise.** Listen can play under a receiver's hiss, at the
  level you set.
- **Progress you can see.** Your practice day by day, each course's accuracy
  over time, and which characters you mix up.
- **A single executable.** Builds for Linux, macOS and Windows, with no
  runtime to install.

## Contents

- [Install](#install)
- [Getting started](#getting-started)
- [Materials](#materials)
- [Sending](#sending)
- [Progress](#progress)
- [Settings](#settings)
- [Your files](#your-files)
- [Commands](#commands)
- [Troubleshooting](#troubleshooting)
- [License](#license)

## Install

morse runs on Linux, macOS and Windows. The tests run on Linux; the macOS and
Windows builds compile, but nobody has tried them on real hardware yet.
On Linux, sound plays through PulseAudio, or through PipeWire with
pipewire-pulse, which most desktop distributions run.

### Download

Get the file for your computer from the
[releases page](https://github.com/sss7526/morse/releases):

| computer | file name ends in |
|---|---|
| Linux on a PC | `linux_amd64.tar.gz` |
| Linux on ARM, such as a Raspberry Pi with a 64-bit OS | `linux_arm64.tar.gz` |
| Mac with Apple silicon (M1 or later) | `macos_arm64.tar.gz` |
| Mac with an Intel processor | `macos_amd64.tar.gz` |
| Windows on a PC | `windows_amd64.zip` |
| Windows on ARM | `windows_arm64.zip` |

**Linux and macOS.** Unpack the file and move `morse` to a folder on your
PATH. From the folder you downloaded it to:

```sh
tar xzf morse_*.tar.gz
sudo mkdir -p /usr/local/bin
sudo mv morse_*/morse /usr/local/bin/
```

On a Mac, also clear the flag that macOS puts on downloads, or it refuses to
open morse:

```sh
xattr -d com.apple.quarantine /usr/local/bin/morse
```

**Windows.** Unpack the zip, open the unpacked folder in Windows Terminal, and
run `.\morse.exe`.

<details>
<summary>Verify a download</summary>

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

### Build from source

You need Go 1.27.5 or later, from [go.dev/dl](https://go.dev/dl/).

```sh
go install github.com/sss7526/morse/cmd/morse@latest
```

Or from a clone, with git and make:

```sh
git clone https://github.com/sss7526/morse.git
cd morse
make install
```

Both put `morse` in Go's bin folder: `~/go/bin` on Linux and macOS,
`%USERPROFILE%\go\bin` on Windows, or the folder `GOBIN` names if you set it.

## Getting started

Run `morse` in a terminal. The menu has one row per skill:

| key | skill | what you do |
|---|---|---|
| **L** | Listen | hear Morse and type what you heard |
| **R** | Read | see a dot-dash pattern and type its character |
| **F** | Flash | watch a lamp blink Morse and type what it sent |
| **S** | Send | see text and key it in Morse |

Press a row's letter to start it. Left and right change the row's
[material](#materials), and morse remembers your choice. The Send row also
offers [free keying](#free-keying), one press of left from Characters. **O**
opens the settings and **Q** quits; Ctrl+C quits from anywhere. Every screen
lists its keys along the bottom.

### How the course works

You start with two characters, K and M. The next character joins, always in
the same order, once you have both of these:

- 90% of your last 50 answers right.
- At least 8 of the last 10 answers to your newest character right. Until
  then, the drill asks for it about one time in five, or more.

Before a new character's first prompt, the drill introduces it: Listen plays
it three times, Read and Flash show its pattern, and Send shows the pattern
and plays it once.

Each skill keeps its own progress, and so does each material within a skill.
Copying a stream of groups is harder than copying one character at a time,
so groups start again at K and M. Progress saves after every answer, so you
can quit at any time.

The line under each menu row shows the course of that row's material:

```
level 12 of 41  … U R E S N A P T L W  (last 37: 89%)
```

It gives the level, the newest characters, and your score over your last
answers at this level, the ones the 90% rule counts. When only the newest
character holds the next one back, the line says so: `W: 6 of 8 needed`. A
course with no answers yet shows `(not started)`.

### During a drill

| key | what it does |
|---|---|
| Esc | pause; Esc again ends the session |
| Enter or Space | resume after a pause; check a typed group or word |
| Tab | replay the prompt in Listen and Flash |
| Space | in a typed phrase, a space; Enter alone checks the phrase |
| Backspace | correct what you typed |

A wrong answer shows the right one. Listen also plays both codes, the right
one and the one you pressed, so you hear the difference. Each session ends on
a summary of how you did, with a bar for each character and any character
you unlocked.

## Materials

A row's material sets what its drill plays. Some materials open only once
your Characters course in the same skill reaches a level, so they never ask
for a character you have not met.

| material | skills | opens at level | what you drill |
|---|---|---|---|
| Characters | Listen, Read, Flash, Send | start | one character at a time |
| Groups | Listen, Flash, Send | start | five characters at a time |
| Prosigns | Listen, Send | start | 11 procedural signals, such as AR and SK |
| My calls | Listen, Send | start | your own callsign and your contacts' |
| Words | Listen, Send | 8 | 1,770 common English words |
| Abbreviations | Listen, Send | 10 | 47 on-air abbreviations, such as TNX and 73 |
| Callsigns | Listen, Send | 24 | made-up amateur radio callsigns |
| Q-codes | Listen, Send | 26 | 20 Q-codes, such as QTH and QRS |
| Phrases | Listen, Send | 32 | lines of a contact (QSO), such as `UR RST 599 599` |

In groups, each character counts as one answer, so ten groups make 50 answers.
Words, callsigns, My calls, Q-codes and abbreviations count a whole item as
one answer, right only when you copy or key every character. A phrase counts
one answer for each of its words. Each character still keeps its own
accuracy, so items that hold your weak characters come up more often.

### Groups

Listen plays five characters with the gaps your Farnsworth setting gives.
Type them as you hear them, then press Enter or Space. Flash keys the same
kind of group on its lamp.

The check lines your copy up with what was sent, so a missed character counts
against that character alone: `KMSU` for `KMRSU` scores R missed and the
other four right. The screen shows what was sent above what you typed, with
each wrong character underlined, and a group with a mistake plays again.

### Prosigns

A prosign is two or three letters sent as one character, with no gap between
the letters. AR sounds as `.-.-.`: A (`.-`) and R (`.-.`) run together. Books
print a prosign's letters under a bar, and plain text writes them as `<AR>`.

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

The course starts with AR and SK and adds the next prosign in the table at
each level.

- **Listen:** type the prosign's letters, such as `S` `K` for SK, with no
  Enter. Typed first, a key that sends the prosign's code also counts: `+`
  for AR, `&` for AS, `=` for BT and `(` for KN.
- **Send:** key the prosign as one character. A gap after the A of AR ends
  the character there, and it reads as A.

The result stays up until you press Enter, so you can read the meaning.

### Words, callsigns, Q-codes and abbreviations

- **Words** are 1,770 of the most frequent words in film and TV subtitles,
  over the 26 letters. The course starts with K M U R E S N A, which spell
  enough words to drill. H joins at level 22, so THE, THAT and HAVE wait until
  then.
- **Callsigns** are a prefix, a digit and one to three letters, now and then
  ending in `/P` (portable) or `/M` (mobile), with prefixes from 27 countries.
  morse makes them up in real formats; any match with a real station is
  coincidental.
- **Q-codes and abbreviations** show their meaning beside the result, as
  `sent  Q T H   location`. Send shows the meaning under the item to key.

The screen shows a cursor while you type, with no slot per letter, so it does
not give the length away. In Listen, the result of a callsign, a Q-code or an
abbreviation stays up until you press Enter.

### My calls

Enter your own callsign and the callsigns of stations you work often on the
Callsigns row of the [settings](#settings), then choose My calls on the
Listen or Send row. With two or more contacts, your own callsign comes up in
about one prompt of every three.

My calls has no levels. It opens from the first day, and introduces each
character you have not met right before the first callsign that uses it.

### Phrases

Phrases plays the lines two stations send each other in a contact, such as
`GM OM TNX FER CALL`. The result shows what the line says, here "good
morning, old man, thanks for the call", and stays up until you press Enter.
"Old man" is a friendly name for any operator.

- **What changes.** The names, places, signal reports, power, antennas and
  weather come from lists. morse makes up the callsigns.
- **Your callsign.** Set it on the Callsigns row of the
  [settings](#settings), and the lines you would send carry it, as does a
  station's answer to you, once your Phrases course has reached all its
  characters. morse makes one up until then, and in a line with no room for a
  long callsign.
- **Typing in Listen.** Type spaces between words if you like; they do not
  count toward the score. Press Enter to check.
- **Keying in Send.** Send shows the phrase and what it says, and under them
  the characters morse has read so far, with a space where your pause was long
  enough to end a word. Extra spaces can show up until morse has learned your
  spacing. The gaps do not count toward the score.
- **Prosigns.** In Listen, type a prosign's letters as a word of their own,
  such as `TU 73 SK`. In Send, key them as one character.
- **Scoring.** Each word is one answer, so a phrase can finish a session a few
  answers past its length.

The course starts with 26 characters and ends with 42: the letters, the
digits, `/`, `?`, and the prosigns AR, SK, KN and BK.

## Sending

The Send drill reads your keyboard as a Morse key. It starts with the tap
paddle, which works in every terminal. Choose another keyer in the settings;
the others need [a terminal that reports key
releases](#terminals-for-iambic-and-straight-keys):

| keyer | default keys | how it keys |
|---|---|---|
| tap paddle | `[` dit, `]` dah | Each press sends one element. |
| straight key | Space | The tone sounds while you hold the key. A press of about 1.7 dits or more is a dah, and the limit moves with the length of the dahs you send. |
| iambic A, iambic B | `[` dit, `]` dah | Hold a paddle to repeat its element, or squeeze both to alternate dits and dahs. |

You can bind the keys to any others in the settings, the arrow keys included.
The two iambic modes differ when you release a squeeze: mode A finishes the
element it is sending and stops, and mode B adds one more element of the
other kind. The paddles send at your character speed.

**morse learns how you key.** Each keyer learns your rhythm from every answer
whose dots and dashes match the prompt's: how long you pause inside and
between characters. A character ends once your pause runs past your own
spacing, so the drill follows you as your keying changes. On the straight key,
morse also learns your speed and how long your dahs run, so you can send
slower than you copy.

Your rhythm and speed serve every Send material. Resetting all Send progress
forgets them; resetting one material keeps them.

After each answer, the drill draws the correct timing above what you keyed.
On the straight key it also shows your speed, your dah to dit ratio, and each
gap in dits.

### Sending a group, word, callsign or phrase

Groups, Words, Callsigns, My calls, Q-codes, Abbreviations and Phrases on the
Send row have you key a whole item in one go, at your own pace. As you key,
the screen shows your dots and dashes, with a space wherever your spacing ends
a character, and rereads them all against your timing as each mark arrives.
For a phrase it shows the characters they read as.

When what you keyed reads as the prompt, the item ends by itself; otherwise
press Enter to check it. A miss plays the prompt and spells out up to two
wrong characters beside what you keyed, such as `K -.-   keyed .-.`. A `#`
marks a pattern that is no character.

On the straight key, the result of a phrase you keyed right shows three gaps in
dits: inside characters, between characters and between words. Standard timing
is 1, 3 and 7.

### Free keying

Free keying gives you a key and no prompts. Choose it on the Send row with
left and right, press **S**, and send whatever you like. morse shows how it
reads to someone else.

| on screen | what it shows |
|---|---|
| the panel | the text you sent, with prosigns by name and `#` for a pattern that is no character |
| the line under it | the dots and dashes of the character you are keying, then what it reads as |
| the timing line | your speed, and your spacing beside the target, such as `letters 4.2 (3)` |

Tab clears the text, and Esc returns to the menu.

**It reads you by the standard.** The Send drills adapt to your spacing, and
free keying holds you to the usual one: a dash is three dots long, letters
stand three dots apart and words seven, or farther with a Farnsworth speed
set. If your letters stand too far apart, spaces appear between them, as
another operator would hear it.

On the straight key it follows your speed, so you can send as slowly as you
like. It starts from the speed the Send drills learned, or from your character
speed before they have, and finds yours once you have sent both a dot and a
dash. Until then your first letters can read wrong. The paddles send at your
character speed.

Free keying saves nothing. It does not change your levels, what the drills
learned of your keying, or your practice time.

### Terminals for iambic and straight keys

The tap paddle works in every terminal. The straight key and the iambic
paddles need a terminal that reports when you release a key:

| system | use one of these | tap paddle only |
|---|---|---|
| Linux | kitty, Ghostty, foot, Alacritty, WezTerm | GNOME Terminal, Terminator, Tilix, Konsole |
| macOS | iTerm2, kitty, Ghostty, Alacritty, WezTerm | the built-in Terminal app |
| Windows | Windows Terminal on Windows 11, up to date | versions before 1.25 |

- **WezTerm** needs `config.enable_kitty_keyboard = true` in its configuration
  file.
- **macOS** is tested in iTerm2. The others listed there support the kitty
  keyboard protocol, which carries the releases.

To check a terminal, run `morse keytest`, then press and release a key. It
says `key releases: reported` when every keyer works there. In a terminal that
does not report releases, Send uses the tap paddle whichever keyer you chose,
and the menu says so.

### Using a real paddle

morse reads a USB paddle as a keyboard, so the paddle has to type a key for each
side.

1. Plug it in and see what it sends. Some paddles type ordinary keys, some act
   as a mouse, and some send the Ctrl keys.
2. If it types ordinary keys, choose those as the dit and dah keys in the
   settings.
3. If it acts as a mouse or sends Ctrl, use a key remapping program to turn its
   two sides into `[` and `]`, the default dit and dah keys. On Linux,
   [input-remapper](https://github.com/sezanzeb/input-remapper) does this.
4. Open morse in a terminal from the table above and choose iambic A or
   iambic B in the settings. In other terminals the paddle works as a tap
   paddle.

## Progress

![The progress pages: practice by day, the courses, and one course's trend and characters](docs/progress.gif)

Press **P** on the menu. Left and right turn the page, and Enter on a course
opens it.

| page | what it shows |
|---|---|
| Activity | each day of the last 26 weeks, your totals for this week, last week and all time, and how many days in a row you practiced |
| Courses | each course you started: its level, your last 12 sessions as bars, your score on the menu, time and last practice |
| Trend | a course's accuracy over 10 days, weeks or months, against the 90% that unlocks a character; up and down switch between them |
| Characters | a course's characters over their last 100 answers, the weakest first, and what you answered instead |

- **Practice time** is the time from one answer to the next, at most a minute
  each. A break in the middle of a session adds one minute. Free keying has no
  answers, so it does not count.
- **Response** on these pages is your median time, so one long pause does not
  move it. The summary after a session shows the average. Only single
  characters and prosigns are timed.
- **Change** compares your last 100 answers to a character with the 100
  before. It stays empty until you have both, and while the difference is
  small enough to be chance.
- **Resetting a course** deletes its history from these pages too.

## Settings

![The settings screen: changing the character speed and the noise](docs/settings.gif)

Press **O** on the menu. Up and down choose a setting; left and right change
it and save it at once.

| setting | default | what it does |
|---|---|---|
| Character speed | 20 WPM | the speed of each character |
| Farnsworth speed | off | lengthens the gaps between characters, and between the words of a phrase, in every material but single characters, and in `morse play` |
| Tone | 600 Hz | |
| Volume | 40% | |
| Noise | off | a receiver's hiss under Listen sessions, see below |
| Answers per session | 50 | |
| Pause after correct | 0.5 s | the wait before the next prompt in drills that move on by themselves |
| Keyer | tap paddle | see [Sending](#sending) |
| Straight key, Dit paddle, Dah paddle | Space, `[`, `]` | press Enter, then the new key |
| Callsigns | none | your callsign and your contacts', for My calls, and your callsign for Phrases; press Enter to edit |
| Check for updates | on | see below |

**Noise.** The level compares the hiss with the tone, from 25% to 200% in
steps of 25%: at 100% both are equally loud. Changing it plays a short sample.
The tone gets quieter as the noise rises, so that the two together stay within
your volume. Your answers count the same with noise as without.

**Callsigns.** The editor has two fields: your callsign, and your contacts'
callsigns, one per line, where spaces and commas also separate them. Tab
switches fields, and Esc checks both, saves them and returns. A callsign
holds letters, digits and `/`, with at least one letter and one digit, at
most 16 characters, and each `/` between two other characters. The editor
holds up to 100 contacts, and refuses one listed twice or one that matches
your own callsign.

**Keys.** Esc, Tab, Enter and Ctrl+C control the drills, so the settings
refuse them as keyer keys.

**Resetting progress.** The Reset progress row at the bottom opens a screen
that resets a skill's courses, or all of them, after you confirm. On the
Listen, Flash and Send rows, left and right choose every course of the skill
or a single material. A reset deletes the answers too, so the
[progress pages](#progress) lose them.

**Update check.** With Check for updates on, morse asks GitHub for its newest
release when it starts, and the menu shows a line when a newer one is
available. After an answer, it waits a day before it asks again. With no
network, the check fails quietly and the trainer works as usual.

<details>
<summary>What the update check sends and keeps</summary>

The request goes to `api.github.com`, through your proxy if you set
`HTTPS_PROXY`, and carries the version you run. GitHub also sees your IP
address, as with any web request. morse sends nothing else and downloads
nothing. After a check that fails, it asks again at the next start.

morse keeps the time of the last answer and the version it named with your
settings, in [`morse.db`](#your-files).

</details>

## Your files

morse keeps your settings and progress in one file, `morse.db`, in a `morse`
folder:

| system | folder |
|---|---|
| Linux | `~/.config/morse`, or `$XDG_CONFIG_HOME/morse` if you set `XDG_CONFIG_HOME` |
| macOS | `~/Library/Application Support/morse` |
| Windows | `%AppData%\morse`, usually `C:\Users\NAME\AppData\Roaming\morse` |

- **One trainer at a time.** While morse runs, it locks `morse.db`. A second
  morse on the same file, or `morse reset`, refuses until you quit the first.
  `morse play` works beside it. The system frees the lock when morse exits,
  even after a crash. If morse cannot take the lock, as on a `.lock` file
  another user owns, it runs without it and says so.
- **What morse records.** `morse.db` holds your settings and callsigns, your
  levels, what the Send drills learned of your keying, and every answer: what
  morse sent, what you answered, when, whether it was right and, for a right
  answer to a single character, how long it took. It stays on your computer. It is a
  SQLite database, which other tools can read.
- **Copying your data.** Quit morse first, then copy `morse.db`. If morse
  crashed, start and quit it once before you copy, since the newest answers
  may still be in a second file beside it. To put a copy back, quit morse,
  delete `morse.db-wal` and `morse.db-shm` if they are there, and replace
  `morse.db`.
- **Settings morse cannot use.** morse says which one at start and runs on
  the default settings and your saved callsigns. The next setting you change
  saves them.
- **Another file.** `-data PATH` uses the file at PATH, with settings and
  progress of its own. A second learner on the same account can have one.
- **Upgrades.** Until version 1, a new version of morse can refuse the file
  an older one wrote, and the reverse. When morse cannot read your file, it
  says why and names `morse reset all`, which starts over, settings included,
  and keeps the old file as `morse.db.bak`. To keep the choice of going back,
  copy `morse.db` before you upgrade.

## Commands

```
morse                      open the trainer
morse play "CQ CQ DE"      play text in Morse at your saved speed and tone
morse reset send           clear the Send courses; also listen, read, flash or all
morse reset listen:groups  clear one material's course
morse keytest              show the key events your terminal sends
morse version              print the version
```

- `morse play` writes prosigns as `<AR>`.
- `morse reset` asks before it clears anything. With nothing named, it clears
  every course, keeps your settings and leaves a copy as `morse.db.bak`.
- The materials `morse reset` takes are `characters`, `groups`, `prosigns`,
  `words`, `callsigns`, `mycalls`, `qcodes`, `abbreviations` and `phrases`.
  Read holds only characters, and Flash only characters and groups.
- Flags change a setting for one run without saving it. `morse train -h` and
  `morse play -h` list them.

## Troubleshooting

**`morse: command not found` after a Go install.** Add Go's bin folder to
your PATH, and add the same line to `~/.bashrc` or `~/.zshrc` to keep it:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

**macOS refuses to open morse** because it cannot check it for malicious
software. Clear the download flag:

```sh
xattr -d com.apple.quarantine /usr/local/bin/morse
```

**The straight key or the paddles act like a tap paddle.** Your terminal does
not report key releases; see [Terminals for iambic and straight
keys](#terminals-for-iambic-and-straight-keys).

**The sound stops mid-session,** as when the sound server restarts. Listen,
and Send on a paddle, end on the summary, which names the error, within a few
seconds or at your next key press. The menu then shows that there is no audio
until you restart morse. Read, Flash and Send on the straight key carry on
without sound.

## License

[MIT](LICENSE). The word list comes from Hermit Dave's
[FrequencyWords](https://github.com/hermitdave/FrequencyWords) under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
