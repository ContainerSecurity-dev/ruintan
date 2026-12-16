# ADR-003: A UI-owned status model mapped from the SDK

Status: Accepted

## Context

The frontend needs a closed set of statuses to render badges and enable actions. The SDK (`github.com/docker/sandbox-sdk/go`) exposes nine: `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unspecified`. The SDK and the Sandboxes API are experimental, so the set may grow. `backend/domain` must not import the SDK (ADR-001), so the domain owns its own `SandboxStatus`.

## Decision

`backend/domain` defines nine statuses: `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unknown`. They are the contract across the Wails bridge and the TypeScript mirror in `frontend/src/bridge/types.ts`.

The local provider maps SDK values one-to-one for the eight visible statuses. `SandboxStatusUnspecified` and **any unrecognized value** map to `unknown`. No mapping is an error; an unknown status renders as a neutral badge and the row still works.

Status semantics:

- Transitions: `creating → starting → running ⇄ degraded`, `running/stopped → stopping → stopped`, `running/stopped → deleting` (terminal).
- `stopped` and `failed` are resting states the user acts on (start, delete). `deleting` is terminal; the row disappears on the next poll.
- `failed` means the daemon gave up on the sandbox; the SDK reports a `Failure{reason, message}` alongside it. The v1 `Sandbox` type does not carry it (the message alone does not have a UI home yet); showing it is future work on the bridge contract, not the domain.
- `unknown` makes no claim about the sandbox; lifecycle buttons stay enabled so the user can probe (an action either works and refreshes state, or fails with a mapped error).

The status filter in `ListSandboxes(status: SandboxStatus | '')` passes a domain status straight through to the provider, which forwards it as the wire filter.

## Consequences

- The UI never crashes on a new SDK status; the worst case is a gray badge.
- A new SDK status becomes first-class only after someone edits the mapping, the domain enum, the TypeScript mirror, and the badge table — an intentional, small migration.
- Actions are gated on optimistic rules (start offered on `stopped`/`failed`, stop on `running`/`degraded`, delete on anything not `deleting`) rather than exact machine checks, because `unknown` must remain operable.
