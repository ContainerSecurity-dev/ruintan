# Work package 2: React frontend

Agent: GLM (OpenCode subagent)
Started: 2026-12-16

## The goal

Build the RuinTan UI in `frontend/`: Vite + React + TypeScript (strict), the bridge types from
`docs/plan.md`, a real Wails adapter plus an auto-selected mock bridge, the sandbox table with
lifecycle actions, polling that pauses when hidden, and a Vitest + Testing Library suite against
the mock. All tooling verified inside Docker (`node:24`) because the host has no Node.

## How it went

(Chronological, first person. Dead ends included.)

### Contracts first

Read `AGENTS.md`, `docs/plan.md`, ADR-001, `backend/domain/*.go` and `backend/provider/provider.go`
before writing anything. The bridge contract is fixed in the plan: `SandboxStatus` (9 values),
`Sandbox`, `CreateSpec`, `BridgeError` (5 codes) and the six `Bridge` methods (`ProviderInfo`,
`ListSandboxes(status)`, `CreateSandbox`, `StartSandbox`, `StopSandbox`, `DeleteSandbox`). I mirror
them verbatim in `frontend/src/bridge/types.ts` and treat them as untouchable. One thing the plan
does not pin down: _how_ a rejected Wails promise carries the `BridgeError` — Wails v2 rejects with
the Go error's string. So the adapter normalizes every rejection through `toBridgeError`
(object / JSON string / `"code: message"` / plain Error → `internal`), which keeps the UI
decoupled from WP1's exact serialization choice.

### Toolchain check before writing config

The work package told me to check the npm version inside `node:24` and upgrade in-container if it
predates 11.10.0 (the first version that honours `min-release-age`). Checked first thing:

```console
$ docker run --rm node:24 sh -c "node -v && npm -v"
v24.24.0
11.21.3
```

11.21.3 ≥ 11.10.0, so no upgrade step is needed and `npm ci` works with the shipped npm directly.
The engines floor (`node >=24`, `npm >=11.10.0`) plus `engine-strict=true` in `frontend/.npmrc`
fails loudly if a future image regresses. `ignore-scripts=true` is set there too.

I also asked the registry what's current, because guessing major versions wastes container cycles:
vite 8.4.x, vitest 5.1.x, `@vitejs/plugin-react` 6.x, jsdom 31, `eslint-plugin-react-hooks` 7.x,
`eslint-plugin-react-refresh` 0.5.x, `globals` 17. Package ranges pin those majors and the
lockfile pins exact versions.

A nice detail while installing: `npm install` resolved vite to **8.4.2**, not the 8.4.4 that
`npm view` reported — `min-release-age=5` had refused the freshly published 8.4.4. The cooldown is
visibly doing its job on this lockfile.

### ESLint plugin archaeology

`eslint-plugin-react-hooks` v7 (current) restructured its configs, and I didn't want to guess. I
wrote a throwaway introspection script, ran it in the container, and learned:

- `configs['recommended-latest']` is `{ plugins: ['react-hooks'], rules: {...} }` — the `plugins`
  array is **not** flat-config compatible (flat config wants an object map). So my `eslint.config.js`
  registers the plugin itself and spreads only the rules. v7 adds a pile of new rules
  (`set-state-in-effect`, `purity`, `immutability`, `refs`, …) at error level.
- `eslint-plugin-jsx-a11y` 6.10 exposes `flatConfigs.recommended` — self-contained, dropped into
  the flat array as-is.
- `eslint-plugin-react-refresh` has no config presets — plain plugin + `only-export-components`.

Deleted the introspection script afterwards; the eslint config is the durable record.

### Bridge layer

- `src/bridge/types.ts` — the plan's contract, verbatim, plus a named `ProviderInfo` for the
  inline return type (same shape).
- `src/bridge/errors.ts` — `toBridgeError` normalization, `isBridgeError` guard, `bridgeError`
  factory. Unit-tested for all four input shapes.
- `src/bridge/wails.ts` — calls `window.go.main.App.*`, wraps every promise so rejections are
  always `BridgeError`s. `createWailsBridge()` throws a descriptive error if the bindings are
  missing (the "fails clearly outside Wails" guard), and `window.go` presence is what selects it.
- `src/bridge/mock.ts` — in-memory daemon: 220 ms call latency, create walks
  `creating → starting → running` (~1.2 s + 1.6 s), start/stop/deleting transitions with guards so
  stale timers can't resurrect deleted sandboxes, lifecycle validation that mirrors the daemon
  (`conflict` on wrong-state transitions, `not_found`, `invalid_input` on empty/long names,
  `conflict` on duplicates, `daemon_unavailable` everywhere when turned down), a one-shot
  `simulateListFailure`, `setDaemonAvailable`, `snapshot()` for assertions, and a five-sandbox demo
  seed so `npm run dev` isn't an empty screen.
- `src/bridge/index.tsx` — `selectBridge()` (wails when `window.go` exists, mock otherwise),
  `BridgeProvider` and `useBridge`.

### UI

State lives in two hooks; components are dumb. `useSandboxes` owns polling: fetch on
mount/filter-change/refresh, `setInterval` at 3 s, a `visibilitychange` listener that stops the
interval when hidden and refetches immediately when visible again. `useAppState` composes provider
status + list into three derived screens (`connecting` / `daemon-unavailable` / `ready`) —
derived at render time, never stored, which matters below.

Components: `SandboxTable` (name, status badge, image, kits, relative created time; `aria-label`ed
row actions; `th scope` everywhere), `StatusFilter` (a labelled `select` that passes the filter
straight to `ListSandboxes` — server-side on purpose), `Modal` (focus trap, Escape, focus restore),
`CreateDialog` (client validation + bridge errors inline, `aria-invalid`/`aria-describedby`),
`ConfirmDialog` (`role="alertdialog"`, Cancel focused first), `DaemonUnavailable` (the required
"Docker Sandboxes daemon not available" heading, reason message, Retry), `ErrorBanner`
(`role="alert"`, Retry or Dismiss).

Theme is CSS variables only: light values in `:root`, dark overrides under
`prefers-color-scheme: dark`, `color-scheme: light dark` for native widgets. Badge colors are
explicit fg/bg pairs per status for both themes — no `color-mix()`, because Ubuntu 22.04's
WebKitGTK is too old for it (ADR-001's packaging note about WebKitGTK versions is why that
matters). No UI component library anywhere.

### What lint caught

First verification round: `tsc` passed; eslint failed with the new react-hooks v7
`set-state-in-effect` rule — my mount effect called `void checkProvider()`, a `useCallback` whose
setStates live after an `await`, but the rule can't see asynchrony through an external function
call. Restructuring into `useProviderStatus` (async load defined _inside_ the effect, the blessed
pattern `useSandboxes` already used, plus a `recheck()` callback reserved for the Retry button)
fixed it without a suppression. Two `react-refresh/only-export-components` warnings on
`bridge/index.tsx` (a provider file inherently exports a component + hook) got a scoped
config override — that's a legitimate file-shape decision, not a code smell.

Also a design fix the tests forced: when the daemon dies _mid-poll_, the daemon screen was showing
the stale, empty provider message from mount. `providerMessage` now prefers the fresh
`daemon_unavailable` list error over the cached provider one.

### Verification (all inside `node:24`, worktree mounted at `/src`)

```console
$ npm run format:check && npm run lint && npm run typecheck
All matched files use Prettier code style!
(eslint: clean, no output)
(tsc: clean, no output)

$ npm test
Test Files  7 passed (7)
     Tests  48 passed (48)

$ npm run build
vite v8.4.2 building client environment for production build...
✓ 33 modules transformed.
dist/index.html                   0.39 kB │ gzip:  0.26 kB
dist/assets/index-CZuwlpYj.css   6.86 kB │ gzip:  2.06 kB
dist/assets/index-D-W4oA3N.js   236.34 kB │ gzip: 73.93 kB
✓ built in 167ms

$ npm ci --no-fund --no-audit && npm test
(reinstalls from the lockfile; 48/48 still green)
```

## Decisions

| Decision                                                                                                            | Why                                                                                                                                                          | Alternatives                                                                 |
| ------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------- |
| npm from the `node:24` image as-is (11.21.3)                                                                        | Already ≥ 11.10.0, so the dependency cooldown is enforced by the shipped npm                                                                                 | Upgrading npm in every ephemeral container run — noise for nothing           |
| `window.go.main.App` presence selects wails vs mock bridge                                                          | Plan requires: real adapter in Wails, mock in plain `vite dev`                                                                                               | Env flag / query param — more knobs, no benefit                              |
| `toBridgeError` accepts object / JSON-string / `"code: message"` / Error                                            | Wails v2 rejects with the Go error's string; WP1 owns the exact `domain.Error` serialization, so the adapter handles all plausible shapes defensively        | Assume one shape and break when WP1 lands                                    |
| Mock rejects with frozen `{ code, message }` objects                                                                | Matches the `BridgeError` contract exactly; plain objects keep `rejects.toMatchObject` assertions trivial                                                    | A `BridgeError` class — nicer stacks but a name clash with the contract type |
| Fixed mock delays (220 ms API, ~1.2–1.6 s transitions), no jitter                                                   | "Realistic" but deterministic — fake-timer tests assert exact boundaries (219 ms → pending, +1 ms → resolved)                                                | Random jitter — flaky tests                                                  |
| Delete removes the sandbox within the API latency (no `deleting` period)                                            | Keeps "row disappears after confirm" testable without long sleeps; `deleting` is still covered by seeded rows                                                | Blocking ~1 s then waiting a poll cycle — slow, racy tests                   |
| UI lifecycle policy: start ⟵ `stopped`/`failed`; stop ⟵ `running`/`degraded`; delete ⟵ `stopped`/`failed`/`unknown` | Transitional states get no actions; deleting a _running_ sandbox would race the daemon, so the UI teaches stop-then-delete; the mock enforces the same rules | Allow delete while running — guarantees `conflict` on every accidental click |
| Status filter passed straight to `ListSandboxes`                                                                    | Exercises the contract's `status: SandboxStatus \| ''` parameter; the mock implements the same filtering                                                     | Filter client-side — hides contract bugs                                     |
| Single strict `tsconfig.json`, `tsc` in the build script                                                            | Project references + `noEmit` is the template's footgun; one project covering `src` + `vite.config.ts` is simpler                                            | Vite template's tsconfig.app/node split                                      |
| Screens derived at render time, never stored                                                                        | The react-hooks v7 `set-state-in-effect` rule forbids sync setState in effects; derivation needs no effects at all                                           | An effect that flips screen state on errors — rule violation                 |
| ESLint override: `react-refresh/only-export-components` off for `bridge/index.tsx`                                  | A React context provider file legitimately exports component + hook; the warning has no fix that isn't worse                                                 | Splitting provider and hook across files — more imports, same warning        |
| Theme via `prefers-color-scheme` + CSS variables only, explicit per-status color pairs                              | Work package says "following the system"; `color-mix()` needs a WebKitGTK newer than Ubuntu 22.04's                                                          | A manual toggle; `color-mix()` — silent bad colors on older GTK              |

## Surprises and problems

- `eslint-plugin-react-hooks` v7's flat config exports aren't what the old docs say —
  `recommended-latest`'s `plugins: ['react-hooks']` array is unusable in flat config, so the plugin
  is registered manually and only the rules are spread. Cost me an introspection round trip.
- `set-state-in-effect` is _strict_: it flags calling any setState-bearing external function from
  an effect, even when every setState sits behind an `await`. The fix (define the async loader
  inside the effect) is actually the better pattern anyway — it enabled the `cancelled` guard for
  free.
- In jsdom tests, visible text collides more than you'd think: the filter `select` renders one
  `<option>` per status (so `getByText('starting')` matches twice) and the delete dialog's `<h2>`
  shares its label with the confirm button. Scoped queries (`{ selector: '.status-badge' }`,
  `getByRole`) are the cure.
- `min-release-age=5` silently changed my dependency resolution: vite 8.4.4 was published within
  the cooldown, so the lockfile got 8.4.2. Exactly the supply-chain behaviour the setting exists
  for, but it would be confusing in a `npm install` that "refuses" the newest version.

## What is left

- Real in-Wails verification needs WP1's `App` bindings — until that lands, the wails adapter is
  covered by unit tests with a stubbed `window.go`, not exercised end-to-end.
- The poll's auto-recovery behaviour (daemon comes back mid-run → screen flips back without a
  click) is deliberate but worth a UX pass with the real daemon.
- Accessibility: markup is labelled, roled, focus-trapped and keyboard-operable, but nobody has
  driven it with an actual screen reader on WebKitGTK yet.
- A `coverage` threshold setting for vitest could be added when CI (WP3) asks for it.

## How to verify

All commands run with the worktree mounted into `node:24`, e.g.

```bash
docker run --rm -v "$PWD:/src" -w /src/frontend node:24 sh -c \
  "npm ci && npm run format:check && npm run lint && npm run typecheck && npm test && npm run build"
```

- `npm run format:check` — Prettier clean.
- `npm run lint` — eslint clean (flat config, typescript-eslint + react-hooks v7 + jsx-a11y).
- `npm run typecheck` — `tsc` strict, no output.
- `npm test` — 48 tests in 7 files: bridge contract/mocking/selection, lifecycle policy,
  formatting, table rendering + per-status action enabling, create validation, duplicate-name
  conflict, delete confirmation, daemon-unavailable + retry, list-error retry, action-error
  dismissal, and the 3 s polling pause/resume on `visibilitychange` with fake timers.
- `npm run build` — production bundle into `frontend/dist` (git-ignored).
- `npm run dev` in a plain browser: no `window.go`, so the mock bridge runs the UI with the demo
  seed.
