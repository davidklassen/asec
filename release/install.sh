#!/bin/sh
# Installs asec from its GitHub release:
#
#   curl -fsSL https://github.com/davidklassen/asec/releases/latest/download/install.sh | sh

set -eu

fail() {
	echo "install.sh: $*" >&2
	exit 1
}

# The whole script is read before main runs, so a cut download runs nothing.
main() {
	os=$(uname -s)
	arch=$(uname -m)
	case $os/$arch in
	Darwin/arm64) platform=darwin-arm64 ;;
	Darwin/x86_64) platform=darwin-amd64 ;;
	Linux/x86_64) platform=linux-amd64 ;;
	Linux/aarch64 | Linux/arm64) platform=linux-arm64 ;;
	*) fail "asec has no build for $os $arch; it runs on macOS and Linux, on amd64 and arm64" ;;
	esac
	url=https://github.com/davidklassen/asec/releases/latest/download
	dir=$HOME/.local/bin
	archive=asec-$platform.tar.gz

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	# dash runs the EXIT trap on exit, not on a signal.
	trap 'exit 1' HUP INT TERM
	curl -fsSL -o "$tmp/$archive" "$url/$archive" || fail "cannot download $url/$archive"

	tar -xzf "$tmp/$archive" -C "$tmp" asec
	mkdir -p "$dir"
	# A move in one directory replaces a running asec without a gap.
	cp "$tmp/asec" "$dir/.asec.new"
	chmod 755 "$dir/.asec.new"
	mv -f "$dir/.asec.new" "$dir/asec"
	echo "installed $dir/asec"
	"$dir/asec" version || fail "$dir/asec does not run"

	case :$PATH: in
	*:"$dir":*) ;;
	*) printf '%s is not in PATH; add it with:\nexport PATH="%s:$PATH"\n' "$dir" "$dir" ;;
	esac
}

main
