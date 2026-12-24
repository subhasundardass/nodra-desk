# Application modules

Nodra Desk is a modular monolith: one application, one shared platform runtime, and one configured database. Modules own application-specific behavior. They are not separate services and should not create private copies of platform infrastructure.

Application modules currently live under `internal/modules/<module>`. A module is composed by the application in `internal/app`.

## Module contract

A module implements:

```go
type Module interface {
    Name() string
    Register(*ModuleContext) error
}
```

A module may also implement optional lifecycle interfaces:

```go
type ModuleInitializer interface {
    Initialize(context.Context) error
}

type ModuleShutdowner interface {
    Shutdown(context.Context) error
}
```

Keep `Register` focused on registering the module's resources, methods, and hooks. Use `Initialize` only for work that requires startup context after registrations are complete. Use `Shutdown` to release resources acquired by a successful initialization.

## Module context

The current `ModuleContext` exposes:

| Field | Purpose |
| --- | --- |
| `Database` | Shared database wrapper; use its Ent client, SQL pool, and dialect rather than opening another connection pool. |
| `Metadata` | Shared DocType metadata service. |
| `Documents` | Shared document service. |
| `Resources` | Resource registry for module-owned resource handlers. |
| `Methods` | Registry for named method handlers. |
| `Hooks` | Registry for document/runtime lifecycle hooks. |

The context does **not** currently expose the background job engine. The job engine is platform infrastructure owned by the runtime. Do not write module code against a hypothetical `ModuleContext.Jobs` field.

## Startup sequence

Startup has two phases:

1. Every supplied module is checked for nil/empty/duplicate names and then registers through `Register`, in registration order.
2. Optional `Initialize` methods run in registration order.

All module registrations complete before any module initializer runs. This allows modules to register handlers and hooks without depending on which initializer happens to run first.

If an initializer fails, modules whose initialization completed successfully are shut down in reverse order. During normal runtime shutdown, the shared background job engine stops first, followed by initialized modules in reverse order.

A module whose `Initialize` fails is not added to the initialized list; its own initializer must clean up any partial resources before returning the error.

## Dependency and ownership rules

- Use platform services through `ModuleContext`; do not construct a second metadata/document runtime inside a module.
- Use `ModuleContext.Database` for module repositories and transactions; never open a private database pool.
- Authenticated methods that read or modify a resource must declare the appropriate `Action`. The runtime checks the action against resource permissions and role grants before the handler runs.
- Keep business-specific behavior in the module, not in HTTP handlers or desktop transport adapters.
- Register callable behavior through the resource/method/hook registries rather than exposing arbitrary functions.
- Do not create module-owned database pools or duplicate framework tables.
- Keep dependencies between modules explicit. Prefer a shared platform contract over importing another module's private implementation.
- Treat metadata, request values, and user-provided identifiers as untrusted input.
- Enforce authorization in the runtime/service path; frontend visibility is not authorization.

## Background jobs

The durable job engine is implemented in `platform/job` and attached to the shared runtime. Its handler registry is separate from `ModuleContext` in the current implementation. Job handler registration/wiring belongs in the application composition layer until a deliberate module-facing contract is introduced.

Job delivery is at least once. Handlers must be idempotent and honor context cancellation. See [Background jobs](../platform/job/README.md).

## Example module shape

```go
type ReportsModule struct{}

func (ReportsModule) Name() string { return "Reports" }

func (ReportsModule) Register(ctx *app.ModuleContext) error {
    // Register resources, methods, and hooks with the shared registries.
    return nil
}

func (ReportsModule) Initialize(ctx context.Context) error {
    // Optional startup work after all modules have registered.
    return nil
}

func (ReportsModule) Shutdown(ctx context.Context) error {
    // Release resources acquired by Initialize.
    return nil
}
```

This is a structural example. Replace the package and registration calls with the actual handler contracts used by the module; do not add empty lifecycle methods when no initialization or cleanup is needed.

## Related documentation

- [Framework architecture](architecture/framework.md)
- [Metadata and DocTypes](architecture/metadata.md)
- [Storage architecture](architecture/storage.md)
- [UI design system](ui-design-system.md)
