# morse

A Morse code trainer for the terminal, built on the Koch method. It drills
copying by ear, reading code, and sending with your keyboard as a straight key
or a paddle. Copying by ear and sending use single characters, groups of five,
the prosigns, common English words, made-up amateur radio callsigns, your own
callsign and your contacts', or the Q-codes and abbreviations of an on-air
contact.

## How it teaches

The Koch method plays every character at full speed from the first lesson, so
you learn each one as a single sound at the speed you will hear on the air.
You start with two characters, K and M. When you answer 90% of your last 50
correctly, the next character joins, always in the same order.
Characters you miss or answer slowly come up more often. Listen, Read, Flash
and Send each keep their own progress, and every other material keeps its
own apart from single characters.

## Install

morse runs on Linux, macOS and Windows. It is tested on Linux. The macOS and
Windows versions build, but have not been tried on real hardware yet. On
Linux, sound plays through PulseAudio, or through PipeWire with its PulseAudio
support (pipewire-pulse), which most desktop distributions run.

### Download

The releases page, <https://github.com/sss7526/morse/releases>, has morse
ready to run. Download the file for your computer:

| computer | file name ends in |
|---|---|
| Linux on a PC | `linux_amd64.tar.gz` |
| Linux on ARM, such as a Raspberry Pi with a 64-bit OS | `linux_arm64.tar.gz` |
| Mac with Apple silicon (M1 or later) | `macos_arm64.tar.gz` |
| Mac with an Intel processor | `macos_amd64.tar.gz` |
| Windows on a PC | `windows_amd64.zip` |
| Windows on ARM | `windows_arm64.zip` |

On Linux and macOS, unpack it and move `morse` to a folder on your PATH. From
the folder you downloaded it to:

```
tar xzf morse_*.tar.gz
sudo mkdir -p /usr/local/bin
sudo mv morse_*/morse /usr/local/bin/
```

If macOS refuses to open morse because it cannot check it for malicious
software, clear the download flag:

```
xattr -d com.apple.quarantine /usr/local/bin/morse
```

On Windows, unpack the zip, open the unpacked folder in Windows Terminal, and
run `.\morse.exe`.

`checksums.txt` on the releases page lists the SHA-256 hash of each file. On
Linux, `sha256sum -c checksums.txt --ignore-missing` checks the downloads in
the same folder. With the GitHub CLI, `gh attestation verify FILE --repo
sss7526/morse` confirms that a file came from this repository's release build.

### Build with Go

You need Go 1.27.5 or later, from <https://go.dev/dl/>.

With Go alone:

```
go install github.com/sss7526/morse/cmd/morse@latest
```

Or from a clone, with git and make:

```
git clone https://github.com/sss7526/morse.git
cd morse
make install
```

Both put `morse` in Go's bin folder: `~/go/bin` on Linux and macOS,
`%USERPROFILE%\go\bin` on Windows, or the folder named by `GOBIN` if you set
it. If your shell answers `morse: command not found`, add the folder to your
PATH, and add the same line to `~/.bashrc` or `~/.zshrc` to keep it:

```
export PATH="$PATH:$(go env GOPATH)/bin"
```

## Drills

Run `morse` to open the menu, then press a letter to start a drill:

| key | drill | you |
|---|---|---|
| L | Listen | hear a character, a group of five, a prosign, a word, a callsign, a Q-code or an abbreviation, and type it |
| R | Read | see its dot-dash pattern and type the character |
| F | Flash | watch a lamp blink a character or a group of five, and type it |
| S | Send | see a character, a group of five, a prosign, a word, a callsign, a Q-code or an abbreviation, and key it in Morse |

O opens the settings, and Q quits. Ctrl+C quits from anywhere.

Each menu row shows its drill's material, the kind of prompt it plays. Left
and right change the material on the highlighted row: Listen and Send offer
Characters, one at a time, Groups of five, Prosigns, Words, Callsigns, My calls
(the callsigns you enter in the settings), Q-codes, or Abbreviations. Flash
offers Characters or Groups, and Read offers Characters. morse remembers your
choice.

Each material in Listen, Read, Flash and Send keeps its own course, since
copying, reading a pattern, reading a lamp and sending are separate skills,
and copying a stream of groups is harder than copying one character at a time.
Character and group courses start at K and M, the prosigns course at AR and SK
(see [Prosigns](#prosigns)), the words, callsigns, Q-codes and abbreviations
courses start further in (see [Words](#words), [Callsigns](#callsigns) and
[Q-codes and abbreviations](#q-codes-and-abbreviations)), and My calls has no
levels (see [Your callsigns](#your-callsigns)). Answers in one course never
count toward another. The progress line under each menu row shows the course
of the material it plays: its level, its newest characters and, in
parentheses, your score over your last answers at that level, which the 90%
rule reads. A course with no answers yet shows `(not started)`.

A drill introduces each new character before asking for it: Listen plays it
three times, Read and Flash show its pattern, and Send shows the pattern and
plays it once. A course of any other material skips the introduction of a
character you have already answered as a single character in the same
skill.

During a drill:

- Esc pauses. Enter or Space resumes, and Esc again ends the session.
- Tab replays the prompt in Listen and Flash.
- A wrong answer shows the right character. Listen then plays the right code
  and the code of the key you pressed, so you hear both.

Each session ends on a summary: your accuracy, your mean response time, a bar
for each character, and any character you unlocked. A groups session shows
how many groups you copied or keyed without an error in place of the response
time, and a session of words, callsigns, My calls, Q-codes or abbreviations
counts its prompts and how many you got right.
Progress saves after every answer, so you can quit at any time.

If the sound stops during a session, as when the sound server restarts,
Listen and Send on a paddle (the tap paddle included) end on the summary,
which names the error, within a few seconds or at your next key press. The
menu then shows that there is no audio until you restart morse. Read, Flash
and Send on the straight key carry on without sound.

### Prosigns

A prosign is two or three letters sent as one character: their dots and
dashes run together with the short gap inside a letter, and no letter gap
between them. AR sounds as `.-.-.`, A (`.-`) and R (`.-.`) with nothing
between. Books print a prosign's letters under a bar, and plain text writes
them in angle brackets, as `<AR>`; on the air, only the missing gap marks one.
morse shows a prosign as its letters, with its meaning beside it.

Choose Prosigns on the Listen or Send row to drill these eleven:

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

The prosigns course is open from the start. It begins with AR and SK and adds
the next prosign in the table each time you answer 90% of your last 50
correctly.

In Listen, type the prosign's letters: `S` `K` answers SK, with no Enter.
Backspace corrects, Tab replays the prosign and clears your letters, and Esc
pauses and drops them. A key with a Morse code that continues no prosign's
name ends the answer at once. It counts as wrong, unless it comes first and
sends the prosign's code: `+` for AR, `&` for AS, `=` for BT or `(` for KN.
After letters that spell no prosign, such as `SQ`, Listen plays only the
prosign again, since the letters have no code of their own. In Send, key the
prosign as one character with no letter gap; a gap after the A of AR ends the
character there, and it reads as A.

The result of a prosign stays up until you press Enter, so you can read its
meaning. The `=` at level 17 of the character course sends BT, and its
introduction and result show `=  BT, new section` the same way.

### Groups

Choose Groups on the Listen row to hear five characters at a time, with the
character gaps your Farnsworth setting gives. Type them as you hear them; the
answer stops at five characters, and Backspace corrects. When the group has
finished, Enter or Space checks your copy. Each character counts as one answer
toward the 90% that unlocks the next character in the groups course, so ten
groups make 50 answers.

The groups course starts at K and M however far your single characters have
come, so groups also grow one character at a time. Tab replays a group and
keeps what you typed. Esc pauses and clears it, and resuming plays the group
again.

The check lines your copy up with what was sent, so a character you miss
counts against that character alone. Copying `KMSU` for `KMRSU` scores R
missed and the other four right. The screen then shows what was sent above
what you typed, with each wrong character underlined, and a group with a
mistake plays again.

Choose Groups on the Flash row to watch the lamp key five characters in one
stream, with the character gaps your Farnsworth setting gives. Type them as
in Listen; Tab flashes the group again. A group with a mistake stays on
screen for as long as it took to flash, plus 0.4 s and your pause after a
correct answer. Flash groups keep a course of their own, which the Reset
flash progress row and `morse reset flash:groups` clear.

### Words

Choose Words on the Listen row to hear common English words, one at a time:
1,770 of the most frequent words in film and TV subtitles. The words course
uses the 26 letters alone, in the usual order, and starts with K M U R E S N
A, the first eight, which spell enough words to drill. H joins at level 22 of
the words course, so THE, THAT and HAVE wait until then. The Words choice opens
once your characters in the same skill reach level 8, where A joins, so a
words session never asks for a letter you have not met on its own.

Type the word as you hear it. The screen shows a cursor in place of a slot per
letter, so it does not give the word's length away. When the word has
finished, Enter or Space checks your copy. A word counts as one answer, right
only when you copy every letter, so the 90% bar runs over your last 50 words.
Each letter still counts toward its own accuracy, which picks the words: a
weak letter comes up in more of them. Tab, Esc and a missed word work as in
groups.

### Callsigns

Choose Callsigns on the Listen row to hear amateur radio callsigns, one at a
time. A callsign is a prefix, a digit and one to three letters, and now and
then ends in `/P` (portable) or `/M` (mobile). The prefixes are ones amateurs
use in 27 countries, among them the United States, Canada, the United Kingdom,
Germany, Japan and Australia. morse makes up callsigns in real formats; any
match with a station's callsign is coincidental.

The callsigns course uses the letters, the digits and `/`, in the usual order.
It starts at level 21, with the letters through G and the digit 5, the first
level that holds a digit and spells a prefix. The Callsigns choice opens once
your characters in the same skill reach level 24, where 5 joins. Copy a
callsign as you copy a word: the screen shows a cursor, a callsign counts as
one answer, right only when you copy every character, and each character
still counts toward its own accuracy, so a weak one comes up more often. Tab,
Esc and a miss work as in groups. The result stays up until you press Enter
for the next callsign, so you can check it letter by letter.

### Your callsigns

Enter your own callsign and the callsigns of stations you work often on the
Callsigns row of the settings (see [Settings](#settings)), then choose My
calls on the Listen or Send row to drill them. With two or more contacts,
your callsign comes up in about one prompt of every three, and your contacts
share the rest. Contacts that hold the characters you miss come up more
often.

My calls opens from the first day and has no levels: it neither unlocks
characters nor waits for them. Each character you have not answered before,
in My calls or as a single character in the same skill, comes in just before
the first callsign that uses it, the way a new Koch character comes in. A
callsign counts as one answer, right only when you copy or key every
character, and each character still counts toward its own accuracy within My
calls. The result stays up until you press Enter, as in Callsigns. The menu
row and the session summary show your callsigns and how many of your recent
My calls answers were right.

### Q-codes and abbreviations

Choose Q-codes or Abbreviations on the Listen or Send row to drill the
shorthand of an on-air contact: 20 Q-codes, such as QTH (location) and QRS
(send slower), and 47 abbreviations, such as TNX (thanks), FB (fine business)
and 73 (best regards). Each course uses only the characters its list holds, in
the usual order, except that a new character waits until an item can use it:
the abbreviations course brings in L after G, for GL, and Q after C, for CQ.
The Q-codes course starts at level 15, where Q joins it, and opens once your
characters in the same skill reach level 26, where Q joins them. The
abbreviations course starts at level 10, the first that spells ten
abbreviations, and opens once your characters reach level 10.

A Q-code or abbreviation counts as one answer, right only when you copy or key
every character, and each character still counts toward its own accuracy, so
a weak one comes up more often. A character that no Q-code or abbreviation at
your level holds, such as M before O brings OM, comes up alone. Listen holds
the meaning back until you answer. The result shows it beside what was sent,
as `sent  Q T H   location`, or under it when your answer runs long, and in
Listen stays up until you press Enter. Send shows the meaning under the
Q-code or abbreviation to key.

## Sending

The Send drill reads your keying from the keyboard. Choose a keyer in the
settings:

| keyer | default keys | how it keys |
|---|---|---|
| straight key | Space | The tone sounds while you hold the key. A press of two dits or more is a dah, and in a group, word or callsign the long presses are the dahs. |
| iambic A, iambic B | `[` dit, `]` dah | Hold a paddle to repeat its element, or squeeze both to alternate dits and dahs. A tap during an element is sent next. |
| tap paddle | `[` dit, `]` dah | Each press sends one element. |

- **Straight key:** morse learns your speed as you key and remembers it between
  sessions, so you can send slower than the speed you copy at.
- **Rhythm:** each keyer learns your rhythm from every answer whose dots and
  dashes match the prompt's, even one whose spacing ran two characters
  together: how long your dahs run, and how long you pause inside a character
  and between characters, after a dit and after a dah. A character ends once
  your pause runs past the pauses you leave inside a character, so the drill
  follows your spacing as it changes. In the Send characters drill a
  character also waits at least 3 of your dits, the standard gap between
  characters. Each keyer keeps its own rhythm.
- **Iambic:** when you release a squeeze, mode A finishes the element it is
  sending and stops, and mode B adds one more element of the other kind. The
  paddles send at the character speed.
- After each answer the drill draws the character's correct timing above what
  you keyed. For a straight key it also shows your speed, your dah to dit
  ratio, and each gap in dits. A wrong answer plays the correct code.

You can bind the keys to any others in the settings, the arrow keys included.

The learned speed and rhythm belong to you and serve every Send material.
Resetting all Send progress forgets them; resetting one Send material keeps
them.

### Sending more than one character

Choose Groups, Words, Callsigns, My calls, Q-codes or Abbreviations on the Send
row to key five characters, a word, a callsign, a Q-code or an abbreviation in
one go. The screen shows what to key, with a Q-code's or abbreviation's meaning
under it, and below that the dots and dashes you have keyed so far, with a
space wherever your spacing ends a character. Each mark rereads all you have
keyed against your own timing, so a dot, dash or space already shown can change
as your later marks arrive. Key at your own pace: when what you keyed reads as
what was shown, it ends on its own once your pause runs past the end of a
character. When it does not, press Enter to check it; a mark you are still
holding is left out.

The check lines your sending up with what was shown, as in Listen groups, and
marks a pattern that is no character with `#`. A miss plays what was shown and
spells out up to two wrong characters, each with its dots and dashes beside
the ones you keyed, such as `K -.-   keyed .-.`. For a straight key the screen
also shows the speed you keyed at, your dah to dit ratio, and your mean pause
inside and between characters, in dits. The result stays up until you press
Enter for the next one. Send words open once your Send characters reach level
8, Send abbreviations at level 10, Send callsigns at level 24, and Send Q-codes
at level 26.

### Terminals

The straight key and the iambic paddles need to know when you release a key.
Terminals that support the kitty keyboard protocol report it: kitty, foot,
Ghostty, WezTerm, Alacritty and iTerm2. GNOME Terminal, Terminator, Tilix,
Konsole and macOS Terminal.app do not, and in those the Send drill uses the tap
paddle. Run `morse keytest` to see what your terminal reports.

## Settings

Press O on the menu. Up and down choose a setting, and left and right change it
and save it at once.

| setting | default | |
|---|---|---|
| Character speed | 20 WPM | the speed of each character |
| Farnsworth speed | off | lengthens the gaps between characters in every material but single characters, and in `morse play` |
| Tone | 600 Hz | |
| Volume | 40% | |
| Answers per session | 50 | |
| Pause after correct | 0.5 s | the wait before the next prompt in drills that move on by themselves |
| Keyer | straight key | see [Sending](#sending) |
| Straight key, Dit paddle, Dah paddle | Space, `[`, `]` | press Enter, then the new key |
| Callsigns | none | your callsign and the callsigns of stations you work often, for My calls; press Enter to edit them |
| Check for updates | on | see below |

The Callsigns row opens an editor with two fields: your callsign, and your
contacts' callsigns, one per line, where spaces and commas also separate
them. Tab moves between the fields, and Esc checks both, saves them and
returns to the settings. A callsign holds letters, digits and `/`, at least
one letter and one digit, and at most 16 characters, with each `/` between
two other characters. morse writes it in capitals. The editor refuses a
contact listed twice or the same as your own callsign, and holds up to 100
contacts.

With Check for updates on, morse asks GitHub for its newest release when it
starts, and the menu shows a line when a newer one is out. After a check that
gets an answer, morse waits a day before it asks again; after one that fails,
it asks at the next start. The request goes to `api.github.com`, through your
proxy if you set `HTTPS_PROXY`, and carries the version you run; GitHub also
sees your IP address, as with any web request. morse sends nothing else and
downloads nothing. With no network the check fails quietly and the trainer
works as usual. The time of the last answer and the version it named live in
`update.json` in a `morse` folder under your user cache directory: `~/.cache`
on Linux, or `$XDG_CACHE_HOME` if you set it, `~/Library/Caches` on macOS, and
`%LocalAppData%` on Windows.

Esc, Tab, Enter and Ctrl+C control the drills and cannot be bound. The bottom
of the settings screen resets progress after you confirm: a skill's courses,
or all of them. On the Reset listen and Reset send progress rows, left and
right choose every course of the skill or only its characters, groups,
prosigns, words, callsigns, My calls, Q-codes or abbreviations. On the Reset
flash progress row they choose every course, the characters or the groups.

Your settings and progress are two files, `settings.json` and `progress.json`,
in a `morse` folder:

| system | folder |
|---|---|
| Linux | `~/.config/morse`, or `$XDG_CONFIG_HOME/morse` if you set `XDG_CONFIG_HOME` |
| macOS | `~/Library/Application Support/morse` |
| Windows | `%AppData%\morse`, usually `C:\Users\NAME\AppData\Roaming\morse` |

While the trainer runs it holds both files. A second trainer on the same
files exits with `morse: <file> is open in another morse`, and `morse reset`
exits with `morse reset: <file> is open in another morse; quit it first`.
Each hold is a lock on a `.lock` file beside the file it guards, which the
system frees when morse exits, even after a crash. When morse cannot take a
lock, as on a `.lock` file another user owns, it runs without it and says so:
the trainer on its menu, and `morse reset` on the terminal.

A setting `settings.json` holds that morse does not know, such as a misspelled
name, changes nothing. The trainer's menu names the first such setting at
start, as `<file>: unknown setting "updatecheck", ignored`, and so does
`morse play`. When the trainer stops before its menu, it prints these
warnings after the error.

Until version 1, a new version of morse can refuse the files an older one
wrote, and an older version can refuse a newer one's. When morse cannot read
your progress, it says why and names `morse reset all`, which starts over and
keeps the old file as `progress.json.bak`, or replaces the backup an earlier
reset left. To keep the choice of going back, copy both files before you
upgrade.

## Commands

```
morse                      open the trainer
morse play "CQ CQ DE"      play text in Morse at your saved speed and tone
morse reset send           clear the send courses; also listen, read, flash or all
morse reset listen:groups  clear one material's course; also listen:characters
morse keytest              show the key events your terminal sends
morse version              print the version
```

`morse play` writes prosigns as `<AR>`. `morse reset` asks before it clears
anything, and with nothing named it clears every course and keeps the old file
as `progress.json.bak`. A material is characters, groups, prosigns, words,
callsigns, mycalls, qcodes or abbreviations: `morse reset listen:words` clears
the words course alone. Read holds only characters, and flash only characters
and groups; `morse reset` refuses any other material for them. Flags change a
setting for one run without saving it: `morse train -h` and `morse play -h`
list them.

## License

[MIT](LICENSE). The word list comes from Hermit Dave's
[FrequencyWords](https://github.com/hermitdave/FrequencyWords) under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
