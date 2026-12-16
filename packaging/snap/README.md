# Snap packaging

RuinTan ships as a strict-confinement snap built against `core24`, because the binary is
compiled on Ubuntu 24.04 in the dev image and `core24` is the matching base.

This file records the confinement evaluation. It is honest about what is known and what is
not: the exact transport the sandbox SDK uses is owned by WP1 (`backend/provider/local`)
and has not landed yet, so the daemon-access story below is written as a decision tree
over the possibilities rather than a single verified path.

## What the app needs

1. **GUI.** A WebKitGTK 4.1 window: X11 or Wayland, OpenGL for compositing, GTK settings.
2. **The Docker Sandboxes daemon.** The provider talks to a local daemon over some
   transport: a Unix socket (the Docker Engine socket at `/var/run/docker.sock`, or a
   sandbox-specific one), or a TCP endpoint.
3. Nothing else. No home-directory writes are required for v1.

## Confinement evaluation

### Strict confinement and the daemon socket

Under strict confinement every path access is mediated by snapd, and there is **no
interface for an arbitrary Unix socket**. The realistic options, best first:

1. **The Docker Engine socket via the built-in `docker` interface.**
   snapd's `docker` interface grants `/{,var/}run/docker.sock rw` to the connected plug.
   Caveats, all of them hard requirements:
   - it is **super-privileged** and never auto-connects; users must run
     `snap connect ruintan:docker docker:docker-daemon`;
   - distributing through the Snap Store requires an **approved snap declaration**;
   - the slot is provided by the **docker snap**. With Docker Engine installed from
     `apt` (`docker.io`/`docker-ce`) there is no slot to connect to — the snap will not
     reach the daemon.
   This is the plug we ship. If the sandbox SDK turns out to speak to
   `/var/run/docker.sock` (directly or via `DOCKER_HOST=unix://…`), this is the only
   strict-confinement path.

2. **A sandbox-specific socket via `system-files`.**
   If the SDK talks to a socket other than docker.sock (for example a Docker Sandboxes
   daemon under `~/.docker/…` or `/run/…`), the only strict-confinement mechanism is a
   `system-files` plug granting that path. `system-files` requires a **store-approved
   snap declaration** and is not auto-connected either. When WP1 confirms the socket
   path, add the plug here and file the declaration request; until then we do not ship
   a guess.

3. **A TCP endpoint via plain `network`.**
   If the daemon is reachable over TCP (`DOCKER_HOST=tcp://…`), the standard `network`
   plug already granted in our YAML is sufficient and nothing needs store approval.
   This would be the cleanest strict-confinement story; whether the local sbx daemon
   can be configured that way is an open question for WP1.

### Classic confinement

Classic confinement would sidestep all socket problems (full system access), but:

- the Snap Store grants classic **only after a manual review** — it must be requested
  with a justification and is not given out routinely;
- sideloaded classic snaps (`snap install --dangerous`) work today without approval,
  but that is not a distribution channel;
- a classic snap forfeits the security story that is the point of snaps.

We therefore do not ship classic. If options 1–3 all fail after WP1 lands, the
pragmatic fallback is a classic snap for sideloading, and this README gets a
store-approval plan.

### GUI interfaces

`desktop`, `desktop-legacy`, `gsettings`, `opengl`, `x11`, `wayland`, `unity7`, `home`
and `network` are the standard set for a desktop WebKitGTK app and are auto-connected
on a desktop system. `opengl` matters for WebKit's GPU process. All runtime libraries
(GTK3, WebKitGTK 4.1, GLib) are bundled via `stage-packages`, because the core24 base
does not ship them.

## Building

The snap cannot be built in the dev image: snapcraft wants snapd/LXD, which Docker
containers do not provide. The release workflow builds it with Canonical's snapcraft
rock (`ghcr.io/canonical/snapcraft:8_core24`, digest-pinned in release.yml) in
`--destructive-mode`, after `make package` has assembled `dist/snap-root`. On Linux,
the same build works locally:

```sh
mkdir -p snap
cp packaging/snap/snapcraft.yaml snap/snapcraft.yaml
docker run --rm --privileged -v "$PWD":/project -w /project \
  ghcr.io/canonical/snapcraft:8_core24 --destructive-mode
```

On macOS the bind mount above fails: snapcraft writes `user.*` extended attributes
while staging packages, and Docker Desktop's virtiofs bridge does not carry Linux
xattrs. Copy the project into the container instead:

```sh
docker run -d --privileged --name snapbuild \
  --entrypoint sleep ghcr.io/canonical/snapcraft:8_core24 infinity
docker exec snapbuild mkdir -p /project
docker cp snap/snapcraft.yaml snapbuild:/project/snap/
docker cp -r dist/snap-root snapbuild:/project/dist/
docker exec -w /project snapbuild snapcraft --destructive-mode
docker cp snapbuild:/project/ruintan_*.snap .
docker rm -f snapbuild
```

Two quirks worth knowing: the rock passes container arguments straight to `snapcraft`
(its pebble entrypoint takes snapcraft's own arguments, so the command word is
omitted), and `craftctl` is on the pebble service PATH but not the image's default
PATH — `docker exec` needs `PATH=/usr/libexec/snapcraft:$PATH` exported first.

`snapcraft` validates `snapcraft.yaml` far better than any linter; until the release
workflow actually runs on a tag, this YAML is best-effort and marked `grade: devel`.
