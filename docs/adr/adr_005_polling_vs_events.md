# ADR-005: Poll the list; design the seam for events

Status: Accepted

## Context

The UI must show sandbox state that changes outside it — the daemon moves sandboxes through statuses, the CLI can act on them, timeouts and failures happen with no RuinTan involvement. The Sandboxes API and SDK expose no watch or event subscription: `List` is the only read surface, and mutations are polled operations internally by the SDK. Wails does give Go→JS push (`EventsEmit`), but today there is nothing to push.

## Decision

v1 polls `ListSandboxes` every 3 seconds while the window is visible (`POLL_INTERVAL_MS` in `frontend/src/hooks/useSandboxes.ts`). The rules, as implemented:

- Polling runs only while the provider is available; the daemon-unavailable state does not poll, it waits for a Retry.
- The interval follows document visibility: hidden tabs stop the timer, returning to visible fires one immediate poll and restarts it. A slow response may overlap the next tick — accepted, because a list call is idempotent and cheap locally, and no request stacking protection is worth the complexity at this scale.
- Mutations do not patch rows from their return values. Every successful action (start, stop, create, delete) triggers one immediate list refresh, which confirms or corrects the affected row; the next tick follows up. The per-row buttons stay disabled while its action is pending (`busy`), so a user cannot double-fire.
- A failed poll maps its error per ADR-004. A non-daemon error shows a banner with Retry while the last successful list stays on screen — a poll error never clears the table. A `daemon_unavailable` poll error flips the app to the daemon-unavailable state (ADR-004), where recovery is the Retry button or a restart.
- The status filter is applied provider-side via the bridge argument, not client-side, so a poll returns only what it needs to. Changing the filter restarts the effect and refetches immediately.
- Poll cadence is a frontend constant, not a bridge or backend concern.

Events can replace polling later without touching the bridge contract: a Go-side watcher (daemon log tailing, or a watch API if the SDK grows one) would emit a Wails event with a `Sandbox`, the store would apply it, and polling would become a fallback or disappear. The bridge method signatures do not change; only the frontend store gains a listener.

## Consequences

- Up to 3 s of staleness between an external change (e.g. `sbx stop` in a terminal) and the table. Acceptable for a supervisory UI; actions trigger an immediate refresh anyway.
- The daemon sees one list call every 3 s per visible window. Cheap locally, and no new daemon surface is required.
- The UI is correct today with an experimental SDK instead of depending on stable event semantics that do not exist yet.
- When events arrive, the polling code is deleted rather than refactored — the isolation of poll handling in one hook is deliberate.
