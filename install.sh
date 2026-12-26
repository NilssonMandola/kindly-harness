#!/bin/sh
# Installs kindly, or updates it, from the releases on GitHub:
#
#   curl -fsSL https://raw.githubusercontent.com/NilssonMandola/kindly-harness/main/install.sh | sh
#
# KINDLY_VERSION picks a version such as 0.1.0 instead of the latest. KINDLY_DIR is where kindly goes instead of
# ~/.local/bin. It needs no sudo, and changes nothing else.
set -eu

fail() {
	echo "kindly: $*" >&2
	exit 1
}

# Everything is in a function that the last line calls, so a download that breaks off runs nothing.
main() {
	releases=https://github.com/NilssonMandola/kindly-harness/releases
	dir=${KINDLY_DIR:-$HOME/.local/bin}

	case $(uname -s) in
	Darwin) os=darwin ;;
	Linux) os=linux ;;
	*) fail "this script is for macOS and Linux. For Windows, take the zip from $releases" ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "there is no build for $(uname -m). With Go: go install github.com/NilssonMandola/kindly-harness/cli/kindly@latest" ;;
	esac
	for tool in curl tar awk; do
		command -v "$tool" >/dev/null || fail "this script needs $tool"
	done

	version=${KINDLY_VERSION:-}
	if [ -z "$version" ]; then
		# the page of the latest release sends to the one of its tag
		version=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$releases/latest") || fail "could not reach $releases"
		version=${version##*/}
	fi
	version=${version#v}
	name=kindly-harness_${version}_${os}_${arch}

	temp=$(mktemp -d)
	trap 'rm -rf "$temp"' EXIT
	trap 'exit 1' INT TERM
	for file in "$name.tar.gz" checksums.txt; do
		curl -fsSL -o "$temp/$file" "$releases/download/v$version/$file" || fail "could not download $file of version $version"
	done

	wanted=$(awk -v file="$name.tar.gz" '$2 == file { print $1 }' "$temp/checksums.txt")
	if command -v sha256sum >/dev/null; then
		got=$(sha256sum "$temp/$name.tar.gz")
	elif command -v shasum >/dev/null; then
		got=$(shasum -a 256 "$temp/$name.tar.gz")
	else
		fail "this script needs sha256sum or shasum to check the download"
	fi
	[ -n "$wanted" ] && [ "${got%% *}" = "$wanted" ] || fail "the download does not match its checksum, so nothing was installed"

	tar -xzf "$temp/$name.tar.gz" -C "$temp"
	mkdir -p "$dir"
	# moving within the folder replaces a kindly that is running without breaking it
	cp "$temp/$name/kindly" "$dir/.kindly.new"
	chmod 755 "$dir/.kindly.new"
	mv -f "$dir/.kindly.new" "$dir/kindly"
	echo "Installed kindly $("$dir/kindly" version) in $dir"

	found=$(command -v kindly || true)
	if [ -z "$found" ]; then
		echo "Your shell does not look there yet. Add this line to its startup file, such as ~/.zshrc or ~/.bashrc:"
		echo "  export PATH=\"$dir:\$PATH\""
	elif [ "$found" != "$dir/kindly" ]; then
		echo "But 'kindly' still starts $found, which comes first in your PATH. Remove that one to use this."
	fi
	echo "Next, in your project: kindly init"
}

main
