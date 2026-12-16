# ADR-006: deb first, AppImage second, snap later — confinement decides the order

Status: Accepted

## Context

Ubuntu is the first target, and `sbx` itself is distributed there as the `docker-sbx` deb from Docker's apt repository. A desktop app needs a launcher, dependency resolution, and an update story. The runtime needs GTK3 and WebKitGTK; on Ubuntu 22.04+ (and 24.04, the oldest release `sbx` supports on Linux) that means the `libwebkit2gtk-4.1-0` ABI and a Wails build with `-tags webkit2_41` (see ADR-001). Crucially, RuinTan reaches the sandbox daemon over a Unix socket whose candidate paths are all under **hidden dotfile directories**: `${XDG_STATE_HOME:-~/.local/state}/sandboxes/sandboxes/sandboxd/sandboxd.sock`, with `~/.sbx/run/d/…` and `/tmp/sboxd-<uid>-…` fallbacks.

## Decision

Ship three targets, in this order of investment:

1. **deb (primary).** Matches how `sbx` ships; `apt` resolves `libgtk-3-0` and `libwebkit2gtk-4.1-0` automatically; the process runs unconfined, so the dotfile socket paths just work. Update story: download a new deb, or the distro's tooling.
2. **AppImage (secondary).** Zero-install and distro-flexible for the Linux long tail; also unconfined. Costs: it needs FUSE on the host (`libfuse2t64` on Ubuntu 24.04, `libfuse2` on 22.04, or `--appimage-extract-and-run`), and it can't declare GUI runtime dependencies — the install guide carries them.
3. **snap (later).** Strict confinement blocks all daemon socket paths, because Snap's `home` interface does not grant access to hidden files. A correct snap needs `personal-files` interface grants for the socket directories (a store review process), or classic confinement (store approval, increasingly refused). Neither is v1 work; the gap is documented here so nobody is surprised later.

The deb and AppImage build from the same Wails binary (`-tags webkit2_41`); packaging mechanics, CI wiring and release assets are WP3 territory (ADR-010).

RuinTan's process confinement is orthogonal to sandbox isolation: the microVMs are managed by `sandboxd` on the host, not by the UI process. A confined RuinTan only loses the ability to *talk to* the daemon, which is exactly what the snap analysis is about.

## Consequences

- Ubuntu users get the best experience via deb, aligned with the `sbx` install path the guide already walks them through.
- Snap interest from the community has a documented blocker and a documented fix instead of a silent failure.
- A future snap must not quietly degrade to "daemon always unavailable" — the daemon-unavailable banner (ADR-004) should link to a confinement note in the install guide when running under snap.
- Three release artifacts for WP3 to build and test; the deb and AppImage share a binary, so the cost is mostly CI surface.
