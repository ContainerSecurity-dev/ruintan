#!/bin/sh
# Shared helpers for the packaging scripts. Sourced, not executed.

set -eu

SCRIPT_DIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH='' cd -- "$SCRIPT_DIR/.." && pwd)
BIN=${BIN:-build/bin/ruintan}
DIST=${DIST:-dist}

die() {
  printf 'packaging: %s\n' "$*" >&2
  exit 1
}

require_binary() {
  if [ ! -f "$REPO_ROOT/$BIN" ]; then
    die "no app binary at $BIN - run 'make build' first.
The binary cannot exist until WP1 (wp/1-backend) lands main.go, app.go and
wails.json, and WP2 (wp/2-frontend) lands frontend/. Until those branches
merge, 'make build' and 'make package' fail here by design."
  fi
}

# Debian upstream versions must not contain '-'; git describe separators become '+'.
detect_version() {
  if [ -n "${VERSION:-}" ]; then
    printf '%s' "$VERSION"
    return 0
  fi
  if git -C "$REPO_ROOT" describe --tags --always --dirty >/dev/null 2>&1; then
    git -C "$REPO_ROOT" describe --tags --always --dirty | sed 's/^v//' | tr '-' '+'
  else
    printf '0.0.0+dev'
  fi
}

changelog_date() {
  if [ -n "${SOURCE_DATE_EPOCH:-}" ]; then
    date -R -d "@${SOURCE_DATE_EPOCH}"
  else
    date -R
  fi
}

appimage_arch() {
  case "$1" in
    amd64) printf 'x86_64' ;;
    arm64) printf 'aarch64' ;;
    *) die "unsupported architecture for AppImage: $1" ;;
  esac
}
