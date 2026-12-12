#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../dist"
sha256sum --check checksums.txt
test "$(find . -maxdepth 1 -name '*.tar.gz' | wc -l)" = 4
test "$(find . -maxdepth 1 -name '*.zip' | wc -l)" = 2
test "$(find . -maxdepth 1 -name '*.deb' | wc -l)" = 2
test "$(find . -maxdepth 1 -name '*.rpm' | wc -l)" = 2
test -s homebrew/Casks/asx.rb
test -s scoop/asx.json
bash -n aur/asx-bin.pkgbuild
for file in *.tar.gz *.zip; do
  case "$file" in
    *.zip) contents=$(unzip -Z1 "$file" | sort) ;;
    *) contents=$(tar -tzf "$file" | sort) ;;
  esac
  [[ "$contents" == $'LICENSE\nREADME.md\nasx' || "$contents" == $'LICENSE\nREADME.md\nasx.exe' ]]
done
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export HOME="$work" XDG_CONFIG_HOME="$work/.config"
export AWS_CONFIG_FILE="$work/config" AWS_SHARED_CREDENTIALS_FILE="$work/credentials"
printf '[profile demo]\nregion = us-east-1\n' > "$AWS_CONFIG_FILE"
mkdir "$work/bin"
for operation in install upgrade; do
  tar -xzf ./*_linux_amd64.tar.gz -C "$work/bin" asx
  "$work/bin/asx" --version
  if [[ $operation == install ]]; then
    "$work/bin/asx" default demo
  fi
  [[ $("$work/bin/asx" default) == demo ]]
done
"$work/bin/asx" remove --shell bash
rm "$work/bin/asx"
test -s "$AWS_CONFIG_FILE"
