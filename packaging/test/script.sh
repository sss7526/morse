#!/bin/sh
# Tests packaging/install.sh on Linux or macOS:
#   sh packaging/test/script.sh OLD NEW
# OLD and NEW are folders that each hold the files of one release, as
# make installers writes them. Everything goes to a temporary home folder.
set -eu

script=$(cd "$(dirname "$0")/.." && pwd)/install.sh
old=$(cd "$1" && pwd)
new=$(cd "$2" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# The space catches a path that the script or the menu entry leaves unquoted.
HOME="$work/a home"
mkdir "$HOME"
export HOME SHELL=/bin/bash
unset XDG_DATA_HOME XDG_CONFIG_HOME ZDOTDIR SUDO_USER
bin=$HOME/.local/bin
# A copy of morse that the computer has must not reach the tests.
PATH=/usr/bin:/bin:/usr/sbin:/sbin

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	[ ! -f "$work/out" ] || sed 's/^/  | /' "$work/out" >&2
	exit 1
}

# run runs the script on a release and keeps what it prints.
run() {
	release=$1
	shift
	MORSE_RELEASE="file://$release" sh "$script" "$@" >"$work/out" 2>&1
}

# says fails unless the last run printed a line that starts with $1.
says() { grep -q "^$1" "$work/out" || fail "wanted the output to say: $1"; }

# state lists every file under the home folder with its hash.
state() { (cd "$HOME" && find . -type f -exec cksum {} + | sort); }

# refuses fails unless the command stops with an error and changes no file.
refuses() {
	before=$(state)
	if "$@"; then fail "wanted an error from: $*"; fi
	[ "$before" = "$(state)" ] || fail "files changed after: $*"
}

passed() { printf 'ok: %s\n' "$*"; }

version() { "$bin/morse" version; }

case $(uname -s) in
Darwin) os=macos rc=.bash_profile icon=Applications/Morse.app/Contents/Resources/morse.icns ;;
*) os=linux rc=.bashrc icon=.local/share/icons/hicolor/256x256/apps/io.github.sss7526.morse.png ;;
esac

run "$old" || fail "the first install"
says "Installed morse v"
says "Open a new terminal"
was=$(version)
[ -s "$HOME/$icon" ] || fail "no icon at $icon"
if [ $os = linux ]; then
	grep -qxF "Exec=\"$bin/morse\" -hold" "$HOME/.local/share/applications/io.github.sss7526.morse.desktop" ||
		fail "the menu entry does not start the installed program"
else
	plutil -lint "$HOME/Applications/Morse.app/Contents/Info.plist" >/dev/null || fail "Info.plist"
	[ -x "$HOME/Applications/Morse.app/Contents/MacOS/Morse" ] || fail "the app does not run"
fi
[ -z "$(find "$HOME" -name '*.new')" ] || fail "a temporary file stayed"
[ "$(sh -c '. "$1"; command -v morse' _ "$HOME/$rc")" = "$bin/morse" ] || fail "$rc does not put morse on the PATH"
passed "install"

before=$(state)
run "$old" || fail "the same version again"
says "Installed $was again"
[ "$before" = "$(state)" ] || fail "a second install changed a file"
passed "the same version again"

run "$new" || fail "the update"
now=$(version)
[ "$was" != "$now" ] || fail "both releases are $now"
says "Updated $was to ${now#morse }"
[ "$(grep -c '# morse$' "$HOME/$rc")" = 1 ] || fail "$rc has more than one line for morse"
passed "an update"

run "$old" || fail "an older version"
says "Updated $now to ${was#morse }"
[ "$(version)" = "$was" ] || fail "the older version is not there"
passed "an older version"

cp -R "$new" "$work/damaged"
for f in "$work"/damaged/morse_*.tar.gz; do printf x >>"$f"; done
refuses run "$work/damaged"
says "morse: the download does not match its checksum"
rm "$work"/damaged/morse_*.tar.gz
refuses run "$work/damaged"
passed "a damaged or missing archive"

# A download cut off anywhere but in the last line runs nothing.
sed '$d' "$script" >"$work/cut.sh"
before=$(state)
MORSE_RELEASE="file://$new" sh "$work/cut.sh"
[ "$before" = "$(state)" ] || fail "a script that was cut off changed a file"
passed "a script that was cut off"

export SUDO_USER=learner
refuses run "$new"
unset SUDO_USER
says "morse: run this without sudo"
refuses run "$new" --wrong
says "morse: unknown option --wrong"
passed "sudo and unknown options"

mkdir "$work/other"
cp "$bin/morse" "$work/other/morse"
(PATH=$work/other:$PATH && run "$old") || fail "with another morse"
says "Another morse at $work/other/morse runs first"
[ -f "$work/other/morse" ] || fail "the other morse is gone"
(PATH=$bin:$PATH && run "$old") || fail "with morse on the PATH"
[ "$(wc -l <"$work/out" | tr -d ' ')" = 1 ] || fail "wanted one line"
passed "another morse, and the folder already on the PATH"

(SHELL=/bin/zsh && run "$old") || fail "with zsh"
grep -q 'local/bin' "$HOME/.zshrc" || fail "no line in .zshrc"
(SHELL=/usr/bin/fish && run "$old") || fail "with fish"
grep -q '^fish_add_path' "$HOME/.config/fish/conf.d/morse.fish" || fail "no file for fish"
(SHELL=/bin/tcsh && run "$old") || fail "with another shell"
says "Add $bin to your PATH"
if [ $os = macos ]; then
	mv "$HOME/.bash_profile" "$HOME/.profile"
	run "$old" || fail "with .profile"
	[ ! -e "$HOME/.bash_profile" ] || fail "a new .bash_profile hides .profile"
fi
passed "each shell's startup file"

mkdir -p "$HOME/.config/morse" "$HOME/Library/Application Support/morse"
echo progress | tee "$HOME/.config/morse/morse.db" >"$HOME/Library/Application Support/morse/morse.db"
run "$new" --uninstall || fail "the uninstall"
left=$(cd "$HOME" && find . \( -name morse -o -name 'Morse.app' -o -name 'io.github*' \) ! -type d)
[ -z "$left" ] || fail "still there: $left"
[ ! -d "$HOME/Applications/Morse.app" ] || fail "Morse.app is still there"
[ -s "$HOME/.config/morse/morse.db" ] && [ -s "$HOME/Library/Application Support/morse/morse.db" ] || fail "the progress is gone"
run "$new" --uninstall || fail "a second uninstall"
passed "uninstall keeps the progress"
