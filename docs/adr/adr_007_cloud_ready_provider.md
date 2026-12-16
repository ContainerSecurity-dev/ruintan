# ADR-007: The Provider interface is cloud-ready by staying minimal

Status: Accepted

## Context

The SDK works against the local daemon and the hosted Docker Sandboxes API with the same client (`sandbox.NewLocalClient` / `sandbox.NewCloudClient`), but the backends differ in capability: cloud has no host workspace mounts, preset sizes instead of raw CPU/memory, TTLs, cloud policies, and account/subscription states. ADR-001 already forbids leaking local-only concepts into `Provider`. The question is what "ready for cloud" concretely means for the interface as it ships in v1.

## Decision

Cloud-readiness is a property of what the interface _omits_, and v1 omits almost everything backend-specific:

- The six methods (`Name`, `List`, `Get`, `Create`, `Start`, `Stop`, `Delete`) are operations every backend must support. `Create` with `CreateSpec{displayName}` asks for nothing a backend could refuse to provide; kits, templates, resources and TTLs are out until the UI has a use for them.
- Domain fields (`displayName`, `status`, `imageRef`, `kits`, `labels`, `createdAt`, `provider`) exist in both backends' sandbox representations. The `provider` string lets the UI badge origin the moment more than one backend is configured.
- `ProviderInfo`'s `available` + `message` was shaped for cloud from day one: "no active subscription", "sign in" and "daemon not running" are the same UI state — environment not usable, fix described in the message (ADR-004).
- `context.Context` is first-class on every method, so cloud latency and retries don't need a signature change.
- `ListFilter` mirrors the wire filter (status; later display name/kit), so both backends can push filtering down instead of the service layer filtering in memory.

Local-only knowledge stays behind `provider/local`: socket path resolution and its fallbacks, daemon-specific error text, and the handling of the SDK's `Partial` list snapshots (list summaries omit environment/labels/ports until refreshed — `List` leaves them unrefreshed on purpose, `Get` returns full state, and the interface never learns about it).

Extension rule: new capabilities become **optional interfaces** (e.g. `interface { RenewTimeout(ctx, id, ttl) error }`) probed by the service layer with `errors.Is(err, domain.ErrInvalidInput)`-style refusals — never new required methods on `Provider`, never local-only flags. A cloud backend lands as `backend/provider/cloud` plus a provider selection; nothing else moves.

## Consequences

- v1's UI cannot expose cloud features (TTL, sizes) that the interface can't express — that is the price of the minimal surface, and it is paid deliberately.
- The first cloud milestone is plumbing (config, selection, auth) rather than a contract rewrite.
- Every capability proposal now faces a test: "can both backends implement it?" If not, it is an optional interface or it stays out.
- Service-layer capability probing adds a small amount of branching the day optional interfaces appear; the alternative — a fat union interface — would break every fake in the test suite for each addition.
