# RuinTan user guide (v1)

RuinTan is a supervisory desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/): one window that answers "what sandboxes exist on this machine, what state are they in, and what can I do with them?" It is not a terminal, not a Docker Desktop replacement, and in v1 it manages only sandboxes on your own machine (the local `sandboxd` daemon).

Not installed yet? Start with the [Ubuntu install guide](install-ubuntu.md).

## First launch

RuinTan connects to the same local daemon the `sbx` CLI uses. On a healthy machine you land straight in the sandbox table. If `sbx` isn't installed, isn't signed in, or its daemon isn't running, you get a banner instead of a table — with the exact command to fix it in a terminal (`sbx login`, `sbx daemon start`, …). Fix it outside the app; RuinTan retries every few seconds and picks up the change on its own.

The window follows your system theme (light, dark) automatically.

## The sandbox table

Every sandbox the daemon knows about, one row per sandbox, refreshed every few seconds — including changes made outside RuinTan, so a `sbx stop` in another terminal shows up here almost immediately. Each row shows:

- **Name** — the sandbox's display name; the identifier used by all actions.
- **Status** — a colored badge (see below).
- **Image** — the sandbox's image reference.
- **Kits** — the kit references the sandbox was built with.
- **Labels** — the sandbox's labels.
- **Created** — when the daemon created it.

A status filter narrows the list to one status at a time (e.g. only `running`); the provider does the filtering, not the app.

### What the statuses mean

| Status     | Meaning                                                      | What you can do                                                            |
| ---------- | ------------------------------------------------------------ | -------------------------------------------------------------------------- |
| `creating` | The daemon is building the sandbox                           | Wait; it becomes `starting`, then `running`                                |
| `starting` | The sandbox is booting                                       | Wait                                                                       |
| `running`  | The sandbox is up                                            | Stop, delete                                                               |
| `degraded` | Up, but something is wrong (e.g. not responding)             | Stop, delete — or check `sbx daemon logs`                                  |
| `stopping` | Shutting down                                                | Wait                                                                       |
| `stopped`  | Saved on disk; its state survives                            | Start, delete                                                              |
| `deleting` | Being removed                                                | Nothing; the row disappears when done                                      |
| `failed`   | The daemon gave up on it                                     | Start (retry), delete                                                      |
| `unknown`  | The daemon reported a status this version doesn't understand | Any action — it either works and refreshes, or fails with an error message |

`stopped` sandboxes keep everything inside them — installed packages, pulled images, files — so starting one again resumes where it left off. Deleting one destroys its disk and everything on it. That asymmetry is the whole point of having two buttons.

## Creating a sandbox

**New sandbox** opens a dialog that asks for one thing: a display name.

That is deliberate. v1 creates a default sandbox (the daemon's default workload) without workspace mounts, kits, resources, or network rules — those knobs all exist in the `sbx` CLI, and RuinTan won't pretend to expose them until it can expose them honestly. See the [feature map](feature-map.md) for where creation options are heading.

The new sandbox appears in the table as `creating` and moves to `running` on its own. A name that's already taken, or otherwise rejected by the daemon, shows an error on the name field.

## Starting, stopping, deleting

Actions are per-row and always confirmed where they matter:

- **Start** — offered on stopped and failed sandboxes. The row flips through `starting` to `running`.
- **Stop** — offered on running and degraded sandboxes. The row settles in `stopped`; nothing is lost.
- **Delete** — offered on anything not already deleting. It asks for confirmation, because deleting removes the sandbox's filesystem and every image and package inside it — there is no undo. Files in your host working tree are unaffected (only the sandbox's own contents are destroyed), but anything created _inside_ the sandbox goes with it.

Acting on a sandbox that changed state under you (e.g. it stopped between the table render and your click) produces a conflict message rather than a mystery: refresh happens on the next poll tick, and the message says what state the daemon saw.

## Errors

Every failure comes back as a short message with one of five shapes: the environment isn't usable (banner — daemon or sign-in), the sandbox is gone (list refreshes), your input was wrong (form error), the sandbox's state doesn't allow it (toast), or something unexpected happened (toast). The intent is that each message names the next step, and none of them require reading a log to act on. When they do, the log to read is `sbx daemon logs`.

## What v1 deliberately doesn't do

No terminal into sandboxes (`sbx exec`, `sbx attach`), no file transfer (`sbx cp`), no workspace or kit pickers at creation, no network policy management (`sbx policy`), no secrets (`sbx secret`), no logs streaming, no cloud sandboxes. All of these exist in `sbx` today and are on RuinTan's roadmap in the [feature map](feature-map.md) — v1 aims to do the supervisory core well rather than wrap the whole CLI.

## Where to report problems

[Open an issue](https://github.com/ContainerSecurity-dev/ruintan/issues) with the `sbx version`, `sbx diagnose` output, and what the banner or error message said. For security problems, see [SECURITY.md](../SECURITY.md).
