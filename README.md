# morse

A Morse code trainer for the terminal, built on the Koch method. It drills
listening, reading and sending one character at a time. For sending, the
keyboard serves as a straight key or a paddle. Each platform gets one Go binary built
with `CGO_ENABLED=0`; the Linux binaries are statically linked.

## Install

Building needs Go 1.27.5 or later.

```
make install    # installs morse to GOBIN, or GOPATH/bin when GOBIN is unset
make dist       # writes binaries for Linux, macOS and Windows on amd64 and arm64 to dist/
```

On Linux, `morse` plays sound through PulseAudio, or through PipeWire with
pipewire-pulse. The Windows and macOS binaries build, but have not run on real
hardware.

## Drills

`morse` opens the menu.

| key | drill | the learner |
|---|---|---|
| L | Listen | hears a character and presses its key |
| R | Read | sees a character's pattern (`-.-`) and presses its key |
| F | Flash | watches a lamp key a character and presses its key |
| S | Send | sees a character and keys it in Morse |

O opens the settings and Q quits.

Each course starts with K and M and adds the next character, in LCWO's order,
when accuracy over the last 50 answers reaches 90%. Listen, Read and Send keep
separate courses, and Flash shares Read's. A drill introduces each new
character before asking for it. Progress saves after every answer.

During a drill, Esc pauses; Enter then resumes and Esc ends the session on its
results screen. Tab replays the prompt in Listen, Read and Flash. After a
wrong answer the drill shows the correct character, and Listen plays its code
and then the code of the key pressed. After every Send answer the drill draws
the character's code above what was keyed, on one time scale, and after a
wrong one it plays the code.

## Keying

| keyer | default keys | how it keys |
|---|---|---|
| straight key | Space | The key sounds while held. A press of two dits or more is a dah. |
| iambic A, iambic B | `[` dit, `]` dah | Holding a paddle repeats its element, holding both alternates them, and a tap during an element is sent next. Releasing both paddles during an element ends the sequence after it in mode A, and adds one element of the other kind in mode B. |
| tap paddle | `[` dit, `]` dah | Each press queues one element. |

The paddle keyers send at the character speed. In the send drill, a silence of
three dits ends a character.

The straight key decoder follows the learner's dit length as it changes, and
the send course saves it after each answer, so the next session starts from
the learner's own speed. Resetting send progress clears it.

The straight key and the iambic keyers need key release events. Terminals that
support the kitty keyboard protocol send them: kitty, foot, Ghostty, WezTerm,
Alacritty and iTerm2. GNOME Terminal, Terminator, Tilix, Konsole and macOS
Terminal.app do not, and there the send drill uses the tap paddle. `morse
keytest` prints each key event the terminal sends, with its time.

## Settings

The settings screen changes a setting with left and right and saves it at
once.

| setting | default |
|---|---|
| Character speed | 20 WPM |
| Farnsworth speed | off |
| Tone | 600 Hz |
| Volume | 40% |
| Answers per session | 50 |
| Pause after correct | 0.5 s |
| Keyer | straight key |
| Straight key, Dit paddle, Dah paddle | Space, `[`, `]` |

A binding row takes the next key pressed after Enter. Esc, Tab, Enter and
Ctrl+C control the drills and cannot be bound. The screen also resets the
progress of one course, or of all of them, after confirmation.

`settings.json` and `progress.json` live in a `morse` folder under the user
config directory:

| platform | folder |
|---|---|
| Linux | `$XDG_CONFIG_HOME/morse`, or `~/.config/morse` when `XDG_CONFIG_HOME` is unset |
| macOS | `~/Library/Application Support/morse` |
| Windows | `%AppData%\morse`, usually `C:\Users\NAME\AppData\Roaming\morse` |

The flags of `morse train` and `morse play` override the saved settings for
one run without changing the file. `-settings` and `-progress` name other
files.

## Commands

```
morse [train] [flags]      run the trainer; morse train -h lists the flags
morse play [flags] TEXT    play TEXT in Morse; <AR> writes a prosign
morse reset [-y] [MODE...] clear the progress of listen, read, flash, send or all
morse keytest              print the key events the terminal sends
morse version              print the version
```

## Development

`make ci` runs formatting, tests, lint for Linux, macOS and Windows, the build,
a check that no binary uses cgo and that the Linux binaries link statically,
and govulncheck. `make help` lists every target. `PLAN.md` holds the design,
the measurements behind it and the milestones.

The project has no license yet.
