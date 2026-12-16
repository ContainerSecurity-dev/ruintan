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
*(True when this branch started. The Day 2 review round rebased onto merged WP1+WP2 and
re-verified everything against the real binary — Day 1 sections keep their original narrative.)*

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
| govulncheck | `v1.11.0` | `proxy.golang.org/golang.org/x/vuln/@latest` (the releases API stops at v1.1.4) | Go module checksum DB |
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

### Day 1 — the dev image builds for real

First attempt died on `E: Unable to locate package libfuse2-2`: noble has **no fuse2 package at
all** (only fuse3). I dropped it — inside containers AppImages run extracted anyway
(`APPIMAGE_EXTRACT_AND_RUN=1`), so nothing needs it. Lesson: verify package names against the
archive, never memory.

Second attempt built green on arm64 in about four minutes:

```text
#9 + APPIMAGE_EXTRACT_AND_RUN=1 /usr/local/bin/linuxdeploy --version
#9 linuxdeploy version 1-alpha (git commit ID cc7b864), GitHub actions build 331 built on 2025-11-07 19:42:17 UTC
#11 naming to docker.io/library/ruintan-dev:latest done
```

### Day 1 — lint, vet, tests and the failure paths

`make lint` (shellcheck + yamllint + actionlint, all inside the image) needed three fixes:
`# shellcheck source=SCRIPTDIR/common.sh` directives so shellcheck follows the sourced helpers
(SC1091), and `MAINTAINER` moved out of common.sh into build-deb.sh (SC2034 — each file is checked
standalone). yamllint's default comment rule wanted two spaces before `#`, which fights the
mandated `@<sha> # vX` pinning style; I relaxed exactly that sub-rule
(`comments: {min-spaces-from-content: 1}`) in the Makefile, not the pin style. First try I even
guessed the option name wrong (`min-spaces-before-comment` → `min-spaces-from-content`).

`go vet ./...` and `go test ./...` pass on the scaffold (domain + provider, no test files yet —
those come with WP1). The pre-merge failure paths all behave:

```text
$ make test-frontend
frontend/ is missing - WP2 (wp/2-frontend) has not merged yet; nothing to test
$ make build
main.go and wails.json come from WP1 (wp/1-backend), frontend/ from WP2 (wp/2-frontend); until both merge, wails build cannot run
$ make package
packaging: no app binary at build/bin/ruintan - run 'make build' first. ...
```

### Day 1 — deb and AppImage machinery, verified with a stub binary

I could not build the real app (WP1/WP2 missing), so I compiled a stub that *links WebKitGTK 4.1
and GTK3* (`gcc stub.c -Wl,--no-as-needed $(pkg-config webkit2gtk-4.1)`) — my first stub linked
only libc because Ubuntu's default `--as-needed` dropped the unused libs. With the realistic
NEEDED set, `dpkg-shlibdeps` produced the true Depends line:

```text
Depends: libatk1.0-0t64 (>= 1.12.4), libc6 (>= 2.34), libcairo-gobject2 (>= 1.10.0), libcairo2 (>= 1.2.4),
 libgdk-pixbuf-2.0-0 (>= 2.22.0), libglib2.0-0t64 (>= 2.16.0), libgtk-3-0t64 (>= 3.0.0), libharfbuzz0b (>= 0.6.0),
 libjavascriptcoregtk-4.1-0, libpango-1.0-0 (>= 1.14.0), libpangocairo-1.0-0 (>= 1.14.0), libsoup-3.0-0 (>= 2.4.0),
 libwebkit2gtk-4.1-0 (>= 2.5), zlib1g (>= 1:1.1.4)
```

That also settled the t64 question empirically: webkit2gtk has **no** t64 suffix on noble, gtk3 and
glib do. `dpkg -i` inside the dev image then reports `Status: install ok installed` with
`/usr/bin/ruintan` in place. Lintian forced two real fixes: reference
`/usr/share/common-licenses/Apache-2.0` instead of embedding the license text, and strip the
binary (`strip --strip-unneeded`); remaining tags are the benign `initial-upload-closes-no-bugs`
and `no-manual-page`.

linuxdeploy then built a genuine AppImage in the container:

```text
packaging: built /src/dist/RuinTan_0.1.0-test_aarch64.AppImage
Exportable Squashfs 4.0 filesystem, zstd compressed ... Filesystem size 66353.80 Kbytes
```

Notes from that run, all acted on: the plugin prefers `LDAI_OUTPUT`/`LINUXDEPLOY_OUTPUT_VERSION`
over the legacy `$OUTPUT`/`$VERSION` (switched); `Development;System;` in the desktop file triggers
a "more than one main category" hint (now just `Development;`); and appimagetool wants AppStream
metainfo (added `packaging/assets/ruintan.metainfo.xml`, installed by all three builders, plus
`desktop-file-utils` and `appstream` in the dev image to validate it). One supply-chain gap I
cannot close upstream: appimagetool downloads the type-2 runtime from
`AppImage/type2-runtime/releases/download/continuous` at build time — no checksum, no pin, and it
is *continuous*. Documented here; a pinned runtime would need vendoring the runtime file.

Bug I found in my own build-all.sh while testing: artifacts from earlier runs (different versions)
leaked into `SHA256SUMS`, and entries carried a `./` prefix. build-all.sh now clears old
artifacts first and emits bare filenames:

```text
61df7f2d17bcd14652d1ed5256bbb8848a290ad44f36c4114a7c5a91073b1fd2  RuinTan_0.1.0-test_aarch64.AppImage
dae83747c083af2b0e8364e9d50870c71bd6808b501abe5cd38bc5ffc91a4c00  ruintan_0.1.0-test-1_arm64.deb
```

Wiring `appstreamcli validate` + `desktop-file-validate` into build-deb.sh caught a real spec issue
on its first run (exit 3 — warnings are errors there): my component ID
`io.github.containersecurity-dev.ruintan` tripped `cid-rdns-contains-hyphen`, because reverse-DNS
labels must not contain hyphens and the GitHub org name has one. There is no way to keep the
GitHub-page-style ID and be validator-clean, so the metainfo now uses
`dev.containersecurity.ruintan` (mirrors the org name without the hyphen) plus a `<developer>`
element. After the fix: `Validation was successful: infos: 1, pedantic: 1` — the remaining
`content-rating-missing` info is optional OARS metadata. The deb re-build ran green end to end.

### Day 1 — snapcraft in a container: four attempts and a legacy image

My decisions table originally said the snap was "untestable from this Mac" (snapd/LXD don't run in
Docker Desktop). That was too pessimistic: `snapcore/snapcraft:stable` is amd64-only but
destructive mode needs neither snapd nor LXD, so `docker run --platform linux/amd64` under
Rosetta/QEMU can build the snap for real. Staging a scratch project dir (not the worktree —
destructive mode writes `parts/`, `stage/`, `prime/` into the project) with `dist/snap-root` and
`snap/snapcraft.yaml`, exactly the layout release.yml produces, then running snapcraft gave:

Attempt 1 failed schema validation — `'adopt-info' is a required property or 'version' is a
required property`. A bare `version-script` is not a valid top-level property; it must hang off a
part that the top-level `adopt-info` names. Attempt 2 got one step further and failed with
`Additional properties are not allowed ('version-script' was unexpected)` — the `dump` plugin
does not accept `version-script` at all. The core24 way is `craftctl set version=…` inside the
part's `override-pull`.

That fix also let me delete the most fragile line in release.yml: it had pinned the release
version by sed-editing the version-script inside the yaml. Now the version travels as the
`SNAPCRAFT_VERSION` environment variable (snapcraft's part steps inherit the container
environment), with `git describe` as the fallback for local builds from a real checkout:

```yaml
override-pull: |
  craftctl default
  if [ -n "${SNAPCRAFT_VERSION:-}" ]; then
    v="${SNAPCRAFT_VERSION}"
  else
    v="$(git describe --tags --always --dirty 2>/dev/null | sed 's/^v//')"
  fi
  craftctl set version="${v:-0.0.0}"
```

Outcome of the third attempt is recorded below.

Attempt 3 exposed the real problem with the image, not the yaml:

```text
The following snaps are required but not installed as snapcraft is running inside docker
or podman container: core24.
...
/bin/sh: 26: craftctl: not found
```

`snapcore/snapcraft` is the *legacy* docker image (its docs still talk about core16/18, and the
Docker Hub tags look untouched for years). The current Canonical-recommended container images are
the **snapcraft rocks**, `ghcr.io/canonical/snapcraft` — and the `8_core24` tag is built for
exactly this: an Ubuntu 24.04 image where snapcraft 8 builds core24 snaps in destructive mode
(`--privileged` is required for overlayfs during the prime step, per Canonical's own CI scripts).
Two bonuses: the rock is multi-arch (amd64 *and* arm64), so my smoke test now runs natively instead
of emulated, and its pebble entrypoint passes container arguments straight to snapcraft —
`docker run <image> snapcraft --destructive-mode` is a usage error; the invocation is
`docker run <image> --destructive-mode`. I verified the argument convention empirically
(`--version` alone prints `snapcraft 8.14.5`; passing `sh -c …` exits 64).

release.yml and the snap README now use the rock, digest-pinned the same way as the dev image's
base (`:8_core24@sha256:f51fc5…`, tag kept for human readability, digest authoritative).

### Day 1 — amd64 parity: emulation cannot exec AppImages

CI runs amd64 natively, my Mac builds it emulated — worth proving the Dockerfile works for both.
The first amd64 attempt failed in `apt-get` (exit 100; a transient emulation hiccup — a plain
retry got past it). The retry sailed through apt, Go, Node and the `go install` tools… and died
at linuxdeploy:

```text
+ APPIMAGE_EXTRACT_AND_RUN=1 /usr/local/bin/linuxdeploy --version
/bin/sh: 1: /usr/local/bin/linuxdeploy: Exec format error
```

That was worth investigating rather than shrugging off. Two probes isolated it: a static
`busybox:amd64` image runs fine under emulation (`amd64-elf-ok`), and the downloaded
linuxdeploy-x86_64.AppImage is a perfectly valid `ELF 64-bit LSB pie executable, x86-64,
static-pie linked` — 19.4 MB, correct file. Conclusion: Docker Desktop's binfmt emulation execs
static ET_EXEC amd64 ELFs but **not static-PIE ones** — and every type-2 AppImage runtime is
static-pie by design. I reproduced it in a bare `--platform linux/amd64 ubuntu:24.04` container.

The fix is not "skip the check on amd64" — CI is native amd64, where exec works, and weakening CI
for a purely local reason would be backwards. The Dockerfile now verifies the download's ELF
machine type with `file` (`x86-64` / `aarch64` per target arch) instead of exec-ing it at
image-build time; the functional check happens where it matters, in `build-appimage.sh` when
linuxdeploy actually runs. After that, the amd64 image builds green.

### Day 1 — snap, attempts 4–6: the macOS bind mount is not a Linux filesystem

With the rock, snapcraft finally accepted the yaml and pulled and built the parts — then failed
staging:

```text
Failed to write attribute 'user.craft_parts.origin_stage_package' on
'/project/parts/runtime/.../libpixman-1.so.0.42.2'
Recommended resolution: Make sure your filesystem supports extended attributes.
```

`/project` was a Docker Desktop bind mount from macOS, and Linux `user.*` xattrs do not survive
the virtiofs bridge. GitHub runners have a native filesystem, so release.yml is correct as
written — this is a local-verification problem only. Workaround for the smoke test: `docker cp`
the project into the container (native overlayfs) and run snapcraft there.

One subtlety the workaround exposed: inside the rock, `craftctl` lives at
`/usr/libexec/snapcraft/craftctl`, which is on the PATH of the pebble `snapcraft` *service* but
not the image's default PATH. Via `docker run` (pebble path) scriptlets find craftctl; via
`docker exec` they do not, and the override-pull fails with `craftctl: command not found`. CI
uses `docker run`, so it gets the right PATH; my exec-based workaround needs
`PATH=/usr/libexec/snapcraft:$PATH` prepended.

### Day 1 — snap, attempt 6: a real 129 MB snap

```text
Packed ruintan_0.1.0-test_arm64.snap
snapcraft-exit=0
```

And the packed metadata is exactly right:

```text
name: ruintan
version: 0.1.0-test        <- SNAPCRAFT_VERSION passed through to the scriptlet, as designed
confinement: strict
grade: devel
plugs: [... desktop, x11, wayland, network,] docker
```

The build itself only linter-flagged two things, both explainable. 24 "unused library" entries
(libunwind, libvulkan, …) come from staging the whole WebKitGTK/GTK runtime closure while the stub
binary links none of it — the real Wails binary will use them. And one real finding:

```text
Icon 'ruintan' specified in desktop file not found in prime directory
```

The icons *were* in prime at `usr/share/icons/hicolor/{256x256,scalable}/apps/ruintan.{png,svg}`,
but snapcraft's desktop-file linter wants an in-snap path it can resolve — snapd does no host
icon-theme lookup. Canonical's own docs show the pattern: rewrite the bare `Icon=` name to an
absolute path inside the snap. That sed now runs in build-snap.sh *on the snap's copy only* —
the deb and AppImage keep the bare XDG name, which is correct for them (an absolute `/usr/...`
path would be wrong inside a mounted AppImage).

Attempt 7 rebuilt with that fix: `Packed ruintan_0.1.0-test_arm64.snap`, exit 0, and the icon
warning is gone. Only the stub-explained "unused library" notes remain.

### Day 2 — review round: the real binary replaces the stub

The PR review landed together with WP1 (PR #2) and WP2 (PR #3) merging into main, and rightly
called out that everything so far rested on a stub. This branch rebased onto origin/main
(clean — WP1/WP2 never touched the packaging/CI surface) and the whole pipeline was re-run
against the real merged tree. Items marked "(review)" came from the review.

**Pre-merge guards removed (review: a deleted file would have produced a green build).** The
Makefile's GO_PRECHECK — which fabricated `frontend/dist/index.html` so vet could pass — is
gone after disproving its premise: `main.go` sits behind `//go:build wails` and `main_stub.go`
builds without tags, so vet and tests on the default tag set pass with *no* frontend/dist at
all. The ci.yml frontend/build skips and release.yml's "must be merged" exit-0 are deleted;
the build job now also runs `go vet -tags "wails,webkit2_41"` for real after `make build` has
produced the frontend, and uploads the binary with `if-no-files-found: error`.

**`./...` no longer walks into node_modules (review caught
`frontend/node_modules/flatted/golang/pkg/flatted` in go test output).** Confirmed with
`go list`: `./...` is 6 packages — the module's 5 plus flatted's vendored Go package;
`. ./backend/...` is exactly the module's own 5. `make vet`, `make test-backend` and the CI
govulncheck step all use the explicit set. No ADR needed: the Makefile carries a two-line
comment.

**The real binary.** `make build` produces an 11 MB Wails binary; run headless it reaches the
Wails GTK frontend (`panic: failed to init GTK` — exactly what a display-less container
should do). Packaging it changed one earlier conclusion: the deb's `Depends` is *leaner* than
the stub's:

```text
real:  libc6, libgdk-pixbuf-2.0-0, libglib2.0-0t64, libgtk-3-0t64,
       libjavascriptcoregtk-4.1-0, libsoup-3.0-0, libwebkit2gtk-4.1-0
stub:  …plus libatk1.0-0t64, libcairo2, libcairo-gobject2, libharfbuzz0b,
       libpango-1.0-0, libpangocairo-1.0-0, zlib1g
```

The stub's plain-gcc link kept those as direct NEEDED entries; the real cgo binary does not.
They remain satisfied transitively (`libgtk-3-0t64` pulls atk/cairo/pango), so the package
still installs cleanly — and the t64 findings are unchanged.

**StartupWMClass, decided by measurement (review challenged the `RuinTan` guess).** Wails v2
has no window-class option; it calls `g_set_prgname` only when `options.Linux.ProgramName` is
set (frontend.go:244 in v2.17.3), and WP1's main.go doesn't set it — so the class is GDK's
default: prgname from argv[0]'s basename with the first letter uppercased. Measured on the
real binary under Xvfb in the dev image:

```text
$ DISPLAY=:99 ./build/bin/ruintan &
$ xprop -name RuinTan WM_CLASS WM_NAME
WM_CLASS(STRING) = "ruintan", "Ruintan"
WM_NAME(STRING) = "RuinTan"
```

The desktop file now says `StartupWMClass=Ruintan` (was `RuinTan` — wrong). On Wayland the
app_id is the bare prgname (`ruintan`), which matches the desktop file name. No WP1
coordination is needed after all; the PR text that asked for one was based on a Wails option
that does not exist.

**…but the AppImage's class is not the deb's (found checking the AppImage the same way).**
The type-2 AppImage runtime preserves argv[0] through linuxdeploy's compiled AppRun, so the
class depends on *how the app is launched*. Measured on the real AppImage under Xvfb:

```text
$ ./RuinTan_0.1.0-test_aarch64.AppImage                 # FUSE mode (the desktop case)
$ xprop -name RuinTan WM_CLASS
WM_CLASS(STRING) = "RuinTan_0.1.0-test_aarch64.AppImage", "RuinTan_0.1.0-test_aarch64.AppImage"
$ APPIMAGE_EXTRACT_AND_RUN=1 ./RuinTan_…AppImage        # container/sandbox case
WM_CLASS(STRING) = "AppRun", "AppRun"
```

So `build-appimage.sh` now rewrites `StartupWMClass` to the AppImage's own filename on the
AppImage's copy of the desktop file (same pattern as the snap's Icon rewrite) — the deb and
snap copies keep `Ruintan`. Caveat, stated plainly: if a user renames the AppImage file, the
match breaks. The durable fix is WP1 setting `options.Linux.ProgramName`, which makes Wails
call `g_set_prgname` and pins the class for *every* launch mode — that is the one real
coordination point, and it replaces the incorrect one this PR used to carry.

**govulncheck v1.1.4 panics on the merged code.** The CI dependency step died with
`panic: unexpected expr: *ast.KeyValueExpr` deep in the x/tools 0.29 SSA builder —
`go mod verify` passes, the crash comes while building the callgraph. The golang/vuln
*releases* API tops out at v1.1.4 (newer tags never got GitHub release objects), but the
module proxy's latest tag is **v1.11.0** (2026-12-10). `go install …@v1.11.0` →
`No vulnerabilities found. exit=0`. Dockerfile.dev is bumped with a comment to keep it
>= v1.11.0.

**Running the real sequence exposed a WP1×WP2 seam.** After `wails build`, generated
`frontend/wailsjs/` exists, and `make test-frontend` fails with 89 eslint errors: the
generated `.js` files fall outside WP2's `**/*.{ts,tsx}` browser-globals block
(`'window' is not defined`), and `models.ts`/`runtime.d.ts` trip no-namespace and
no-explicit-any. WP2 never saw this — their branch never ran a wails build. Fix: `wailsjs`
joins the eslint and prettier ignores, and `frontend/wailsjs/` + `frontend/package.json.md5`
are gitignored — generated artifacts must not be linted or committed. No WP1/WP2 code was
touched.

**Snap rebuilt from the corrected snap-root (attempt 8).** `make package` regenerates
snap-root from the fixed desktop file, so the snap was rebuilt with the proven rock recipe:
`Packed ruintan_0.1.0-test_arm64.snap`, exit 0 — 132.7 MB (the stub-era snap was 129; the
real binary and its embedded frontend account for the difference). The prime directory
confirms the packed snap carries `Icon=/usr/share/icons/hicolor/scalable/apps/ruintan.svg`
and `StartupWMClass=Ruintan`.

**The packaging decisions got an ADR — renumbered to ADR-010.** The per-format desktop-file
rules (Icon resolution, window class per launch mode) and the dev-image pins live in
`docs/adr/adr_010_dev_image_and_packaging.md`; the packaging scripts' comments point at it.
It was drafted as ADR-003 before I learned WP4 (PR #1) owns adr_003 through adr_007, so it was
renumbered with `git mv` and every reference updated. ADR-001's WebKitGTK consequence is the
one it builds on; it references no ADR-006.

### Day 3 — ci.yml runs on GitHub for real, and finds a bug no local run could

The branch's pushes finally triggered real GitHub runs, and the first one failed — not in the
suspected places (the 3.5 GB dev-image artifact uploaded fine; Lint, Go and Frontend were all
green, npm audit included) but in the **Wails build** job:

```text
run 49842217227 (first-round branch state merged into main):
  X Wails build in 2m16s   Dev image 3m42s, Go 59s, Lint 49s, Frontend 1m31s
  Generating bindings: ERROR
  main.go:17:12: pattern all:frontend/dist: no matching files found
```

Reproduced locally in one line (`rm -rf frontend/dist && make build` → the same error), which
also exposed why every earlier local build had passed: my working tree carried a leftover
`frontend/dist` — originally fabricated by the old GO_PRECHECK guard — so `go:embed` was never
exercised against a clean tree. The guard I removed in the review round had been silently
propping up the build.

Root cause, traced in the wails v2.17.3 module source (`pkg/commands/build/build.go`): the CLI
creates missing embed directories before generating bindings — but `CreateEmbedDirectories`
calls `staticanalysis.GetEmbedDetails`, which runs `packages.Load` **without build tags**. With
`main.go` behind `//go:build wails` (and tagless `main_stub.go` carrying the package), wails
never sees the `//go:embed all:frontend/dist` directive, creates nothing, and then bindings
generation — which *does* apply `[wails,webkit2_41]` — fails on the missing pattern.

Fix, in the Makefile's build target: seed `frontend/dist/gitkeep` (the exact name wails itself
uses) when the directory is missing, then run wails build; the vite build wipes and replaces the
placeholder (`frontend/dist` afterwards contains only the real `index.html` + `assets`).
Recorded in ADR-010. Verified locally on a clean tree:

```text
$ rm -rf frontend/dist && make build && make vet-wails
Built '/src/build/bin/ruintan' in 13.836s.
verify-exit=0
```

The fix run, watched to completion on GitHub — **all five jobs green**:

```text
run 49846913462 (commit 4aa46cc) · https://github.com/ContainerSecurity-dev/ruintan/actions/runs/49846913462
  ✓ Dev image    5m11s   (image built, exported, re-imported from the artifact by 4 jobs)
  ✓ Lint         1m17s   (shellcheck + yamllint + actionlint)
  ✓ Go           1m10s   (vet, tests, go mod verify, govulncheck v1.11.0)
  ✓ Frontend     1m8s    (npm ci, eslint, 48 vitest tests, prettier, npm audit)
  ✓ Wails build  2m0s    (make build on a clean checkout, vet-wails, binary upload)
  artifacts: dev-image, app-binary
```

Note what that run proves beyond the fix: this was **native amd64** — the dev image, the cgo
Wails build against WebKitGTK 4.1, govulncheck v1.11.0 and the whole frontend battery all ran
on a real amd64 runner, not the Mac's emulation. The two earlier runs (49842217227 on the
first-round branch, 49845722298 on the review-round push) were cancelled/failed and superseded
by the concurrency group.

**A mirror race, twice — and a decision not to code around it.** The journal push (220faa9)
then failed a build no code change could reach: the Dev image job died on 404s for
`python3.12_3.12.3-1ubuntu0.19` — a package the image does not even list; it rides in as a
yamllint dependency. security.ubuntu.com was serving metadata that still referenced 0.19
while the pool 404'd the file: the first attempt raced a fast mirror (271 MB fetched in 23s),
and the re-run's slow fetch (271 MB in 4min 1s) widened the window and hit the same purge.
After the rollout window closed the pool served 0.19 again (HTTP 200), so no Dockerfile change
was made at first — the race looked transient, and a retry loop seemed like it would blur
genuine failures. The decided next step, if it ever recurred, was a fresh `apt-get update`
between attempts. (It did recur — the reversal below is review-driven.) The re-run after
the window closed is green:

```text
run 49848832636 (commit 220faa9) · https://github.com/ContainerSecurity-dev/ruintan/actions/runs/49848832636
  ✓ Dev image    7m25s   ✓ Go           3m55s
  ✓ Wails build  1m30s   ✓ Lint         2m34s
  ✓ Frontend     3m23s   artifacts: dev-image, app-binary
```

**It recurred, and the reviewer reversed my call (review-driven change).** The next push
(cb66ef3) failed the same way in run
[49853522260](https://github.com/ContainerSecurity-dev/ruintan/actions/runs/49853522260) —
**3 failures in 4 runs** on this branch. The reviewer's probes from their machine:
`security.ubuntu.com` 404s `python3.12-minimal_3.12.3-1ubuntu0.19_amd64.deb` while
`archive.ubuntu.com` 200s it, and the security index they fetched lists 0.18 while the
runners' metadata said 0.19. The security mirrors are inconsistent with each other and with
the index the runners got — a persistent inconsistency, not a rare race. My earlier "no
Dockerfile change" call is reversed.

The apt layer in Dockerfile.dev now retries (ADR-010): each of up to 3 attempts clears
`/var/lib/apt/lists/*`, re-runs `apt-get update`, then `apt-get install
--no-install-recommends`; 15 s between attempts; a loud failure after the third; and
`Acquire::Retries "3"` sits in `/etc/apt/apt.conf.d/80-retries` for per-file network errors.
Still one layer, lists cleaned up at the end, no version pins, no mirror changes. The loop's
logic was proven by running the *exact* Dockerfile command with a fake `apt-get` on PATH —
first the CI failure mode (update ok, install 404ing twice), then the always-fail path:

```text
$ docker run --rm -v "$PWD":/src -v "$TMP":/t -w /src ruintan-dev sh /t/test-apt-loop.sh
== test 1: update ok, install 404s twice, succeeds on attempt 3 ==
fake apt-get update (invocation 1)
fake apt-get install ... (invocation 2)
apt attempt 1/3 failed - retrying with fresh indexes
fake apt-get update (invocation 3)
fake apt-get install ... (invocation 4)
apt attempt 2/3 failed - retrying with fresh indexes
fake apt-get update (invocation 5)
fake apt-get install ... (invocation 6)
test1-exit=0 ok-attempt=6 invocations
== test 2: always fails - must exit non-zero after 3 attempts ==
apt attempt 1/3 failed - retrying with fresh indexes
apt attempt 2/3 failed - retrying with fresh indexes
apt attempt 3/3 failed - retrying with fresh indexes
test2-exit=1
ALL-LOOP-TESTS-PASSED
```

Honest limit, stated plainly: this makes the build *tolerant of mirror inconsistency* — a
persistent archive problem (every index the retry fetches still 404ing) fails the build
loudly after three attempts, by design.

The changed layer was also built for real, emulated amd64 (the CI architecture):

```text
$ docker build --platform linux/amd64 -f Dockerfile.dev -t ruintan-dev-amd64 .
#5 [2/7] RUN printf 'Acquire::Retries "3";\n' > /etc/apt/apt.conf.d/80-retries && ok= \
       && for i in 1 2 3; do ... done && [ "$ok" = yes ] && rm -rf /var/lib/apt/lists/*
#6 [3/7] ... go version go1.27.5 linux/amd64
#8 [5/7] RUN go install ... golang.org/x/vuln/cmd/govulncheck@v1.11.0 ... && govulncheck -version
#11 naming to docker.io/library/ruintan-dev-amd64:latest done
build-exit=0
```

From this machine's edge the mirror was consistent, so the layer passed on attempt 1 (no
`apt attempt N failed` lines) — the retry paths stay unexercised locally, which is exactly why
the fake-apt test above drives them. This is also the first amd64 image carrying govulncheck
v1.11.0.

## Surprises and problems

1. **The SHA mixup that almost shipped.** I batched four `gh api repos/actions/*/releases/latest`
   calls in one shell line and then misread which line belonged to which repo: I first tried to
   resolve `upload-artifact` at tag `v8.0.2` (which is download-artifact's tag). The git-ref
   lookup 404'd instead of silently pinning something wrong, and re-running the queries one repo
   at a time gave the truth: upload-artifact latest is v7.0.2. The lesson is procedural —
   resolve one action at a time, and let the 401/404 you get from a wrong tag be the tripwire
   it is.
2. **Wails v3 has gone stable** (`releases/latest` = v3.1.0) even though ADR-001 says "v3 still
   alpha". The contract pins v2; I took the newest v2 tag (v2.17.3). A future v3 migration is
   its own decision, not something WP3 does in passing.
3. **noble has no fuse2 package** — broke the first image build. AppImages inside containers run
   extracted (`APPIMAGE_EXTRACT_AND_RUN=1`), so it was unnecessary anyway.
4. **The t64 transition is inconsistent**: `libwebkit2gtk-4.1-0` (no suffix) but
   `libgtk-3-0t64` and `libglib2.0-0t64` on 24.04. Guessing would have produced an uninstallable
   deb. `dpkg-shlibdeps` now derives the real set from the binary at build time; the hardcoded
   fallback matches what I observed in the noble archive.
5. **Ubuntu's default linker `--as-needed`** silently dropped webkit from my stub's NEEDED set —
   the first "smoke test" proved nothing until I rebuilt with `-Wl,--no-as-needed`.
6. **appimagetool pulls its runtime from a `continuous` release** at build time (no pin, no
   checksum upstream). Noted as an accepted gap; fixing it means vendoring the type-2 runtime
   file into the image.
7. **Component IDs are stricter than domain names.** `appstreamcli validate` treats warnings as
   errors, and RDNS component IDs may not contain hyphens — so the hyphenated GitHub org name
   cannot appear verbatim in the ID. `dev.containersecurity.ruintan` is the compromise; anyone
   publishing to Flathub/snap-store later should confirm they are happy with that ID first.


## Decisions

| Decision | Why | Alternatives |
| -------- | --- | ------------ |
| Pin the base image by its OCI **index** digest | The digest `docker pull` prints on arm64 is the platform manifest digest and would break amd64 CI builds; the index digest resolves on both | tag-only (unpinned), per-arch digests (breaks multi-arch) |
| Go + Node via official tarballs with hardcoded sha256 | Reproducible and offline-verifiable; upstream publishes checksums for both | NodeSource apt repo (no checksum story, moves under us) |
| Wails/actionlint/govulncheck via `go install pkg@version` | The Go module proxy verifies module content against sum.golang.org — checksum verification for free, exact version pinning | vendoring tarballs; apt (has none of them) |
| linuxdeploy for the AppImage, no appimagetool | linuxdeploy bundles the AppImage plugin (`--output appimage`) and publishes aarch64 + x86_64 builds, so the same script works on my arm64 Mac and on amd64 CI | appimagetool (more manual AppDir work) |
| linuxdeploy pinned by release tag only | Upstream publishes no checksums (verified: no .sha256 assets, nothing in the release body) — tag pinning is the best available; noted honestly | TOFU hardcoding our own observed hash (pretends to be a checksum) |
| Dev image is built once in CI and passed to downstream jobs as a zstd'd `docker save` artifact | Validates Dockerfile.dev as its own CI job and avoids building the ~2 GB image four times per run | rebuild per job (wasteful), GHCR push (needs secrets/registry plumbing not in scope) |
| Snap is built only in the release workflow, best-effort (`continue-on-error`), in the digest-pinned `ghcr.io/canonical/snapcraft:8_core24` rock | The rock is Canonical's current recommended container build env for core24 (the old `snapcore/snapcraft` images are legacy and cannot set up the core24 base); building locally with the same image proved the yaml and workflow steps for real | snapcore/snapcraft (legacy, cannot build core24), LXD in CI (nested virtualisation not needed), skip local verification (the smoke test caught three real bugs) |
| "Dependency checks" = govulncheck + `go mod verify` + `npm audit --audit-level=critical` | That's the SIP-shaped subset that applies to this repo; a lockfile-cooldown validator needs a committed lockfile first (WP2 owns `frontend/package-lock.json`) | importing mithra's whole SIP chain (out of scope for v1, noted for the future) |

## What is left

Honest inventory of what this branch does *not* prove:

1. **ci.yml is now proven on GitHub (green, Day 3) — release.yml is not.** release.yml only
   triggers on a `v*` tag, so its first real execution is the first release; its snap job is
   `continue-on-error` by design. The dev-image artifact flow (3.5 GB image, zstd, upload,
   re-import in four jobs) is exercised by every CI run and held up. The Ubuntu
   security-archive mirror inconsistency (Day 3) is now handled by the apt layer's retry loop
   (ADR-010, review-driven); a persistent archive problem beyond the retries still fails the
   build loudly — re-run then.
2. **The snap's window class is expected, not measured.** snapd launches the binary through
   snap-exec, which should preserve the binary's basename (`ruintan`) — hence
   `StartupWMClass=Ruintan` in the snap's desktop file — but there is no snapd in the dev
   image or CI, so it stays unverified on a real host. Same for store publishing: the
   `docker` plug never auto-connects and needs a store declaration
   (packaging/snap/README.md).
3. **appimagetool's AppImage runtime download is unpinned upstream** (a `continuous` release,
   fetched at build time with no checksum) — accepted supply-chain gap, see surprises.
4. **amd64 packaging remains unproven — but amd64 itself no longer is.** CI now builds the
   dev image, the cgo Wails binary and the whole quality battery on native amd64 (Day 3);
   what this Mac could still not exercise is the *packaging* path on amd64 — linuxdeploy and
   appimagetool runtimes never exec under binfmt emulation. The first tagged release covers
   that.
5. **Renaming the AppImage file breaks dock matching.** The type-2 runtime preserves argv[0],
   so the window class is the file name (ADR-010 has the measurements). The durable fix is
   WP1 setting `options.Linux.ProgramName`, which pins the class for every launch mode —
   the one real coordination point, noted in the PR.

## How to verify

Everything below ran for real on this arm64 Mac (Docker Desktop) on the rebased branch, with
WP1 and WP2 merged and the **real** Wails binary. Tools run inside the dev image, never on the
host. The full CI sequence, exactly as ci.yml orders it:

```text
$ make lint && make vet && make test-backend && make test-frontend \
    && make build && make vet-wails
chain-exit=0

$ make test-backend
ok      github.com/ContainerSecurity-dev/ruintan                       0.004s
?       github.com/ContainerSecurity-dev/ruintan/backend/domain        [no test files]
?       github.com/ContainerSecurity-dev/ruintan/backend/provider      [no test files]
ok      github.com/ContainerSecurity-dev/ruintan/backend/provider/local  0.003s
ok      github.com/ContainerSecurity-dev/ruintan/backend/service       0.002s

$ make test-frontend          # npm ci, eslint, vitest, prettier
Test Files  7 passed (7)
     Tests  48 passed (48)
All matched files use Prettier code style!

$ make build
Built '/src/build/bin/ruintan' in 17.105s.       # the real 11 MB binary
```

The package set, proven with `go list` after `npm ci` (node_modules present):

```text
$ go list ./...                # 6 - includes frontend/node_modules/flatted/golang/pkg/flatted
$ go list . ./backend/...      # 5 - exactly the module's own packages
```

The real binary's window class, measured under Xvfb + xprop (transcripts in Day 2):

```text
WM_CLASS(STRING) = "ruintan", "Ruintan"                          # deb launch
WM_CLASS(STRING) = "RuinTan_0.1.0-test_aarch64.AppImage", "..."  # AppImage, FUSE launch
```

Packaging the real binary and checking every format's desktop file:

```text
$ make package VERSION=0.1.0-test
packaging: built /src/dist/ruintan_0.1.0-test-1_arm64.deb
packaging: built /src/dist/RuinTan_0.1.0-test_aarch64.AppImage       # 72.9 MB
packaging: artifacts in /src/dist with SHA256SUMS for version 0.1.0-test

$ dpkg -i dist/ruintan_0.1.0-test-1_arm64.deb && dpkg -s ruintan | grep Status
Status: install ok installed
$ lintian dist/ruintan_0.1.0-test-1_arm64.deb | grep -c '^E:'
0
$ desktop-file-validate packaging/assets/ruintan.desktop \
    && appstreamcli validate packaging/assets/ruintan.metainfo.xml
desktop-file: OK
? Validation was successful: infos: 1, pedantic: 1

deb desktop file:       Icon=ruintan,        StartupWMClass=Ruintan
snap-root desktop file: Icon=/usr/share/icons/hicolor/scalable/apps/ruintan.svg,
                        StartupWMClass=Ruintan
AppImage desktop file:  Icon=ruintan,
                        StartupWMClass=RuinTan_0.1.0-test_aarch64.AppImage
```

The AppImage also *runs*: under Xvfb in a privileged container (libfuse2 + `/dev/fuse`), a FUSE
launch creates the window and reports exactly the class above. The deb's `Depends` comes from
`dpkg-shlibdeps` on the real binary (Day 2 has the stub comparison).

The dev image builds on both architectures:

```text
$ make image                                                    # arm64, ~4 min
$ docker build --platform linux/amd64 -f Dockerfile.dev -t ruintan-dev-amd64 .
                                                                # amd64 (emulated), green
```

The dependency step exactly as CI runs it, with the rebuilt image:

```text
$ docker run --rm -v "$PWD:/src" -w /src "$DEV_IMAGE" sh -c \
    'go mod verify && govulncheck . ./backend/...'
all modules verified
No vulnerabilities found.
Scanner: govulncheck@v1.11.0

$ docker run --rm -v "$PWD:/src" -w /src/frontend "$DEV_IMAGE" npm audit --audit-level=critical
found 0 vulnerabilities
```

The snap builds in the snapcraft rock, from the snap-root the package step produced (details and
macOS caveats in packaging/snap/README.md):

```text
$ docker exec -w /project -e SNAPCRAFT_VERSION=0.1.0-test snapbuild \
    sh -c 'export PATH=/usr/libexec/snapcraft:$PATH; snapcraft --destructive-mode'
Packed ruintan_0.1.0-test_arm64.snap                            # 132.7 MB
```

Every GitHub Action is pinned to a full commit SHA with its tag as a trailing comment; re-check
any of them with:

```text
$ gh api repos/actions/checkout/git/ref/tags/v7.0.1 --jq .object.sha
3d3c42e5aac5ba805825da76410c181273ba90b1
```
