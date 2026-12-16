# ADR-010: Dev image and per-format packaging quirks

Status: Accepted

## Context

All RuinTan tooling runs in one Docker dev image (Ubuntu 24.04, digests and tarballs SHA-pinned in `Dockerfile.dev`); no Go, Node or Wails on developer machines. ADR-001 already notes that WebKitGTK 4.0 vs 4.1 differs across Ubuntu releases and packaging must declare the right dependency per target. One desktop file is shared across .deb, AppImage and snap, but the three runtimes resolve `Icon=` and the window class differently — measured on the real binary under Xvfb, not assumed. Evidence and probes: `docs/journal/packaging-ci.md`.

## Decision

- Wails builds with `-tags webkit2_41` everywhere; noble ships WebKitGTK 4.1 only.
- `make build` seeds `frontend/dist/gitkeep` when the directory is missing: wails 2.17.3's own embed bootstrap (`CreateEmbedDirectories`) loads the project without build tags, so it cannot see the `//go:embed all:frontend/dist` that lives behind the `wails` tag in main.go, and bindings generation then fails on a clean checkout. The real vite build replaces the placeholder.
- `Icon=ruintan` (bare XDG name) for deb and AppImage; the snap's copy is rewritten to the in-snap absolute path because snapd does no host icon-theme lookup.
- `StartupWMClass=Ruintan` for deb and snap: Wails sets no program name (`options.Linux.ProgramName` unset), so GTK derives the class from argv[0]'s basename (`ruintan`) with the first letter uppercased.
- The AppImage's copy is rewritten to the AppImage's own file name: the type-2 runtime preserves argv[0] through AppRun, so a FUSE launch reports the file name as the class (extract-and-run reports `AppRun`).
- If `options.Linux.ProgramName` is ever set, the class becomes stable for every launch mode and the rewrites collapse to that one value.
- govulncheck stays >= v1.11.0: v1.1.4's vendored x/tools SSA builder panics on this codebase (`unexpected expr: *ast.KeyValueExpr`).
- The dev image's apt layer retries the whole `apt-get update && apt-get install` up to 3 times, each attempt with fresh indexes, plus `Acquire::Retries "3"` in an apt.conf.d snippet: Ubuntu's security mirrors have served indexes whose packages the pool then 404'd (3 of 4 CI runs on this branch), and different edges disagree with each other and with the index. Retrying tolerates the inconsistency without pinning package versions or changing mirrors.
- Generated `frontend/wailsjs/` and `frontend/package.json.md5` are gitignored and excluded from eslint and prettier.

## Consequences

- Renaming the AppImage file breaks dock/window matching until ProgramName is set.
- The snap's class is expected-but-unverified: CI has no snapd.
- Every pin (image digests, action SHAs, tool versions) must be re-resolved on upgrade, not assumed compatible.
- A mirror outage beyond the apt retries still fails the image build loudly — that is deliberate; re-run when the archive recovers.
