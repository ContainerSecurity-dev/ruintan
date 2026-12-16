# ADR-002: The local provider on the Docker Sandboxes SDK

Status: Accepted

## Context

WP1 implements `backend/provider.Provider` against the local Docker Sandboxes daemon through `github.com/docker/sandbox-sdk/go` (experimental; one Go client serves both the local daemon and Cloud). The SDK's model does not match the domain 1:1: handles from `List` are partial until `Refresh`, delete-by-id is idempotent, API errors are `*sandbox.Error` matched by sentinel, and "daemon not running" is not a sentinel at all — it is a dial error wrapped with a message. The frontend does not exist yet (WP2 owns `frontend/`), and unit tests must run in a plain `golang:1.27` container with no GTK, no cgo deps and no daemon.

## Decision

### Provider shape

- Only `backend/provider/local` imports the SDK (per ADR-001). Inside the package the SDK sits behind two unexported interfaces: `daemonClient` (`List`/`Get`/`Create(displayName)`/`Delete`) and `sandboxHandle` (`ID`/`Info`/`Start`/`Stop`). Tests fake both and hand the provider real `sandbox.SandboxInfo` values, so mapping is exercised against SDK types without a daemon.
- The adapter drains the SDK's `iter.Seq2` list into a slice; `Create` maps the domain display name to `sandbox.WithCreateDisplayName`.
- `New()` never fails: if `sandbox.NewLocalClient` fails (for example no `HOME` to compute the socket path), the provider wraps a client whose every call fails `daemon_unavailable`, so the app still starts and the UI can show the daemon-down state.

### Status and error mapping

- Statuses map 1:1 except SDK `unspecified` → domain `unknown`, in both directions; any unrecognized value lands on `unknown` (SDK→domain) or is forwarded verbatim (domain→SDK) after the `unknown` → `unspecified` fixup, because the service validates filters before the provider sees them.
- SDK errors map to the five domain codes of the ADR-004 envelope:

| SDK error                                                                                                                                                                                              | Domain code          |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------- |
| `ErrNotFound`                                                                                                                                                                                          | `not_found`          |
| `ErrConflict`, `ErrAlreadyExists`, `ErrFailedPrecondition`, `ErrGone`, `ErrResourceExhausted`                                                                                                          | `conflict`           |
| `ErrInvalidArgument`, `ErrOutOfRange`, `ErrRequestTooLarge`, `ErrUnsupportedMediaType`                                                                                                                 | `invalid_input`      |
| `ErrUnauthenticated`, `ErrPermissionDenied`                                                                                                                                                            | `daemon_unavailable` |
| `ErrUnsupported`, `ErrUnimplemented`                                                                                                                                                                   | `daemon_unavailable` |
| `ErrUnavailable`, `ErrDeadlineExceeded`                                                                                                                                                                | `daemon_unavailable` |
| dial failures (`fs.ErrNotExist`, `ECONNREFUSED`, the SDK's "the local daemon is not running" / "could not connect to the local daemon" strings), the construction sentinel, `context.DeadlineExceeded` | `daemon_unavailable` |
| anything else, including `context.Canceled`                                                                                                                                                            | `internal`           |

- Messages are fixed human sentences (ADR-004: no paths, no request ids, no SDK detail). The API's `Message` survives only for the actionable classes — `not_found`, the conflict class, `invalid_input` — with a per-class fallback sentence when the API sends none. Every other class carries one fixed message:
  - `daemon_unavailable`: "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`" (connect failures, the construction sentinel), "sign in with `sbx login`, then try again" (`unauthenticated`, `permission_denied`), "this `sbx` version does not support the operation; update Docker Sandboxes and try again" (`unsupported`, `unimplemented`), "the local Docker Sandboxes daemon is not available; try again shortly" (`unavailable`), "the local daemon did not respond in time" (`deadline_exceeded`)
  - `internal`: "an internal error occurred"
- The reason sentinels (`ErrNameInUse`, `ErrSandboxNotRunning`) arrive on conflict-class codes and stay `conflict`; the mapping is code-driven, so a reason the API invents tomorrow cannot change a message's class.
- Kits map to strings by `Name`, falling back to `Ref`. Nil kits/labels become empty slices/maps so the bridge never carries JSON `null`.

### Semantics kept from the SDK

- `List` does **not** `Refresh` partial handles: list summaries omit labels/ports until refreshed, and one extra round-trip per sandbox per poll would be abusive; `Get` returns full state.
- `Delete` is idempotent: the SDK's by-id delete treats an already-deleted sandbox as success, and the provider keeps that.
- `Start`/`Stop` fetch the handle, run the (blocking) transition, and map the refreshed handle.

### Service and bridge

- Validation lives in `backend/service`: display names must be non-blank (trimmed) and at most 100 runes (a client-side cap; the API documents no length limit), ids must be non-blank, unknown status filters are `invalid_input`.
- `ProviderInfo` on the bridge is served by probing with an empty-filter `List`: available = the probe returned, message = the mapped error message. The fixed `Provider` interface has no health method, and the list is what the screen shows anyway. The probe runs uncached on every call: it is a local unix-socket round-trip bounded by the list timeout, it fires when the UI mounts or retries rather than on the 3 s poll, and a cached answer would go stale exactly when the user restarts the daemon — the moment the banner must flip.
- Bridge methods take **no** `context.Context` parameter. Wails registers every method parameter as a JS input and rejects calls whose argument count differs (`ParseArgs`: "received %d arguments to method '%s', expected %d"); nothing injects a context. `App` captures the context Wails hands to `options.App.OnStartup` in the unexported `startup` hook (unexported methods never enter the binding set, which iterates `NumMethod()`), derives every call from it with a per-call timeout (list 10 s, start/stop/delete 2 min, create 5 min), and falls back to `context.Background()` until startup fires, so unit tests run unchanged.
- Errors cross to the frontend as a **JSON string** carried in `Error.message`. `main.go` sets `options.App.ErrorFormatter` to `bridgeError` (untagged `bridge_error.go`): it unwraps with `errors.As` (so wrapping works), builds `{"code": …, "message": …}` and returns the `json.Marshal` of that payload **as a string**. A non-domain error becomes `{"code":"internal","message":"an internal error occurred"}`, so SDK error text, socket paths and request ids never leak. The string is never empty — even the structurally impossible marshal failure falls back to a constant — because the wails runtime settles the promise through `if (message.error)`, and an empty string would turn a failed call into a success.
- Why a string and not the raw object (verified in wails v2.17.3 at `internal/frontend/runtime/desktop/calls.js:181`, re-verified by the reviewer): the dispatcher would serialize an object into `CallbackMessage.Err any`, but the shipped runtime rejects with `message.error instanceof Error ? message.error : new Error(message.error)`, and JSON never deserializes into an `Error` — a raw object arrives as `"[object Object]"`. A JSON string survives that wrap intact: the frontend receives an `Error` whose `.message` is exactly the payload's JSON. This is the **wire contract WP2 must parse** (`JSON.parse(error.message)`); plan.md's `BridgeError` is the type after the frontend adapter normalizes it. Overriding `window.wails.Callback` to recover the raw object was considered and rejected — it depends on wails internals. Wails' own `calls.test.js` only tests string errors.
- `ErrorFormatter` only sees errors returned by the bound method; wails-internal failures ("method not registered", argument-parse errors) bypass it and stay plain strings. The plan.md contract never triggers those paths.

### Bridge error wire example

A rejected `CreateSandbox` (display name already in use) crosses the bridge in three hops:

```text
callback message:  {"error":"{\"code\":\"conflict\",\"message\":\"name in use\"}","callbackid":"main.App.CreateSandbox-3709406729490526"}
rejection value:   Error: {"code":"conflict","message":"name in use"}
frontend adapter:  JSON.parse(error.message) → { code: "conflict", message: "name in use" }
```

The middle line is the exact string in `Error.message`: `bridgeError` always emits `{"code":"…","message":"…"}` with the code first, so the parse can never be ambiguous.

### Build wiring without a frontend

- `main.go` (the Wails entrypoint embedding `all:frontend/dist`) is behind the `wails` build tag; a `!wails` stub `main` keeps `gofmt`/`go vet`/`go test`/`go build` green in containers without GTK, cgo or a built frontend.
- `wails.json` sets `"build:tags": "wails"` because the wails CLI passes no tag common to `wails build` (`desktop,production,…`) and `wails dev` (`dev,devtools,…`), but both merge `build:tags` from `wails.json`.
- On Linux the WebKit version is a build tag too (`webkit2_41`); WP3's dev image picks per distro.

## Consequences

- The service and UI stay testable without a daemon; SDK churn is contained in one package.
- The bridge contract is pinned by a reflection test: the exported `App` methods are exactly the six plan.md methods with exactly the plan.md parameter types, and none takes `context.Context` — a stray ctx or an extra bound method fails CI, not the UI at runtime.
- The error wire format is pinned by tests too: the canonical string is asserted literally, and every error class round-trips through `json.Unmarshal` back to its code and message.
- Daemon-down detection partly relies on SDK message strings; the errno checks hold if those drift, but new failure shapes may surface as `internal` until mapped.
- Labels are empty in list results by design; the UI must use `Get` when it needs them.
- `go test ./...` (untagged) is the CI gate; the tagged compile belongs in the GTK-capable dev image (WP3).
