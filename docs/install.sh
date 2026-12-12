#!/usr/bin/env bash
# Install ASX from the latest published GitHub release.
# curl -fsSL https://noobyco.github.io/asx/install.sh | bash
set -euo pipefail

repo="${ASX_GITHUB_REPO:-noobyco/asx}"
install_dir="${ASX_INSTALL_DIR:-$HOME/.local/bin}"

if [ "$(id -u)" -eq 0 ]; then
  echo "Run the ASX installer as your user, not root." >&2
  exit 1
fi

case "$(uname -s)" in
  Linux) os=linux ;;
  Darwin) os=darwin ;;
  *)
    echo "This installer supports macOS and Linux." >&2
    echo "On Windows, run: powershell -c \"irm https://raw.githubusercontent.com/noobyco/asx/main/docs/install.ps1 | iex\"" >&2
    exit 1
    ;;
esac

case "$(uname -m)" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *)
    echo "Unsupported architecture: $(uname -m)" >&2
    exit 1
    ;;
esac

if [ -n "${ASX_VERSION:-}" ]; then
  version="${ASX_VERSION#v}"
elif [ -n "${ASX_DOWNLOAD_BASE:-}" ] && [ -d "$ASX_DOWNLOAD_BASE" ]; then
  echo "Set ASX_VERSION when installing from a local directory." >&2
  exit 1
else
  meta=$(curl -fsSL -H "Accept: application/vnd.github+json" \
    "https://api.github.com/repos/${repo}/releases/latest")
  tag=$(printf '%s\n' "$meta" | sed -n 's/^  "tag_name": "\(v[^"]*\)".*/\1/p' | head -n 1)
  if [ -z "$tag" ]; then
    echo "No published ASX release was found for ${repo}." >&2
    exit 1
  fi
  version="${tag#v}"
fi

asset="asx_${version}_${os}_${arch}.tar.gz"
download_base="${ASX_DOWNLOAD_BASE:-https://github.com/${repo}/releases/download/v${version}}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

if [ -d "$download_base" ]; then
  cp "$download_base/$asset" "$tmp/$asset"
  cp "$download_base/checksums.txt" "$tmp/checksums.txt"
else
  curl -fsSL -o "$tmp/$asset" "${download_base}/${asset}"
  curl -fsSL -o "$tmp/checksums.txt" "${download_base}/checksums.txt"
fi

expected=$(awk -v asset="$asset" '$NF == asset { print $1; exit }' "$tmp/checksums.txt")
if [ -z "$expected" ]; then
  echo "checksums.txt has no entry for ${asset}." >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  actual=$(sha256sum "$tmp/$asset" | awk '{ print $1 }')
else
  actual=$(shasum -a 256 "$tmp/$asset" | awk '{ print $1 }')
fi
if [ "$actual" != "$expected" ]; then
  echo "Checksum mismatch for ${asset}." >&2
  exit 1
fi

tar -xzf "$tmp/$asset" -C "$tmp" asx
mkdir -p "$install_dir"
mv -f "$tmp/asx" "$install_dir/asx"
chmod 755 "$install_dir/asx"

on_path=0
case ":${PATH}:" in
  *":${install_dir}:"*) on_path=1 ;;
esac

shell_name=$(basename "${SHELL:-bash}")
case "$shell_name" in
  zsh) rc="$HOME/.zshrc" ;;
  fish) rc="$HOME/.config/fish/config.fish" ;;
  *) rc="$HOME/.bashrc" ;;
esac

if [ "$shell_name" = "fish" ]; then
  path_line="fish_add_path \"${install_dir}\""
elif [ "$install_dir" = "$HOME/.local/bin" ]; then
  path_line='export PATH="$HOME/.local/bin:$PATH"'
else
  path_line="export PATH=\"${install_dir}:\$PATH\""
fi

updated_rc=0
if [ "$on_path" -eq 0 ]; then
  if [ ! -f "$rc" ] || ! grep -F "# ASX installer" "$rc" >/dev/null 2>&1; then
    mkdir -p "$(dirname "$rc")"
    {
      echo ""
      echo "# ASX installer"
      echo "$path_line"
    } >> "$rc"
    updated_rc=1
  fi
fi

echo "ASX ${version} installed to ${install_dir}/asx"
if [ "$updated_rc" -eq 1 ]; then
  echo "Added ${install_dir} to PATH in ${rc}."
  echo "Open a new terminal, then run: asx init"
elif [ "$on_path" -eq 0 ]; then
  echo "Open a new terminal so PATH includes ${install_dir}, then run: asx init"
else
  echo "Run: asx init"
fi
