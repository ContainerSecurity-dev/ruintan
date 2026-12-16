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

1. **Wrong import path for the SDK.** My first pass imported `github.com/docker/sandbox-sdk/go/sandbox`. But the SDK repo's `go/` directory _is_ the package: module path `github.com/docker/sandbox-sdk/go`, package name `sandbox`. `go mod tidy` told me plainly: "module ... does not contain package .../go/sandbox". The import is the module path; the package name comes from the `package sandbox` clause. Fixed everywhere.
2. **The SDK's `Start`/`Stop` are variadic** — `Start(ctx, opts ...sandbox.CallOption)`. A Go interface method `Start(context.Context) error` is _not_ satisfied by a variadic method, so my `sandboxHandle` seam had to mirror the variadic signature exactly for `*sandbox.Sandbox` to satisfy it. `go vet` caught it; the seam now declares `...sandbox.CallOption` and the provider passes none.
3. **A typed-nil trap I dodged by construction**: `mapError` returns `*domain.Error`, so every provider method only calls it inside `if err != nil` branches and returns plain `nil` otherwise — returning `mapError(...)` directly would return a non-nil interface wrapping a nil pointer and Wails would report an error on every success.
4. **`domain.Sandbox` is not `==`-comparable** (slice and map fields), so table tests compare with `reflect.DeepEqual`.
5. **The SDK has no git tags**, so the dependency is a pseudo-version pinned to the `main` commit the task told me to read: `v0.0.0-20261215184524-09ac57e81302`.
6. **`go mod tidy` normalized `go 1.27` to `go 1.27.0`** (the SDK's own go.mod requires 1.27.0), which is the same version line — and it kept the wails requirement in go.mod even though the import sits behind the `wails` build tag, so a plain `go build` never downloads it.
7. **The integration test double-checked my error mapping against the real SDK.** With no daemon in the container it skips — and the skip message is the full real chain: `daemon_unavailable: sandbox: GET /v0/sandboxes (request id ...): the local daemon is not running at /root/.local/state/.../sandboxd.sock: ... no such file or directory`. That is the actual SDK dial error detected by my errno/string checks, not a fake. (Each skip takes ~4 s because the SDK retries with backoff before giving up.)

### Verification (all in golang:1.27 containers, worktree mounted at /src)

Untagged (what CI and `make test-backend` will run):

```console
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

```console
$ GOOS=darwin go build ./... && echo DARWIN_BUILD_OK
DARWIN_BUILD_OK
$ GOOS=windows go build ./... && echo WINDOWS_BUILD_OK
WINDOWS_BUILD_OK
```

Integration-tagged (read-only; skips without a daemon):

```console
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

```console
$ apt-get install -y pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev && echo APT_OK
APT_OK
$ go vet -tags "wails,webkit2_41" ./... && echo VET_WAILS_OK
VET_WAILS_OK
$ go build -tags "wails,webkit2_41" -o /dev/null . && echo BUILD_WAILS_OK
BUILD_WAILS_OK
```

So the root package compiles and links under the `wails` tag with the embed present, and stays green without the tag, without GTK and without the frontend.

## Review round (PR #2)

The review came back with two blocking findings. Both were real, both were mine, and my tests had caught neither. What follows is what I got wrong, what I verified in the wails v2.17.3 source before fixing (rather than trusting my memory again), and the re-run evidence.

### Finding 1: `context.Context` on bound methods does not work under Wails v2

I had written `App.ListSandboxes(ctx, status)` on the assumption that Wails injects a context into bound methods. It does not. Verified in the source this time:

- `internal/binding/reflect.go` `getMethods` registers **every** method parameter as a JS input — a leading `context.Context` included.
- `internal/binding/boundMethod.go` rejects any count mismatch: `ParseArgs` — `"received %d arguments to method '%s', expected %d"`; `Call` — `"%s takes %d inputs. Received %d"`. Nothing anywhere injects a context.

So with my old signatures the frontend would have had to pass a ctx argument per call — and plan.md's bridge (`ListSandboxes(status)`, `CreateSandbox(spec)`, …) has none.

The fix:

- Every `App` method now takes exactly the plan.md parameters — no ctx anywhere in the signatures.
- `App` stores the context Wails hands to `options.App.OnStartup` (`pkg/options/options.go`: `OnStartup func(ctx context.Context)`; the linux/darwin/windows frontends call it with the frontend's `f.ctx`) in the unexported `startup` hook — unexported, so it never enters the binding set, which iterates `NumMethod()` and only ever sees exported methods.
- Every call derives from that context with a per-call timeout: list 10 s (also the `ProviderInfo` probe), start/stop/delete 2 min, create 5 min. If wails cancels the startup context, in-flight calls are canceled with it — I verified `OnStartup` receives the frontend's context but did not trace that context's cancellation to the end, so the per-call timeouts do the bounding regardless.
- Until `startup` fires, calls fall back to `context.Background()`, so unit tests work unchanged.
- Two new tests pin this. `TestBridgeContractMatchesPlan` reflects over `*App` and asserts the exported method set is exactly the six plan.md methods, with exactly the plan.md parameter types, and that **no** exported method takes `context.Context`. `TestBridgeCallsDeriveFromWailsStartupContext` proves calls work on the fallback before startup and fail with `context.Canceled` once the startup context is canceled.

(A reflect nuance for posterity: `Type.Method(i).Type.In(0)` for a concrete type is the _receiver_, so the contract test asserts `In(0) == *App` before counting parameters — a future reflect surprise fails the test loudly instead of miscounting. Wails itself counts parameters via `Value.MethodByName().Type()`, which excludes the receiver.)

### Finding 2: the `"code: message"` string did not meet the plan.md `BridgeError` object contract

My original conclusion was "keep the default string; the JS runtime's `new Error(...)` wrap makes `ErrorFormatter` useless for objects". The review's premise was right: the default path — `Err = err.Error()` — sends the `"code: message"` _string_, which violates the fixed `BridgeError` object contract. I re-read the whole chain before fixing:

- `options.ErrorFormatter func(error) any` exists (v2.17.3), and `internal/frontend/dispatcher/calls.go` does `callbackMessage.Err = d.errfmt(err)` — `Err` is `any`, JSON-serialized. With a formatter returning a struct, the callback message is `{"error":{"code":"conflict","message":"name in use"}}`: the structured object, on the wire.
- The caveat from my first pass is still true and now documented precisely: the shipped runtime (`runtime_prod_desktop.js`, `desktop/calls.js`, same in the debug runtime) rejects with `message.error instanceof Error ? message.error : new Error(message.error)`, and JSON never yields an `Error` instance — so the _promise rejection value_ of the auto-generated bindings is an `Error` whose `message` is the object's `String()` form, `"[object Object]"`. Wails' own `calls.test.js` only tests string errors, which matches strings being the only shape wails ever tested.

The fix:

- `bridge_error.go` (untagged, testable): `bridgeError` unwraps with `errors.As` and returns `{ code, message }` for a `*domain.Error`; every other error becomes `{ code: "internal", message: "an internal error occurred" }` — SDK text, socket paths and request ids no longer leak to the frontend.
- `main.go` wires `ErrorFormatter: bridgeError`.
- `bridge_error_test.go` covers direct, wrapped, plain and wrapped-plain errors.
- Boundary documented: wails-internal failures (method-not-registered, argument-parse errors) bypass the formatter and stay strings — paths the plan.md contract never triggers.

**Reviewer decision (round 2).** The reviewer verified the caveat themselves — `desktop/calls.js:181`, `new Error(message.error)` stringifies a non-`Error` value to `"[object Object]"` — and decided: the formatter returns the payload as a **JSON string**, and the frontend parses it. No `window.wails.Callback` override, which would depend on wails internals. `bridgeError` now returns `json.Marshal` of the `{ code, message }` payload, so the frontend receives an `Error` whose `.message` is exactly `{"code":"conflict","message":"name in use"}` and the adapter does `JSON.parse(error.message)`. The string is guaranteed non-empty (the structurally impossible marshal failure falls back to a constant), because the runtime settles the promise through `if (message.error)` — an empty string would resolve a failed call as a success. The exact wire format is asserted literally in the tests and shown as a 3-line example in ADR-002.

### The `ProviderInfo` probe, confirmed acceptable

`ProviderInfo` probes with an empty-filter `List` on every call (the fixed `Provider` interface has no health method). Confirmed acceptable, left as-is: it is a local unix-socket round-trip bounded by the 10 s list timeout; it fires when the UI mounts or retries, not on the 3 s poll (the poll calls `ListSandboxes` directly); and a cached answer would go stale exactly when the user restarts the daemon — the moment the banner must flip.

### Review-round verification (real outputs, golang:1.27 container, worktree at /src)

```console
$ gofmt -l . && echo GOFMT_CLEAN
GOFMT_CLEAN
$ go vet ./... && echo VET_OK
VET_OK
$ go test ./... && echo TEST_OK
ok  	github.com/ContainerSecurity-dev/ruintan	0.006s
?  	github.com/ContainerSecurity-dev/ruintan/backend/domain	[no test files]
?  	github.com/ContainerSecurity-dev/ruintan/backend/provider	[no test files]
ok  	github.com/ContainerSecurity-dev/ruintan/backend/provider/local	0.003s
ok  	github.com/ContainerSecurity-dev/ruintan/backend/service	0.002s
TEST_OK
$ go test -v . 2>&1 | grep -E "^(--- |ok )"
--- PASS: TestBridgeContractMatchesPlan (0.00s)
--- PASS: TestBridgeCallsDeriveFromWailsStartupContext (0.00s)
--- PASS: TestAppProviderInfo (0.00s)
--- PASS: TestAppListSandboxes (0.00s)
--- PASS: TestAppLifecycle (0.00s)
--- PASS: TestBridgeError (0.00s)
ok  	github.com/ContainerSecurity-dev/ruintan	0.002s
```

Tagged Wails entrypoint (trixie + `pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, throwaway `frontend/dist/index.html` for the embed, removed after):

```console
$ go vet -tags "wails,webkit2_41" ./... && echo VET_WAILS_OK
VET_WAILS_OK
$ go build -tags "wails,webkit2_41" -o /dev/null . && echo BUILD_WAILS_OK
BUILD_WAILS_OK
```

Cross-platform compile after the changes:

```console
$ GOOS=darwin go build ./... && echo DARWIN_BUILD_OK
DARWIN_BUILD_OK
$ GOOS=windows go build ./... && echo WINDOWS_BUILD_OK
WINDOWS_BUILD_OK
```

### Round 2 verification (after the JSON-string change; real outputs, golang:1.27)

```console
$ gofmt -l . && echo GOFMT_CLEAN
GOFMT_CLEAN
$ go vet ./... && echo VET_OK
VET_OK
$ go test -count=1 ./... && echo TEST_OK
ok  	github.com/ContainerSecurity-dev/ruintan	0.002s
?  	github.com/ContainerSecurity-dev/ruintan/backend/domain	[no test files]
?  	github.com/ContainerSecurity-dev/ruintan/backend/provider	[no test files]
ok  	github.com/ContainerSecurity-dev/ruintan/backend/provider/local	0.003s
ok  	github.com/ContainerSecurity-dev/ruintan/backend/service	0.002s
TEST_OK
$ go test -v . 2>&1 | grep -E "^(--- |ok )"
--- PASS: TestBridgeContractMatchesPlan (0.00s)
--- PASS: TestBridgeCallsDeriveFromWailsStartupContext (0.00s)
--- PASS: TestAppProviderInfo (0.00s)
--- PASS: TestAppListSandboxes (0.00s)
--- PASS: TestAppLifecycle (0.00s)
--- PASS: TestBridgeError (0.00s)
--- PASS: TestBridgeErrorWireStringIsStable (0.00s)
--- PASS: TestInternalBridgeErrorFallbackMatchesThePayload (0.00s)
ok  	github.com/ContainerSecurity-dev/ruintan	0.002s
```

Tagged Wails entrypoint (trixie + `pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, throwaway `frontend/dist/index.html` for the embed, removed after):

```console
$ go vet -tags "wails,webkit2_41" ./... && echo VET_WAILS_OK
VET_WAILS_OK
$ go build -tags "wails,webkit2_41" -o /dev/null . && echo BUILD_WAILS_OK
BUILD_WAILS_OK
```

## Error-mapping follow-up (wp/1b, PR #5, after #2 and #3 merged)

Post-merge review found the provider's error mapping in `backend/provider/local/errors.go` in disagreement with ADR-004 and leaking internals. Both findings were the reviewer's, not mine — and the embarrassing detail: my original `TestMapError` **asserted the leaks**, pinning the socket path and the request id as the expected messages. The tests were green because they tested exactly the wrong behavior.

### What was wrong

- Six SDK codes fell to `internal` instead of their ADR-004 classes: `unauthenticated`, `permission_denied`, `unsupported`, `unimplemented`, `request_too_large`, `unsupported_media_type`.
- Non-API errors put `err.Error()` straight into `domain.Error.Message`: the daemon-down branch carried the full transport text (request id, `/root/.local/.../sandboxd.sock`), and the internal fallback carried whatever the error happened to say. The `ProviderInfo` banner renders that message, so it reached the UI verbatim.

### The mapping now (all 19 SDK `ErrorCode` values, decided in review)

| SDK code                                                                          | Domain code          | Message                                                                                    |
| --------------------------------------------------------------------------------- | -------------------- | ------------------------------------------------------------------------------------------ |
| `not_found`                                                                       | `not_found`          | API message, fallback "the sandbox was not found"                                          |
| `conflict`, `already_exists`, `failed_precondition`, `gone`, `resource_exhausted` | `conflict`           | API message, fallback "the operation conflicts with the current state of the sandbox"      |
| `invalid_argument`, `out_of_range`, `request_too_large`, `unsupported_media_type` | `invalid_input`      | API message, fallback "the input is not valid"                                             |
| `unauthenticated`, `permission_denied`                                            | `daemon_unavailable` | "sign in with `sbx login`, then try again"                                                 |
| `unsupported`, `unimplemented`                                                    | `daemon_unavailable` | "this `sbx` version does not support the operation; update Docker Sandboxes and try again" |
| `unavailable`                                                                     | `daemon_unavailable` | "the local Docker Sandboxes daemon is not available; try again shortly"                    |
| `deadline_exceeded`                                                               | `daemon_unavailable` | "the local daemon did not respond in time"                                                 |
| `internal`, `upstream_error`, `method_not_allowed`                                | `internal`           | "an internal error occurred"                                                               |

`deadline_exceeded` stays `daemon_unavailable` by the reviewer's decision — ADR-004 is being updated to match the code (docs side). Non-API errors: connect failures and the construction sentinel map to "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`", `context.DeadlineExceeded` to the timeout sentence, `context.Canceled` and everything unrecognized to the generic internal sentence. The reason sentinels `NAME_IN_USE` and `SANDBOX_NOT_RUNNING` are reachable via `errors.Is` (the SDK's `Error.Is` matches reason sentinels) and ride their conflict-class codes — pinned by `TestReasonSentinelsMapToConflict`, which fails loudly if the SDK stops matching them.

### No logging added

The review allowed stderr logging for diagnostics, but the data path has no logging at all today (the only `log` call is `log.Fatal` at startup in `main.go`) and ADR-004 routes diagnostics to the daemon log (`sbx daemon logs`). A new stderr channel would be unobserved in a desktop app. Stayed consistent with the existing code: no logging; raw errors die in `mapError`.

### Follow-up verification (real outputs, golang:1.27 container, worktree at /src)

Scoped to the module packages because `frontend/node_modules` can exist after a WP2 checkout:

```console
$ gofmt -l . && echo GOFMT_CLEAN
GOFMT_CLEAN
$ go vet . ./backend/... && echo VET_OK
VET_OK
$ go test -count=1 . ./backend/... && echo TEST_OK
ok  	github.com/ContainerSecurity-dev/ruintan	0.004s
?   	github.com/ContainerSecurity-dev/ruintan/backend/domain	[no test files]
?   	github.com/ContainerSecurity-dev/ruintan/backend/provider	[no test files]
ok  	github.com/ContainerSecurity-dev/ruintan/backend/provider/local	0.003s
ok  	github.com/ContainerSecurity-dev/ruintan/backend/service	0.002s
TEST_OK
$ go test -count=1 -v ./backend/provider/local 2>&1 | grep -E "^(--- PASS|ok )"
--- PASS: TestFromSDKStatus (0.00s)
--- PASS: TestToSDKStatus (0.00s)
--- PASS: TestToSDKListOptions (0.00s)
--- PASS: TestKitNames (0.00s)
--- PASS: TestLabelsOf (0.00s)
--- PASS: TestMapError (0.00s)
--- PASS: TestReasonSentinelsMapToConflict (0.00s)
--- PASS: TestName (0.00s)
--- PASS: TestList (0.00s)
--- PASS: TestGet (0.00s)
--- PASS: TestCreate (0.00s)
--- PASS: TestLifecycle (0.00s)
--- PASS: TestDelete (0.00s)
--- PASS: TestUnreachableDaemonClient (0.00s)
ok  	github.com/ContainerSecurity-dev/ruintan/backend/provider/local	0.003s
```

`TestMapError` runs 34 rows: all 19 `ErrorCode` values, four empty-message fallbacks, a transport-wrapped API error, and the non-API rows (transport daemon-down string, a wrapped `*net.OpError` dialing `/home/user/.docker/sandboxes/sandboxd.sock`, bare `ECONNREFUSED`/`ENOENT`, the connect string, the construction sentinel, both context errors, a plain error). Every row asserts the exact message and that it contains neither `.sock` nor `request id`, plus per-row bans on the raw SDK text ("the daemon is too old for this endpoint", "overloaded", "no home directory", …).

Tagged Wails entrypoint (trixie + `pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`, throwaway `frontend/dist/index.html` for the embed, removed after):

```console
$ go vet -tags "wails,webkit2_41" . ./backend/... && echo VET_WAILS_OK
VET_WAILS_OK
$ go build -tags "wails,webkit2_41" -o /dev/null . && echo BUILD_WAILS_OK
BUILD_WAILS_OK
```

## Decisions

| Decision                                                                                                        | Why                                                                                                                                                                                                                                                                                                                                     | Alternatives                                                                                                                                                                               |
| --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| SDK behind unexported `daemonClient`/`sandboxHandle` seams in `provider/local`                                  | Table tests with fakes; SDK churn stays in one package; real `sandbox.SandboxInfo` values still exercise the mapping                                                                                                                                                                                                                    | Wrap the whole SDK client type (untestable), or SDK-free seam types (doubles the mapping)                                                                                                  |
| `unspecified` ↔ `unknown`, unknown values fall to `unknown`                                                     | The domain has no `unspecified`; a status the API invents tomorrow must not leak to the UI                                                                                                                                                                                                                                              | Leaking SDK strings; hard error                                                                                                                                                            |
| Daemon-down = `fs.ErrNotExist`/`ECONNREFUSED` errno **and** the SDK's dialer strings                            | The SDK has no sentinel for it; the strings can drift (experimental SDK), the errnos catch the two real cases; `syscall.ECONNREFUSED` compiles on all three GOOS (verified)                                                                                                                                                             | String matching only; errno only                                                                                                                                                           |
| `List` does not `Refresh` handles                                                                               | List summaries are partial (labels/ports omitted); one GET per sandbox per 3 s poll is abusive; `Get` returns full state                                                                                                                                                                                                                | Refresh in List                                                                                                                                                                            |
| `Delete` idempotent (already-gone = success)                                                                    | The SDK's by-id `Delete` already treats it so; the UI's delete button must not error on a stale row                                                                                                                                                                                                                                     | Extra exists-check first                                                                                                                                                                   |
| `ProviderInfo` probes with an empty-filter `List`                                                               | The fixed `Provider` interface has no health method; the probe is exactly what the screen renders                                                                                                                                                                                                                                       | Change the contract (out of bounds), or socket-path sniffing (local-only thinking in the service)                                                                                          |
| Display names: non-blank, ≤ 100 runes                                                                           | The API documents no limit; the UI needs a bound; runes, not bytes, because names are rendered                                                                                                                                                                                                                                          | 64/128; bytes                                                                                                                                                                              |
| Bridge errors cross as a JSON **string** in `Error.message` via `options.App.ErrorFormatter`                    | The stock runtime wraps the callback error value in `new Error(...)` (`calls.js:181`), so a raw object arrives as `"[object Object]"`; a JSON string survives the wrap and `JSON.parse`s without ambiguity; `errors.As` unwraps; the internal branch sanitizes; never empty, because the runtime's `if (message.error)` gates rejection | The raw object (arrives as `"[object Object]"`); the default `"code: message"` string (violates the BridgeError contract); overriding `window.wails.Callback` (depends on wails internals) |
| Bridge methods take no `context.Context`; the `OnStartup` context is captured and per-call timeouts derived     | Wails registers every parameter as a JS input and rejects count mismatches; nothing injects a ctx; plan.md signatures have none                                                                                                                                                                                                         | Frontend passing a ctx per call (not in the contract); a global `context.Background()` (loses the lifecycle tie)                                                                           |
| `main.go` behind `//go:build wails`, `!wails` stub, `"build:tags": "wails"` in wails.json                       | `wails build` (`desktop,production`) and `wails dev` (`dev,devtools`) share no tag, but both merge `build:tags` from wails.json; untagged `go test ./...` then needs neither GTK nor the frontend                                                                                                                                       | Gate on `desktop` (breaks `wails dev`); commit a placeholder `frontend/dist` (WP2's turf, and git-ignored)                                                                                 |
| `New()` never fails; construction errors become `daemon_unavailable` on first call                              | A desktop app must open its window and show the daemon-down banner even when the socket path can't be computed                                                                                                                                                                                                                          | `log.Fatal` on startup                                                                                                                                                                     |
| API messages kept only for `not_found`, the conflict class and `invalid_input`; fixed sentences everywhere else | The UI renders the message; raw SDK and transport text carries socket paths, request ids and upstream detail the user can't act on and shouldn't see (ADR-004)                                                                                                                                                                          | Keeping the full SDK text (leaks); dropping API messages entirely (loses actionable detail like "name in use")                                                                             |
| No stderr logging of mapped-away errors                                                                         | The data path has no logging today and ADR-004 routes diagnostics to the daemon log (`sbx daemon logs`); a stderr channel in a desktop app is unobserved                                                                                                                                                                                | `log.Print` of raw errors (a new, unobserved channel)                                                                                                                                      |

## Surprises and problems

- The SDK's daemon-not-running signal being an unexported `fmt.Errorf` string rather than a sentinel — worked around with the dual errno/string detection and confirmed against the real dial error in the container (the integration skip message shows the full real chain).
- Wails v2.17 has an `ErrorFormatter` option that _almost_ solves structured errors, but the JS runtime's `new Error(...)` wrapping hides the object at the promise layer — revisited in the review round below (Finding 2): the object is on the wire, and WP2 has a recipe for reading it.
- The wails CLI passes `desktop`/`dev` output-type tags but nothing common; `build:tags` in wails.json was the only self-contained hook I own end to end.
- `go vet` on the fakes initially failed on the variadic `Start`/`Stop` mismatch — Go interface satisfaction is exact, including variadicity.

## What is left

- PR: <https://github.com/ContainerSecurity-dev/ruintan/pull/2> (merged); error-mapping follow-up: <https://github.com/ContainerSecurity-dev/ruintan/pull/5>
- For WP2: a rejected promise carries an `Error` whose `.message` is exactly the JSON string `{"code":"…","message":"…"}` — the bridge adapter does `JSON.parse(error.message)` to get plan.md's `BridgeError` (3-line wire example in ADR-002; no `window.wails.Callback` override). Poll `ListSandboxes` every 3 s; `ProviderInfo().message` is empty when available.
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
