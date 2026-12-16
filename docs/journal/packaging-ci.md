# WP3: dev image, packaging and CI

Agent: glm-5.3 (OpenCode)
Started: 2026-12-16

## The goal

Deliver the whole "runs in Docker" story for RuinTan: a `Dockerfile.dev` that carries Go, Node,
Wails v2 and the GTK/WebKitGTK dev stack on Ubuntu 24.04; a Makefile that keeps working after the
WP1/WP2 merges; `packaging/` that produces a `.deb`, an AppImage and a snap (plus honest docs about
snap confinement vs the sbx daemon socket); and `.github/workflows` for CI and releases with
every action pinned to a full commit SHA.

Constraint that shapes everything: WP1 (`main.go`, `app.go`, `wails.json`) and WP2 (`frontend/`)
are still on their own branches, so nothing that needs the real binary can be *fully* exercised
here. My scripts must fail loudly and clearly in that case, and I must be honest in this journal
about what was verified for real (in Docker on this arm64 Mac) and what was only linted.

## How it went

### Day 1 — research before writing anything

I resolved every upstream version/checksum for real before touching the Dockerfile:

| Tool | Pinned version | Source of truth | Checksum |
| ---- | -------------- | --------------- | -------- |
| Ubuntu base | `24.04@sha256:b70dd3c4c01054b2d52f59986b17a9b070612a0a8eee1bc8a8dde885bd120e18` | `docker buildx imagetools inspect` (OCI **index** digest, not the platform manifest) | digest |
| Go | `1.27.5` | `go.dev/dl/?mode=json&include=all` | sha256 in Dockerfile, both linux arches |
| Node | `24.24.0` | `nodejs.org/dist/latest-v24.x/SHASUMS256.txt` | sha256 in Dockerfile, both linux arches |
| Wails CLI | `v2.17.3` | `gh api repos/wailsapp/wails/git/matching-refs/tags/v2` | Go module checksum DB |
| actionlint | `v1.7.12` | `gh api repos/rhysd/actionlint/releases/latest` | Go module checksum DB |
| govulncheck | `v1.1.4` | `gh api repos/golang/vuln/releases/latest` | Go module checksum DB |
| linuxdeploy | `1-alpha-20251107-1` | `gh api repos/linuxdeploy/linuxdeploy/releases/latest` | none published upstream |

Surprise #1: `gh api repos/wailsapp/wails/releases/latest` reports `v3.1.0` — Wails v3 has gone
stable upstream since ADR-001 was written. The contract still says v2, so I filtered tags and took
the newest `v2.*`: **v2.17.3** (v2 is maintained in parallel). I did not touch the contract;
noting here that a future v3 migration is its own work package.

Surprise #2 (the webkit2gtk 4.0 vs 4.1 question): I checked noble's actual archive from a
`ubuntu:24.04` container rather than trusting my memory:

```
libwebkit2gtk-4.1-dev Candidate:2.52.6-0ubuntu0.24.04.2
libwebkit2gtk-4.0-dev            <- no candidate: the package does not exist on 24.04
libgtk-3-dev          Candidate:3.24.41-4ubuntu1.3
libayatana-appindicator3-dev Candidate:0.5.93-1build3
shellcheck            Candidate:0.9.0-1
yamllint              Candidate:1.33.0-1
lintian               Candidate:2.117.0ubuntu1.6
squashfs-tools        Candidate:1:4.6.1-1build1
librsvg2-bin          Candidate:2.58.0+dfsg-1ubuntu0.1
patchelf              Candidate:0.18.0-1.1build1
dpkg-dev              Candidate:1.22.6ubuntu6.7
fakeroot              Candidate:1.33-1
```

So on 24.04 there is only WebKitGTK 4.1 — every `wails build` invocation must carry
`-tags webkit2_41` (Wails v2 defaults to linking the 4.0 API), and the `.deb` must depend on the
4.1 runtime package. That tag lives in the Makefile so no one has to remember it. The runtime
package naming question (t64 suffix or not on noble) I will answer empirically later, from the
built dev image, instead of guessing.

I also resolved the GitHub Actions SHAs (see Decisions below for the mixup that almost got a
wrong tag pinned).

```text
actions/checkout v7.0.1        -> 3d3c42e5aac5ba805825da76410c181273ba90b1
actions/upload-artifact v7.0.2 -> cf430e030ddbb5b0abf93d22962f4752f3646cd9
actions/download-artifact v8.0.2 -> 9000827ccba6bdab643e8b6fd33ac0654aef8333
```

Each was dereferenced through `git/ref/tags/<tag>` (they are lightweight tags pointing straight at
commits, so no annotation hop was needed).

## Decisions

| Decision | Why | Alternatives |
| -------- | --- | ------------ |
| Pin the base image by its OCI **index** digest | The digest `docker pull` prints on arm64 is the platform manifest digest and would break amd64 CI builds; the index digest resolves on both | tag-only (unpinned), per-arch digests (breaks multi-arch) |
| Go + Node via official tarballs with hardcoded sha256 | Reproducible and offline-verifiable; upstream publishes checksums for both | NodeSource apt repo (no checksum story, moves under us) |
| Wails/actionlint/govulncheck via `go install pkg@version` | The Go module proxy verifies module content against sum.golang.org — checksum verification for free, exact version pinning | vendoring tarballs; apt (has none of them) |
| linuxdeploy for the AppImage, no appimagetool | linuxdeploy bundles the AppImage plugin (`--output appimage`) and publishes aarch64 + x86_64 builds, so the same script works on my arm64 Mac and on amd64 CI | appimagetool (more manual AppDir work) |
| linuxdeploy pinned by release tag only | Upstream publishes no checksums (verified: no .sha256 assets, nothing in the release body) — tag pinning is the best available; noted honestly | TOFU hardcoding our own observed hash (pretends to be a checksum) |
| Dev image is built once in CI and passed to downstream jobs as a zstd'd `docker save` artifact | Validates Dockerfile.dev as its own CI job and avoids building the ~2 GB image four times per run | rebuild per job (wasteful), GHCR push (needs secrets/registry plumbing not in scope) |
| Snap is built only in the release workflow, best-effort (`continue-on-error`) | I cannot run snapd/LXD here; snapcore/snapcraft destructive-mode in Docker is the standard CI pattern but is untestable from this Mac before the merge | pretend it's tested (no), skip snap entirely (deliverable requires the script + yaml) |
| "Dependency checks" = govulncheck + `go mod verify` + `npm audit --audit-level=critical` | That's the SIP-shaped subset that applies to this repo; a lockfile-cooldown validator needs a committed lockfile first (WP2 owns `frontend/package-lock.json`) | importing mithra's whole SIP chain (out of scope for v1, noted for the future) |

## What is left

(to be filled as work proceeds)

## How to verify

(to be filled at the end, with real command output)
