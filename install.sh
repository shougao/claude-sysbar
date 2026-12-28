#!/usr/bin/env bash
# Installs or upgrades claude-sysbar on macOS and Linux.
set -euo pipefail

die() {
  echo "claude-sysbar: $*" >&2
  exit 1
}

# Everything runs from main so that a truncated download does nothing.
main() {
  local base os arch asset expected actual dir
  base=${CLAUDE_SYSBAR_BASE_URL:-https://github.com/shougao/claude-sysbar/releases/latest/download}

  case $(uname -s) in
    Darwin) os=darwin ;;
    Linux) os=linux ;;
    *) die "unsupported system $(uname -s); on Windows use install.ps1" ;;
  esac
  case $(uname -m) in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) die "unsupported processor $(uname -m)" ;;
  esac
  asset="claude-sysbar_${os}_${arch}.tar.gz"

  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  echo "Downloading $asset"
  curl -fsSL --retry 2 -o "$tmp/$asset" "$base/$asset" || die "could not download $base/$asset"
  curl -fsSL --retry 2 -o "$tmp/checksums.txt" "$base/checksums.txt" || die "could not download checksums.txt"

  expected=$(awk -v f="$asset" '$2 == f { print $1 }' "$tmp/checksums.txt")
  if command -v sha256sum >/dev/null 2>&1; then
    actual=$(sha256sum "$tmp/$asset" | cut -d ' ' -f 1)
  else
    actual=$(shasum -a 256 "$tmp/$asset" | cut -d ' ' -f 1)
  fi
  if [ -z "$expected" ] || [ "$expected" != "$actual" ]; then
    die "checksum mismatch for $asset; nothing was installed"
  fi

  tar -xzf "$tmp/$asset" -C "$tmp" claude-sysbar
  dir="$HOME/.claude/bin"
  mkdir -p "$dir"
  # Rename into place: a running session may be executing the old file.
  cp "$tmp/claude-sysbar" "$dir/.claude-sysbar.new"
  chmod 755 "$dir/.claude-sysbar.new"
  mv -f "$dir/.claude-sysbar.new" "$dir/claude-sysbar"
  echo "Installed $("$dir/claude-sysbar" --version) in $dir"

  # Exits with 3, after printing what to run, if another status line exists.
  "$dir/claude-sysbar" install
}

main "$@"
