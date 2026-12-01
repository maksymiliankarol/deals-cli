#!/bin/sh
# Installs the deals CLI.
#
#   curl -fsSL <url> | sh
#
# Options (environment variables; set them on the sh side of the pipe):
#   DEALS_VERSION      version to install, e.g. v0.1.0 (default: latest)
#   DEALS_INSTALL_DIR  where to put the binary (default: ~/.local/bin)

set -eu

REPO="maksymiliankarol/deals-cli"

say() { printf '%s\n' "$*"; }
fail() { printf 'error: %s\n' "$*" >&2; exit 1; }

fetch() {
	curl --proto '=https' --tlsv1.2 -fsSL "$1" -o "$2"
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d' ' -f1
	else
		fail "sha256sum or shasum is required to verify the download"
	fi
}

main() {
	os=$(uname -s | tr '[:upper:]' '[:lower:]')
	case "$os" in
		linux | darwin) ;;
		*) fail "unsupported OS: $os (supported: linux, macOS)" ;;
	esac

	machine=$(uname -m)
	case "$machine" in
		x86_64 | amd64) arch=amd64 ;;
		arm64 | aarch64) arch=arm64 ;;
		*) fail "unsupported CPU: $machine" ;;
	esac

	version="${DEALS_VERSION:-latest}"
	case "$version" in
		*[!0-9A-Za-z.+-]*) fail "invalid DEALS_VERSION: $version" ;;
	esac
	if [ "$version" = "latest" ]; then
		base="https://github.com/$REPO/releases/latest/download"
	else
		base="https://github.com/$REPO/releases/download/$version"
	fi

	install_dir="${DEALS_INSTALL_DIR:-$HOME/.local/bin}"
	archive="deals_${os}_${arch}.tar.gz"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT

	say "Downloading deals ($version, $os/$arch)..."
	fetch "$base/$archive" "$tmp/$archive"
	fetch "$base/checksums.txt" "$tmp/checksums.txt"

	expected=$(awk -v f="$archive" '$2 == f { print $1 }' "$tmp/checksums.txt")
	[ -n "$expected" ] || fail "no checksum listed for $archive"
	[ "$expected" = "$(sha256 "$tmp/$archive")" ] || fail "checksum mismatch, aborting"

	tar -xzf "$tmp/$archive" -C "$tmp" deals

	mkdir -p "$install_dir"
	[ -w "$install_dir" ] || fail "$install_dir is not writable (set DEALS_INSTALL_DIR to another directory)"
	install -m 755 "$tmp/deals" "$install_dir/deals.new"
	mv -f "$install_dir/deals.new" "$install_dir/deals"

	say "Installed deals to $install_dir/deals"
	case ":$PATH:" in
		*":$install_dir:"*) ;;
		*)
			say ""
			say "$install_dir is not in your PATH. Add this to your shell profile:"
			say "  export PATH=\"$install_dir:\$PATH\""
			;;
	esac
}

main "$@"