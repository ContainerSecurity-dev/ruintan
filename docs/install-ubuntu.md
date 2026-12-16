# Install RuinTan on Ubuntu

RuinTan is a desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) (`sbx`). It doesn't ship its own sandbox engine: it drives the same local daemon (`sandboxd`) that the `sbx` CLI uses. Get `sbx` working first, and RuinTan will find it.

Ubuntu 24.04 or later is the baseline — that is also the oldest Linux release Docker supports `sbx` on.

## Prerequisites

### 1. Install the `sbx` CLI

You do **not** need Docker Desktop or Docker Engine to use `sbx`; the sandbox daemon manages its own microVMs. Two install paths from the [official install docs](https://docs.docker.com/ai/sandboxes/#install-on-ubuntu):

Install Docker Engine and `sbx` together:

```console
$ curl -fsSL https://get.docker.com | sudo SBX=1 sh
```

Or install only the `sbx` package (`docker-sbx` from Docker's apt repository):

```console
$ curl -fsSL https://get.docker.com | sudo REPO_ONLY=1 sh
$ sudo apt install docker-sbx
```

Check what you got:

```console
$ sbx version
sbx version v0.56.0 ...
```

### 2. Sign in to Docker

Sandboxes don't run until you're signed in:

```console
$ sbx login
```

The command opens a browser for Docker OAuth. See the [FAQ](https://docs.docker.com/ai/sandboxes/faq/) for why sign-in is required.

### 3. Make sure the daemon can run

The daemon starts on demand, but local sandboxes additionally need KVM hardware virtualization. Verify it:

```console
$ lsmod | grep kvm
```

A working setup shows `kvm_intel`, `kvm_amd`, or `kvm_arm64` in the output. If nothing prints, enable virtualization in your BIOS/UEFI settings (Docker can't fix that from here).

Put your user in the `kvm` group, then sign out and back in (or run `newgrp kvm`):

```console
$ sudo usermod -aG kvm $USER
```

Finally, run the built-in doctor and confirm the daemon is up:

```console
$ sbx diagnose
$ sbx daemon status
```

`sbx diagnose` checks the common failures for you — missing CLI binary, daemon reachability, version mismatches, broken authentication. It prints a summary and suggested fixes, so read it top to bottom before filing a bug anywhere.

## Install RuinTan

Download the release for your architecture from [GitHub Releases](https://github.com/ContainerSecurity-dev/ruintan/releases) and pick a format. The RuinTan binary needs GTK3 and WebKitGTK at runtime; how you get them depends on the format.

### Option A: deb (recommended)

```console
$ sudo apt install ./ruintan_<version>_amd64.deb
```

Installing with `apt` (rather than `dpkg -i`) resolves `libgtk-3-0` and `libwebkit2gtk-4.1-0` from your Ubuntu repositories automatically. Launch with `ruintan` or from your desktop's application menu.

### Option B: AppImage

```console
$ chmod +x ruintan_<version>_amd64.AppImage
$ ./ruintan_<version>_amd64.AppImage
```

An AppImage needs FUSE to run. On a fresh Ubuntu this is usually the missing piece — install it with:

```console
$ sudo apt install libfuse2t64    # Ubuntu 24.04
```

On Ubuntu 22.04 the package is `libfuse2`. Alternatively skip FUSE entirely with `./ruintan_*.AppImage --appimage-extract-and-run`.

### Option C: snap

When the snap is published:

```console
$ sudo snap install ruintan
```

Until then you can sideload a `.snap` artifact from the releases page. Note the confinement caveat in the troubleshooting section below — a snap that can't reach the daemon socket shows the same symptom as the daemon being down.

## Troubleshooting

RuinTan shows a banner at the top when it cannot talk to the sandbox daemon. The banner's message tells you which of these cases you're in; the fixes are CLI-side, not app-side.

### Daemon not running

Symptom: banner says the local daemon is not running; `sbx ls` in a terminal fails the same way.

```console
$ sbx daemon status
$ sbx daemon start
$ sbx daemon logs
```

`sbx daemon logs --follow` keeps printing while you reproduce a problem. If commands hang or keep failing, restart the daemon — restarting it does not delete sandbox data:

```console
$ sbx daemon restart
```

If that doesn't help, `sbx diagnose` again; it's the first thing any bug report will ask for.

### Not signed in

Symptom: banner asks you to sign in; `sbx ls` prints a not-authenticated error.

```console
$ sbx login
```

Re-login takes effect on the next list refresh — RuinTan polls every few seconds (see [ADR-005](adr/adr_005_polling_vs_events.md)), so no restart needed.

### WebKitGTK missing

Symptom: the window never opens, and launching from a terminal prints something like `error while loading shared libraries: libwebkit2gtk-4.1.so.0`.

The deb installs this for you; AppImage and snap users may need it explicitly:

```console
$ sudo apt install libgtk-3-0 libwebkit2gtk-4.1-0
```

### Sandboxes fail to create while the app is fine

Symptom: the list loads, but every create ends in `failed`. That's a daemon-side problem, not RuinTan's. Check KVM (step 3 above), check the daemon log (`sbx daemon logs`), and check disk (`sbx df`). The [official troubleshooting page](https://docs.docker.com/ai/sandboxes/troubleshooting/) covers the daemon-side causes in depth — the `running (not responding)` state, eCryptfs state directories, and page-size mismatches all live there.

### The snap can't see the daemon

Strict snap confinement does not grant access to hidden files in your home directory, and the daemon's socket lives under `~/.local/state/sandboxes/…` — a dotfile path. A strictly confined snap therefore reports the daemon as unavailable no matter what. This is a known packaging limitation tracked in [ADR-006](adr/adr_006_packaging_targets.md); until the snap ships with the required interface grants, use the deb or AppImage.

## What's next

- [User guide](user-guide.md) for the v1 features.
- [Feature map](feature-map.md) for where RuinTan is heading.
- Bugs and missing features: [open an issue](https://github.com/ContainerSecurity-dev/ruintan/issues). Include the output of `sbx version`, `sbx diagnose`, and `sbx daemon logs --tail 100`.
