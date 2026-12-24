# Nodra Desk framework architecture

This document describes the current architecture, not a target-state proposal.

## Architectural style

Nodra Desk is a **modular monolith**: one application process per deployment, one shared runtime and platform service set, and one configured database. Application modules register business-specific resources, methods, and hooks. HTTP and Wails desktop transports adapt client requests to the same runtime.

Modules are packages in the application. They are not independently deployed services and should not create private copies of platform infrastructure.

## Main boundaries

| Area | Responsibility |
| --- | --- |
| `cmd/` | Executable entry points for desktop, HTTP server, and CLI. |
| `internal/app/` | Composition root, service wiring, module lifecycle, and shutdown coordination. |
| `internal/transport/` | HTTP and desktop adapters; transport concerns only. |
| `internal/infrastructure/database/` | Database configuration, SQL handle, framework schema, and dialect. |
| `internal/modules/` | Application-owned modules, such as Settings and System. |
| `platform/auth/` | User authentication, password handling, and session services. |
| `platform/metadata/` | DocType definitions, validation, publication, and metadata snapshots. |
| `platform/documents/` | Document model, repositories, naming, validation helpers, and storage selection. |
| `platform/schema/` | Dialect-aware mapping, schema planning, introspection, and execution. |
| `platform/migrations/` | Migration preview/approval/execution records and orchestration. |
| `platform/runtime/` | Shared request execution, authorization, document operations, hooks, and post-commit behavior. |
| `platform/registry/` | Resource registry. |
| `platform/methods/` | Registered method handlers and dispatch contracts. |
| `platform/hooks/` | Lifecycle hook registry and execution. |
| `platform/permissions/` | Role/resource action evaluation. |
| `platform/job/` | Durable background job engine and scheduler. |
| `platform/query/` | Parameterized SQL query builder. |

## Request flow

A normal document operation follows this conceptual path:

1. The frontend calls an API operation through the selected transport.
2. The transport authenticates the request and builds a runtime request.
3. The runtime resolves the published DocType and requested operation.
4. The runtime validates the request and checks the actor's role permission.
5. Metadata-driven validation and registered hooks run where applicable.
6. The document service selects the storage backend and performs persistence.
7. The transport shapes the result or error for the client.

Business rules belong in runtime/application services, not duplicated in HTTP handlers and Wails adapters. UI visibility is not an authorization boundary; permission checks must happen in the runtime.

## Runtime composition

`internal/app.NewRuntimeWithModules` creates the shared metadata, resource, method, document, hook, and job services. It constructs a `ModuleContext`, registers modules, initializes optional module lifecycle implementations, and wires the resulting registries into the runtime.

The current `ModuleContext` exposes:

- `Metadata`
- `Documents`
- `Resources`
- `Methods`
- `Hooks`

Modules must reuse this shared database handle rather than opening their own pool. Authenticated registered methods with a non-empty `Action` are authorized against the resource's published permissions or the authenticated user's role grants before their handler executes.

The background job engine is platform infrastructure owned by the runtime. It is deliberately not exposed as a field on `ModuleContext` in the current contract.

## Application module lifecycle

A module implements `Name() string` and `Register(*ModuleContext) error`. A module may additionally implement `Initialize(context.Context) error` and `Shutdown(context.Context) error`.

All module registrations happen before optional initialization begins. Initializers run in registration order. If initialization fails, modules whose initialization completed successfully are shut down in reverse order. During normal runtime shutdown, the job engine is stopped before the module shutdown hook runs.

See [Application modules](../application-modules.md) for implementation guidance.

## Platform and application ownership

Platform packages provide reusable capabilities. Application modules define business-specific behavior using those capabilities. For example, the durable worker engine is a platform service, while a Reports module's report-generation handler would be application behavior.

Avoid adding business-specific policy to transport packages or turning a module into a second platform. Keep dependency direction toward platform contracts.

## Database responsibilities

Framework tables are managed with Go structs and `database/sql`. Runtime DocType tables are created and synchronized by the schema subsystem. The document repository uses the shared SQL database handle for physical DocType storage and uses a compatibility backend for DocTypes with child-table fields.

See [Storage architecture](storage.md).

## Error and transaction boundaries

Runtime operations should validate and authorize before persistence. Database writes should use the repository/service boundary and preserve optimistic revision checks where supported. Hooks that run after persistence can fail after the write has committed; such failures must be represented as post-commit errors rather than reported as if the database write had rolled back.

Do not perform external side effects inside a database transaction unless the operation has an explicit transactional guarantee. For reliable asynchronous side effects, use an idempotent job handler and account for at-least-once delivery.

## Adding a platform capability

1. Confirm the behavior is reusable across application modules.
2. Define a small platform contract and tests.
3. Put implementation in the owning `platform/<capability>` package.
4. Wire it through `internal/app`.
5. Expose only the necessary interface to modules/transports.
6. Document current guarantees and limitations.
