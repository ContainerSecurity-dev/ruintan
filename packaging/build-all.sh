#!/bin/sh
# Builds every artifact that can be produced inside the dev image:
# the .deb, the AppImage and the snap source root, plus SHA256SUMS.
# Called by 'make package'. The snap itself is built in CI (snapcore image).

set -eu
# shellcheck source=SCRIPTDIR/common.sh
. "$(dirname "$0")/common.sh"

require_binary

VERSION=$(detect_version)
export VERSION

rm -f "$REPO_ROOT/$DIST"/*.deb \
      "$REPO_ROOT/$DIST"/*.AppImage \
      "$REPO_ROOT/$DIST"/*.snap \
      "$REPO_ROOT/$DIST/SHA256SUMS"

sh "$SCRIPT_DIR/build-deb.sh"
sh "$SCRIPT_DIR/build-appimage.sh"
sh "$SCRIPT_DIR/build-snap.sh"

(
  cd "$REPO_ROOT/$DIST"
  find . -maxdepth 1 -type f \( -name '*.deb' -o -name '*.AppImage' \) -printf '%f\0' \
    | LC_ALL=C sort -z | xargs -0 sha256sum > SHA256SUMS
)

printf 'packaging: artifacts in %s with SHA256SUMS for version %s\n' "$REPO_ROOT/$DIST" "$VERSION"
cat "$REPO_ROOT/$DIST/SHA256SUMS"
