#!/usr/bin/env bash
# Usage: render.sh <tag> <checksums.txt>; prints the Homebrew formula.
set -euo pipefail
version=${1#v}
sums=$2

sha() {
  local hash
  hash=$(awk -v f="claude-sysbar_$1.tar.gz" '$2 == f { print $1 }' "$sums")
  [ "${#hash}" -eq 64 ] || { echo "no checksum for $1" >&2; return 1; }
  echo "$hash"
}

darwin_arm64=$(sha darwin_arm64)
darwin_amd64=$(sha darwin_amd64)
linux_arm64=$(sha linux_arm64)
linux_amd64=$(sha linux_amd64)

sed -e "s/@VERSION@/$version/g" \
  -e "s/@SHA_DARWIN_ARM64@/$darwin_arm64/" \
  -e "s/@SHA_DARWIN_AMD64@/$darwin_amd64/" \
  -e "s/@SHA_LINUX_ARM64@/$linux_arm64/" \
  -e "s/@SHA_LINUX_AMD64@/$linux_amd64/" \
  "$(dirname "$0")/claude-sysbar.rb.tmpl"
