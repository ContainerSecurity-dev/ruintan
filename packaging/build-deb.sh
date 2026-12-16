#!/bin/sh
# Builds dist/ruintan_<version>_<arch>.deb. Runs inside the dev image.

set -eu
# shellcheck source=SCRIPTDIR/common.sh
. "$(dirname "$0")/common.sh"

require_binary

MAINTAINER="ContainerSecurity-dev <ContainerSecurity-dev@users.noreply.github.com>"
VERSION=$(detect_version)
ARCH=$(dpkg --print-architecture)
DEB_VERSION="${VERSION}-1"
STAGE="$REPO_ROOT/$DIST/deb/ruintan"
OUT="$REPO_ROOT/$DIST/ruintan_${DEB_VERSION}_${ARCH}.deb"

# Ubuntu 24.04 runtime packages for a webkit2_41 Wails binary (See ADR-001.)
# Names verified against the noble archive: webkit2gtk has no t64 suffix,
# gtk3 and glib do. Used only when dpkg-shlibdeps cannot run; otherwise
# Depends is computed from the binary's NEEDED entries.
FALLBACK_DEPENDS="libgtk-3-0t64, libwebkit2gtk-4.1-0, libglib2.0-0t64"

compute_depends() {
  tmpdir=$(mktemp -d)
  mkdir -p "$tmpdir/debian"
  printf 'Source: ruintan\nPackage: ruintan\nArchitecture: %s\nDescription: helper for dependency computation\n' "$ARCH" \
    > "$tmpdir/debian/control"
  if (cd "$tmpdir" && dpkg-shlibdeps -O -e"$STAGE/usr/bin/ruintan" > "$tmpdir/depends" 2> "$tmpdir/shlibdeps.err"); then
    sed -n 's/^shlibs:Depends=//p' "$tmpdir/depends"
  else
    printf 'packaging: dpkg-shlibdeps failed, using documented fallback Depends\n' >&2
    cat "$tmpdir/shlibdeps.err" >&2 || true
    printf '%s' "$FALLBACK_DEPENDS"
  fi
  rm -rf "$tmpdir"
}

rm -rf "$REPO_ROOT/$DIST/deb"
install -d "$STAGE/DEBIAN" \
  "$STAGE/usr/bin" \
  "$STAGE/usr/share/applications" \
  "$STAGE/usr/share/icons/hicolor/scalable/apps" \
  "$STAGE/usr/share/metainfo" \
  "$STAGE/usr/share/doc/ruintan"

install -m 0755 "$REPO_ROOT/$BIN" "$STAGE/usr/bin/ruintan"
strip --strip-unneeded "$STAGE/usr/bin/ruintan"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.desktop" "$STAGE/usr/share/applications/ruintan.desktop"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.svg" "$STAGE/usr/share/icons/hicolor/scalable/apps/ruintan.svg"
install -m 0644 "$SCRIPT_DIR/assets/ruintan.metainfo.xml" "$STAGE/usr/share/metainfo/ruintan.metainfo.xml"

desktop-file-validate "$STAGE/usr/share/applications/ruintan.desktop"
appstreamcli validate "$STAGE/usr/share/metainfo/ruintan.metainfo.xml"

DEPENDS=$(compute_depends)

cat > "$STAGE/DEBIAN/control" <<EOF
Package: ruintan
Version: ${DEB_VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Maintainer: ${MAINTAINER}
Depends: ${DEPENDS}
Homepage: https://github.com/ContainerSecurity-dev/ruintan
Description: Manage Docker Sandboxes from the desktop
 Desktop UI for Docker Sandboxes (sbx): list sandboxes and manage
 their lifecycle (create, start, stop, delete) against the local
 Docker Sandboxes daemon.
EOF

DATE=$(changelog_date)
sed -e "s/@VERSION@/${DEB_VERSION}/" -e "s/@DATE@/${DATE}/" \
  "$SCRIPT_DIR/deb/changelog.in" | gzip -n -9 > "$STAGE/usr/share/doc/ruintan/changelog.Debian.gz"

{
  printf 'Format: https://www.debian.org/doc/packaging-manuals/copyright-format/1.0/\n'
  printf 'Upstream-Name: ruintan\n'
  printf 'Source: https://github.com/ContainerSecurity-dev/ruintan\n\n'
  printf 'Files: *\n'
  printf 'Copyright: 2026 ContainerSecurity-dev\n'
  printf 'License: Apache-2.0\n'
  printf ' On Debian systems, the complete text of the Apache License, Version 2.0\n'
  printf ' can be found in /usr/share/common-licenses/Apache-2.0.\n'
} > "$STAGE/usr/share/doc/ruintan/copyright"

dpkg-deb --root-owner-group --build "$STAGE" "$REPO_ROOT/$DIST"

if command -v lintian >/dev/null 2>&1; then
  lintian --fail-on error "$OUT" || true
fi

printf 'packaging: built %s\n' "$OUT"
