# ADR-004: A five-code error envelope across the Wails boundary

Status: Accepted

## Context

Go errors cannot cross the Wails bridge as themselves. The SDK's `Error` type has twenty `ErrorCode` values (plus `Details.Reason` sentinels such as `NAME_IN_USE` or `SANDBOX_NOT_RUNNING`), and below the API sit connect-level failures — the daemon's socket absent or refusing. The frontend needs a small, stable set it can branch on to pick an error state. `backend/domain` fixes that set: `daemon_unavailable`, `not_found`, `invalid_input`, `conflict`, `internal`.

## Decision

Every rejected bridge promise carries `{ code, message }` (`domain.Error`). The five codes describe **what the user can do about the failure**, not what broke:

| Code                 | User-facing meaning                                                                 | UI behavior                                     |
| -------------------- | ----------------------------------------------------------------------------------- | ----------------------------------------------- |
| `daemon_unavailable` | The local environment isn't usable right now                                        | Banner with the CLI fix; keep last list visible |
| `not_found`          | The sandbox is gone                                                                 | Refresh the list                                |
| `invalid_input`      | The request was wrong (usually the create form)                                     | Field-level error                               |
| `conflict`           | The sandbox's state doesn't allow the action, the name is taken, or a limit was hit | Toast plus refresh                              |
| `internal`           | Nothing actionable                                                                  | Generic error toast                             |

The provider layer folds SDK and connect errors into these codes:

| Source                                                                            | Mapped to            | Notes                                                                                      |
| --------------------------------------------------------------------------------- | -------------------- | ------------------------------------------------------------------------------------------ |
| Socket `ENOENT` / `ECONNREFUSED` (daemon not running)                             | `daemon_unavailable` | Message: start it with `sbx daemon start`                                                  |
| `unauthenticated`, `permission_denied`                                            | `daemon_unavailable` | Signing in (`sbx login`) is an environment fix, not a request fix; the message says which  |
| `unavailable`, `unsupported`, `unimplemented`                                     | `daemon_unavailable` | Includes "this `sbx` version doesn't support the operation" — fix is updating `docker-sbx` |
| `not_found`, `gone`                                                               | `not_found`          |                                                                                            |
| `invalid_argument`, `out_of_range`, `request_too_large`, `unsupported_media_type` | `invalid_input`      |                                                                                            |
| `conflict`, `already_exists`, `failed_precondition`, `resource_exhausted`         | `conflict`           | Covers `SANDBOX_NOT_RUNNING` and `NAME_IN_USE` reasons, and rate limits                    |
| `internal`, `upstream_error`, `deadline_exceeded`, everything else                | `internal`           |                                                                                            |

Rules:

- The service layer returns `*domain.Error` for every failure path it hands to the bridge; nothing below `App` leaks SDK types upward.
- `message` is one human sentence, safe to render: no paths, no request IDs, no stack traces. The SDK's `Message` is the basis; `Details.Reason` is appended in parentheses when present (`conflict: name already in use (NAME_IN_USE)`).
- `internal` is the default for anything the provider does not recognize — same forward-compatibility posture as `unknown` for statuses (ADR-003).
- Errors from the bridge itself (method not bound) are surfaced as `internal` by the frontend's error path.

## Consequences

- The frontend has exactly five branches to write and test; error states are consistent across screens.
- Diagnosing bugs needs the daemon log (`sbx daemon logs`), because the envelope deliberately discards request IDs. Acceptable for v1; a diagnostics view is future work.
- Adding a code (e.g. `unauthenticated`) later is a coordinated contract change: domain, mapping, TypeScript mirror, UI. The `Details.Reason` sentinels the envelope swallows today are the first candidates.
