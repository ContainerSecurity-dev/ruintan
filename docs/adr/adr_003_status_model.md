# ADR-003: A UI-owned status model mapped from the SDK

Status: Accepted

## Context

The frontend needs a closed set of statuses to render badges and enable actions. The SDK (`github.com/docker/sandbox-sdk/go`) exposes nine: `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unspecified`. The SDK and the Sandboxes API are experimental, so the set may grow. `backend/domain` must not import the SDK (ADR-001), so the domain owns its own `SandboxStatus`.

## Decision

`backend/domain` defines nine statuses: `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unknown`. They are the contract across the Wails bridge and the TypeScript mirror in `frontend/src/bridge/types.ts`.

The local provider maps SDK values one-to-one for the eight visible statuses. `SandboxStatusUnspecified` and **any unrecognized value** map to `unknown` (a switch with a `default` arm — no mapping is an error). In the other direction, `unknown` maps back to `unspecified` for list filters, and every other status is forwarded verbatim; the service validates filters before the provider sees them. An unknown status renders with its own `unknown` badge style and the row still works.

Status semantics:

- Transitions: `creating → starting → running ⇄ degraded`, `running/stopped → stopping → stopped`, `running/stopped → deleting` (terminal).
- `stopped` and `failed` are resting states the user acts on (start, delete). `deleting` is terminal; the row disappears on the next poll.
- `failed` means the daemon gave up on the sandbox; the SDK reports a `Failure{reason, message}` alongside it. The v1 `Sandbox` type does not carry it (the message alone does not have a UI home yet); showing it is future work on the bridge contract, not the domain.

Action availability is decided by fixed per-status allowlists in the frontend (`frontend/src/domain/status.ts`), not inferred from status transitions:

| Action | Offered on                     |
| ------ | ------------------------------ |
| Start  | `stopped`, `failed`            |
| Stop   | `running`, `degraded`          |
| Delete | `stopped`, `failed`, `unknown` |

`unknown` therefore allows Start and Delete but not Stop. A failed action surfaces a mapped error (ADR-004) rather than a disabled button guess.

The status filter in `ListSandboxes(status: SandboxStatus | '')` passes a domain status straight through to the provider, which forwards it as the wire filter.

## Consequences

- The UI never crashes on a new SDK status; the worst case is a gray-spectrum `unknown` badge.
- A new SDK status becomes first-class only after someone edits the mapping, the domain enum, the TypeScript mirror, and the badge table — an intentional, small migration.
- The action allowlists mean mid-transition rows (`creating`, `starting`, `stopping`, `deleting`) offer no actions at all, and a `running` sandbox must be stopped before it can be deleted — WP2's stated rationale (its journal): deleting a running sandbox would race the daemon, so the UI teaches stop-then-delete.
- `frontend/src/domain/status.ts` is the single source of the allowlists; the backend does not gate actions, so the buttons and the domain rules must be kept in sync by convention and tests.
