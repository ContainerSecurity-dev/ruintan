# Security policy

RuinTan is an experimental, open-source project. It is not an official Docker product and carries no SLA or support commitment. The latest release is the only supported version.

## Scope

RuinTan is a desktop UI that drives the local Docker Sandboxes daemon (`sandboxd`) over its Unix socket. It does not run agents, does not manage network policy, does not handle sandbox credentials, and makes no outbound network calls itself. In scope: the RuinTan application, its packaging, and how it handles data from the daemon. Out of scope: the `sbx` CLI, the daemon and the Sandboxes API — report those through Docker's official channels at [docs.docker.com/security](https://docs.docker.com/security/).

By design RuinTan inherits the daemon's security posture: sandbox isolation, network policy and credential handling all belong to `sbx` itself ([sandbox security model](https://docs.docker.com/ai/sandboxes/security/)). A RuinTan window should never be a way around them; if you find one, that is a reportable bug.

## Reporting a vulnerability

Report privately via [GitHub Security Advisories](https://github.com/ContainerSecurity-dev/ruintan/security/advisories/new). Do not open a public issue for anything security-sensitive, including crashes that leak memory contents, path handling, or anything that lets sandbox-contained data reach the host in a way `sbx` would block.

Please include:

- RuinTan version (from the release page or `About`)
- `sbx version` and `sbx diagnose` output
- Steps to reproduce, and what you expected instead
- The relevant `sbx daemon logs` excerpt, if the daemon was involved

## Handling

- Acknowledgement: best effort within a few days — this is a volunteer project.
- Fixes are prioritized by severity and shipped in the next ordinary release; no private patch channel exists.
- Coordinated disclosure: we credit reporters in the release notes unless you prefer otherwise.

## Hardening notes for reviewers

- The frontend never talks to the SDK; all privileged access flows through the Wails-bound `App` methods behind the `Provider` interface.
- Errors crossing the bridge are the five-code envelope of ADR-004 — messages are single human sentences without paths, request IDs or stack traces, so logs and toasts cannot leak daemon internals.
- The deb and AppImage ship unconfined by design (ADR-006); a future snap must not silently lose access to the daemon socket, and its confinement gap is documented rather than worked around.
