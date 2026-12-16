# ADR-004: A five-code error envelope across the Wails boundary

Status: Accepted

## Context

Go errors cannot cross the Wails bridge as themselves. The SDK's `Error` type has twenty `ErrorCode` values (plus `Details.Reason` sentinels such as `NAME_IN_USE` or `SANDBOX_NOT_RUNNING`), and below the API sit connect-level failures — the daemon's socket absent or refusing. The frontend needs a small, stable set it can branch on to pick an error state. `backend/domain` fixes that set: `daemon_unavailable`, `not_found`, `invalid_input`, `conflict`, `internal`.

The wire format is decided in [ADR-002](adr_002_local_provider.md): the Wails runtime settles rejected calls through `new Error(message.error)`, so the backend `ErrorFormatter` sends the `{code, message}` payload as a **JSON string**, and the frontend adapter (`frontend/src/bridge/errors.ts`) parses `Error.message` back into the `BridgeError` type. This ADR owns the envelope's semantics; it does not repeat ADR-002's mechanism.

## Decision

### Codes

The five codes describe **what the user can do about the failure**, not what broke:

| Code                 | User-facing meaning                                                                 | UI behavior                                  |
| -------------------- | ----------------------------------------------------------------------------------- | -------------------------------------------- |
| `daemon_unavailable` | The local environment isn't usable right now                                        | Full-screen state with the fix; Retry button |
| `not_found`          | The sandbox is gone                                                                 | Refresh the list                             |
| `invalid_input`      | The request was wrong (usually the create form)                                     | Field-level error                            |
| `conflict`           | The sandbox's state doesn't allow the action, the name is taken, or a limit was hit | Toast plus refresh                           |
| `internal`           | Nothing actionable                                                                  | Generic error toast                          |

### Wire format

The envelope crosses the bridge as a JSON string in `Error.message`; after the frontend adapter parses it, it is the typed `BridgeError` of plan.md. Anything that fails to parse — including Wails-internal failures such as "method not registered" or argument-parse errors, which bypass the `ErrorFormatter` and arrive as plain strings — degrades to `internal` with the raw text as the message. See ADR-002 for the exact format and why a string (not an object) is the only shape that survives the runtime's `Error` wrapping.

### SDK mapping

The provider layer folds SDK and connect errors into these codes:

| Source                                                                                                 | Mapped to            | Notes                                                                                                                                        |
| ------------------------------------------------------------------------------------------------------ | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Socket `ENOENT` / `ECONNREFUSED` (daemon not running), client construction, `context.DeadlineExceeded` | `daemon_unavailable` | Fixed sentences: "the local daemon is not running" / "could not connect to the local daemon" (the constants the merged code already carries) |
| `unauthenticated`, `permission_denied`                                                                 | `daemon_unavailable` | Message: sign in with `sbx login` — an environment fix, not a request fix                                                                    |
| `unavailable`, `deadline_exceeded`                                                                     | `daemon_unavailable` | A timeout means the environment is not usable right now                                                                                      |
| `unsupported`, `unimplemented`                                                                         | `daemon_unavailable` | Includes "this `sbx` version doesn't support the operation" — fix is updating `docker-sbx`                                                   |
| `not_found`                                                                                            | `not_found`          |                                                                                                                                              |
| `invalid_argument`, `out_of_range`, `request_too_large`, `unsupported_media_type`                      | `invalid_input`      |                                                                                                                                              |
| `conflict`, `already_exists`, `failed_precondition`, `gone`, `resource_exhausted`                      | `conflict`           | Covers `NAME_IN_USE` and `SANDBOX_NOT_RUNNING` reasons, and rate limits                                                                      |
| `internal`, `upstream_error`, `context.Canceled`, everything else                                      | `internal`           |                                                                                                                                              |

The table is the contract. The follow-up backend change (WP1b) implements the rows the merged code does not have yet — sign-in detection with its fixed `sbx login` message, `request_too_large`/`unsupported_media_type` → `invalid_input`, `unsupported`/`unimplemented` → `daemon_unavailable`, and the fixed-message rule below. The merged code already matches the rest, including `gone` → `conflict` and `deadline_exceeded` → `daemon_unavailable`. It also replaces today's raw `err.Error()` text in `Message` with the fixed sentences; until it lands, the mapping above is the contract and the messages are not yet.

### Messages

Messages are **fixed human sentences**, safe to render: raw SDK error text, socket paths and request ids never reach the UI. The sign-in variants tell the user to run `sbx login`; the daemon-down variants say the daemon is not running or could not be reached (the two sentences the merged code already carries as constants); the version-gap variants say the installed `sbx` does not support the operation. The docs own the full fix steps — [the install guide's troubleshooting section](../install-ubuntu.md#troubleshooting) maps each sentence to its command. The provider selects the sentence from the mapped cause; it does not forward SDK text.

### Reason sentinels

The SDK's `Details.Reason` sentinels (`NAME_IN_USE`, `SANDBOX_NOT_RUNNING`, …) are deliberately **not surfaced in v1** — the fixed sentences absorb them. They are the first candidates for a contract extension the day the UI needs to distinguish cases within one code (e.g. name collisions in the create dialog).

## Consequences

- The frontend has exactly five branches to write and test; error states are consistent across screens.
- Because raw SDK text and request ids never cross the bridge, bug reports need the daemon log (`sbx daemon logs`) for diagnosis. Acceptable for v1; a diagnostics view is future work.
- The mapping table is the reconciliation point between backend and ADRs: new SDK codes land as `internal` until someone adds a row here and in `backend/provider/local/errors.go`.
- Adding a sixth code (e.g. `unauthenticated` for a first-class sign-in state) is a coordinated contract change: domain, mapping, TypeScript mirror, UI. The reason sentinels above are the same story one level down.
