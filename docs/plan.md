# Plan

v1: list sandboxes and manage their lifecycle (create, start, stop, delete) against the local Docker Sandboxes daemon. Ubuntu first. Local only, with the abstraction ready for Docker Cloud.

Out of scope for v1: terminal, agent launcher, network policy, secrets, kits, file browser, logs.

## Contracts (fixed, do not change without a journal note)

Go, already in the repo: `backend/domain` and `backend/provider/provider.go`.

Wails bridge, exposed by `App` in the root package. The TypeScript mirror lives in `frontend/src/bridge/types.ts`.

```ts
type SandboxStatus = 'creating'|'starting'|'running'|'degraded'|'stopping'|'stopped'|'deleting'|'failed'|'unknown';
interface Sandbox { id: string; displayName: string; status: SandboxStatus; imageRef: string; kits: string[]; labels: Record<string,string>; createdAt: string; provider: string }
interface CreateSpec { displayName: string }
interface BridgeError { code: 'daemon_unavailable'|'not_found'|'invalid_input'|'conflict'|'internal'; message: string }

interface Bridge {
  ProviderInfo(): Promise<{ name: string; available: boolean; message: string }>;
  ListSandboxes(status: SandboxStatus | ''): Promise<Sandbox[]>;
  CreateSandbox(spec: CreateSpec): Promise<Sandbox>;
  StartSandbox(id: string): Promise<Sandbox>;
  StopSandbox(id: string): Promise<Sandbox>;
  DeleteSandbox(id: string): Promise<void>;
}
```

Rejected promises carry a `BridgeError`. The frontend polls `ListSandboxes` (every 3 s while visible). Events can replace polling later.

## Work packages

Each agent works in its own git worktree on branch `wp/<n>-<slug>`, owns only the paths listed, and writes `docs/journal/<slug>.md` as a running blog-style journal.

| WP | Branch | Owns | Deliverable |
| -- | ------ | ---- | ----------- |
| 1 | `wp/1-backend` | `backend/provider/local/`, `backend/service/`, root `main.go`, `app.go`, `wails.json` | Local provider on the SDK, service layer, `App` bound methods, status mapping, error mapping, unit tests with fakes. |
| 2 | `wp/2-frontend` | `frontend/` | React + TS + Vite UI: sandbox table, status badges, create dialog, start/stop/delete with confirm, daemon-unavailable state, system theme. Mock bridge for dev and Vitest tests. |
| 3 | `wp/3-packaging-ci` | `Dockerfile.dev`, `Makefile`, `packaging/`, `.github/` | Dev image (Go 1.27, Node, Wails v2, GTK/WebKit), `.deb`, AppImage, snap builds, CI with pinned SHAs and the SIP checks that apply, release workflow. |
| 4 | `wp/4-docs` | `docs/` (except journals), `README.md`, `AGENTS.md` | ADRs for local-daemon provider, status model, error envelope and packaging; user docs; install guide for Ubuntu; a Narwhal-inspired feature map. |

Merge order: 1, 2 and 3 are independent. 4 last.
