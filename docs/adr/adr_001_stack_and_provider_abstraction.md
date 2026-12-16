# ADR-001: Wails v2, React, and a Provider abstraction

Status: Accepted

## Context

We want a cross-platform desktop UI for `sbx`, Ubuntu first. The only SDK is Go (`github.com/docker/sandbox-sdk/go`). The SDK works against the local daemon and Docker Cloud with the same client, but the SDK and API are experimental. Narwhal (the macOS app) is proprietary, so we only take inspiration from it.

## Decision

- Wails v2 for the shell: one language for backend and SDK, small binaries, WebKitGTK on Ubuntu. Wails v3 is still alpha.
- React + TypeScript + Vite for the frontend.
- The UI depends on a `Provider` interface and SDK-independent domain types. Only `provider/local` imports the SDK. Cloud becomes another implementation later.

## Consequences

- The SDK can break without touching the UI.
- Some SDK features are not exposed until the interface has a use for them.
- WebKitGTK 4.0 vs 4.1 differs across Ubuntu releases. Packaging must declare the right dependency per target.
