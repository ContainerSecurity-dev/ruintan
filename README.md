# RuinTan

Cross-platform desktop UI for [Docker Sandboxes](https://docs.docker.com/ai/sandboxes/) (`sbx`). Ubuntu first, macOS and Windows later.

RuinTan talks to the local Docker Sandboxes daemon through the [Docker Sandboxes Go SDK](https://github.com/docker/sandbox-sdk). The backend is designed so Docker Cloud can be added as a second implementation later.

> Experimental. The Docker Sandboxes API and SDK are experimental and may change.

## Status

Scaffolding. v1 scope is sandbox list and lifecycle (create, start, stop, delete, status). See [docs/plan.md](docs/plan.md).

## Stack

- Wails v2 (Go backend, web frontend)
- React + TypeScript + Vite
- `github.com/docker/sandbox-sdk/go` (Go 1.27+)

## Develop

All tooling runs in a container, so nothing has to be installed on the host except Docker.

```bash
make image      # build the dev image (Go, Node, Wails, GTK/WebKit)
make test       # go test + frontend tests
make build      # build the Linux binary into build/bin
make package    # .deb, AppImage, snap into dist/
```

## Docs

- [Plan and work packages](docs/plan.md)
- [Architecture decisions](docs/adr/)
- [Engineering journal](docs/journal/)
- [Contributor and agent guide](AGENTS.md)

## License

Apache-2.0. See [LICENSE](LICENSE).
