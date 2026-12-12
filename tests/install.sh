#!/usr/bin/env bash
# Install from the snapshot archives produced by goreleaser.
set -euo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
shopt -s nullglob
assets=("$root"/dist/asx_*_linux_amd64.tar.gz)
if [ "${#assets[@]}" -ne 1 ]; then
  echo "expected one linux/amd64 archive in dist/" >&2
  exit 1
fi
archive=$(basename "${assets[0]}")
version=${archive#asx_}
version=${version%_linux_amd64.tar.gz}

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export HOME="$work" SHELL=/bin/bash
export PATH=/usr/bin:/bin
export ASX_VERSION="$version" ASX_DOWNLOAD_BASE="$root/dist"

bash "$root/docs/install.sh"
test -x "$work/.local/bin/asx"
"$work/.local/bin/asx" --version
test "$(grep -c '# ASX installer' "$work/.bashrc")" -eq 1
grep -F 'export PATH="$HOME/.local/bin:$PATH"' "$work/.bashrc" >/dev/null

bash "$root/docs/install.sh"
test "$(grep -c '# ASX installer' "$work/.bashrc")" -eq 1

export PATH="$work/.local/bin:$PATH"
before=$(wc -c < "$work/.bashrc")
bash "$root/docs/install.sh"
test "$(wc -c < "$work/.bashrc")" -eq "$before"
