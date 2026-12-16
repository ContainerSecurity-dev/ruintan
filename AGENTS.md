# RuinTan - Development Guide

Desktop UI for Docker Sandboxes. Wails v2: Go backend in `backend/`, React + TypeScript + Vite frontend in `frontend/`.

## Architecture

- The frontend never talks to the SDK. It calls Wails-bound methods on `App` only. The TypeScript mirror of the bridge contract lives in `frontend/src/bridge/types.ts`.
- `backend/domain`: SDK-independent types (`Sandbox`, `SandboxStatus`, `CreateSpec`, `Error`). Nothing in this package imports the SDK.
- `backend/provider`: the `Provider` interface. Services depend on it, never on a concrete implementation.
- `backend/provider/local`: implementation backed by the Docker Sandboxes local daemon via `github.com/docker/sandbox-sdk/go`.
- Cloud is a future `backend/provider/cloud` implementing the same interface. Do not leak local-only concepts into `Provider` (see ADR-007).
- Errors cross the Wails boundary as a JSON string carrying `{ code, message }` — the wire format is ADR-002's (the runtime wraps the value in `Error.message`; the frontend adapter parses it back out). Never raw SDK errors. The five codes, the SDK mapping and the UI behavior per code are fixed in ADR-004.
- Statuses are the nine domain values; SDK statuses map per ADR-003 (unrecognized values become `unknown`, never an error).
- The frontend polls `ListSandboxes` while visible; the rules are in ADR-005.

## Conventions

- Conventional commits.
- Do not add explanatory code comments. Only ADR references (`// See ADR-001.`). Longer rationale goes in `docs/adr/`.
- Interfaces first, dependency injection, no globals.
- Every GitHub Action is pinned to a full commit SHA with the tag as a trailing comment. Resolve the SHA from upstream and verify it. Never commit a placeholder SHA.
- Builds and tests run in the dev container (`make ...`). Do not assume Go, Node or Wails on the host.
- Go tests use fakes of `Provider`. No test may need a real daemon unless tagged `integration`.
- Frontend tests use Vitest and Testing Library against a mocked Wails bridge.
- Markdown files are validated with `markdownlint-cli2` and `prettier --check` in a Node container (see `CONTRIBUTING.md`). Do not hand-justify violations. The root configs cover documentation only; `frontend/` formats itself with its own `.prettierrc.json` via `npm run format`, and the generated/installed frontend trees are excluded from the root checks.

## Docs

- ADRs live in `docs/adr/`, numbered sequentially. adr_002 is reserved for the local provider decision (WP1) and adr_010 for the packaging implementation (WP3); write around them, never create them from another work package.
- ADR style: `Context` (the forces), `Decision` (what we do), `Consequences` (what it costs). Short, decision-focused, no tutorials. `Status:` line at the top.
- User-facing docs: `docs/install-ubuntu.md`, `docs/user-guide.md`, `docs/feature-map.md`. Verify every `sbx` fact against the official docs (<https://docs.docker.com/ai/sandboxes/>) or the installed CLI before writing it; never invent commands or flags.
- The feature map must label what is v1 versus later, and anything inspired by Narwhal must be based on its public README and docs only — its source is proprietary.

## Journal (mandatory)

Every agent keeps a journal in `docs/journal/<work-package>.md`, written like a blog post: what you set out to do, what you tried, what surprised you, what broke, decisions and why, what is left. Write as you go, not at the end. Start from `docs/journal/TEMPLATE.md`. Commit it with your work.

## Workflow

- One branch and git worktree per work package, named `wp/<n>-<slug>`.
- Open a PR against `main`. Do not push to `main`.
- Commit author email is `aerabi@gmx.de` (already set in the repo config).
- Do not edit another work package's directories. If a contract needs to change, write it in your journal and stop at that boundary.
