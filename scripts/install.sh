#!/usr/bin/env bash
# Install ipd from the latest (or tagged) GitHub Release.
#
#   curl -fsSL https://raw.githubusercontent.com/Inflowenger/plugin-dev-cli/main/scripts/install.sh | bash
#
# Optional:
#   VERSION=v0.1.0 bash install.sh     # pin a release tag
#   INSTALL_DIR=$HOME/bin bash install.sh
#   REPO=Inflowenger/plugin-dev-cli bash install.sh

set -euo pipefail

REPO="${REPO:-Inflowenger/plugin-dev-cli}"
APP="${APP:-ipd}"
VERSION="${VERSION:-latest}"
INSTALL_DIR="${INSTALL_DIR:-}"

die()  { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }
info() { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()   { printf '\033[1;32mOK\033[0m  %s\n' "$*"; }

need() { command -v "$1" >/dev/null 2>&1 || die "need '$1' on PATH"; }

need curl
need uname
need mktemp

# ── detect platform ──────────────────────────────────────────────────────────
os="$(uname -s | tr '[:upper:]' '[:lower:]')"
arch="$(uname -m)"

case "$os" in
  linux)  os=linux ;;
  darwin) os=darwin ;;
  msys*|cygwin*|mingw*) os=windows ;;
  *) die "unsupported OS: $(uname -s) (want linux|darwin|windows)" ;;
esac

case "$arch" in
  x86_64|amd64)   arch=amd64 ;;
  aarch64|arm64)  arch=arm64 ;;
  *) die "unsupported arch: $(uname -m) (want amd64|arm64)" ;;
esac

asset="${APP}-${os}-${arch}"
if [ "$os" = windows ]; then
  asset="${asset}.exe"
fi

# ── resolve download URL ─────────────────────────────────────────────────────
api="https://api.github.com/repos/${REPO}/releases"
if [ "$VERSION" = latest ]; then
  release_url="${api}/latest"
else
  release_url="${api}/tags/${VERSION}"
fi

info "resolving ${VERSION} release for ${REPO}"
json="$(curl -fsSL \
  -H "Accept: application/vnd.github+json" \
  -H "X-GitHub-Api-Version: 2022-11-28" \
  "$release_url")" || die "could not fetch release metadata from ${release_url}"

tag="$(printf '%s' "$json" | grep -oE '"tag_name"[[:space:]]*:[[:space:]]*"[^"]+"' | head -1 | sed 's/.*"\([^"]*\)"$/\1/')"
[ -n "$tag" ] || die "no tag_name in release response — has a release been published?"

pick_url() {
  local name="$1"
  printf '%s' "$json" | grep -oE "https://[^\"]+/${name}" | head -1
}

# Prefer the stable unversioned asset name, then fall back to versioned.
download_url="$(pick_url "$asset")"
if [ -z "$download_url" ]; then
  # versioned: ipd-v0.1.0-linux-amd64
  versioned="${APP}-${tag}-${os}-${arch}"
  [ "$os" = windows ] && versioned="${versioned}.exe"
  download_url="$(pick_url "$versioned")"
fi
[ -n "$download_url" ] || die "no asset matching ${asset} (or ${APP}-${tag}-${os}-${arch}) in release ${tag}"

# ── install location ─────────────────────────────────────────────────────────
if [ -z "$INSTALL_DIR" ]; then
  if [ -w /usr/local/bin ] 2>/dev/null; then
    INSTALL_DIR=/usr/local/bin
  elif [ -d "$HOME/.local/bin" ] || mkdir -p "$HOME/.local/bin" 2>/dev/null; then
    INSTALL_DIR="$HOME/.local/bin"
  else
    INSTALL_DIR="$HOME/bin"
    mkdir -p "$INSTALL_DIR"
  fi
else
  mkdir -p "$INSTALL_DIR"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

dest_name="$APP"
[ "$os" = windows ] && dest_name="${APP}.exe"

info "downloading ${tag} → ${asset}"
curl -fsSL "$download_url" -o "${tmp}/${dest_name}"
chmod +x "${tmp}/${dest_name}"

target="${INSTALL_DIR}/${dest_name}"
if [ -w "$INSTALL_DIR" ]; then
  mv "${tmp}/${dest_name}" "$target"
else
  info "installing to ${target} (needs sudo)"
  sudo mv "${tmp}/${dest_name}" "$target"
fi

ok "installed ${target} (${tag})"
if ! command -v "$APP" >/dev/null 2>&1; then
  printf 'add to PATH:\n  export PATH="%s:$PATH"\n' "$INSTALL_DIR"
fi
"$target" version 2>/dev/null || "$target" --help | head -5 || true
