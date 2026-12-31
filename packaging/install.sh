#!/bin/sh
# Installs morse for the current user, or updates it:
#   curl -fsSL https://github.com/sss7526/morse/releases/latest/download/install.sh | sh
# To remove it, add "-s -- --uninstall" after sh. Progress and settings stay.
set -eu

repo=https://github.com/sss7526/morse
id=io.github.sss7526.morse
bin=$HOME/.local/bin
data=${XDG_DATA_HOME:-$HOME/.local/share}
app=$HOME/Applications/Morse.app

# Calling main on the last line keeps a download that was cut off from running
# in part.
main() {
	if [ -n "${SUDO_USER:-}" ]; then fail "run this without sudo: it installs for your user"; fi
	if [ "${1:-}" = --uninstall ]; then
		uninstall
		return
	fi
	[ $# = 0 ] || fail "unknown option $1"
	platform
	if packaged; then fail "the morse-trainer package is installed; update it with your package manager, or remove it first"; fi

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp" "$bin/morse.new"' EXIT
	trap 'exit 1' HUP INT TERM
	# The archive and its checksum come from one release, even when another is
	# published in between. MORSE_RELEASE names another place, for the tests.
	from=${MORSE_RELEASE:-}
	if [ -z "$from" ]; then
		tag=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$repo/releases/latest")
		from=$repo/releases/download/${tag##*/}
	fi
	name=morse_${os}_$arch
	curl -fsSL -o "$tmp/$name.tar.gz" "$from/$name.tar.gz"
	curl -fsSL -o "$tmp/checksums.txt" "$from/checksums.txt"
	want=$(awk -v f="$name.tar.gz" '$2 == f { print $1 }' "$tmp/checksums.txt")
	if [ -z "$want" ] || [ "$(checksum "$tmp/$name.tar.gz")" != "$want" ]; then
		fail "the download does not match its checksum; nothing changed"
	fi
	tar -xzf "$tmp/$name.tar.gz" -C "$tmp"

	# The new program runs from its own folder, since some systems let nothing
	# run from the temporary one.
	mkdir -p "$bin"
	cp "$tmp/$name/morse" "$bin/morse.new"
	chmod 755 "$bin/morse.new"
	new=$("$bin/morse.new" version) || fail "the new version does not run on this computer; nothing changed"
	old=$("$bin/morse" version 2>/dev/null) || old=
	"install_$os" "$tmp/$name/desktop"
	mv -f "$bin/morse.new" "$bin/morse"

	if [ -z "$old" ]; then
		printf 'Installed %s.\n' "$new"
	elif [ "$old" = "$new" ]; then
		printf 'Installed %s again.\n' "$new"
	else
		printf 'Updated %s to %s.\n' "$old" "${new#morse }"
	fi
	other=$(command -v morse || :)
	if [ -n "$other" ] && [ "$other" != "$bin/morse" ]; then
		printf 'There is another morse at %s. Remove it, so that it does not run in place of this one.\n' "$other"
	fi
	add_to_path
}

fail() {
	printf 'morse: %s\n' "$*" >&2
	exit 1
}

uninstall() {
	rm -f "$bin/morse" "$data/applications/$id.desktop" "$data"/icons/hicolor/*/apps/"$id".*
	rm -rf "$app"
	printf 'Removed morse. Your progress and settings are still there.\n'
}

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

# packaged reports whether a package manager holds morse. The menu entry this
# script writes would hide the package's.
packaged() {
	{ dpkg-query -W -f '${Status}' morse-trainer 2>/dev/null | grep -q 'ok installed'; } ||
		rpm -q morse-trainer >/dev/null 2>&1 ||
		pacman -Q morse-trainer >/dev/null 2>&1
}

checksum() {
	if command -v sha256sum >/dev/null; then sha256sum "$1"; else shasum -a 256 "$1"; fi | cut -d ' ' -f 1
}

install_linux() {
	for icon in "$1"/icons/hicolor/*/apps/*; do
		put "$icon" "$data/icons/hicolor/${icon#*/hicolor/}"
	done
	# The desktop may start without ~/.local/bin on its PATH.
	sed "s|^Exec=morse|Exec=\"$bin/morse\"|" "$1/$id.desktop" >"$tmp/desktop"
	put "$tmp/desktop" "$data/applications/$id.desktop"
	update-desktop-database "$data/applications" 2>/dev/null || :
	gtk-update-icon-cache -q -t -f "$data/icons/hicolor" 2>/dev/null || :
}

# put copies a file into place in one step, so that a stopped install leaves
# the old one whole.
put() {
	mkdir -p "$(dirname "$2")"
	cp "$1" "$2.new"
	chmod 644 "$2.new"
	mv -f "$2.new" "$2"
}

install_macos() {
	mkdir -p "$(dirname "$app")"
	rm -rf "$app.new"
	cp -R "$1/Morse.app" "$app.new"
	rm -rf "$app"
	mv "$app.new" "$app"
}

add_to_path() {
	case :$PATH: in *":$bin:"*) return ;; esac
	line='export PATH="$HOME/.local/bin:$PATH" # morse'
	case ${SHELL##*/} in
	zsh) rc=${ZDOTDIR:-$HOME}/.zshrc ;;
	bash) rc=$(bash_startup) ;;
	fish)
		rc=${XDG_CONFIG_HOME:-$HOME/.config}/fish/conf.d/morse.fish
		line='fish_add_path ~/.local/bin # morse'
		;;
	*)
		printf 'Add %s to your PATH to run morse by name.\n' "$bin"
		return
		;;
	esac
	if ! grep -qsxF "$line" "$rc"; then
		mkdir -p "$(dirname "$rc")"
		printf '\n%s\n' "$line" >>"$rc"
	fi
	printf 'Open a new terminal to run morse by name.\n'
}

# bash_startup names the file bash reads in a new terminal. On macOS that is
# the first of three that exists, so a new .bash_profile would hide the others.
bash_startup() {
	if [ "$os" = linux ]; then
		printf '%s\n' "$HOME/.bashrc"
		return
	fi
	for f in .bash_profile .bash_login .profile; do
		if [ -e "$HOME/$f" ]; then
			printf '%s\n' "$HOME/$f"
			return
		fi
	done
	printf '%s\n' "$HOME/.bash_profile"
}

main "$@"
