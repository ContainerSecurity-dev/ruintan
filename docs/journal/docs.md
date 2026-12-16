# Work package 4: documentation

Agent: GLM (OpenCode subagent)
Started: 2026-12-16

## The goal

I own everything a reader touches: the ADR series (adr_003 onward, skipping adr_002 which WP1 owns and adr_010 which WP3 owns), `docs/install-ubuntu.md`, `docs/user-guide.md`, `docs/feature-map.md`, plus improvements to `README.md` and `AGENTS.md`, and new `CONTRIBUTING.md` and `SECURITY.md`. No code changes. The contracts in `backend/domain` and `backend/provider/provider.go` are fixed; if a doc makes a contract look wrong, I write that here and stop at the boundary.

## How it went

### Day 1, morning: reading before writing

I started by reading everything I own and everything that constrains me: `AGENTS.md`, `README.md`, `docs/plan.md`, `adr_001`, `backend/domain/*.go`, `backend/provider/provider.go`, the `Makefile` and `go.mod`. The repo is a scaffold — two commits, no `frontend/`, no `backend/provider/local/`, no `Dockerfile.dev`, no `.github/`.

I checked the sibling worktrees (read-only, as agreed): all three (`wp/1-backend`, `wp/2-frontend`, `wp/3-packaging-ci`) are still at the scaffold commit `e18fdfc`. So the other agents' implementations do not exist yet. That settles a big question: my docs must be anchored on the _contracts_ (`plan.md`, the domain types, the provider interface, the bridge shape in the plan) and on verified external facts (`sbx`, the SDK, Wails), not on code I can read in a sibling tree. Where an ADR makes a mapping decision (status mapping, error mapping), I am the first to write it down; WP1 should reconcile with these ADRs if they picked differently, and the PR description says so.

### Day 1, midday: fact-gathering

The brief says "do not invent commands or flags", so before writing a word of `install-ubuntu.md` I verified everything I could against the host's `sbx` v0.56.0 and the official docs:

- Read-only CLI checks on the host: `sbx --help`, `sbx version`, `sbx ls --help`, `sbx daemon --help`, `sbx setup --help`, `sbx create --help`, `sbx diagnose --help`.
- Official docs fetched and mined: the Sandboxes landing page, install, get-started, architecture and troubleshooting pages, and the API/SDK page.

Facts that shaped the docs:

1. **`sbx` on Linux requires Ubuntu 24.04+** (per the official install page). So RuinTan's Ubuntu baseline is 24.04 too. This aligns neatly with WebKitGTK: Ubuntu 22.04+ uses the `libwebkit2gtk-4.1-0` ABI, and the Wails v2 docs confirm the runtime deps (`libgtk-3-0`, `libwebkit2gtk-4.1-0`) and the `webkit2_41` build tag.
2. **Docker Engine is NOT required.** The install page says plainly: "You don't need Docker Desktop or Docker Engine to use `sbx`." The daemon RuinTan talks to is `sandboxd`, reached over a Unix socket. Getting this wrong would have been embarrassing.
3. **The exact socket path**, from the SDK source (`local_daemon.go`): `sandboxd.sock` under `${XDG_STATE_HOME:-~/.local/state}/sandboxes/sandboxes/sandboxd/`, with fallbacks (`~/.sbx/run/d`, `/tmp/sboxd-<uid>-sandboxes`) when the path is too long for a Unix socket. This matters for the snap confinement ADR: all candidates are hidden dotfile paths, and Snap's `home` interface does not grant access to hidden files — a strictly confined snap cannot reach the daemon without `personal-files` interface grants.
4. **The SDK status set** (from `sandboxes.go`): `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unspecified`. The domain model in the repo has the same eight visible statuses plus `unknown` — so `unspecified` (and any future unrecognized value) folds into `unknown`. The bridge contract in the plan lists exactly those nine domain statuses.
5. **The SDK error model** (from `errors.go`): twenty `ErrorCode` values plus `Details.Reason` sentinels (`NAME_IN_USE`, `SANDBOX_NOT_RUNNING`, `RATE_LIMIT`, …). The domain error envelope has five codes — so ADR-004's job is defining the fold from twenty-plus to five, in a way the UI can actually branch on.
6. **KVM** is required for _local sandboxes_ (`lsmod | grep kvm`, `kvm` group, `usermod -aG kvm $USER`) — verified from the official install page. The GUI itself doesn't need KVM (the daemon manages the microVMs), but a user who can't create sandboxes will file bugs against the app if the guide doesn't mention it.
7. **Narwhal's public surface**, from its GitHub README and docs site only: a macOS app, proprietary, "alpha in private testing", with sessions, shells, work, artifacts, canvases, approvals ("Needs you"), PR review, notifications, schedules, kits, sbxenv, appearances, Stream Deck, and an experimental Agent Host Protocol. I built the feature map from its docs-site navigation and README, and labeled what is v1, near, and later.

### Day 1, afternoon: drafting the ADRs

With the facts pinned, I wrote five ADRs (adr_003 through adr_007) in the house style of adr_001: Context / Decision / Consequences, short and decision-focused.

- adr_003: status model + SDK mapping. The interesting decision: `unknown` is the default for _anything_ the provider doesn't recognize, not just `unspecified` — the forward-compatibility play, since the SDK is experimental and its status set can grow.
- adr_004: error envelope across the Wails boundary. The interesting decision: the five codes describe _what the UI can do about the error_, not what broke — `daemon_unavailable` covers sign-in and daemon-down both ("the local environment isn't usable; fix it in a terminal"), with the message field carrying the disambiguation. I mapped all twenty SDK codes plus the connect-level errors (`ENOENT`/`ECONNREFUSED` → daemon not running).
- adr_005: polling vs events. The SDK exposes no watch/stream API, so there is nothing to push; v1 polls `ListSandboxes` every 3 s while visible, per the plan. The decision records how events replace polling later without a bridge signature change.
- adr_006: packaging targets and confinement trade-offs. Real content thanks to fact 3: deb primary (matches how `sbx` itself ships, apt resolves the WebKitGTK pair), AppImage second (unconfined, FUSE caveat), snap last (strict confinement blocks the dotfile socket paths; needs `personal-files` grants or classic). Implementation mechanics are explicitly left to WP3's adr_010.
- adr_007: cloud-readiness of the Provider interface. The SDK's one-client-two-backends design (`NewLocalClient` / `NewCloudClient`) is the anchor; the decision is that the interface stays capability-minimal and everything local-only stays out of it, with optional interfaces as the growth path.

One contract-shaped snag while writing adr_004: the SDK's `Error` carries `Details.Reason` strings (e.g. `NAME_IN_USE`) that the five-code envelope cannot express, and the domain `Sandbox` type has no `failure` field even though the SDK reports `Failure{reason, message}` on failed sandboxes. Both are fine for v1 — the message absorbs the reason — but they are flagged below for WP1.

### Day 1, afternoon: the user-facing docs

`install-ubuntu.md` practically wrote itself once the facts were pinned — structure: get `sbx` working (three verified steps), then install RuinTan in one of three formats, then troubleshooting keyed to the failure states the app can actually detect (daemon down, WebKitGTK missing) plus the snap-confinement footnote from ADR-006. Favorite find: `sbx diagnose` has a `--format github-issue` option, which is why the "report a problem" sections ask for `sbx diagnose` output by name.

`user-guide.md` is deliberately honest about what the buttons _don't_ do — v1's create dialog asks only for a display name, and the guide says that's deliberate rather than apologizing for it. Every claim is anchored to the bridge contract from the plan (poll every 3 s, status filter passed through, five error shapes per ADR-004).

`feature-map.md` needed the most care because of the Narwhal constraint. Five tiers (v1 / next / later / cloud / beyond), each row carrying an "inspired by" or "rides on" provenance — the sbx command that makes it real, or the Narwhal doc page that inspired it — plus a "what RuinTan is not trying to be" section, because the supervisor-vs-session-environment framing is the most important thing for anyone arriving from Narwhal's docs. First draft had a typo in the Narwhal docs URL (`narwal`) — caught on re-read, fixed before commit.

`README.md` and `AGENTS.md` were extended, not restructured: the scaffold's conventions were right, they were thin on the new ADR series, docs rules and the not-an-official-Docker-product disclaimer. `CONTRIBUTING.md` documents the container-only workflow, the contract-freeze rule, and the two validation commands. `SECURITY.md` routes reports through GitHub Security Advisories (private), scopes out sbx/daemon issues to Docker's own channel, and says clearly there is no SLA.

### Day 1, evening: validation — the linter had opinions

I ran both tools against everything, in a node:24 container mounting only this worktree. First `markdownlint-cli2` run: **240 issues in 16 files**. The bulk was MD013 (80-column line length), which I had half-remembered as off by default — it is not, in markdownlint v0.42. It flagged not just my files but the scaffold's own `plan.md`, `adr_001` and the original `AGENTS.md` — the scaffold was never lint-clean to begin with.

Three choices: reflow ~200 lines to 80 columns (impossible inside tables, and it would churn the fixed contract file), add lint ignores, or add a config. I added a config — `.markdownlint-cli2.jsonc` disabling only MD013, everything else at defaults — and fixed the remaining rules _in content_:

- MD014 (`$` prompts without output): stripped prompts from command-list blocks in `install-ubuntu.md`; the one block that shows output (`sbx version`) keeps its `$`.
- MD033 (inline HTML): the scaffold's `TEMPLATE.md` used `<Work package title>`-style placeholders, which read as HTML to the linter. Switched to `{Work package title}` — same convention, lint-clean, and it doesn't change what a journal must contain.
- MD034 (bare URL): one in my own `AGENTS.md` docs section, now wrapped in angle brackets.

Re-run: `Summary: 0 issues in 0 files`.

Prettier's first `--check` flagged 7 files. Six were mine — `--write` realigned tables and swapped `*emphasis*` for `_emphasis_`; I diffed each rewrite, all whitespace/marker style, zero semantic change. The seventh was `docs/plan.md`, and this is the boundary I stopped at: prettier wants to reflow the embedded TypeScript contract block (expanded unions, double quotes) and realign the work-package table. That file is labeled "Contracts (fixed, do not change without a journal note)" and three agents were promised it won't move under them, so a formatter rewrite of the contract's presentation is exactly the churn the promise exists to prevent. I added a `.prettierignore` for `docs/plan.md` with an explanatory comment and left the file byte-identical. **Flag for the maintainer:** if `plan.md` should ever be prettier-formatted, do it in a dedicated, reviewed commit — never as a drive-by.

Link check: a throwaway node script (run in the container, deleted before commit) extracted every markdown link from the repo, checked internal targets against the filesystem and external URLs with real HTTP requests. Result: 23 internal links OK; 26 external link instances (17 unique URLs) all returning 200.

## Decisions

| Decision                                                                                                 | Why                                                                                                                                                 | Alternatives                                                                                                       |
| -------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| Anchor all docs on the contracts + verified external facts, not sibling trees                            | Sibling worktrees are still at the scaffold commit; the contracts are the only stable truth                                                         | Waiting for the other WPs to land (I merge last; would stall docs-first decisions)                                 |
| Map SDK `unspecified` _and any unrecognized status_ → `unknown`                                          | Forward compatibility: the SDK is experimental; a new value must not crash the UI                                                                   | Exhaustive switch that fails closed (rebuild per SDK release)                                                      |
| Error codes describe the recovery action, not the cause; sign-in failures map to `daemon_unavailable`    | The UI has exactly five behaviors to offer; "sign in" and "start the daemon" both mean "open a terminal, then retry"; the message disambiguates     | Adding an `unauthenticated` code (contract change — not mine); mapping to `internal` (hides the fix from the user) |
| deb is the primary Ubuntu target                                                                         | `sbx` itself ships as `docker-sbx` deb; apt resolves the WebKitGTK/GTK runtime pair; unconfined socket access just works                            | AppImage-first (weaker deps story); snap-first (confinement work)                                                  |
| snap is a later target, behind `personal-files` grants                                                   | All daemon socket candidates live under hidden dotfile paths, which Snap's `home` interface excludes                                                | Classic confinement (store approval); bundling a socket proxy (complexity)                                         |
| Narwhal feature map built only from its public README + docs site nav                                    | Its source is proprietary; claiming internals would be invention                                                                                    | Guessing at implementation from screenshots                                                                        |
| Markdown tooling: `.markdownlint-cli2.jsonc` (MD013 off) + `.prettierignore` (plan.md); rest at defaults | 80-column wrap churns every edit, is impossible in tables, and the scaffold was never 80-wrapped; plan.md is a fixed contract prettier would reflow | Reflowing everything (churns the fixed file); blanket ignores for MD014/MD033/MD034 (fixed in content instead)     |
| `plan.md` left byte-identical, excluded from prettier                                                    | The contract file must not move under the agents building against it                                                                                | Running `prettier --write` over it and calling it formatting (the contract text itself would change)               |

## Surprises and problems

- `sbx` does **not** need Docker Engine on the host. My first-draft assumption ("install Docker first") was wrong, and is exactly the kind of thing the brief said not to invent.
- The daemon socket path is _three_ possible paths depending on socket length limits — found only by reading `local_daemon.go`, and it's the crux of the snap story.
- The SDK's `SandboxInfo.Partial` flag (list responses omit ports/labels/etc. until `Refresh`) is something WP1 will have to handle; I mention it in adr_007 as a local-implementation concern, not a contract one.
- `sbx create` in v0.56 has a _huge_ flag surface (clone mode, page sizes, TTLs, policies). Tempting to put in the user guide; none of it is reachable through the v1 bridge (`CreateSpec` is `displayName` only), so it stays in the feature map as "later".
- markdownlint v0.42 enables MD013 (line length) by default — 240 findings on the first run, over half of them in files the scaffold itself shipped.

## What is left

- Push the branch and open the PR against `main`.
- Hand off to WP1, in the PR description, the two envelope observations from adr_004 (swallowed `Details.Reason` sentinels; no `failure` field on the domain `Sandbox`) plus the mapping ADRs (003/004) so the local provider reconciles with them instead of inventing its own mapping.
- Screenshot placeholders: `docs/user-guide.md` describes UI states in words only — once WP2's UI lands, screenshots would make it much better. Deliberately not faked now.
- The snap section of the install guide says "when the snap is published" — accurate today; revisit if WP3 ships a snap in this release.

## How to verify

Run from the repo root (tooling in containers; nothing needed on the host but Docker):

```console
docker run --rm -v "$PWD":/work -w /work node:24 npx -y markdownlint-cli2 "**/*.md"
docker run --rm -v "$PWD":/work -w /work node:24 npx -y prettier --check "**/*.md"
```

Actual output from the final validation run (2026-12-16):

```text
$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y markdownlint-cli2 "**/*.md"
markdownlint-cli2 v0.24.2 (markdownlint v0.42.2)
Finding: **/*.md
Linting: 16 files
Summary: 0 issues in 0 files

$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y prettier --check "**/*.md"
Checking formatting...
All matched files use Prettier code style!
```

Link check (throwaway script, since deleted): 23 internal links resolved; 17 unique external URLs all returned 200, including `docs.docker.com/ai/sandboxes/`, the install/get-started/architecture/troubleshooting/FAQ pages, `docs.docker.com/ai/sandboxes-api/`, `github.com/docker-studio/narwhal`, `dockerstud.io/narwhal/`, `github.com/docker/sandbox-sdk`, this repo's releases/issues/advisory pages, `docs.docker.com/security/`, and `conventionalcommits.org`.

Facts to re-verify against the host before trusting them blindly (they were checked against `sbx` v0.56.0 on 2026-12-16): the `docker-sbx` package name, `sbx login`, `sbx daemon status/start/logs/restart`, `sbx diagnose`, `libfuse2t64` on Ubuntu 24.04.
