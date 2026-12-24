# Nodra Desk platform and module standard

This is the required implementation contract for every new Nodra Desk module. It describes the current platform APIs and the conventions modules must follow. It is not a proposal for a second framework.

## 1. Architectural rule

Nodra Desk is a modular monolith with one shared runtime and database connection pool. The platform owns reusable infrastructure; each application module owns its business rules and screens.

```text
Frontend route / screen
  -> shared UI components
  -> frontend API client (nodra.call / nodra.list)
  -> Wails or HTTP transport
  -> shared platform runtime
  -> registered module method
  -> module service
  -> module repository
  -> shared database
```

Desktop and web must call the same registered backend methods. Do not put business rules in React components, HTTP handlers, Wails adapters, or transport-specific code.

## 2. Ownership boundaries

| Concern | Owner |
| --- | --- |
| App shell, navigation, command window, workspace tabs | Frontend platform |
| Inputs, field renderer, forms, lists, filters, tables | Shared frontend components |
| API client and desktop/HTTP transport selection | `frontend/src/api/` |
| Authentication, sessions and role permissions | Platform |
| DocType metadata, validation, naming and document lifecycle | Platform |
| Database connection, schema tools and migrations | Platform/infrastructure |
| Method/resource/hook registration and request execution | Platform runtime |
| Business validation and workflow | Application module service |
| Module-specific queries and persistence | Application module repository |
| Module screen composition and columns | Application module frontend |

A module may extend a shared primitive when the pattern is genuinely reusable. It must not create private copies of platform infrastructure.

## 3. Backend module structure

Use this structure when a module has custom business logic:

```text
internal/modules/<module>/
  module.go          # register resources and methods
  service.go         # business rules and orchestration
  repository.go      # module-specific persistence
  types.go           # request/result types when needed
  service_test.go
  repository_test.go
```

Keep it smaller when the module does not need every layer. Do not create empty packages just to satisfy a folder template.

### Layer responsibilities

1. **Method handler:** adapt the registered method call to a service call. Parse and validate transport-neutral arguments.
2. **Service:** enforce business rules, coordinate repositories/platform services, and own transaction boundaries.
3. **Repository:** execute parameterized database queries and map database records to typed Go values.
4. **Model/types:** represent module-owned data and service inputs/outputs.

Repositories must use the shared database handle from `ModuleContext.Database`; do not open another database pool.

### Module context

The module registration context provides:

- `Database`: shared database wrapper. Use `Client()` for Ent-managed framework models, `SQLDB()` for module repositories and transactions, and `Dialect()` for dialect-aware SQL.
- `Metadata`: published DocType definitions.
- `Documents`: shared physical DocType document service.
- `Resources`, `Methods`, `Hooks`: shared registration points.

Do not create another runtime, metadata service, document service, or database connection inside a module.

### Registration example

```go
package auction

import (
    "context"
    "errors"

    "github.com/incurl/nodra-desk/internal/app"
    "github.com/incurl/nodra-desk/platform/methods"
    "github.com/incurl/nodra-desk/platform/registry"
)

type Module struct{}

func (Module) Name() string { return "Auction" }

func (Module) Register(platform *app.ModuleContext) error {
    repository := NewRepository(platform.Database.SQLDB(), platform.Database.Dialect())
    service := NewService(repository)

    resource := registry.Resource{
        Name: "AuctionTransfer",
        Methods: []string{"AuctionTransfer.confirm"},
    }
    if err := platform.Resources.Register(resource); err != nil {
        return err
    }

    return platform.Methods.Register(methods.Method{
        Name:          "AuctionTransfer.confirm",
        Resource:      "AuctionTransfer",
        Authenticated: true,
        Action:        "update",
        Handler: func(ctx context.Context, call methods.Call) (any, error) {
            if call.Document == "" {
                return nil, errors.New("document name is required")
            }
            return service.Confirm(ctx, call.Document, call.ActorID)
        },
    })
}
```

The example assumes the Auction module defines `NewRepository`, `NewService`, and `Confirm`. It demonstrates the registration boundary, not a ready-made auction workflow.

### Authentication and authorization

- Set `Authenticated: true` for methods that require a signed-in user.
- Set `Action` to one of the supported resource actions: `read`, `create`, `update`, `delete`, `submit`, or `cancel`.
- The runtime authenticates the session and enforces the declared action against the resource permissions / role grants before invoking the handler.
- Use `RequiredRole` only as an additional coarse role restriction, not as a replacement for action permissions.
- Keep ownership, record-level, and workflow-specific checks in the service.
- Never trust roles or actor IDs supplied by the frontend. The runtime supplies authenticated actor and role information.

A method that changes a resource should not omit its action. Public methods are reserved for the explicit login flow.

### Data and transactions

- Business records should be modeled as physical DocTypes, each with its own `tbl_<DocType>` table. Child DocTypes also use physical tables.
- Use `ModuleContext.Documents` for standard DocType persistence and `ModuleContext.Metadata` for published definitions.
- Do not add a generic document table, generic repository, JSON fallback store, or runtime-generated catch-all table.
- Use a module repository for specialized module-owned support tables or queries that are not represented by DocTypes.
- Use parameterized SQL only. Never interpolate user-provided values into SQL.
- Use `SQLDB().BeginTx(ctx, ...)` for multi-step SQL transactions; commit only after all writes succeed and always arrange rollback on early returns.
- Do not perform network calls or other non-transactional side effects inside a database transaction.
- Use reviewed migrations for module-owned schema changes. DocType schema changes follow the existing DocType publish and schema synchronization workflow. Production schema changes must follow the repository's versioned migration policy.

## 4. Frontend module structure

Keep module screens under the existing frontend source tree and follow the route conventions already used by the app. A simple module can use:

```text
frontend/src/
  routes/
    auction.transfers.tsx
  modules/
    auction/
      api.ts
      components/
      types.ts
```

Do not recreate the application shell, navigation system, workspace tabs, command window, or global keyboard handling inside a module.

### API contract

Use the shared API client:

```ts
import { nodra } from "@/api";

// Standard DocType list
const result = await nodra.list("AuctionTransfer", {
  limit: 50,
  offset: 0,
});

// Module-specific business method
const confirmation = await nodra.call<ConfirmResult>(
  "AuctionTransfer",
  "confirm",
  { document: transferName },
);
```

The client constructs the qualified method name and chooses the Wails or HTTP transport. Do not use raw `fetch`, call Wails bindings directly from screens, or create a second API client. Add a focused API wrapper in the module only when it improves type safety or reuse; it must delegate to `nodra.call` / `nodra.list`.

The HTTP method endpoint currently wraps successful method results in `{ result: ... }`; the frontend client unwraps that envelope. Follow the existing API error contract rather than inventing a new response envelope per module.

### UI rules

- Follow [UI design system](ui-design-system.md) for every screen.
- Use shared `WorkspaceHeader`, `WorkspaceSection`, `DataTable`, `FormField`, `Input`, `Button`, badges and field renderers where appropriate.
- Use existing design tokens and ERP table classes. Keep the existing compact visual density.
- Keep module CSS scoped under one unique module root class.
- Use semantic labels, visible focus states, accessible icon buttons and keyboard navigation.
- Handle loading, empty, error, disabled, validation and responsive states.
- Keep filters and actions in the standard toolbar area; do not invent a new table or form theme.

## 5. Navigation and screen registration

- Add menu items in the central navigation definition, not in a module-owned sidebar.
- Add routes using the existing TanStack Router conventions.
- Use the shared command window and workspace tabs by making the route discoverable through the existing navigation configuration.
- Preserve role-based navigation visibility, but always enforce permissions again on the backend.

## 6. Platform capability checklist

Before creating a new helper, inspect the existing capability first.

| Need | Existing platform capability |
| --- | --- |
| Authentication and sessions | `platform/auth` |
| DocType metadata and publishing | `platform/metadata` |
| Physical DocType schema | `platform/schema`, `platform/migrations` |
| Document CRUD and lifecycle | `platform/documents`, `platform/runtime` |
| Registered business methods | `platform/methods`, `platform/registry` |
| Permissions | `platform/permissions`, `platform/runtime` |
| Lifecycle hooks | `platform/hooks` |
| Files | `platform/files` |
| Background jobs | `platform/job` |
| Audit records | `platform/audit` |
| Parameterized query building | `platform/query` |
| Frontend API and transport selection | `frontend/src/api/` |
| Shared forms, fields, tables and layout | `frontend/src/components/` |

If a required reusable capability is genuinely missing, add it centrally, test it, document it, and then consume it from modules. Do not solve the same problem independently in multiple modules.

### Current capability gaps

The current repository has no shared report-definition/execution package and no universal PDF/print layout service. Do not assume these are already implemented or build a separate report engine inside each module. When a real module requires them, define the shared report inputs, authorization, result shape, export/print contract, and tests first, then add one platform implementation.

## 7. Required checks before committing

Run the checks relevant to the change:

```sh
go test ./...
go vet ./...
cd frontend
pnpm typecheck
pnpm build
```

Also test the affected workflow on both HTTP/web and Wails desktop where possible. Report checks that could not be run; never mark them as passed without execution.

## 8. Module completion checklist

- [ ] Business data has explicit physical models / DocTypes.
- [ ] No generic document storage or duplicate platform runtime was introduced.
- [ ] Resource and methods are registered through the shared registries.
- [ ] Authenticated write/read methods declare the correct `Action`.
- [ ] Record-level and workflow rules live in the service.
- [ ] Repositories use the shared database pool and parameterized queries.
- [ ] Transactions cover related writes.
- [ ] Frontend calls use `nodra.call` / `nodra.list`.
- [ ] Shared UI components and design tokens are reused.
- [ ] Navigation and routes use central app conventions.
- [ ] Loading, empty, error, validation, keyboard and responsive states are handled.
- [ ] Backend and frontend checks have been run and results recorded.

**Rule:** platform once, business logic per module, shared UI/API conventions everywhere.
