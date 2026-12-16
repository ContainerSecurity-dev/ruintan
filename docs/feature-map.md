# Feature map

Where RuinTan is heading, in rough order. Heavily inspired by [Project Narwhal](https://dockerstud.io/narwhal/), Docker's macOS app for sandboxed coding agents. Narwhal's source is proprietary and closed — everything below about it comes from its public [README](https://github.com/docker-studio/narwhal) and [docs site](https://dockerstud.io/narwhal/) alone, and nothing here claims knowledge of its internals. Where an idea comes from Narwhal it says so; where a feature rides on an existing `sbx` command, that command is named.

The rule for the map: a feature lands only when RuinTan can do it honestly — full functionality, clear errors, no fake knobs. The `sbx` CLI supports far more than the v1 UI exposes; that gap is a roadmap, not an oversight.

## v1 — supervisory core (this release)

| Feature                                                   | Status |
| --------------------------------------------------------- | ------ |
| Sandbox table: name, status, image, kits, labels, created | Done   |
| Status badges for all nine domain statuses                | Done   |
| Status filter                                             | Done   |
| Create sandbox (display name, default workload)           | Done   |
| Start, stop, delete with confirmation                     | Done   |
| Daemon-unavailable banner with CLI hints                  | Done   |
| System theme (light/dark)                                 | Done   |

Everything below is **not in v1**.

## Next — making sandboxes useful from the UI (local)

| Feature                                                                      | Rides on                                                                      | Inspired by                            |
| ---------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | -------------------------------------- |
| Terminal into a sandbox                                                      | `sbx exec`, `sbx attach`                                                      | Narwhal's shells and terminals         |
| Agent launcher: create a sandbox for an agent with a workspace folder picker | `sbx create AGENT PATH` (agents: claude, codex, copilot, cursor, and friends) | Narwhal's setup cards and agent picker |
| File transfer: copy files in and out, read files the sandbox hands back      | `sbx cp`                                                                      | Narwhal's work and artifacts           |
| Sandbox inspector: published ports, bindings, failure details                | `sbx inspect`                                                                 | Narwhal's sandbox views                |
| Disk hygiene: usage view and prune stopped sandboxes                         | `sbx df`, `sbx prune`                                                         | —                                      |
| Daemon log viewer                                                            | `sbx daemon logs`                                                             | —                                      |

## Later — governance and configuration (local)

| Feature                                                                                                | Rides on                                | Inspired by                                  |
| ------------------------------------------------------------------------------------------------------ | --------------------------------------- | -------------------------------------------- |
| Network policy management: view rules, allow a host, choose a preset (allow-all / balanced / deny-all) | `sbx policy`                            | Narwhal's sandbox network rules in Settings  |
| Secrets: store agent credentials without handing them to the sandbox                                   | `sbx secret`                            | Narwhal's agent sign-in setup                |
| Kits: pick kits at creation, manage kit sources, update a running sandbox's kits                       | `sbx kit`, `sbx create --kit`           | Narwhal's kits and "update a sandbox's kits" |
| Declarative sandbox configs from files                                                                 | `sbx env` (experimental), `sbxenv.yaml` | Narwhal's sbxenv files                       |
| Setup assistant: detect or offer to install `sbx`, walk sign-in, pick first agent                      | `sbx setup`, `sbx login`                | Narwhal's card-based setup                   |
| Port publishing UI                                                                                     | `sbx port`                              | —                                            |

## Cloud — when Docker-managed compute joins

The `Provider` interface was designed so this is a new implementation, not a redesign ([ADR-007](adr/adr_007_cloud_ready_provider.md)).

| Feature                                           | Rides on                                           |
| ------------------------------------------------- | -------------------------------------------------- |
| Cloud sandboxes with the same table and lifecycle | Sandboxes API / SDK (`NewCloudClient`)             |
| Cloud sizing and TTL management                   | `--cpus`/`--memory`/`--ttl` (API: sizes, timeouts) |
| Move sandboxes between local and cloud            | `sbx move`                                         |
| Scheduled runs                                    | `sbx schedule`                                     |
| Volumes and snapshots                             | `sbx volume`, API snapshots                        |

Cloud features arrive behind a provider switch, so local-only users see none of them.

## Beyond — ideas we watch, not promise

- Narwhal's sessions and chat surface — the "one window where the agent's work comes back to you" model — are a much larger product than a supervisor. RuinTan borrows pieces (terminals, artifacts) first.
- Narwhal's experimental Agent Host Protocol and follow-from-your-phone ideas are interesting; nothing in RuinTan depends on them.
- Narwhal's PR-review flows and notifications: natural once work/artifacts exist.

## What RuinTan is not trying to be

- Not a replacement for the `sbx` CLI — the CLI stays the source of truth; the UI is a window onto the same daemon.
- Not Narwhal for Linux — Narwhal is a proprietary, session-centric work environment; RuinTan is an open (Apache-2.0) supervisory UI that takes feature inspiration where the underlying `sbx` capability exists.
- Not a Docker Desktop replacement — sandboxes only, no containers, images or compose screens.
