# Install RuinTan on Ubuntu

RuinTan is a desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) (`sbx`). It doesn't ship its own sandbox engine: it drives the same local daemon (`sandboxd`) that the `sbx` CLI uses. Get `sbx` working first, and RuinTan will find it.

Ubuntu 24.04 or later is the baseline — that is also the oldest Linux release Docker supports `sbx` on.

## Prerequisites

### 1. Install the `sbx` CLI

You do **not** need Docker Desktop or Docker Engine to use `sbx`; the sandbox daemon manages its own microVMs. Two install paths from the [official install docs](https://docs.docker.com/ai/sandboxes/#install-on-ubuntu):

Install Docker Engine and `sbx` together:

```console
curl -fsSL https://get.docker.com | sudo SBX=1 sh
```

Or install only the `sbx` package (`docker-sbx` from Docker's apt repository):

```console
curl -fsSL https://get.docker.com | sudo REPO_ONLY=1 sh
sudo apt install docker-sbx
```

Check what you got:

```console
$ sbx version
sbx version v0.56.0 ...
```

### 2. Sign in to Docker

Sandboxes don't run until you're signed in:

```console
sbx login
```

The command opens a browser for Docker OAuth. See the [FAQ](https://docs.docker.com/ai/sandboxes/faq/) for why sign-in is required.

### 3. Make sure the daemon can run

The daemon starts on demand, but local sandboxes additionally need KVM hardware virtualization. Verify it:

```console
lsmod | grep kvm
```

A working setup shows `kvm_intel`, `kvm_amd`, or `kvm_arm64` in the output. If nothing prints, enable virtualization in your BIOS/UEFI settings (Docker can't fix that from here).

Put your user in the `kvm` group, then sign out and back in (or run `newgrp kvm`):

```console
sudo usermod -aG kvm $USER
```

Finally, run the built-in doctor and confirm the daemon is up:

```console
sbx diagnose
sbx daemon status
```

`sbx diagnose` checks the common failures for you — missing CLI binary, daemon reachability, version mismatches, broken authentication. It prints a summary and suggested fixes, so read it top to bottom before filing a bug anywhere.

## Install RuinTan

No release artifacts are published yet. Until a release lands on [GitHub Releases](https://github.com/ContainerSecurity-dev/ruintan/releases), build from source — all tooling runs in a container, so the host needs only Docker:

```console
git clone https://github.com/ContainerSecurity-dev/ruintan.git
cd ruintan
make image     # dev image: Go, Node, Wails v2, GTK/WebKitGTK (Ubuntu 24.04)
make build     # Linux binary into build/bin/
make package   # .deb and AppImage into dist/, with SHA256SUMS
```

When releases are published, pick a format. The RuinTan binary needs GTK3 and WebKitGTK at runtime; how you get them depends on the format. (Package names below are Ubuntu 24.04's; the 64-bit time_t transition renamed the GTK packages to `…t64` on that release.)

### Option A: deb (recommended)

```console
sudo apt install ./ruintan_<version>-1_amd64.deb
```

Installing with `apt` (rather than `dpkg -i`) resolves the GTK3 and WebKitGTK runtime packages from your Ubuntu repositories automatically. Launch with `ruintan` or from your desktop's application menu.

### Option B: AppImage

```console
chmod +x RuinTan_<version>_amd64.AppImage
./RuinTan_<version>_amd64.AppImage
```

An AppImage needs FUSE to run. On a fresh Ubuntu this is usually the missing piece — install it with:

```console
sudo apt install libfuse2t64    # Ubuntu 24.04
```

On Ubuntu 22.04 the package is `libfuse2`. Alternatively skip FUSE entirely with `./RuinTan_*.AppImage --appimage-extract-and-run`.

### Option C: snap

There is no snap to install yet. It is a work in progress with a known confinement gap: the daemon's socket lives under hidden dotfile paths (`~/.local/state/sandboxes/…`), which strict snap confinement does not grant access to, so a strict snap cannot reach the daemon at all until it ships with the required interface grants. The evaluation is tracked in [ADR-006](adr/adr_006_packaging_targets.md); until then, use the deb or AppImage.

## Troubleshooting

When RuinTan cannot talk to the sandbox daemon, it shows a full-screen state whose message names the fix — the fixes themselves are CLI-side, not app-side. Press Retry after fixing the cause; that state does not poll on its own.

### Daemon not running

Symptom: the message says the daemon is not running and tells you to start it with `sbx daemon start`; `sbx ls` in a terminal fails the same way.

```console
sbx daemon status
sbx daemon start
sbx daemon logs
```

`sbx daemon logs --follow` keeps printing while you reproduce a problem. If commands hang or keep failing, restart the daemon — restarting it does not delete sandbox data:

```console
sbx daemon restart
```

If that doesn't help, run `sbx diagnose` again; it's the first thing any bug report will ask for.

### Not signed in

Symptom: the message asks you to sign in; `sbx ls` prints a not-authenticated error.

```console
sbx login
```

### WebKitGTK missing

Symptom: the window never opens, and launching from a terminal prints something like `error while loading shared libraries: libwebkit2gtk-4.1.so.0`.

The deb installs this for you (its dependencies are computed from the binary's actual library needs); AppImage users may need it explicitly:

```console
sudo apt install libgtk-3-0t64 libwebkit2gtk-4.1-0
```

### Sandboxes fail to create while the app is fine

Symptom: the list loads, but every create ends in `failed`. That's a daemon-side problem, not RuinTan's. Check KVM (step 3 above), check the daemon log (`sbx daemon logs`), and check disk (`sbx df`). The [official troubleshooting page](https://docs.docker.com/ai/sandboxes/troubleshooting/) covers the daemon-side causes in depth — the `running (not responding)` state, eCryptfs state directories, and page-size mismatches all live there.

## What's next

- [User guide](user-guide.md) for the v1 features.
- [Feature map](feature-map.md) for where RuinTan is heading.
- Bugs and missing features: [open an issue](https://github.com/ContainerSecurity-dev/ruintan/issues). Include the output of `sbx version`, `sbx diagnose`, and `sbx daemon logs`.
