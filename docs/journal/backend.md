# WP1: Go backend (local provider, service, Wails-bound App)

Agent: glm-5.3 (OpenCode)
Started: 2026-12-16

## The goal

Build everything behind the fixed contracts in `backend/domain` and `backend/provider/provider.go`:

1. `backend/provider/local` — the `Provider` implementation on top of `github.com/docker/sandbox-sdk/go`, with status mapping (SDK `unspecified` → domain `unknown`), error mapping (daemon down → `daemon_unavailable`, not found → `not_found`, …), and the SDK behind a small internal interface so tests use fakes.
2. `backend/service` — a thin service over `Provider` that validates input (empty/overlong display names, empty ids, bogus status filters → `invalid_input`).
3. Root `App` with the Wails-bound methods from `docs/plan.md` plus `main.go`/`wails.json`. The frontend does not exist in my branch (WP2 owns `frontend/`), so the Wails entrypoint must not break `go test ./...` in the plain container.
4. Table-driven unit tests with fakes only, plus an optional `integration`-tagged test that skips itself when no daemon answers.

## How it went

### Reading the SDK first

Before writing anything I read the SDK clone (`go/sandboxes.go`, `go/client.go`, `go/errors.go`, `go/local_daemon.go`, `go/transport.go`, `go/operation.go`, `go/list.go`). What matters for the provider:

- `sandbox.NewLocalClient()` returns `*Client` with `.Sandboxes`; `List(ctx, ListSandboxesOptions)` is an `iter.Seq2[*Sandbox, error]`, `Get(ctx, id)`, `Create(ctx, opts...)` with `WithCreateDisplayName`, and `SandboxesClient.Delete(ctx, id)` (by id, no handle needed, "an already-deleted sandbox succeeds" — i.e. idempotent).
- Handles from `List` are **partial**: `SandboxInfo` "omit Environment, Labels, Ports, Endpoint, and Failure until Refresh" (sandboxes.go, doc on `SandboxInfo`). `Get` returns a full handle.
- API errors are `*sandbox.Error` with `errors.Is` sentinels (`ErrNotFound`, `ErrConflict`, `ErrInvalidArgument`, `ErrUnavailable`, …).
- "Daemon not running" is NOT a sentinel: `dialLocalDaemon` wraps `ENOENT`/`ECONNREFUSED` (Unix) or `fs.ErrNotExist` (Windows pipe) in `fmt.Errorf("the local daemon is not running at %s ...: %w")`, and the transport wraps that again. So detection is either errno-based (`errors.Is`) or the wrapper message. I use both, because the SDK is experimental and the string could drift, while the errno check survives the dialer being reached at all.
- `SandboxKit` has both `Ref` and `Name`; the domain wants `kits: string[]`, so the provider maps `Name` with a fallback to `Ref`.
- The SDK repo has **no git tags** (checked the clone: `git tag` is empty), so the dependency is a pseudo-version pinned to the current `main` commit.

Design decisions taken before coding (full table at the bottom):

- The internal seam in `provider/local` is `daemonClient` (List/Get/Create/Delete taking a display-name string) plus `sandboxHandle` (ID/Info/Start/Stop). The real adapter drains the SDK iterator; fakes implement the same two interfaces and hand the provider realistic `sandbox.SandboxInfo` values, so the mapping code is exercised against the SDK's own types without a daemon.
- `Delete` follows the SDK's by-id `Delete` semantics: an already-deleted sandbox is a success, not `not_found`. The UI stays idempotent for free.
- `List` does not `Refresh` each handle (one extra round-trip per sandbox on every 3 s poll would be rude), so labels arrive empty from list summaries; `Get` returns them. Documented in ADR-002.
- `ProviderInfo` has no counterpart in the fixed `Provider` interface, so the service probes with `List(ctx, ListFilter{})`: available = the call returned, message = the daemon error's message otherwise.
- Wails v2 rejects bound-method promises with the error's `Error()` **string**, not a serialized struct, so the `*domain.Error` crosses as `"code: message"` (the format fixed in `backend/domain/errors.go`) and WP2's bridge layer rebuilds `{ code, message }` from it. Journal note for WP2; nothing to change in the contract.

### Toolchain probing (in Docker)

Everything runs through `zsh -lic 'cd /Users/mohammad-ali/Dev/ruintan-wp-1-backend && docker run --rm -v $PWD:/src -w /src golang:1.27 ...'`. First findings:

- Container network works; `go list -m` resolves both `github.com/docker/sandbox-sdk/go@<sha>` (pseudo-version, no tags upstream) and `github.com/wailsapp/wails/v2@latest`.

### The Wails facts that shaped the design (read from the wails v2.17.3 source, in Docker)

I pulled `github.com/wailsapp/wails/v2@v2.17.3` into a module-cache volume and read the actual dispatch path rather than trusting my memory:

- **Errors cross as strings.** `internal/frontend/dispatcher/calls.go`: on a returned error the callback message gets `Err = err.Error()` (a string), and the JS runtime (`internal/frontend/runtime/desktop/calls.js`) rejects with `new Error(message.error)`. v2.17 added `options.ErrorFormatter func(error) any`, but the JS side still does `new Error(...)` on the value, so a returned struct would arrive as `[object Object]`. Conclusion: keep the default and let `*domain.Error.Error()` — `"code: message"`, the format fixed in `backend/domain/errors.go` — cross the bridge. WP2 rebuilds `{ code, message }` by splitting on the first `":"`. Nothing in the fixed contract changes; noted in ADR-002.
- **The asset server finds index.html itself.** `pkg/assetserver/assethandler.go` runs `FindPathToFile(vfs, "index.html")` and `io/fs.Sub`s to that directory, so the standard `//go:embed all:frontend/dist` + `AssetServer: &assetserver.Options{Assets: assets}` works with the dist directory nested in the FS.
- **No build tag is passed by every wails invocation.** `wails build` passes `-tags desktop,production,...`; `wails dev` passes `-tags dev,devtools,...` (it sets `OutputType: "dev"`). BUT both merge `build:tags` from `wails.json` into the tag list (`cmd/wails/build.go` and `cmd/wails/internal/dev/dev.go` both parse `projectConfig.BuildTags`). So the plan is: `main.go` behind `//go:build wails`, a `//go:build !wails` stub that keeps `go vet/test/build ./...` green in a plain container, and `"build:tags": "wails"` in my `wails.json` so every real wails invocation compiles the real entrypoint. No coordination needed from WP3's Makefile or WP2's dev loop.
- **webkit2gtk version on Linux** is selected by the `webkit2_41` tag (`#cgo webkit2_41 pkg-config: webkit2gtk-4.1`); default is 4.0. The dev container (WP3) will decide per distro; for my compile check on Debian trixie (the golang:1.27 base) I need 4.1.

### Writing the code

Structure settled as:

- `backend/provider/local/sdk.go` — the internal seam (`daemonClient`, `sandboxHandle`) + the adapter over `*sandbox.SandboxesClient` + the construction-failure fallback.
- `backend/provider/local/provider.go` — `Provider` implementing the fixed interface.
- `backend/provider/local/mapping.go` — status/kit/label mapping.
- `backend/provider/local/errors.go` — SDK→domain error mapping.
- `backend/service/service.go` — validation + `ProviderInfo` probe.
- `app.go` (untagged), `main.go` (`//go:build wails`), `main_stub.go` (`//go:build !wails`), `wails.json`.

### Dead ends and surprises while building

1. **Wrong import path for the SDK.** My first pass imported `github.com/docker/sandbox-sdk/go/sandbox`. But the SDK repo's `go/` directory *is* the package: module path `github.com/docker/sandbox-sdk/go`, package name `sandbox`. `go mod tidy` told me plainly: "module ... does not contain package .../go/sandbox". The import is the module path; the package name comes from the `package sandbox` clause. Fixed everywhere.
2. **The SDK's `Start`/`Stop` are variadic** — `Start(ctx, opts ...sandbox.CallOption)`. A Go interface method `Start(context.Context) error` is *not* satisfied by a variadic method, so my `sandboxHandle` seam had to mirror the variadic signature exactly for `*sandbox.Sandbox` to satisfy it. `go vet` caught it; the seam now declares `...sandbox.CallOption` and the provider passes none.
3. **A typed-nil trap I dodged by construction**: `mapError` returns `*domain.Error`, so every provider method only calls it inside `if err != nil` branches and returns plain `nil` otherwise — returning `mapError(...)` directly would return a non-nil interface wrapping a nil pointer and Wails would report an error on every success.
4. **`domain.Sandbox` is not `==`-comparable** (slice and map fields), so table tests compare with `reflect.DeepEqual`.
5. **The SDK has no git tags**, so the dependency is a pseudo-version pinned to the `main` commit the task told me to read: `v0.0.0-20261215184524-09ac57e81302`.
6. **`go mod tidy` normalized `go 1.27` to `go 1.27.0`** (the SDK's own go.mod requires 1.27.0), which is the same version line — and it kept the wails requirement in go.mod even though the import sits behind the `wails` build tag, so a plain `go build` never downloads it.
7. **The integration test double-checked my error mapping against the real SDK.** With no daemon in the container it skips — and the skip message is the full real chain: `daemon_unavailable: sandbox: GET /v0/sandboxes (request id ...): the local daemon is not running at /root/.local/state/.../sandboxd.sock: ... no such file or directory`. That is the actual SDK dial error detected by my errno/string checks, not a fake. (Each skip takes ~4 s because the SDK retries with backoff before giving up.)

### Verification (all in golang:1.27 containers, worktree mounted at /src)

Untagged (what CI and `make test-backend` will run):

```
$ gofmt -l . && echo GOFMT_CLEAN
GOFMT_CLEAN
$ go vet ./... && echo VET_OK
VET_OK
$ go test ./... && echo TEST_OK
ok  	github.com/ContainerSecurity-dev/ruintan	0.002s
?   	github.com/ContainerSecurity-dev/ruintan/backend/domain	[no test files]
?   	github.com/ContainerSecurity-dev/ruintan/backend/provider	[no test files]
ok  	github.com/ContainerSecurity-dev/ruintan/backend/provider/local	0.003s
ok  	github.com/ContainerSecurity-dev/ruintan/backend/service	0.002s
TEST_OK
```

Portability of the untagged tree (the SDK has platform-specific daemon dial code; `syscall.ECONNREFUSED` needed to compile everywhere):

```
$ GOOS=darwin go build ./... && echo DARWIN_BUILD_OK
DARWIN_BUILD_OK
$ GOOS=windows go build ./... && echo WINDOWS_BUILD_OK
WINDOWS_BUILD_OK
```

Integration-tagged (read-only; skips without a daemon):

```
$ go test -tags integration ./backend/provider/local/ -run TestLocalDaemon -v
=== RUN   TestLocalDaemonList
    integration_test.go:34: no local Docker Sandboxes daemon reachable: daemon_unavailable: ...
--- SKIP: TestLocalDaemonList (4.00s)
=== RUN   TestLocalDaemonGetMissing
    integration_test.go:57: no local Docker Sandboxes daemon reachable: daemon_unavailable: ...
--- SKIP: TestLocalDaemonGetMissing (4.01s)
PASS
```

The tagged Wails entrypoint, compiled against real GTK/WebKit headers (golang:1.27 = Debian trixie + `pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, throwaway `frontend/dist/index.html` for the `go:embed`, deleted afterwards):

```
$ apt-get install -y pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev && echo APT_OK
APT_OK
$ go vet -tags "wails,webkit2_41" ./... && echo VET_WAILS_OK
VET_WAILS_OK
$ go build -tags "wails,webkit2_41" -o /dev/null . && echo BUILD_WAILS_OK
BUILD_WAILS_OK
```

So the root package compiles and links under the `wails` tag with the embed present, and stays green without the tag, without GTK and without the frontend.

## Decisions

| Decision | Why | Alternatives |
| -------- | --- | ------------ |
| SDK behind unexported `daemonClient`/`sandboxHandle` seams in `provider/local` | Table tests with fakes; SDK churn stays in one package; real `sandbox.SandboxInfo` values still exercise the mapping | Wrap the whole SDK client type (untestable), or SDK-free seam types (doubles the mapping) |
| `unspecified` ↔ `unknown`, unknown values fall to `unknown` | The domain has no `unspecified`; a status the API invents tomorrow must not leak to the UI | Leaking SDK strings; hard error |
| Daemon-down = `fs.ErrNotExist`/`ECONNREFUSED` errno **and** the SDK's dialer strings | The SDK has no sentinel for it; the strings can drift (experimental SDK), the errnos catch the two real cases; `syscall.ECONNREFUSED` compiles on all three GOOS (verified) | String matching only; errno only |
| `List` does not `Refresh` handles | List summaries are partial (labels/ports omitted); one GET per sandbox per 3 s poll is abusive; `Get` returns full state | Refresh in List |
| `Delete` idempotent (already-gone = success) | The SDK's by-id `Delete` already treats it so; the UI's delete button must not error on a stale row | Extra exists-check first |
| `ProviderInfo` probes with an empty-filter `List` | The fixed `Provider` interface has no health method; the probe is exactly what the screen renders | Change the contract (out of bounds), or socket-path sniffing (local-only thinking in the service) |
| Display names: non-blank, ≤ 100 runes | The API documents no limit; the UI needs a bound; runes, not bytes, because names are rendered | 64/128; bytes |
| Bridge errors cross as the `"code: message"` string | Wails v2 rejects with `err.Error()`; `domain/errors.go` already fixes that format; `ErrorFormatter` cannot carry a struct (JS wraps it in `new Error(...)` → `[object Object]`) | `ErrorFormatter` returning JSON (breaks on the JS side anyway) |
| `main.go` behind `//go:build wails`, `!wails` stub, `"build:tags": "wails"` in wails.json | `wails build` (`desktop,production`) and `wails dev` (`dev,devtools`) share no tag, but both merge `build:tags` from wails.json; untagged `go test ./...` then needs neither GTK nor the frontend | Gate on `desktop` (breaks `wails dev`); commit a placeholder `frontend/dist` (WP2's turf, and git-ignored) |
| `New()` never fails; construction errors become `daemon_unavailable` on first call | A desktop app must open its window and show the daemon-down banner even when the socket path can't be computed | `log.Fatal` on startup |

## Surprises and problems

- The SDK's daemon-not-running signal being an unexported `fmt.Errorf` string rather than a sentinel — worked around with the dual errno/string detection and confirmed against the real dial error in the container (the integration skip message shows the full real chain).
- Wails v2.17 has an `ErrorFormatter` option that *almost* solves structured errors, but the JS runtime's `new Error(...)` wrapping makes it useless for objects — worth knowing for WP2.
- The wails CLI passes `desktop`/`dev` output-type tags but nothing common; `build:tags` in wails.json was the only self-contained hook I own end to end.
- `go vet` on the fakes initially failed on the variadic `Start`/`Stop` mismatch — Go interface satisfaction is exact, including variadicity.

## What is left

- PR: https://github.com/ContainerSecurity-dev/ruintan/pull/2
- For WP2: parse `"code: message"` rejections into `BridgeError` (split on the first `:`); poll `ListSandboxes` every 3 s; `ProviderInfo().message` is empty when available.
- For WP3: the dev image picks the webkit tag per distro (`webkit2_41` on trixie/24.04+), and CI should run the untagged suite plus the tagged build in the GTK image.
- Not done here (deliberately): no `Get`-binding on the bridge (plan.md has none), no logging layer, no events; the `integration` tests are read-only and skip without a daemon, so a full lifecycle round-trip against a real daemon remains a manual/CI-later exercise.

## How to verify

All commands run from the repo root through Docker (nothing is installed on the host):

```bash
# unit tests, no daemon, no GTK, no frontend
docker run --rm -v $PWD:/src -w /src golang:1.27 sh -c \
  'gofmt -l . && go vet ./... && go test ./...'

# the same, plus the read-only integration tests (skip when no daemon)
docker run --rm -v $PWD:/src -w /src golang:1.27 sh -c \
  'go test -tags integration ./...'

# the Wails entrypoint compiles and links (Debian trixie; adapt the webkit tag per distro)
docker run --rm -v $PWD:/src -w /src golang:1.27 bash -c \
  'apt-get update -qq && apt-get install -y -qq pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev \
   && mkdir -p frontend/dist && echo placeholder > frontend/dist/index.html \
   && go build -tags "wails,webkit2_41" -o /dev/null . && rm -rf frontend/dist'

# cross-platform compile of the untagged tree
docker run --rm -v $PWD:/src -w /src golang:1.27 sh -c \
  'GOOS=darwin go build ./... && GOOS=windows go build ./...'
```
