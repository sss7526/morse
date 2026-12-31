#!/bin/sh
# Runs the installer tests in containers of the systems that morse installs on:
#   sh packaging/test/containers.sh OLD NEW
# OLD and NEW are folders below the current one, as make installers writes them.
# The containers run at the same time, and their output follows in order.
set -eu

old=$1
new=$2
logs=$(mktemp -d)
trap 'rm -rf "$logs"' EXIT

# start runs one test in one image, after a command that gets what the test needs.
start() {
	(
		if docker run --rm -v "$PWD:/morse:ro" -w /morse "$2" \
			sh -c "{ $3; } >/tmp/setup 2>&1 || { cat /tmp/setup; exit 1; }; sh packaging/test/$1.sh $old $new"; then
			echo "passed"
		else
			echo "FAILED"
		fi
	) >"$logs/$1 on ${2%%:*}" 2>&1 &
}

start script ubuntu:24.04 "apt-get update && apt-get install -y curl"
start script alpine:latest "apk add curl"
start script fedora:latest true
start package ubuntu:24.04 "apt-get update && apt-get install -y curl"
start package debian:stable-slim "apt-get update && apt-get install -y curl"
start package fedora:latest true
start package archlinux:latest true
wait

status=0
for log in "$logs"/*; do
	printf '\n== %s ==\n' "${log##*/}"
	cat "$log"
	[ "$(tail -n 1 "$log")" = passed ] || status=1
done
exit $status
