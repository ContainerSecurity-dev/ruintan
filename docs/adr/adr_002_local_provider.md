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
- SDK errors map to the five domain codes:

| SDK error | Domain code |
| --------- | ----------- |
| `ErrNotFound` | `not_found` |
| `ErrConflict`, `ErrAlreadyExists`, `ErrFailedPrecondition`, `ErrGone`, `ErrResourceExhausted` | `conflict` |
| `ErrInvalidArgument`, `ErrOutOfRange` | `invalid_input` |
| `ErrUnavailable`, `ErrDeadlineExceeded` | `daemon_unavailable` |
| dial failures (`fs.ErrNotExist`, `ECONNREFUSED`, the SDK's "the local daemon is not running" / "could not connect to the local daemon" strings), the construction sentinel, `context.DeadlineExceeded` | `daemon_unavailable` |
| anything else, including `context.Canceled` | `internal` |

- The message is the API's `Message` when set, else the full SDK error text (which carries the request id).
- Kits map to strings by `Name`, falling back to `Ref`. Nil kits/labels become empty slices/maps so the bridge never carries JSON `null`.

### Semantics kept from the SDK

- `List` does **not** `Refresh` partial handles: list summaries omit labels/ports until refreshed, and one extra round-trip per sandbox per poll would be abusive; `Get` returns full state.
- `Delete` is idempotent: the SDK's by-id delete treats an already-deleted sandbox as success, and the provider keeps that.
- `Start`/`Stop` fetch the handle, run the (blocking) transition, and map the refreshed handle.

### Service and bridge

- Validation lives in `backend/service`: display names must be non-blank (trimmed) and at most 100 runes (a client-side cap; the API documents no length limit), ids must be non-blank, unknown status filters are `invalid_input`.
- `ProviderInfo` on the bridge is served by probing with an empty-filter `List`: available = the probe returned, message = the mapped error message. The fixed `Provider` interface has no health method, and the list is what the screen shows anyway.
- Errors cross Wails v2 as **strings**: wails rejects the promise with `err.Error()`, so a `*domain.Error` arrives as `"code: message"` (the format fixed in `backend/domain/errors.go`). The frontend bridge splits on the first `":"` to rebuild `{ code, message }`. Wails v2.17's `ErrorFormatter` cannot carry a struct: the JS runtime wraps the value in `new Error(...)`, which would stringify it to `[object Object]`.

### Build wiring without a frontend

- `main.go` (the Wails entrypoint embedding `all:frontend/dist`) is behind the `wails` build tag; a `!wails` stub `main` keeps `gofmt`/`go vet`/`go test`/`go build` green in containers without GTK, cgo or a built frontend.
- `wails.json` sets `"build:tags": "wails"` because the wails CLI passes no tag common to `wails build` (`desktop,production,…`) and `wails dev` (`dev,devtools,…`), but both merge `build:tags` from `wails.json`.
- On Linux the WebKit version is a build tag too (`webkit2_41`); WP3's dev image picks per distro.

## Consequences

- The service and UI stay testable without a daemon; SDK churn is contained in one package.
- Daemon-down detection partly relies on SDK message strings; the errno checks hold if those drift, but new failure shapes may surface as `internal` until mapped.
- Labels are empty in list results by design; the UI must use `Get` when it needs them.
- `go test ./...` (untagged) is the CI gate; the tagged compile belongs in the GTK-capable dev image (WP3).
