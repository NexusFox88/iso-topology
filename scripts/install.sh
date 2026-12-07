#!/bin/sh
# Install a verified release into a user-owned directory. No sudo or profile edits.
set -eu
version='0.23.1' # release-version
install_dir="${ISOTOPO_INSTALL_DIR:-$HOME/.local/bin}"
while [ "$#" -gt 0 ]; do
  case "$1" in
    --version) version="${2:?missing version}"; shift 2 ;;
    --dir) install_dir="${2:?missing directory}"; shift 2 ;;
    --help) printf '%s\n' 'Usage: sh install.sh [--version 0.22.0] [--dir PATH]' 'Upgrade: run the installer for the desired release again.' 'Uninstall: remove isotopo and isotopo-mcp from the installation directory.'; exit 0 ;;
    *) printf 'Unknown argument: %s\n' "$1" >&2; exit 2 ;;
  esac
done
version=${version#v}
case "$version" in ''|*[!0-9.]*|.*|*.) echo 'Expected a stable numeric release version' >&2; exit 2;; esac
case "$(uname -s)" in Darwin) system=darwin;; Linux) system=linux;; *) echo 'Use install.ps1 on Windows; only macOS and Linux are supported here.' >&2; exit 1;; esac
case "$(uname -m)" in arm64|aarch64) arch=arm64;; x86_64|amd64) arch=amd64;; *) echo 'Supported CPUs: amd64 and arm64' >&2; exit 1;; esac
for command in curl tar; do command -v "$command" >/dev/null || { echo "Missing $command" >&2; exit 1; }; done
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT HUP INT TERM
archive="isotopo_${version}_${system}_${arch}.tar.gz"
base="https://github.com/NexusFox88/iso-topology/releases/download/v${version}"
printf 'Downloading iso-topology %s (%s/%s)…\n' "$version" "$system" "$arch" >&2
curl --fail --location --retry 2 --connect-timeout 20 --max-time 600 --silent --show-error "$base/$archive" -o "$work/$archive"
curl --fail --location --retry 2 --connect-timeout 20 --max-time 60 --silent --show-error "$base/checksums.txt" -o "$work/checksums.txt"
expected=$(awk -v name="$archive" '$2 == name {print $1}' "$work/checksums.txt")
[ "${#expected}" = 64 ] || { echo 'Missing or ambiguous checksum' >&2; exit 1; }
if command -v sha256sum >/dev/null; then actual=$(sha256sum "$work/$archive" | awk '{print $1}'); else actual=$(shasum -a 256 "$work/$archive" | awk '{print $1}'); fi
[ "$actual" = "$expected" ] || { echo 'Checksum mismatch; nothing installed.' >&2; exit 1; }
tar -xzf "$work/$archive" -C "$work" isotopo isotopo-mcp
mkdir -p "$install_dir"
# Stage each binary in the target filesystem; rename never edits a running inode.
for binary in isotopo isotopo-mcp; do
  [ ! -d "$install_dir/$binary" ] || { echo "Refusing to replace a directory: $install_dir/$binary" >&2; exit 1; }
  staging=$(mktemp "$install_dir/.$binary.XXXXXX")
  cp "$work/$binary" "$staging"
  chmod 755 "$staging"
  mv -f "$staging" "$install_dir/$binary"
done
printf '\nInstalled to %s\n' "$install_dir"
printf 'Connect your agent: "%s/isotopo" setup --list\n' "$install_dir"
printf 'Generic MCP configuration: "%s/isotopo" setup generic\n' "$install_dir"
printf 'Then ask your agent to draw your architecture: https://iso-topology.mintlify.site/quickstart\n'
printf 'Add this directory to PATH in your shell profile: %s\n' "$install_dir"
printf 'Upgrade with this installer. Uninstall by removing those two binaries; your diagrams are kept.\n'
