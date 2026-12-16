# RuinTan

Cross-platform desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) (`sbx`). Ubuntu first, macOS and Windows later.

RuinTan talks to the local Docker Sandboxes daemon (`sandboxd`) through the [Docker Sandboxes Go SDK](https://github.com/docker/sandbox-sdk). The backend is designed so Docker Cloud can be added as a second implementation later.

> Experimental. RuinTan is an open-source community project and not an official Docker product. The Docker Sandboxes API and SDK are experimental and may change.

## What v1 does

One window that supervises the sandboxes on your machine:

- sandbox table (name, status, image, kits, created) with status badges, refreshed every 3 seconds
- create (display name), start, stop, delete with confirmation
- status filter, daemon-unavailable state with a Retry button and a one-sentence reason, system theme

It is deliberately not a wrapper for the whole `sbx` CLI yet — see the [feature map](docs/feature-map.md) for what comes next (terminal, agent launcher, files, network policy, secrets, kits, cloud).

## Requirements

- Ubuntu 24.04 or later (the oldest Linux release `sbx` supports)
- The [`sbx` CLI](https://docs.docker.com/ai/sandboxes/#install-on-ubuntu) signed in to a Docker account — RuinTan drives its daemon, it doesn't replace it
- KVM hardware virtualization for local sandboxes

Details and troubleshooting: [docs/install-ubuntu.md](docs/install-ubuntu.md).

## Stack

- Wails v2 (Go backend, web frontend; WebKitGTK on Linux)
- React + TypeScript + Vite
- `github.com/docker/sandbox-sdk/go` (Go 1.27+)

## Develop

All tooling runs in a container, so nothing has to be installed on the host except Docker.

```bash
make image      # build the dev image (Go 1.27, Node, Wails v2, GTK/WebKitGTK)
make test       # go test + frontend tests (incl. frontend lint and format check)
make build      # build the Linux binary into build/bin
make package    # .deb and AppImage into dist/ (snap source root; the snap is built in CI)
make check      # lint + vet + test
```

Architecture in two sentences: the frontend never touches the SDK — it calls Wails-bound methods on `App`, which talks to a `Provider` interface over SDK-independent domain types; only `backend/provider/local` imports the SDK. The decisions live in the [ADRs](docs/adr/).

## Docs

- [Install on Ubuntu](docs/install-ubuntu.md)
- [User guide](docs/user-guide.md)
- [Feature map](docs/feature-map.md)
- [Plan and work packages](docs/plan.md)
- [Architecture decisions](docs/adr/)
- [Engineering journal](docs/journal/)
- [Contributor and agent guide](AGENTS.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## License

Apache-2.0. See [LICENSE](LICENSE).
