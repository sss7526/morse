# Colors for dark and light terminals

Status: built, waiting for the run by hand.

**Goal:** every text reads at 4.5:1 or better, the contrast WCAG 2 asks for, on common
dark and light terminals.

**Today:** one set of colors serves every terminal. The lowest contrast of each on six
common dark backgrounds and four light ones:

| color | used for | dark | light |
|---|---|---|---|
| purple | titles, the cursor | 3.1 | 4.1 |
| green | right answers | 5.6 | 2.2 |
| red | wrong answers | 4.2 | 3.0 |
| gray | hints, key help | 3.1 | 4.0 |

## The two sets

| color | dark | lowest | in 256 colors | light | lowest | in 256 colors |
|---|---|---|---|---|---|---|
| purple | `#A78BFA` | 5.2 | 5.2 | `#6639BA` | 6.5 | 4.9 |
| green | `#3FB950` | 5.6 | 5.3 | `#116329` | 6.5 | 7.0 |
| red | `#FF7B72` | 5.6 | 6.0 | `#A40E26` | 6.9 | 6.6 |
| gray | `#9198A1` | 4.9 | 4.7 | `#59636E` | 5.4 | 5.4 |

Dark backgrounds: black, `#0D1117`, Ubuntu's `#300A24`, Catppuccin's `#1E1E2E`,
Dracula's `#282A36`, Solarized's `#002B36`. Light: white, `#EFF1F5`, `#FDF6E3`,
`#FBF1C7`.

## Decisions

**D1. The terminal's answer picks the set.** Bubble Tea asks for the background, and
the callsign editor already uses it. A terminal that gives no answer gets the dark set.

**D2. No setting.** A background between the two, or a terminal with 16 colors, whose
palette the user picks, can still fall short. A setting waits until someone reports it.

**D3. The lamp keeps its colors on both.** It has a ground of its own. Its unlit shade
uses today's gray, so that gray gets a name of its own, and lit and dark stay as far
apart as they are.

**D4. The shapes stay.** Underlines, bars and labels already carry what green and red
say, for the color blind and under `NO_COLOR`.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: two sets

- `styles.go`: a `palette` with the four colors, `darkPalette` and `lightPalette`, and
  `usePalette`, which builds the styles from one. The package's style variables keep
  their names, so the 19 files that use them stay as they are.
- `colorShade`, `#6E7681`, for the unlit lamp.
- The menu asks for the background each time it opens, and `App.Update` picks the set.
  Bubble Tea passes on no later change.
- The callsign editor draws its fields in the set's colors and stops asking by itself.
  The library's own colors fall short on white.
- The log records `background=dark`, `light` or `unknown`.
- Tests: every color of a set reaches 4.5:1 on its backgrounds, in true color and in
  256; the answer changes a drawn screen; no answer leaves the dark set; the lamp draws
  the same on both.

### Step 2: documents

- New recordings of the menu, the settings and the progress pages.
- `PLAN.md`: the rule under Frontend. The contrast part of Accessibility leaves the
  list.
- A review and its fixes, then this file goes.

## Run by hand

1. The menu, a wrong answer in each skill and the progress pages in GNOME Terminal, on
   a dark profile and a light one.
2. The same in kitty.
3. Flash on the light profile: the lamp looks as it does on the dark one.
