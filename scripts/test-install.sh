#!/usr/bin/env bash
# Runs install.sh against locally built assets with a throwaway HOME.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() { echo "FAIL: $*" >&2; exit 1; }
sha() { if command -v sha256sum >/dev/null; then sha256sum "$@"; else shasum -a 256 "$@"; fi; }

asset="claude-sysbar_$(go env GOOS)_$(go env GOARCH).tar.gz"
mkdir -p "$tmp/assets" "$tmp/build"
publish() {
  CGO_ENABLED=0 go build -ldflags "-X main.version=$1" -o "$tmp/build/claude-sysbar" .
  tar -czf "$tmp/assets/$asset" -C "$tmp/build" claude-sysbar
  (cd "$tmp/assets" && sha "$asset" >checksums.txt)
}
install_to() {
  env -u CLAUDE_CONFIG_DIR HOME="$1" CLAUDE_SYSBAR_BASE_URL="file://$tmp/assets" bash "$root/install.sh" >"$tmp/log" 2>&1
}

publish 1.0.0
home="$tmp/home with space"
mkdir "$home"
bin="$home/.claude/bin/claude-sysbar"
install_to "$home" || { cat "$tmp/log"; fail "fresh install"; }
[ "$("$bin" --version)" = "claude-sysbar 1.0.0" ] || fail "version"
command=$(sed -n 's/^ *"command": "\(.*\)",$/\1/p' "$home/.claude/settings.json")
line=$(HOME="$home" bash -c "$command") || true
[[ $line == "cpu "* ]] || fail "configured command does not run: $command"

publish 1.0.1
install_to "$home" || { cat "$tmp/log"; fail "upgrade"; }
[ "$("$bin" --version)" = "claude-sysbar 1.0.1" ] || fail "upgrade version"

mkdir -p "$tmp/bad"
sed 's/^......../00000000/' "$tmp/assets/checksums.txt" >"$tmp/sums"
cp "$tmp/assets/checksums.txt" "$tmp/good" && cp "$tmp/sums" "$tmp/assets/checksums.txt"
if install_to "$tmp/bad"; then fail "bad checksum accepted"; fi
grep -qi checksum "$tmp/log" || fail "no checksum message"
[ ! -e "$tmp/bad/.claude/bin/claude-sysbar" ] || fail "binary left after bad checksum"
cp "$tmp/good" "$tmp/assets/checksums.txt"

mkdir -p "$tmp/other/.claude"
echo '{"statusLine":{"type":"command","command":"mine.sh"}}' >"$tmp/other/.claude/settings.json"
cp "$tmp/other/.claude/settings.json" "$tmp/before"
if install_to "$tmp/other"; then fail "conflict reported success"; fi
cmp -s "$tmp/before" "$tmp/other/.claude/settings.json" || fail "conflict changed settings"
[ -x "$tmp/other/.claude/bin/claude-sysbar" ] || fail "binary missing after conflict"
grep -q 'install --force' "$tmp/log" || fail "no --force hint"

echo "install.sh: ok"
