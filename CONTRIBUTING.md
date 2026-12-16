# Contributing to RuinTan

RuinTan is an experimental, open-source (Apache-2.0) desktop UI for Docker Sandboxes. It is not an official Docker product. There is no SLA; patches and review happen on a best-effort basis.

## Setup

You need only Docker on the host. Go, Node and Wails run inside the dev container:

```bash
make image      # build the dev image (Go 1.27, Node, Wails v2, GTK/WebKit)
make test       # go test + frontend tests
make build      # build the Linux binary into build/bin
make package    # .deb and AppImage into dist/ (snap source root; the snap is built in CI)
```

Never assume Go, Node or Wails on the host, and never run a host `npm install` in `frontend/`.

## Workflow

1. Fork or branch: `wp/<n>-<slug>` per work package, or a short topic branch.
2. [Conventional commits](https://www.conventionalcommits.org) — `feat:`, `fix:`, `docs:`, `chore:`, …
3. Open a PR against `main`. Never push to `main`.
4. Read `AGENTS.md` first — it is the source of truth for architecture and conventions, and it applies to humans too.

## Code expectations

- Tests: Go tests use fakes of `Provider` (never a real daemon unless tagged `integration`); frontend tests use Vitest and Testing Library against a mocked Wails bridge. New code ships with tests.
- Comments: no explanatory code comments. ADR references only (`// See ADR-003.`); rationale goes in `docs/adr/`.
- Interfaces first, dependency injection, no globals. Only `backend/provider/local` may import the SDK.
- GitHub Actions must be pinned to full commit SHAs with the tag as a trailing comment. Never a placeholder SHA, never a floating tag.
- Do not change the contracts in `backend/domain`, `backend/provider/provider.go` or `docs/plan.md` without coordinating: open an issue or write it in your journal and stop at that boundary.

## Docs expectations

- Verify every `sbx` fact against the [official Sandboxes docs](https://docs.docker.com/ai/sandboxes/) or the installed CLI. Never invent commands, flags or paths.
- ADRs are short and decision-focused (`Context` / `Decision` / `Consequences`). adr_002 and adr_010 are reserved.
- Anything inspired by Narwhal must come from its public README and docs only — its source is proprietary; never claim knowledge of its internals.

Validate before pushing:

```bash
docker run --rm -v "$PWD":/work -w /work node:24 \
  npx -y markdownlint-cli2 "**/*.md"
docker run --rm -v "$PWD":/work -w /work node:24 \
  npx -y prettier --check "**/*.md"
```

Both must pass. Fix violations in the content; rule changes belong in the root config files, never in inline ignores. The checks cover documentation only — `frontend/` formats itself with `npm run format:check`, run inside `frontend/`.

## Reporting problems in the app

Bugs and features: [GitHub issues](https://github.com/ContainerSecurity-dev/ruintan/issues). Include the output of `sbx version` and `sbx diagnose`. Security issues go to [SECURITY.md](SECURITY.md) instead.
