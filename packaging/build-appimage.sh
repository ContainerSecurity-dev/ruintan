#!/bin/sh
# Builds dist/RuinTan_<version>_<arch>.AppImage with linuxdeploy.
# Runs inside the dev image, where AppImages always execute extracted
# (APPIMAGE_EXTRACT_AND_RUN=1) because containers have no FUSE.

set -eu
# shellcheck source=SCRIPTDIR/common.sh
. "$(dirname "$0")/common.sh"

require_binary

VERSION=$(detect_version)
DEB_ARCH=$(dpkg --print-architecture)
ARCH=$(appimage_arch "$DEB_ARCH")
APPDIR="$REPO_ROOT/$DIST/appimage/RuinTan.AppDir"
OUT="$REPO_ROOT/$DIST/RuinTan_${VERSION}_${ARCH}.AppImage"

rm -rf "$REPO_ROOT/$DIST/appimage"
install -d "$APPDIR/usr/bin" "$APPDIR/usr/share/metainfo" "$APPDIR/icons"

install -m 0755 "$REPO_ROOT/$BIN" "$APPDIR/usr/bin/ruintan"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.metainfo.xml" "$APPDIR/usr/share/metainfo/ruintan.metainfo.xml"
rsvg-convert -w 512 -h 512 "$SCRIPT_DIR/assets/ruintan.svg" -o "$APPDIR/icons/ruintan.png"

APPIMAGE_EXTRACT_AND_RUN=1 LINUXDEPLOY_OUTPUT_VERSION="$VERSION" LDAI_OUTPUT="$OUT" \
  /usr/local/bin/linuxdeploy \
    --appdir "$APPDIR" \
    --executable "$APPDIR/usr/bin/ruintan" \
    --desktop-file "$SCRIPT_DIR/assets/ruintan.desktop" \
    --icon-file "$APPDIR/icons/ruintan.png" \
    --output appimage

rm -rf "$APPDIR/icons"

[ -f "$OUT" ] || die "linuxdeploy reported success but $OUT is missing"
printf 'packaging: built %s\n' "$OUT"
