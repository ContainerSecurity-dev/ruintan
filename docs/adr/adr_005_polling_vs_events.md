# ADR-005: Poll the list; design the seam for events

Status: Accepted

## Context

The UI must show sandbox state that changes outside it — the daemon moves sandboxes through statuses, the CLI can act on them, timeouts and failures happen with no RuinTan involvement. The Sandboxes API and SDK expose no watch or event subscription: `List` is the only read surface, and mutations are polled operations internally by the SDK. Wails does give Go→JS push (`EventsEmit`), but today there is nothing to push.

## Decision

v1 polls `ListSandboxes` every 3 seconds while the window is visible.

- One poll in flight at a time; a slow response skips the next tick instead of stacking.
- A mutation's return value updates the affected row immediately; the next poll confirms or corrects it. No optimistic UI beyond that.
- A failed poll maps its error per ADR-004 and shows the banner state, but the last successful list stays on screen — a poll error never clears the table.
- The status filter is applied provider-side via the bridge argument, not client-side, so a poll returns only what it needs to.
- Poll cadence is a frontend constant, not a bridge or backend concern.

Events can replace polling later without touching the bridge contract: a Go-side watcher (daemon log tailing, or a watch API if the SDK grows one) would emit a Wails event with a `Sandbox`, the store would apply it, and polling would become a fallback or disappear. The bridge method signatures do not change; only the frontend store gains a listener.

## Consequences

- Up to 3 s of staleness between an external change (e.g. `sbx stop` in a terminal) and the table. Acceptable for a supervisory UI; actions return fresh state anyway.
- The daemon sees one list call every 3 s per open window. Cheap locally, and no new daemon surface is required.
- The UI is correct today with an experimental SDK instead of depending on stable event semantics that do not exist yet.
- When events arrive, the polling code is deleted rather than refactored — the isolation of poll handling in the store is deliberate.
