#!/bin/sh
# Tests the Linux packages with the system's package manager, as root in a
# container that packaging/test/containers.sh starts:
#   sh packaging/test/package.sh OLD NEW
# OLD and NEW are folders that each hold the files of one release, as
# make installers writes them.
set -eu

old=$1
new=$2
case $(uname -m) in
x86_64) arch=amd64 ;;
aarch64) arch=arm64 ;;
esac
out=/tmp/out

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	[ ! -f $out ] || sed 's/^/  | /' $out >&2
	exit 1
}

# quietly runs a command and keeps what it prints for fail.
quietly() { "$@" >$out 2>&1; }

passed() { printf 'ok: %s\n' "$*"; }

if command -v apt-get >/dev/null; then
	ext=deb
	# Debian's own morse holds the same program.
	rival() { add morse; }
	add() { quietly apt-get install -y --no-install-recommends "$@"; }
	add_older() { add --allow-downgrades "$@"; }
	remove() { quietly apt-get remove -y morse-trainer; }
	owned() { dpkg -L morse-trainer; }
elif command -v dnf >/dev/null; then
	ext=rpm
	add() { quietly dnf install -y "$@"; }
	add_older() { add "$@"; }
	remove() { quietly dnf remove -y morse-trainer; }
	owned() { rpm -ql morse-trainer; }
else
	ext=pkg.tar.zst
	add() { quietly pacman -U --noconfirm "$@"; }
	add_older() { add "$@"; }
	remove() { quietly pacman -R --noconfirm morse-trainer; }
	owned() { pacman -Qlq morse-trainer; }
fi
was=./$old/morse_linux_$arch.$ext
now=./$new/morse_linux_$arch.$ext

mkdir -p "$HOME/.config/morse"
echo progress >"$HOME/.config/morse/morse.db"

if [ $ext = deb ]; then
	rival || fail "Debian's morse does not install"
	add "$was" || fail "install in place of Debian's morse"
	if dpkg -s morse 2>/dev/null | grep -q 'ok installed'; then fail "Debian's morse is still there"; fi
	remove || fail "remove"
	passed "install in place of Debian's morse"
elif [ $ext = rpm ]; then
	quietly dnf install -y bsd-games || fail "bsd-games does not install"
	if add "$was"; then fail "installed beside bsd-games"; fi
	grep -q 'conflicts with bsd-games' $out || fail "dnf names no conflict"
	quietly dnf remove -y bsd-games || fail "remove bsd-games"
	passed "a refusal beside bsd-games"
fi

add "$was" || fail "install"
v1=$(/usr/bin/morse version)
for f in applications/io.github.sss7526.morse.desktop \
	icons/hicolor/48x48/apps/io.github.sss7526.morse.png \
	icons/hicolor/256x256/apps/io.github.sss7526.morse.png \
	icons/hicolor/scalable/apps/io.github.sss7526.morse.svg; do
	[ -s /usr/share/$f ] || fail "no /usr/share/$f"
done
owned | grep -q '/morse-trainer/licenses/go/LICENSE$' || fail "the package holds no licenses"
passed "install"

add "$was" || fail "the same version again"
[ "$(/usr/bin/morse version)" = "$v1" ] || fail "the same version differs"
passed "the same version again"

add "$now" || fail "the update"
v2=$(/usr/bin/morse version)
[ "$v1" != "$v2" ] || fail "both releases are $v1"
passed "an update"

add_older "$was" || fail "an older version"
[ "$(/usr/bin/morse version)" = "$v1" ] || fail "the older version is not there"
passed "an older version"

if MORSE_RELEASE="file://$PWD/$new" sh packaging/install.sh >$out 2>&1; then
	fail "the script installed beside the package"
fi
grep -q 'the morse-trainer package is installed' $out || fail "the script does not name the package"
[ ! -e "$HOME/.local/bin/morse" ] || fail "the script left a program"
passed "the script stops beside the package"

remove || fail "remove"
left=$(find /usr -name morse -type f -o -name 'io.github.sss7526*' -o -name morse-trainer)
[ -z "$left" ] || fail "still there: $left"
[ -s "$HOME/.config/morse/morse.db" ] || fail "the progress is gone"
passed "removal keeps the progress"
