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
- adr_004: error envelope across the Wails boundary. The interesting decision: the five codes describe _what the UI can do about the error_, not what broke — `daemon_unavailable` covers sign-in and daemon-down both ("the local environment isn't usable; fix it in a terminal"), with the message field carrying the disambiguation. I mapped all nineteen SDK codes plus the connect-level errors (`ENOENT`/`ECONNREFUSED` → daemon not running).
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

### Day 2: the other work packages merged — reconciling with reality

PRs #2 (backend) and #3 (frontend) landed on `main`, and I was asked to update PR #1 against the real code. I merged `origin/main` into this branch: clean, no conflicts. The collision the round-1 brief predicted — my root prettier/markdownlint configs vs `frontend/package.json` — never happened, because WP2 scoped all of its formatting inside `frontend/` (`.prettierrc.json`, `.prettierignore`, `.npmrc`). What the merge did bring was markdown nobody had ever linted: **128 issues in 5 files** on the first post-merge run.

#### What I re-read before touching a word

- `backend/provider/local/errors.go`, `mapping.go`, `provider.go`, `sdk.go`, `backend/service/service.go`, `app.go`, `bridge_error.go` — the real error and status mapping, the validation layer, the call timeouts (list 10 s, actions 2 min, create 5 min), and the JSON-string wire format.
- `frontend/src` in full: `domain/status.ts` (the action allowlists), the three hooks (polling, screens, mutation flow), every component for the exact strings (headings, buttons, empty states), `bridge/errors.ts` (the adapter), `styles.css` (badge colors, `prefers-color-scheme`).
- WP3's worktree, read-only: its `Makefile`, `packaging/build-deb.sh`, `build-appimage.sh`, `build-all.sh`, `packaging/snap/snapcraft.yaml` + `README.md` — the real artifact names and the confinement state.
- The host `sbx` again — this time for the flags my round-1 verification never checked.

#### What changed, file by file

- **adr_004** — rewritten per the reviewer's decisions: `unauthenticated`/`permission_denied` → `daemon_unavailable` (fixed message telling the user to run `sbx login`); `unsupported`/`unimplemented` → `daemon_unavailable`; `request_too_large`/`unsupported_media_type` → `invalid_input`; `deadline_exceeded` → `daemon_unavailable` — my round-1 draft said `internal`, and a timeout meaning "the environment is not usable right now" is the right read; the merged code agreed with the reviewer, not with me. The wire-format section now defers to ADR-002's JSON-string contract instead of describing the promise shape wrong. The reason sentinels are documented as deliberately unsurfaced in v1 and as the first candidates for a contract extension — replacing my round-1 claim that they were appended to messages in parentheses (nothing appends them). Messages are fixed human sentences; raw SDK text, socket paths and request ids never reach the UI. The ADR also stated plainly that the then-merged code still forwarded raw `err.Error()` in `Message`, casting the table as the contract ahead of WP1b's implementation — a framing that lasted until WP1b landed that same afternoon (see the second merge below).
- **adr_003** — verified line-by-line against `mapping.go` (it already matched: switch default → `unknown`, `unknown` → `unspecified` for filters, the service validates filters before the provider sees them). The consequence I had guessed as "optimistic rules" is now the real thing: fixed per-status allowlists in `frontend/src/domain/status.ts` (Start on `stopped`/`failed`, Stop on `running`/`degraded`, Delete on `stopped`/`failed`/`unknown`), with WP2's rationale quoted from its journal (deleting a running sandbox would race the daemon, so the UI teaches stop-then-delete).
- **adr_005** — every rule re-verified against the real hooks and restated as implemented: polling runs only while the provider is available; `visibilitychange` stops and resumes the timer with an immediate refetch; there is no in-flight guard (accepted openly, not hidden); mutations discard their return values and trigger one immediate refresh; a `daemon_unavailable` poll error flips the app to the daemon screen; any poll error keeps the last successful table on screen.
- **user-guide.md** — rewritten against the real UI: exact empty states ("No sandboxes yet. Create one to get started."), the "New sandbox" dialog and its pending labels, the confirm dialog text, the real columns (no Labels column; empty Kits renders "—"; rows sorted newest-created-first then by name; hover shows the absolute time), and the real flows (create stays pending until the daemon finishes; a stuck start gives up after two minutes; list errors get a Retry banner, action errors a Dismiss banner).
- **install-ubuntu.md** — caught an invented flag of my own: `sbx daemon logs --tail 100` does not exist (`--follow` is the only tail-ish flag; verified against the host binary). Artifact names now verified against WP3's real scripts (`ruintan_<version>-1_<arch>.deb`, `RuinTan_<version>_<arch>.AppImage`, SHA256SUMS, dependencies computed by `dpkg-shlibdeps` with the `t64` fallback names). The snap section cites what WP3 actually drafted: strict confinement, no `personal-files` plug yet — the exact gap ADR-006 predicted, visible in their own snap README.
- **feature-map.md** — the v1 table claimed a "labels" column the real UI doesn't have (and per ADR-002, `List` doesn't refresh partial handles, so it would render permanently empty); labels moved to the future inspector row. The daemon-unavailable entry is a state, not a banner. The cloud sizing row now names flags verified on `sbx create` (`--cpus`/`--memory`; TTL is `sbx ttl`, a separate command — `--ttl` was another invention caught this round).
- **README / AGENTS / CONTRIBUTING** — the wire-format line now matches ADR-002 (a JSON string, not a bare `{ code, message }` object), `make package` is described as deb + AppImage + snap source root, and the daemon-unavailable bullet softened to "a one-sentence reason" on the morning's evidence (the then-merged constants stated the problem) — also overtaken by WP1b that afternoon (below).

#### The 128 lint findings and the boundary call

Eighty-two were table-pipe alignment (MD060) — prettier realigning tables, no word changes. Eleven were unlabeled code fences (MD040) in the merged journals — labeled `console` with a stateful script; every one was terminal output. Thirty-four were hard tabs (MD010) — inside real pasted `go test` output, where tabs are the actual bytes; converting them to spaces would falsify the evidence, so MD010 now allows tabs inside fenced code (a config change, documented in the config). One bare URL (MD034) — the PR link in `backend.md`, angle-bracketed. Prettier also normalized `*emphasis*` to `_emphasis_` in the WP files and realigned their tables, `adr_002` included.

That last sentence is the boundary call of the round: those files belong to WP1 and WP2, but they arrived on `main` never having met the root configs (their branches never carried them), and `CONTRIBUTING.md` promises every contributor that the two commands pass. I verified every change to a file I don't own with `git diff -w --word-diff` — fence labels, URL brackets, emphasis markers, table padding; zero words changed — and recorded it here and in the commit message. The alternative, excluding their files from the checks, would have made that promise false for the first contributor after this merge.

#### Config hardening, proven with a canary

Both root configs now explicitly exclude the installed and generated frontend trees (`node_modules`, `dist`, `coverage`, `wailsjs`). To prove it, I planted a violation-filled `README.md` inside `frontend/node_modules/`: the root markdownlint run skips it (its finder line reads `!**/node_modules/**`), the root prettier run passes — and the frontend's own `npm run format:check` still passes with its own config untouched (`npm ci` + format:check in the container). The canary and the installed tree were removed afterwards; the outputs below were produced with the canary present.

#### Day-2 validation (real output, 2026-12-16)

```text
$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y markdownlint-cli2 "**/*.md"
markdownlint-cli2 v0.24.2 (markdownlint v0.42.2)
Finding: **/*.md !**/node_modules/** !frontend/dist/** !frontend/wailsjs/**
Linting: 19 files
Summary: 0 issues in 0 files

$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y prettier --check "**/*.md"
Checking formatting...
All matched files use Prettier code style!

$ docker run --rm -v "$PWD/frontend":/f -w /f node:24 sh -c "npm ci --no-fund --no-audit && npm run format:check"
(npm ci reinstalls from the lockfile — output elided)
> ruintan-frontend@0.1.0 format:check
> prettier --check .

Checking formatting...
All matched files use Prettier code style!

$ node .linkcheck.mjs   # throwaway script, run in the container, deleted after
internal: 26 checked, 26 ok
external: 15 unique urls, 15 ok
```

Round 1's link check counted 17 unique URLs because it also extracted URLs from inside code blocks; this round checks rendered links only.

#### WP1b landed mid-round: a second merge of main

While the Day-2 round was being finalized, WP1b — the backend follow-up ADR-004 had been written to specify — merged to `main` as PR #5, and GitHub flipped PR #1 to "conflicting". So: a second merge of `origin/main`, this time with real conflicts in the two files WP1b and I had both touched (`adr_002_local_provider.md`, `docs/journal/backend.md`). Their content is authoritative and my side of both files had been formatting-only, so I took theirs and re-applied the mechanical pass to the new text: `console` fence labels (eleven new fences), prettier, angle brackets for the two new bare PR links.

What the landed code changed beyond the six new mapping rows:

- The messages **name the fix** — "start it with `sbx daemon start`", "sign in with `sbx login`, then try again", "update Docker Sandboxes and try again" — a stronger position than the morning's constants, which only stated the problem. My morning decision ("messages state the problem; the docs own the fix steps") was overtaken by events; the decision row below now records the landed design, and the user guide and README went back to naming the fix.
- The API's own message survives for the three actionable classes (`not_found`, `conflict`, `invalid_input`), with per-class fallback sentences when the API sends none (`messageOr` in `errors.go`). ADR-004's Messages section documents that exception alongside the fixed-sentence rule.
- The constants I quoted that morning as "the two sentences the merged code already carries" are now **detection** strings: `isDaemonUnreachable` matches the SDK's dial errors by errno or by those two substrings, and the user-facing sentence for connect failures is the fix-naming one.
- ADR-004's Context said "twenty `ErrorCode` values"; WP1b's test enumeration has nineteen, and the test file is the ground truth. Fixed (and the Day-1 note above too).

WP1b's journal says "ADR-004 is being updated to match the code (docs side)" — this subsection is that update. The ADR now quotes the landed sentences in its mapping table, its Messages section is the landed `messageOr` design, and the "until WP1b lands" paragraph is replaced by "implemented as landed, pinned by `TestMapError`". The UI-behavior column also stopped claiming toasts the real UI doesn't have — both action-error classes are dismissible banners.

#### Day-2 second validation (after the WP1b merge, real output, 2026-12-16)

No canary this time — the morning's run already proved the config exclusions; this run is over the final tree:

```text
$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y markdownlint-cli2 "**/*.md"
markdownlint-cli2 v0.24.2 (markdownlint v0.42.2)
Finding: **/*.md !**/node_modules/** !frontend/dist/** !frontend/wailsjs/**
Linting: 19 files
Summary: 0 issues in 0 files

$ docker run --rm -v "$PWD":/work -w /work node:24 npx -y prettier --check "**/*.md"
Checking formatting...
All matched files use Prettier code style!

$ node .linkcheck.mjs   # throwaway script again, run in the container, deleted after
internal: 26 checked, 26 ok
external: 16 unique urls, 16 ok

$ docker run --rm -v "$PWD/frontend":/f -w /f node:24 sh -c "npm ci --no-fund --no-audit && npm run format:check"
> ruintan-frontend@0.1.0 format:check
> prettier --check .

Checking formatting...
All matched files use Prettier code style!

$ git diff origin/main --stat -- docs/plan.md backend/
(no output — byte-identical to main)
```

The external count went from 15 to 16 URLs: WP1b's journal links PR #5.

## Decisions

| Decision                                                                                                 | Why                                                                                                                                                                                       | Alternatives                                                                                                            |
| -------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Anchor all docs on the contracts + verified external facts, not sibling trees                            | Sibling worktrees are still at the scaffold commit; the contracts are the only stable truth                                                                                               | Waiting for the other WPs to land (I merge last; would stall docs-first decisions)                                      |
| Map SDK `unspecified` _and any unrecognized status_ → `unknown`                                          | Forward compatibility: the SDK is experimental; a new value must not crash the UI                                                                                                         | Exhaustive switch that fails closed (rebuild per SDK release)                                                           |
| Error codes describe the recovery action, not the cause; sign-in failures map to `daemon_unavailable`    | The UI has exactly five behaviors to offer; "sign in" and "start the daemon" both mean "open a terminal, then retry"; the message disambiguates                                           | Adding an `unauthenticated` code (contract change — not mine); mapping to `internal` (hides the fix from the user)      |
| deb is the primary Ubuntu target                                                                         | `sbx` itself ships as `docker-sbx` deb; apt resolves the WebKitGTK/GTK runtime pair; unconfined socket access just works                                                                  | AppImage-first (weaker deps story); snap-first (confinement work)                                                       |
| snap is a later target, behind `personal-files` grants                                                   | All daemon socket candidates live under hidden dotfile paths, which Snap's `home` interface excludes                                                                                      | Classic confinement (store approval); bundling a socket proxy (complexity)                                              |
| Narwhal feature map built only from its public README + docs site nav                                    | Its source is proprietary; claiming internals would be invention                                                                                                                          | Guessing at implementation from screenshots                                                                             |
| Markdown tooling: `.markdownlint-cli2.jsonc` (MD013 off) + `.prettierignore` (plan.md); rest at defaults | 80-column wrap churns every edit, is impossible in tables, and the scaffold was never 80-wrapped; plan.md is a fixed contract prettier would reflow                                       | Reflowing everything (churns the fixed file); blanket ignores for MD014/MD033/MD034 (fixed in content instead)          |
| `plan.md` left byte-identical, excluded from prettier                                                    | The contract file must not move under the agents building against it                                                                                                                      | Running `prettier --write` over it and calling it formatting (the contract text itself would change)                    |
| Bring the merged WP markdown under the root rules mechanically, not by exclusion                         | Their branches predated the configs; excluding them would make CONTRIBUTING's promise false for the first contributor after this merge                                                    | Per-file lint ignores (the promise goes false); rewriting their prose (oversteps the boundary)                          |
| MD010 allows tabs inside fenced code                                                                     | Journals paste real `go test`/Makefile output where hard tabs are the authentic bytes                                                                                                     | Converting pasted tabs to spaces (falsifies the evidence)                                                               |
| Root checks explicitly ignore the installed and generated frontend trees                                 | `frontend/` formats itself; after `npm ci` a root glob would sweep hundreds of installed READMEs                                                                                          | Relying on `.gitignore` (neither tool reads it)                                                                         |
| Fixed messages name the fix; the install guide owns the fuller steps                                     | WP1b's landed constants carry the sentences ("start it with `sbx daemon start`", "sign in with `sbx login`, then try again"); a problem-only sentence leaves the user guessing what to do | Problem-statement-only messages (my morning position, written against the pre-WP1b constants and overtaken hours later) |

## Surprises and problems

- `sbx` does **not** need Docker Engine on the host. My first-draft assumption ("install Docker first") was wrong, and is exactly the kind of thing the brief said not to invent.
- The daemon socket path is _three_ possible paths depending on socket length limits — found only by reading `local_daemon.go`, and it's the crux of the snap story.
- The SDK's `SandboxInfo.Partial` flag (list responses omit ports/labels/etc. until `Refresh`) is something WP1 will have to handle; I mention it in adr_007 as a local-implementation concern, not a contract one.
- `sbx create` in v0.56 has a _huge_ flag surface (clone mode, page sizes, TTLs, policies). Tempting to put in the user guide; none of it is reachable through the v1 bridge (`CreateSpec` is `displayName` only), so it stays in the feature map as "later".
- markdownlint v0.42 enables MD013 (line length) by default — 240 findings on the first run, over half of them in files the scaffold itself shipped.
- Round 1 verified `sbx` commands; round 2 verified flags — and caught two inventions of my own that had survived round 1 (`--tail` on `sbx daemon logs`, `--ttl` on `sbx create`). "Verify every sbx fact" has to include the flags.
- The merged `errors.go` already mapped more rows than the reviewer's list (`gone`/`resource_exhausted` → `conflict`, `unavailable`/`deadline_exceeded` → `daemon_unavailable`) — the reviewer's items were the deltas, and my round-1 table was right on those rows and wrong on `deadline_exceeded`.
- `make image` and `make package` exist as targets on `main`, but their inputs (`Dockerfile.dev`, `packaging/`) only exist in WP3's unmerged branch.
- WP2's bridge adapter already accepts the JSON-string wire format — it was built tolerant of every plausible shape before WP1's review round fixed the format, so the wire change didn't break them.
- WP1b (PR #5) landed while the Day-2 round was in flight — PR #1 flipped to conflicting between my first and second merge of `main`. With four work packages landing in one day, "merge main once" is not a plan.
- My own ADR-004 Context claimed "twenty `ErrorCode` values"; WP1b's tests enumerate nineteen. Even counts are facts to verify, not vibes.

## What is left

- ~~Push the branch and open the PR~~ — done: <https://github.com/ContainerSecurity-dev/ruintan/pull/1>. Hand-off notes for WP1 (the two envelope observations from adr_004, and the request to reconcile with the 003/004 mappings) are in the PR description. The Day-2 reconciliation round is pushed to the same PR.
- ~~**WP1b** (backend follow-up): implement the ADR-004 rows the merged code didn't have yet, and the fixed sentences~~ — landed as PR #5 while this round was in flight; ADR-004 now documents the landed mapping and messages instead of specifying pending work.
- WP3's merge: `Dockerfile.dev` and `packaging/` are referenced by the `Makefile` but live in WP3's branch; the install guide's build-from-source path assumes the plan's merge order (WP4 merges last). On this branch alone, `make image` and `make package` wait for WP3.
- Screenshots for `user-guide.md` once the app runs against a real daemon — still prose-only, deliberately.
- The snap is not published; the install guide says so and points at ADR-006. Revisit if WP3 ships one.

## How to verify

Run from the repo root (tooling in containers; nothing needed on the host but Docker):

```console
docker run --rm -v "$PWD":/work -w /work node:24 npx -y markdownlint-cli2 "**/*.md"
docker run --rm -v "$PWD":/work -w /work node:24 npx -y prettier --check "**/*.md"
docker run --rm -v "$PWD/frontend":/f -w /f node:24 sh -c "npm ci && npm run format:check"
```

The first two commands must pass for the whole repo; the third proves the frontend's own formatting is unaffected by the root configs. Actual output from the Day-1 final validation run (2026-12-16):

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
