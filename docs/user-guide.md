# RuinTan user guide (v1)

RuinTan is a supervisory desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/): one window that answers "what sandboxes exist on this machine, what state are they in, and what can I do with them?" It is not a terminal, not a Docker Desktop replacement, and in v1 it manages only sandboxes on your own machine (the local `sandboxd` daemon).

Not installed yet? Start with the [Ubuntu install guide](install-ubuntu.md).

## First launch

While RuinTan connects you see a "Connecting to Docker Sandboxes…" state. From there the app goes to exactly one of two places:

- **The sandbox table**, with a "Docker Sandboxes — local" line in the header.
- **The daemon-unavailable state**: the daemon isn't reachable, you aren't signed in, or `sbx` isn't installed. The heading reads "Docker Sandboxes daemon not available", the message is one sentence naming the fix (for example: "sign in with `sbx login`, then try again", or "the local Docker Sandboxes daemon is not running; start it with `sbx daemon start`"), and a **Retry** button re-checks once you've fixed it in a terminal — the [troubleshooting section of the install guide](install-ubuntu.md#troubleshooting) has the full steps.

The daemon-unavailable state does not poll in the background; press Retry (or reopen the app) after fixing the cause.

The window follows your system theme (light, dark) automatically.

## The sandbox table

Every sandbox the daemon knows about, one row per sandbox. The list refreshes every 3 seconds while the window is visible — including changes made outside RuinTan, so a `sbx stop` in another terminal shows up here almost immediately. Rows are ordered newest-created first, then by name. Each row shows:

- **Name** — the sandbox's display name; the identifier used by all actions.
- **Status** — a colored badge (see below).
- **Image** — the sandbox's image reference.
- **Kits** — the kits the sandbox was built from (empty shows as "—").
- **Created** — how long ago the daemon created it; hover for the absolute time.

A **Status** selector above the table narrows the list to one status at a time (plus "All"); the daemon does the filtering, not the app.

With no sandboxes the table says so: "No sandboxes yet. Create one to get started." with a filter set, "No sandboxes with status '…'."

### What the statuses mean

| Status     | Meaning                                                     | What you can do                                                               |
| ---------- | ----------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `creating` | The daemon is building the sandbox                          | Wait; it becomes `starting`, then `running`                                   |
| `starting` | The sandbox is booting                                      | Wait                                                                          |
| `running`  | The sandbox is up                                           | Stop, delete (after stopping)                                                 |
| `degraded` | Up, but something is wrong (e.g. not responding)            | Stop, delete (after stopping) — or check `sbx daemon logs`                    |
| `stopping` | Shutting down                                               | Wait                                                                          |
| `stopped`  | Saved on disk; its state survives                           | Start, delete                                                                 |
| `deleting` | Being removed                                               | Nothing; the row disappears when done                                         |
| `failed`   | The daemon gave up on it                                    | Start (retry), delete                                                         |
| `unknown`  | The daemon reported a status this version doesn't recognize | Start, delete — either works and refreshes the state, or fails with a message |

`stopped` sandboxes keep everything inside them — installed packages, pulled images, files — so starting one again resumes where it left off. Deleting one destroys its disk and everything on it. That asymmetry is the whole point of having two buttons.

## Creating a sandbox

**New sandbox** opens a dialog titled "New sandbox" that asks for one thing: a display name (required, at most 100 characters).

That is deliberate. v1 creates a default sandbox (the daemon's default workload) without workspace mounts, kits, resources, or network rules — those knobs all exist in the `sbx` CLI, and RuinTan won't pretend to expose them until it can expose them honestly. See the [feature map](feature-map.md) for where creation options are heading.

Creating can take a while: the call waits until the daemon has finished creating the sandbox, and the dialog stays pending until then. Once it closes, the new sandbox is in the table and settles into `running` on its own. A name that's already taken, or otherwise rejected, shows the daemon's own reason in the dialog, under the name field.

## Starting, stopping, deleting

Actions are per-row buttons, enabled only for statuses where they make sense — **Start** on `stopped`/`failed`, **Stop** on `running`/`degraded`, **Delete** on `stopped`/`failed`/`unknown`. While one row's action is pending, that row's buttons are disabled.

- **Start** — the row moves through `starting` to `running`; the call waits for the daemon to finish the transition, and a stuck one gives up after two minutes with an error.
- **Stop** — the row settles in `stopped`; nothing is lost.
- **Delete** — asks for confirmation ("Delete _name_? This permanently removes the sandbox from the Docker Sandboxes daemon. This action cannot be undone."), because deleting removes the sandbox's filesystem and every image and package inside it — there is no undo. Files in your host working tree are unaffected (only the sandbox's own contents are destroyed), but anything created _inside_ the sandbox goes with it.

Acting on a sandbox that changed state under you (e.g. it stopped between the table render and your click) produces a conflict message rather than a mystery — and the immediate refresh after every action shows the row in the state the daemon actually saw.

## Errors

Every failure comes back as a short message with one of five shapes: the environment isn't usable (the daemon-unavailable state, with the fix in its message), the sandbox is gone (list refreshes), your input was wrong (an error under the form field), the sandbox's state doesn't allow it (a dismissible banner above the table), or something unexpected happened (also a banner). List errors additionally get a Retry button on their banner; the table underneath keeps its last successful content while they're up. The intent is that every message is one plain sentence: the fixed ones name the fix ("sign in with `sbx login`, then try again"; "start it with `sbx daemon start`"), and where the daemon's own answer is the useful part — a rejected name, a state it doesn't allow — the message is the daemon's. The [troubleshooting section of the install guide](install-ubuntu.md#troubleshooting) maps each problem to its fix. When a problem needs the daemon log, the log is `sbx daemon logs`.

## What v1 deliberately doesn't do

No terminal into sandboxes (`sbx exec`, `sbx attach`), no file transfer (`sbx cp`), no workspace or kit pickers at creation, no network policy management (`sbx policy`), no secrets (`sbx secret`), no logs streaming, no cloud sandboxes. All of these exist in `sbx` today and are on RuinTan's roadmap in the [feature map](feature-map.md) — v1 aims to do the supervisory core well rather than wrap the whole CLI.

## Where to report problems

[Open an issue](https://github.com/ContainerSecurity-dev/ruintan/issues) with the `sbx version`, `sbx diagnose` output, and what the error message said. For security problems, see [SECURITY.md](../SECURITY.md).
