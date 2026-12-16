# Work package 4: documentation

Agent: GLM (OpenCode subagent)
Started: 2026-12-16

## The goal

I own everything a reader touches: the ADR series (adr_003 onward, skipping adr_002 which WP1 owns and adr_010 which WP3 owns), `docs/install-ubuntu.md`, `docs/user-guide.md`, `docs/feature-map.md`, plus improvements to `README.md` and `AGENTS.md`, and new `CONTRIBUTING.md` and `SECURITY.md`. No code changes. The contracts in `backend/domain` and `backend/provider/provider.go` are fixed; if a doc makes a contract look wrong, I write that here and stop at the boundary.

## How it went

### Day 1, morning: reading before writing

I started by reading everything I own and everything that constrains me: `AGENTS.md`, `README.md`, `docs/plan.md`, `adr_001`, `backend/domain/*.go`, `backend/provider/provider.go`, the `Makefile` and `go.mod`. The repo is a scaffold — two commits, no `frontend/`, no `backend/provider/local/`, no `Dockerfile.dev`, no `.github/`.

I checked the sibling worktrees (read-only, as agreed): all three (`wp-1-backend`, `wp/2-frontend`, `wp-3-packaging-ci`) are still at the scaffold commit `e18fdfc`. So the other agents' implementations do not exist yet. That settles a big question: my docs must be anchored on the _contracts_ (`plan.md`, the domain types, the provider interface, the bridge shape in the plan) and on verified external facts (`sbx`, the SDK, Wails), not on code I can read in a sibling tree. Where an ADR makes a mapping decision (status mapping, error mapping), I am the first to write it down; I'll flag in this journal that WP1 should reconcile with these ADRs if they picked differently.

### Day 1: fact-gathering (the fun part)

The brief says "do not invent commands or flags", so before writing a word of `install-ubuntu.md` I verified everything I could against the host's `sbx` v0.56.0 and the official docs:

- `sbx --help`, `sbx version`, `sbx ls --help`, `sbx daemon --help`, `sbx setup --help`, `sbx create --help`, `sbx diagnose --help` — all run read-only on the host. The command surface is rich (attach, cp, create, exec, inspect, ls, move, port, prune, rm, run, stop, ttl, daemon, df, diagnose, mcp, policy, reset, schedule, secret, settings, template, tui, volume, env, kit, skills).
- Official docs I fetched and mined: the [Sandboxes landing page](https://docs.docker.com/ai/sandboxes/), [install](https://docs.docker.com/ai/sandboxes/install/), [get started](https://docs.docker.com/ai/sandboxes/get-started/), [architecture](https://docs.docker.com/ai/sandboxes/architecture/), [troubleshooting](https://docs.docker.com/ai/sandboxes/troubleshooting/), and the [API/SDK page](https://docs.docker.com/ai/sandboxes-api/).

Facts that shaped the docs:

1. **`sbx` on Linux requires Ubuntu 24.04+** (per the official install page). So RuinTan's Ubuntu baseline is 24.04 too — the app is useless where `sbx` refuses to run. This aligns neatly with WebKitGTK: Ubuntu 22.04+ uses the `libwebkit2gtk-4.1-0` ABI, and the Wails v2 docs confirm the runtime deps (`libgtk-3-0`, `libwebkit2gtk-4.1-0`) and the `webkit2_41` build tag.
2. **Docker Engine is NOT required.** The install page says plainly: "You don't need Docker Desktop or Docker Engine to use `sbx`." The daemon RuinTan talks to is `sandboxd`, reached over a Unix socket, not the Docker daemon. Getting this wrong would have been embarrassing.
3. **The exact socket path**, from the SDK source (`local_daemon.go`): `sandboxd.sock` under `${XDG_STATE_HOME:-~/.local/state}/sandboxes/sandboxes/sandboxd/`, with fallbacks (`~/.sbx/run/d`, `/tmp/sboxd-<uid>-sandboxes`) when the path is too long for a Unix socket. This matters for the snap confinement ADR: all of those are hidden dotfile paths, and Snap's `home` interface does not grant access to hidden files — a strictly confined snap cannot even reach the daemon without `personal-files` interface grants.
4. **The SDK status set** (from `sandboxes.go`): `creating`, `starting`, `running`, `degraded`, `stopping`, `stopped`, `deleting`, `failed`, `unspecified`. The domain model in the repo has the same eight visible statuses plus `unknown` — so `unspecified` (and any future unrecognized value) must fold into `unknown`. The bridge contract in the plan lists exactly those nine domain statuses. The mapping is 1:1 except that tail.
5. **The SDK error model** (from `errors.go`): twenty `ErrorCode` values plus `Details.Reason` sentinels (`NAME_IN_USE`, `SANDBOX_NOT_RUNNING`, `RATE_LIMIT`, ...). The domain error envelope has five codes — `daemon_unavailable`, `not_found`, `invalid_input`, `conflict`, `internal`. So the ADR-004 job is defining the fold from twenty-plus to five, in a way the UI can actually branch on.
6. **KVM** is required for _local sandboxes_ (`lsmod | grep kvm`, `kvm` group, `usermod -aG kvm $USER`) — verified from the official install page. The GUI itself doesn't need KVM (the daemon manages the microVMs), but a user who can't create sandboxes will file bugs against the app if the guide doesn't mention it.
7. **Narwhal's public surface**, from its GitHub README and docs site only: it's a macOS app, proprietary, "alpha in private testing", with sessions, shells, work, artifacts, canvases, approvals ("Needs you"), PR review, notifications, schedules, kits, sbxenv, appearances, Stream Deck, and an experimental Agent Host Protocol. I built the feature map from its docs-site navigation and README, and labeled what is v1, near, and later.

### Day 1: drafting the ADRs

With the facts pinned, I wrote five ADRs (adr_003 through adr_007), keeping each to the house style of adr_001: Context / Decision / Consequences, short and decision-focused.

- adr_003: status model + SDK mapping. The interesting decision: `unknown` is the default for _anything_ the provider doesn't recognize, not just `unspecified` — that's the forward-compatibility play, since the SDK is experimental and its status set can grow.
- adr_004: error envelope across the Wails boundary. The interesting decision: the five codes describe _what the UI can do about the error_, not what broke — `daemon_unavailable` covers sign-in and daemon-down both (both are "the local environment isn't usable; fix it in a terminal"), with the message field carrying the disambiguation. I mapped all twenty SDK codes plus the connect-level errors (`ENOENT`/`ECONNREFUSED` → daemon not running).
- adr_005: polling vs events. The SDK exposes no watch/stream API, so there is nothing to push; v1 polls `ListSandboxes` every 3 s while the window is visible, per the plan. The decision records how to swap in events later without a bridge signature change.
- adr_006: packaging targets and confinement trade-offs. This one has real content because of fact 3: deb is primary (matches how `sbx` itself ships on Ubuntu, gets dependency resolution for the WebKitGTK pair), AppImage second (unconfined, portable, FUSE caveat), snap last (strict confinement blocks the dotfile socket paths; needs `personal-files` grants or classic). I deliberately left implementation mechanics to WP3's adr_010.
- adr_007: cloud-readiness of the Provider interface. The SDK's one-client-two-backends design (`NewLocalClient` / `NewCloudClient`) is the anchor; the decision is that the interface stays capability-minimal and everything local-only stays out of it.

I hit one contract-shaped snag while writing adr_004: the SDK's `Error` struct carries useful `Details.Reason` strings (e.g. `NAME_IN_USE`) that the five-code envelope cannot express, and the domain `Sandbox` type has no `failure` field even though the SDK reports `Failure{Reason, Message}` on failed sandboxes. Both are fine for v1 — the message field absorbs the reason — but I note them below under "What is left" rather than touching the contracts.

## Decisions

| Decision                                                                                              | Why                                                                                                                                              | Alternatives                                                                                                               |
| ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------- |
| Anchor all docs on the contracts + verified external facts, not sibling trees                         | Sibling worktrees are still at the scaffold commit; the contracts are the only stable truth                                                      | Waiting for the other WPs to land (I merge last; would stall the whole point of docs-first decisions)                      |
| Map SDK `unspecified` _and any unrecognized status_ → `unknown`                                       | Forward compatibility: the SDK is experimental and its status set can grow; a new value must not crash the UI                                    | Exhaustive switch that fails closed (rebuild required per SDK release)                                                     |
| Error codes describe the recovery action, not the cause; sign-in failures map to `daemon_unavailable` | The UI has exactly five behaviors to offer; "sign in" and "start the daemon" both mean "open a terminal, then retry" — the message disambiguates | Adding an `unauthenticated` code (contract change — not mine to make); mapping to `internal` (hides the fix from the user) |
| deb is the primary Ubuntu target                                                                      | `sbx` itself ships as `docker-sbx` deb; apt resolves the WebKitGTK/GTK runtime pair; unconfined socket access just works                         | AppImage-first (weaker deps story), snap-first (confinement work)                                                          |
| snap is a later target, behind `personal-files` grants                                                | All daemon socket candidates live under hidden dotfile paths, which Snap's `home` interface excludes                                             | Classic confinement (store approval needed); bundling a socket proxy (complexity, no user ask)                             |
| Narwhal feature map built only from its public README + docs site nav                                 | Its source is proprietary; claiming internals would be invention                                                                                 | Guessing at implementation from screenshots                                                                                |

## Surprises and problems

- `sbx` does **not** need Docker Engine on the host. My first draft assumption ("install Docker first") was wrong and is exactly the kind of thing the brief said not to invent.
- The daemon socket path is _three_ possible paths depending on socket length limits — I only found this by reading `local_daemon.go`, and it's the crux of the snap story.
- The SDK's `SandboxInfo.Partial` flag (list responses omit ports/labels/etc. until `Refresh`) is something WP1 will have to handle; I mention it in adr_007 as a local-implementation concern, not a contract one.
- `sbx create` in v0.56 has a _huge_ flag surface (clone mode, page sizes, TTLs, policies). Tempting to put in the user guide; none of it is reachable through the v1 bridge (`CreateSpec` is `displayName` only), so it stays in the feature map as "later".

### Day 1, afternoon: the user-facing docs

`install-ubuntu.md` practically wrote itself once the facts were pinned — the structure is: get `sbx` working (three verified steps), then install RuinTan in one of three formats, then troubleshooting keyed to the two failure states the app can actually detect (daemon down, WebKitGTK missing) plus the snap-confinement footnote from ADR-006. My favorite find while writing it: `sbx diagnose` prints a `--format github-issue` option, which is why the "report a problem" section asks for `sbx diagnose` output by name.

`user-guide.md` is deliberately honest about what the buttons _don't_ do — v1's create dialog asks only for a display name, and the guide says that's deliberate rather than apologizing for it. I anchored every claim to the bridge contract from the plan (poll every 3 s, status filter passed through, five error shapes per ADR-004).

`feature-map.md` needed the most care because of the Narwhal constraint. I built it in five tiers (v1 / next / later / cloud / beyond), gave every row an "inspired by" or "rides on" provenance — the sbx command that makes it real, or the Narwhal doc page that inspired it — and added a "what RuinTan is not trying to be" section, because the README-level framing (supervisor, not a session-based work environment) is the most important thing for anyone arriving from Narwhal's docs site to understand. First draft had a typo in the Narwhal docs URL (`narwal`) — caught it on re-read, fixed before commit.

## What is left

- Validation pass: markdownlint + prettier in the node container, plus a link check over external URLs (results pasted below once run).
- README/AGENTS improvements, CONTRIBUTING.md, SECURITY.md.
- Push, PR, and flag the two envelope observations above to the WP1 owner in the PR description.

## How to verify

See the validation section at the end of this journal for the actual command output.
