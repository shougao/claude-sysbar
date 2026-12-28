#!/usr/bin/env bash
# Checks the generated Homebrew formula.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

n=0
for t in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  n=$((n + 1))
  printf '%064d  claude-sysbar_%s.tar.gz\n' "$n" "$t"
done >"$tmp/checksums.txt"

packaging/homebrew/render.sh v1.2.3 "$tmp/checksums.txt" >"$tmp/claude-sysbar.rb"
ruby -c "$tmp/claude-sysbar.rb" >/dev/null || fail "ruby syntax"
if grep -q '@' "$tmp/claude-sysbar.rb"; then fail "placeholder left"; fi
grep -q 'version "1.2.3"' "$tmp/claude-sysbar.rb" || fail "version"
n=0
for t in darwin_arm64 darwin_amd64 linux_arm64 linux_amd64; do
  n=$((n + 1))
  after_url=$(grep -A1 "download/v1.2.3/claude-sysbar_$t.tar.gz" "$tmp/claude-sysbar.rb")
  [[ $after_url == *"sha256 \"$(printf '%064d' "$n")\""* ]] || fail "$t hash"
done

sed '$d' "$tmp/checksums.txt" >"$tmp/short.txt"
if packaging/homebrew/render.sh v1.2.3 "$tmp/short.txt" >/dev/null 2>&1; then fail "missing hash accepted"; fi
echo "formula: ok"
