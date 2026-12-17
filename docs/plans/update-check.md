# Update check

Status: done. The trainer ran end to end in a pseudo-terminal: online,
offline, over a hung connection, and after an upgrade with the answer still
cached.

morse tells the learner when a newer release is out. It asks GitHub at most
once a day, when it starts, and a learner with no network sees no
difference: no delay, no error.

## Decisions

**U1. The source is GitHub's latest-release endpoint.** `GET
https://api.github.com/repos/sss7526/morse/releases/latest` returns the
newest release that is neither a draft nor a prerelease, and morse reads its
`tag_name`. The request sends `Accept: application/vnd.github+json`,
`X-GitHub-Api-Version: 2022-11-28` and `User-Agent: morse/VERSION`, since
GitHub refuses a request with no user agent. It sends no token. GitHub
allows 60 unauthenticated requests an hour from one address, and morse makes
at most one a day.

**U2. golang.org/x/mod/semver compares versions.** The Go command uses the
same package. A build whose version is not semver, such as `devel`, never
asks. A pseudo-version from `go install` at a commit sorts as a prerelease
of the next patch, so it counts as newer than the release it follows.

**U3. A state file holds the last answer for a day.** `update.json` in
`os.UserCacheDir()/morse` holds the time of the last successful check and
the version it found. At start morse asks only when that check is 24 hours
old or more, or dated in the future; otherwise it uses the version on file.
A failed request leaves the file alone, so the next start asks again. A
missing, unreadable or malformed file counts as no check, and with no cache
directory morse asks at every start.

**U4. The check never holds up the program.** It runs in a Bubble Tea
command, outside the update loop, under a 5-second timeout for the whole
request. Any failure gives no notice and no message: no network, a DNS
failure, the timeout, a status other than 200, a body past 1 MiB that cuts
the JSON short (the real body is about 15 KB), or a tag that is not semver.
Quitting does not wait for it.

**U5. The menu shows the notice.** Under the menu's footer:
`morse v0.3.0 is out: https://github.com/sss7526/morse/releases/latest`,
only while the setting is on and the version found is newer than the
running one.

**U6. A setting turns it off.** `update_check` in `settings.json`, on by
default, so a settings file from an earlier version loads with it on. A
"Check for updates" row on the settings screen turns it on and off with left
and right. Off hides the notice at once and stops the requests from the
next start. On asks at the next start.

**U7. No flag and no subcommand.** The setting is the one control.

**U9. A build's version sorts where the build belongs.** GoReleaser links
the tag, and a snapshot the next patch version's prerelease, such as
`v0.4.2-SNAPSHOT-abc1234` after `v0.4.1`. `make install` links a version
only at a tag on a clean tree; elsewhere it links none, and Go's stamp
from the repository names the build, such as
`v0.2.1-0.20261216185153-ab67019e5f99+dirty`, which sorts after
`v0.2.0`. `git describe` output such as `v0.2.0-48-gab67019` would read as
a prerelease of `v0.2.0` and sort before it, so a build from main would
announce the release it already contains.

**U8. The request carries nothing about the learner** beyond what any HTTPS
request shows GitHub: the address it comes from, and the version in the user
agent. The README says so and names the setting.

## Measured

- M1. The endpoint returned `v0.2.0`, neither draft nor prerelease, in a
  14,702-byte body on 2026-12-16.

## Steps

### 1. `internal/update`

`update.Checker{Version, URL, Client, Timeout, StatePath, Now}` with
`Newer() string`, `LatestURL`, `Interval = 24 * time.Hour` and
`DefaultStatePath()`. Tests against `httptest.Server`:

- `TestNewerFindsANewerRelease`: the server answers `v0.3.0` to `v0.2.0`;
  Newer returns it, writes the state, and the request carried the three
  headers.
- `TestNewerIgnoresOlderAndEqual`: `v0.2.0` and `v0.1.0` give "".
- `TestNewerSkipsADevelBuild`: version `devel` makes no request.
- `TestNewerCountsAPseudoVersion`: `v0.2.1-0.20261216183410-368dfe7ffc03`
  against `v0.2.0` gives "", against `v0.2.1` gives `v0.2.1`.
- `TestNewerUsesAFreshState`: a check an hour old makes no request and
  answers from the file; 24 hours old, and one dated tomorrow, ask again.
- `TestNewerFailuresGiveNoNotice`: a closed server, status 500, 403,
  malformed JSON, a tag that is not semver, a body over the limit, and a
  server slower than the timeout each give "" with no state written, or
  the version on file when it has one.
- `TestNewerWithoutState`: StatePath "" asks every time.
- `TestNewerIgnoresACorruptState`: a malformed file counts as no check.

### 2. The setting

`Settings.UpdateCheck` (`json:"update_check"`), true in `DefaultSettings`;
`carry` copies it; a "Check for updates" row after Callsigns, value on or
off, with the hint `Left and right turn it on or off. morse asks GitHub
when it starts.` Tests: an old settings file loads with it on; the row
toggles and saves; carry copies it; the settings screen still fits 24
lines.

### 3. The app

`Config.NewerRelease func() string` and `Config.Release string`. `App.Init`
batches a command that calls NewerRelease when the setting is on and the
function is set; the App stores the answer from its message in
`Config.Release`; the menu shows the notice. Tests: the notice appears; the
setting off makes no call and hides a notice already found; a nil
NewerRelease makes no command; the menu still fits 80 columns with the
notice.

### 4. Wiring and docs

`train` builds the Checker from `resolveVersion`, `LatestURL`,
`DefaultStatePath` and `time.Now`. README: the setting in the settings
table and a paragraph on the check, what it sends, and how to turn it off.
PLAN.md: the setting, the state file and `internal/update` in the layout.

## Done when

`make ci` passes, and by hand: a build linked as `v0.1.0` shows the notice
for the latest release; with `HTTPS_PROXY=http://127.0.0.1:9` the menu
opens at once with no notice; turning the setting off hides the notice;
a second start within the day makes no request.

## Do not

- Download or install anything: the notice links to the release page.
- Ask again within a day of a successful check, retry within a run, or
  ask from any subcommand but the trainer.
- Show an error, or delay the menu, when the check fails.
- Send a token, the learner's settings or progress, or any identifier
  beyond the version.
