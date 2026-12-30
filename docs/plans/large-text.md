# Large text and small windows

Status: draft. First of two accessibility plans;
[screen-reader.md](screen-reader.md) follows it.

**Goal:** a learner who doubles the terminal's font size can still practice, change every
setting and quit.

**Today:** the terminal sets the font size, and a larger font leaves fewer columns and
rows. WCAG 2 asks that text can grow to 200%, which turns 80 by 24 into 40 by 12. morse
centers each screen and the terminal cuts off what does not fit:

| screen | columns | rows | in a smaller window |
|---|---|---|---|
| menu | 72 | 15 | at 60 columns the last key's name is cut; at 40 by 12 the speed and all key help are gone |
| settings | 54 | 24 | the rows at the end and the key help are cut |
| callsign editor | 49 | 20 | |
| resets | 65 | 11 | |
| drill | 55, and 78 with a full grid | 19 | |
| results | 51, more with several columns | 9 and up | |
| activity | 68 | 23 | |
| course list | 78 | 23 | |
| trend, characters | 80 | 23 | |

morse also hides the terminal's cursor and leaves it wherever drawing stopped. A screen
magnifier that follows the cursor then shows the wrong part of the screen.

| step | adds | checked by |
|---|---|---|
| 1 | the window's size on every screen, and help that wraps | `tui` tests |
| 2 | menu, settings, resets, callsigns and results in 40 by 12 | `tui` tests |
| 3 | drills in 40 by 12, with a smaller lamp | `tui` tests |
| 4 | a notice on the progress pages in a window too small for them | `tui` tests |
| 5 | the cursor on the selected row | `tui` tests, the magnifier |
| 6 | the documents, a review and its fixes | `make ci`, the run by hand |

## Decisions

**D1. The terminal sets the text size.** Every terminal has a font setting, and a program
inside it cannot change the font. morse adapts to the window that results.

**D2. 40 by 12 is the smallest window morse supports**, 80 by 24 at twice the text size.
Below it, a screen names the size it needs and the size the window has. Keys still work
there, and a drill pauses.

**D3. Two layouts.** A window of 80 by 24 or more gets today's screens unchanged. A
smaller one gets the compact layout. One threshold keeps the number of screens to test at
two for each.

**D4. The progress pages keep needing 80 by 24.** They are charts and tables that use every
column. In a smaller window they show the notice from D2 and the course's level and score
in words.

**D5. Bubble Tea and Bubbles supply the parts.** Bubble Tea reports the size in
`WindowSizeMsg` and places the cursor through `View.Cursor`. Bubbles' `viewport` scrolls a
list and keeps the selected line on screen with `EnsureVisible`. Its `help` shortens a long
line with an ellipsis, which would hide keys, so morse wraps the line instead. Nothing in
the libraries chooses a layout by size.

**D6. The lamp shrinks with the window.** The flash rule in WCAG 2.3.1 allows any rate while
the lamp covers under 2.8% of the screen. The lamp's 36 cells cover 1.9% of 80 by 24 and
7.5% of 40 by 12. The compact lamp is 6 by 2, 12 cells, which is 2.5% of 40 by 12.

## Steps

Each step is one commit. Before each, run `make fmt` and `make ci`.

### Step 1: the size

- `Config` gets `width` and `height`, which `App.Update` sets on a `WindowSizeMsg`, and
  `compact()`, true when either is known and under 80 or 24.
- `App.Update` passes the size on to the screen after it notes it, so the drill can pause.
- `helpLine` takes the width and wraps between entries, never inside one.
- `App.View` shows the notice of D2 under 40 by 12.
- Tests: the size reaches each screen; help at 40 columns loses no entry; the notice names
  both sizes; a window with no size yet draws the full layout.

### Step 2: menu, settings, resets, callsigns and results

- **Menu:** the title, a line for each skill with its key, name, material and level as
  `27/41`, then the description of the selected row, then any notice, then the help. The
  speed line and the keyer lines go.
- **Settings and resets:** the list sits in a `viewport` as tall as the space left, with
  the selected row always in it. Below it the selected row shows its full value, since the
  longest value and label need 54 columns.
- **Callsigns:** the contacts field takes the height left.
- **Results:** the bars go, and the characters flow as `K 9/10` in as many columns as fit,
  weakest first, in a `viewport`.
- Tests: each screen, with every row selected in turn, fits 40 by 12, 60 by 20 and 80 by 24;
  the selected row is always in view; the full layout is the same as before at 80 by 24.

### Step 3: drills

- `panelWidth`, `panelHeight` and `panelInner` become the full layout's values of a
  `layout` that the drill asks for.
- The compact panel has no border and no padding: 40 columns and nine lines, the height the
  panel's text already keeps to.
- The header shortens to `Listen 27/41   12/50   83%`.
- The grid of characters goes. It shows no key the learner lacks, and the wrong answer
  names the key pressed.
- `lamp` takes its size from the layout.
- `bars` and `strip` already narrow to the width they are given.
- Tests: every phase of every skill and material fits 40 by 12, with the longest item of
  each; the lamp covers under 2.8% of any window from 40 by 12 up; a resize during a drill
  changes the layout and keeps the prompt; a window under 40 by 12 pauses the drill.

### Step 4: the progress pages

- Under 80 by 24 each page shows its title, the notice and, for a course, its level and the
  score of its last 50 answers.
- Tests: each page at 40 by 12 and at 79 by 24.

### Step 5: the cursor

- The `screen` interface's `view` returns its text and where the cursor goes, or nowhere.
  `App.View` adds the offset that centering makes and sets `View.Cursor`.
- The menu, settings, resets and course list put it on the `>` of the selected row.
- The callsign editor's fields give their own through `Cursor()`, with the virtual cursor
  off.
- Drills, free keying and the results hide it, since nothing there moves by row.
- The cursor is a steady block, so it adds no blinking.
- Tests: the cursor's cell holds `>` on every row of each list, in both layouts; the drill
  has no cursor.

### Step 6: documents

- `README.md`: larger text in the terminal, the smallest window, and what the progress pages
  need.
- `PLAN.md`, under Frontend: the two layouts, the smallest window and the lamp's two sizes.
- A review and its fixes, then this file goes.

## Checks with tools

| tool | checks |
|---|---|
| `go test` | that no screen passes its window |
| `tmux` at 40 by 12, 60 by 20 and 80 by 24 | the real program, on the database `docs/demo` writes |
| GNOME's magnifier, with its caret tracking on | that it follows the selected row |

## Run by hand

1. GNOME Terminal at twice the font size: a session in each skill, a changed setting, a new
   contact.
2. The same in kitty, with the font size changed during a drill.
3. The magnifier at 2x on the menu and the settings.

## Open questions

- Whether learners who enlarge text want the grid of characters back, with a key that shows
  it.
- Whether the progress pages need a compact form of their own.
