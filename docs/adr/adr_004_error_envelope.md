# ADR-004: A five-code error envelope across the Wails boundary

Status: Accepted

## Context

Go errors cannot cross the Wails bridge as themselves. The SDK's `Error` type has nineteen `ErrorCode` values (plus `Details.Reason` sentinels such as `NAME_IN_USE` or `SANDBOX_NOT_RUNNING`), and below the API sit connect-level failures — the daemon's socket absent or refusing. The frontend needs a small, stable set it can branch on to pick an error state. `backend/domain` fixes that set: `daemon_unavailable`, `not_found`, `invalid_input`, `conflict`, `internal`.

The wire format is decided in [ADR-002](adr_002_local_provider.md): the Wails runtime settles rejected calls through `new Error(message.error)`, so the backend `ErrorFormatter` sends the `{code, message}` payload as a **JSON string**, and the frontend adapter (`frontend/src/bridge/errors.ts`) parses `Error.message` back into the `BridgeError` type. This ADR owns the envelope's semantics; it does not repeat ADR-002's mechanism.

## Decision

### Codes

The five codes describe **what the user can do about the failure**, not what broke:

| Code                 | User-facing meaning                                                                 | UI behavior                                  |
| -------------------- | ----------------------------------------------------------------------------------- | -------------------------------------------- |
| `daemon_unavailable` | The local environment isn't usable right now                                        | Full-screen state with the fix; Retry button |
| `not_found`          | The sandbox is gone                                                                 | Refresh the list                             |
| `invalid_input`      | The request was wrong (usually the create form)                                     | Field-level error                            |
| `conflict`           | The sandbox's state doesn't allow the action, the name is taken, or a limit was hit | Dismissible banner plus refresh              |
| `internal`           | Nothing actionable                                                                  | Dismissible banner                           |

### Wire format

The envelope crosses the bridge as a JSON string in `Error.message`; after the frontend adapter parses it, it is the typed `BridgeError` of plan.md. Anything that fails to parse — including Wails-internal failures such as "method not registered" or argument-parse errors, which bypass the `ErrorFormatter` and arrive as plain strings — degrades to `internal` with the raw text as the message. See ADR-002 for the exact format and why a string (not an object) is the only shape that survives the runtime's `Error` wrapping.

### SDK mapping

The provider layer folds SDK and connect errors into these codes:

| Source                                                                                                 | Mapped to            | Notes                                                                                                                                                                   |
| ------------------------------------------------------------------------------------------------------ | -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Socket `ENOENT` / `ECONNREFUSED` (daemon not running), client construction, `context.DeadlineExceeded` | `daemon_unavailable` | "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`"; a context timeout gets "the local daemon did not respond in time"                 |
| `unauthenticated`, `permission_denied`                                                                 | `daemon_unavailable` | "sign in with `sbx login`, then try again" — an environment fix, not a request fix                                                                                      |
| `unavailable`, `deadline_exceeded`                                                                     | `daemon_unavailable` | "the local Docker Sandboxes daemon is not available; try again shortly" / "the local daemon did not respond in time" — the environment, not the request, is the problem |
| `unsupported`, `unimplemented`                                                                         | `daemon_unavailable` | "this `sbx` version does not support the operation; update Docker Sandboxes and try again"                                                                              |
| `not_found`                                                                                            | `not_found`          | The API's message when it sends one, else "the sandbox was not found"                                                                                                   |
| `invalid_argument`, `out_of_range`, `request_too_large`, `unsupported_media_type`                      | `invalid_input`      | The API's message (e.g. "a sandbox with that display name already exists"), else "the input is not valid"                                                               |
| `conflict`, `already_exists`, `failed_precondition`, `gone`, `resource_exhausted`                      | `conflict`           | The API's message, else "the operation conflicts with the current state of the sandbox"; covers `NAME_IN_USE`/`SANDBOX_NOT_RUNNING` reasons and rate limits             |
| `internal`, `upstream_error`, `context.Canceled`, everything else                                      | `internal`           | "an internal error occurred", always                                                                                                                                    |

The table is the contract, and it is implemented as landed (WP1b, PR #5): `mapError` and `mapAPIError` in `backend/provider/local/errors.go` carry every row, and `TestMapError` pins each one — including per-row bans on the SDK internals (socket paths, request ids, "daemon too old" transport text) that the fixed sentences exist to keep out of the UI.

### Messages

Messages are **fixed human sentences**, safe to render: socket paths, request ids and SDK internals never reach the UI. The `daemon_unavailable` and `internal` sentences are constants in `errors.go`, and they name the fix where there is one:

- "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`" — connect failures, client construction
- "sign in with `sbx login`, then try again" — `unauthenticated`, `permission_denied`
- "this `sbx` version does not support the operation; update Docker Sandboxes and try again" — `unsupported`, `unimplemented`
- "the local Docker Sandboxes daemon is not available; try again shortly" — `unavailable`
- "the local daemon did not respond in time" — `deadline_exceeded`, context timeouts
- "an internal error occurred" — `internal`, always

The three actionable classes are the exception: `not_found`, `conflict` and `invalid_input` carry the API's own message when it sends one — that text is user-facing feedback ("a sandbox with that display name already exists"), not internals — with a per-class fallback sentence when it sends none (`messageOr` in `errors.go`). The [install guide's troubleshooting section](../install-ubuntu.md#troubleshooting) owns the fuller fix steps around each sentence.

### Reason sentinels

The SDK's `Details.Reason` sentinels (`NAME_IN_USE`, `SANDBOX_NOT_RUNNING`, …) are deliberately **not surfaced in v1**: they ride their conflict-class code (pinned by `TestReasonSentinelsMapToConflict`), and what the UI shows is that class's message. They are the first candidates for a contract extension the day the UI needs to distinguish cases within one code (e.g. name collisions in the create dialog).

## Consequences

- The frontend has exactly five branches to write and test; error states are consistent across screens.
- Because raw SDK text and request ids never cross the bridge, bug reports need the daemon log (`sbx daemon logs`) for diagnosis. Acceptable for v1; a diagnostics view is future work.
- The mapping table is the reconciliation point between backend and ADRs: new SDK codes land as `internal` until someone adds a row here and in `backend/provider/local/errors.go`.
- Adding a sixth code (e.g. `unauthenticated` for a first-class sign-in state) is a coordinated contract change: domain, mapping, TypeScript mirror, UI. The reason sentinels above are the same story one level down.
