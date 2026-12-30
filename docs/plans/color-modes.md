# Color modes

Status: draft. First of three accessibility plans; [large-text.md](large-text.md)
and [screen-reader.md](screen-reader.md) follow it.

**Goal:** a color-blind learner picks colors in which right, wrong, headings and hints
stay apart at a glance.

**Today:** one dark set and one light set serve everyone. Words, bars and underlines
carry every meaning too, so nobody misses an answer, but the colors add nothing for some
learners. DaltonLens 0.1.5 simulates each kind of color blindness at full strength. The
figures are CIEDE2000 differences, where about 2 is the least an eye sees side by side:

| set | seen with | right and wrong | headings and hints |
|---|---|---|---|
| dark | full color vision | 67 | 16 |
| dark | protanopia, red-green | 16 | 22 |
| dark | deuteranopia, red-green | **5** | 20 |
| dark | tritanopia, blue-yellow | 52 | **3** |
| light | full color vision | 62 | 16 |
| light | protanopia | 14 | 23 |
| light | deuteranopia | **6** | 21 |
| light | tritanopia | 46 | **4** |

| step | adds | checked by |
|---|---|---|
| 1 | the setting, its flag and the four modes | `store`, `cmd/morse` and `tui` tests |
| 2 | a sample of the colors on the settings screen | `tui` tests |
| 3 | the documents, a review and its fixes | `make ci`, the simulator, the run by hand |

## The modes

| mode | flag value | for |
|---|---|---|
| Standard | `standard` | full color vision, or a system color filter |
| Red-green | `red-green` | protanopia and deuteranopia |
| Blue-yellow | `blue-yellow` | tritanopia |
| Terminal | `terminal` | the terminal's own 16 colors, so its theme decides |

| mode | background | heading | right | wrong | hint |
|---|---|---|---|---|---|
| Red-green | dark | `#FFFFAF` | `#5FAFFF` | `#FF5F00` | `#9198A1` |
| Red-green | light | `#5F005F` | `#005FD7` | `#875F00` | `#59636E` |
| Blue-yellow | dark | `#FFFF5F` | `#00D7FF` | `#FF5F87` | `#9198A1` |
| Blue-yellow | light | `#8700AF` | `#005F5F` | `#D70000` | `#59636E` |
| Terminal | either | color 5 | color 2 | color 1 | the terminal's text color |

The new headings, rights and wrongs come from the 256-color set, so true color and 256
colors show the same thing. The hints keep today's grays.

| mode | background | seen with | right and wrong | headings and hints |
|---|---|---|---|---|
| Red-green | dark | protanopia | 61 | 37 |
| Red-green | dark | deuteranopia | 64 | 38 |
| Red-green | light | protanopia | 64 | 26 |
| Red-green | light | deuteranopia | 67 | 18 |
| Blue-yellow | dark | tritanopia | 72 | 26 |
| Blue-yellow | light | tritanopia | 56 | 27 |

The lowest contrast of any new color on the backgrounds in `styles_test.go` is 4.67, for
the red-green wrong on Dracula's gray. WCAG 2 asks for 4.5.

## Decisions

**D1. The learner picks the mode.** Windows and macOS have color filters, and KDE has a
correction effect. A filter shifts the whole screen, and a terminal program has no
standard way to learn that one is on. A learner whose filter works stays on Standard.
Xbox Accessibility Guideline 103 asks for presets or a free choice of colors.

**D2. Presets, and no color picker.** A picker needs a contrast check for every choice.
Terminal mode covers a learner who wants colors of their own: the terminal's theme
sets them.

**D3. The background still picks dark or light** within a mode, by the terminal's answer.
Terminal mode has one set, since the theme already suits its background.

**D4. Hints in Terminal mode take the plain text color.** Bright black, the usual gray,
nearly vanishes on some themes.

**D5. `NO_COLOR` wins over every mode.** `colorprofile` strips the color as it writes, so
no code changes.

**D6. The lamp keeps its colors in every mode.** Lit and dark differ in lightness and in
glyph, and its color carries no meaning.

**D7. Each new pair stays apart on a 16-color terminal.** `colorprofile` maps right, wrong
and heading of each new set to three different colors. That ruled out `#FFD75F` as the
dark blue-yellow heading, which maps to the same red as wrong.

**D8. Charm offers no color-blind palettes.** Lip Gloss gives dark and light choice,
contrast helpers and conversion between color depths. The sets above are morse's own.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: the setting and the modes

- `internal/store/settings.go`:
  - `type Colors string`, the constants `StandardColors`, `RedGreenColors`,
    `BlueYellowColors` and `TerminalColors`, the list `ColorModes` in that order, and
    `ParseColors`, which calls `enum.Parse`.
  - `Settings.Colors`, `StandardColors` by default, checked in `Validate`, and saved as
    `colors` through `fields`. A database without the row reads the default.
- `cmd/morse/settings.go`: the training flag `-colors`, whose text lists the modes with
  `enum.Series`.
- `internal/tui/styles.go`:
  - `palettes`, a map from each mode to its dark and light `palette`. `darkPalette` and
    `lightPalette` become its Standard entry.
  - `usePalette` stays. `choosePalette(mode store.Colors, dark bool)` calls it.
    `followBackground` goes.
- `internal/tui/config.go`: `carry` copies `Colors`. `Config.useColors` calls
  `choosePalette` with the mode and `c.background`; `unknown` counts as dark. `change`
  calls it when the mode changed.
- `internal/tui/tui.go`: `New` calls `useColors`, so the first screen has the mode. On a
  `BackgroundColorMsg` the app notes the background, then calls `useColors`.
- `internal/tui/keytest.go`: the key test reads no settings and keeps Standard.
- `internal/tui/log.go`: `settingValues` records `colors`.
- `internal/tui/settings.go`: a `Colors` row after `Pause after correct`, with `stepColors`
  going round the modes as `stepKeyer` does. The screen then fills 24 rows, the most an 80
  by 24 terminal shows.
- Tests:
  - `store`: the default, a saved mode read back, and an unknown mode refused with the
    names of the modes.
  - `cmd/morse`: `-colors` applies for the run and leaves the saved setting alone.
  - `tui`: the contrast test runs over every mode but Terminal, in true color and in 256
    colors; right, wrong and heading of each such set convert to three different colors
    out of 16; the row changes a drawn screen at once; a new background keeps the mode; the
    settings screen fits 24 rows.

### Step 2: a sample

- While the `Colors` row is selected and no notice shows, the status lines read
  `heading  right  wrong  hint`, each word in its own style, with `wrong` underlined.
- Tests: the sample shows on that row alone, changes with the mode, and gives way to a
  notice.

### Step 3: documents

- `README.md`: a `Colors` row in the settings table, and a short section that says which
  mode suits whom, that a system filter goes with Standard, and that `NO_COLOR` turns color
  off.
- `PLAN.md`, under Frontend: the modes, the scores a new color must reach (20 or more
  between right and wrong, and 15 or more between headings and hints, for the learners a
  mode serves) and DaltonLens as the tool that measures them.
- A new recording of the settings screen.
- A review and its fixes, then this file goes.

## Checks with tools

| tool | checks |
|---|---|
| `go test` | contrast, 16-color separation, the size of the screen |
| DaltonLens (`pip install daltonlens`) on the colors | the two tables of differences above |
| DaltonLens on VHS screenshots | the menu, a right and a wrong answer in each skill, the results and the progress pages, in each mode, as each kind of color blindness shows them |

The Python tools run outside the repository and stay out of `make ci`.

## Run by hand

1. In GNOME Terminal on a dark profile and a light one: step through the modes on the
   settings row and watch the sample.
2. A right and a wrong answer in each skill, in Red-green and Blue-yellow.
3. Terminal mode under two themes.
4. `NO_COLOR=1 morse`, in any mode, shows no color.

A simulation shows which colors collide. Only a color-blind learner can say whether a mode
helps, so the README asks for reports.
