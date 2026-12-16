#!/bin/sh
# Assembles dist/snap-root, the tree the snapcraft dump-part packages.
# snapcraft itself cannot run in this dev image (it needs snapd/LXD);
# the release workflow runs it in the canonical snapcraft rock. See
# packaging/snap/README.md for the confinement evaluation.

set -eu
# shellcheck source=SCRIPTDIR/common.sh
. "$(dirname "$0")/common.sh"

require_binary

ROOT="$REPO_ROOT/$DIST/snap-root"

rm -rf "$ROOT"
install -d "$ROOT/usr/bin" \
  "$ROOT/usr/share/applications" \
  "$ROOT/usr/share/metainfo" \
  "$ROOT/usr/share/icons/hicolor/scalable/apps" \
  "$ROOT/usr/share/icons/hicolor/256x256/apps"

install -m 0755 "$REPO_ROOT/$BIN" "$ROOT/usr/bin/ruintan"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.desktop" "$ROOT/usr/share/applications/ruintan.desktop"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.metainfo.xml" "$ROOT/usr/share/metainfo/ruintan.metainfo.xml"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.svg" "$ROOT/usr/share/icons/hicolor/scalable/apps/ruintan.svg"
rsvg-convert -w 256 -h 256 "$SCRIPT_DIR/assets/ruintan.svg" -o "$ROOT/usr/share/icons/hicolor/256x256/apps/ruintan.png"

# snapd does no host icon-theme lookup, so the snap's desktop file needs the
# in-snap path; deb and AppImage keep the bare XDG name. (See ADR-001.)
sed -i 's|^Icon=ruintan$|Icon=/usr/share/icons/hicolor/scalable/apps/ruintan.svg|' \
  "$ROOT/usr/share/applications/ruintan.desktop"

printf 'packaging: prepared %s (build the snap with: snapcraft --destructive-mode)\n' "$ROOT"
