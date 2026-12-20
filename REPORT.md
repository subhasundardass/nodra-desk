Nodra Desk architecture report

## Scope and evidence

- The Nodra GitMCP documentation index and raw architecture documents were fetched through the MCP server.
- The MCP code-search endpoint returned no indexed matches, so source conclusions were cross-checked against the local repository checkout.
- The repository was not modified.
- Validation performed:
  - `go test ./...` — passed
  - `go test -cover ./...` — passed
  - `pnpm typecheck` — passed
  - `git status --short` — no tracked-file modifications

The MCP documentation is partly historical and partly aspirational:

- `doctype-framework-plan.md` describes the intended architecture.
- `phase1.md` describes an earlier phase and is no longer an accurate description of the current runtime.
- `doctype-extensions.md` describes extension behavior that is not present in the current source.

---

# 1. Architecture overview

Nodra Desk is a Go application framework with three entry surfaces:

1. **Standalone HTTP server** — `cmd/server/main.go`
2. **Wails desktop application** — `cmd/desktop/main.go`
3. **CLI/operator tooling** — `cmd/nodra/main.go`

The HTTP and Wails adapters are intended to share the same platform runtime. The composition root constructs:

- metadata service
- document service
- auth service
- resource registry
- method registry
- hook registry
- background job engine
- shared runtime

The central construction path is `internal/app/runtime.go`. HTTP service construction is in `internal/app/services.go`.

The intended dependency direction is:

```text
HTTP / Wails / CLI
        |
        v
application composition
        |
        v
platform runtime
        |
        +-- metadata
        +-- documents
        +-- permissions
        +-- methods
        +-- hooks
        +-- registry
        +-- jobs
        |
        v
Ent framework tables / narrow SQL
```

---

# 2. Package responsibilities

| Package                            | Responsibility                                                                                             |
| ---------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `cmd/server`                       | Loads configuration, opens database, creates HTTP services, installs graceful shutdown                     |
| `cmd/desktop`                      | Builds Wails app, embeds frontend assets, creates desktop bridge service                                   |
| `cmd/nodra`                        | CLI entrypoint                                                                                             |
| `internal/app`                     | Composition root, module lifecycle, runtime construction, HTTP server construction                         |
| `internal/config`                  | Viper configuration and production validation                                                              |
| `internal/infrastructure/database` | SQLite/PostgreSQL opening, Ent bridge, pool setup, production file protection                              |
| `internal/transport/http`          | REST routes, authentication middleware, request parsing, response mapping                                  |
| `internal/transport/desktop`       | Wails bridge methods, desktop authentication and role resolution                                           |
| `internal/cli`                     | DocType validation/publish/list, database status/migration, generation and seeding                         |
| `platform/runtime`                 | Shared request validation, authorization, method dispatch, document lifecycle                              |
| `platform/metadata`                | Definition validation, normalization, checksums, immutable snapshots, catalog, publish/revision repository |
| `platform/documents`               | Document model, lifecycle, physical/generic persistence, list/search/naming                                |
| `platform/schema`                  | Metadata-to-table mapping, dialect-aware SQL planning/execution/introspection                              |
| `platform/migrations`              | Persistent schema migration preview/approval/execution state                                               |
| `platform/auth`                    | Passwords, bearer session tokens, users, roles, session expiry                                             |
| `platform/permissions`             | Generic role/resource/action permission evaluator                                                          |
| `platform/registry`                | Registered application resources                                                                           |
| `platform/methods`                 | Registered application methods and handlers                                                                |
| `platform/hooks`                   | Ordered lifecycle hook registration and execution                                                          |
| `platform/job`                     | Raw-SQL background job store, worker, scheduler and retry engine                                           |
| `platform/audit`                   | Audit service interface; no persistent implementation is wired                                             |
| `platform/query`                   | Dialect-aware SQL query builder                                                                            |
| `ent`                              | Generated Ent client and framework tables                                                                  |
| `frontend`                         | React SPA, TanStack Router/Query, metadata-driven forms and lists                                          |

Notable package gaps:

- `internal/modules/settings/service.go` is not referenced by application bootstrap.
- `internal/modules/system/doc.go` contains no implementation.
- `platform/audit` has a service interface but no repository implementation or bootstrap wiring.
- Ent schemas for `Job` and `Artifact` exist, but the active job engine uses raw `nodra_jobs` tables and no artifact service exists.

---

# 3. HTTP request lifecycle

## Construction

`internal/app/services.go` creates:

- `platform/auth.Service`
- shared `platform/runtime.Runtime`
- HTTP `httptransport.Server`

`NewServicesWithJobs` optionally starts the runtime job engine.

## Route and middleware lifecycle

`internal/transport/http/routes.go` registers all routes and wraps the mux in:

```text
securityHeaders
  -> requestLog
    -> loginRateLimit
      -> authenticate
        -> route handler
```

Public routes are only:

- `GET /healthz`
- `POST /api/v1/auth/login`

Everything else requires a bearer token.

## Authentication

`internal/transport/http/middleware.go`:

1. Parses `Authorization: Bearer <token>`
2. Calls `auth.Service.Authenticate`
3. Loads the current user and database-resolved roles
4. Places the user in request context

The authenticated user is not passed into the runtime as an actor ID. Only role names are propagated.

## Document request lifecycle

`internal/transport/http/documents.go` converts a route into:

```go
platformruntime.Request{
    Resource: doctype,
    Method:   doctype + "." + operation,
    Roles:    authenticatedRoleNames,
    Document: name,
    Values:   values,
}
```

The runtime then:

1. Checks resource and method registration.
2. Resolves published metadata.
3. Checks role permissions.
4. Dispatches the operation.
5. Executes validation and persistence.
6. Returns a document, name, or lifecycle result.

The runtime’s primary dispatch path is `platform/runtime/call.go`. Its authorization checks are in `platform/runtime/validate.go`.

## Standard operation dispatch

For published DocTypes, standard operations can be resolved directly from current metadata without a registered resource/method entry:

- `get`
- `create`
- `update`
- `delete`
- `submit`
- `cancel`

If a method is registered with a handler, it is treated as a custom application method. If it has no handler/action, the runtime can dispatch it as a built-in lifecycle operation.

---

# 4. Wails desktop request lifecycle

The desktop entrypoint creates:

- database
- shared runtime
- auth service
- `desktop.Service`
- Wails application

The desktop service is a Wails bridge, not a separate business layer.

`internal/transport/desktop/service.go`:

1. Authenticates the supplied token.
2. Loads database-resolved roles.
3. Clears any caller-supplied role.
4. Calls the shared runtime.

The frontend dynamically imports generated Wails bindings when `isDesktop()` is true. Browser requests use normal HTTP fetch.

The frontend API adapter is `frontend/src/api/client.ts`. It chooses desktop bindings or HTTP based on the current location.

---

# 5. DocType lifecycle

## 1. Definition discovery

The filesystem catalog scans `doctypes/**/doctype.json` using `platform/metadata/catalog.go`.

It reports:

- `draft`
- `published`
- `update_available`
- `invalid`

The catalog is independent of the publication repository.

## 2. Validation and normalization

`platform/metadata/definition.go` performs structural validation:

- names and field names
- supported field types
- required options
- naming rules
- title/search fields
- workflow structure
- permission uniqueness

It does not validate Link or child target existence at publication time.

## 3. Publication

`platform/metadata/repository.go` publishes a new immutable revision inside an Ent transaction.

Publication behavior:

- new DocType → version 1
- changed checksum → increment version
- unchanged checksum → idempotent, no new revision

`platform/metadata/service.go` then refreshes the immutable in-memory metadata snapshot.

If persistence succeeds but snapshot refresh fails, the definition is persisted but the runtime keeps the previous snapshot. The error explicitly describes this partial-success condition.

## 4. Runtime visibility

The metadata registry is an atomic immutable snapshot. Runtime readers obtain published definitions from that snapshot.

The runtime uses live metadata for:

- standard operation resolution
- document validation
- permission evaluation
- storage definition
- naming rules
- link/child validation

## 5. Schema migration

Publishing metadata does **not** execute DDL.

The separate `nodra db migrate` flow:

1. Loads published DocTypes.
2. Maps metadata to a desired schema.
3. Introspects the current table.
4. Plans changes.
5. Persists a migration preview.
6. Executes safe supported operations.

The migration orchestration is `platform/migrations/service.go`.

The schema executor supports:

- create table
- add column
- create index
- drop index

It rejects alter-column and drop-column operations at `platform/schema/executor.go`.

The CLI applies safe changes automatically and skips breaking or unsupported changes.

---

# 6. Document lifecycle

The runtime create path is `platform/runtime/create.go`.

Create flow:

1. Resolve published definition.
2. Resolve caller-supplied or generated name.
3. Validate request permission.
4. Apply field defaults.
5. Validate caller values and read-only restrictions.
6. Run `before_create`.
7. Revalidate trusted hook changes.
8. Apply naming rule:
   - `series`
   - `field`
   - `hash`
9. Persist through selected storage backend.
10. Run `after_create`.

Update flow:

1. Resolve existing document name.
2. Check permission.
3. Read current document.
4. Merge caller-supplied fields.
5. Validate values/read-only fields.
6. Run `before_update`.
7. Revalidate.
8. Persist.
9. Run `after_update`.

Submit/cancel flow is in `platform/runtime/lifecycle.go`.

Lifecycle state values are defined in `platform/documents/lifecycle.go`:

- Draft: `0`
- Submitted: `51`
- Cancelled: `98`

Hooks are registration-ordered and synchronous. There is no transaction-bound repository or outbox.

Post-commit hook failures are reported as `PostCommitHookError`, but the database mutation has already succeeded.

---

# 7. Database persistence

## Framework tables

`internal/infrastructure/database/database.go` opens SQLite or PostgreSQL and creates an Ent client.

Ent-managed framework tables include:

- users
- roles
- sessions
- DocType catalog
- DocType revisions
- generic documents
- migrations
- app settings
- generated job/artifact schemas

Development configuration may auto-migrate Ent tables. Production configuration requires `database.auto_migrate: false`.

## Physical DocType tables

The runtime normally writes to `tbl_<lowercase_doctype>`.

The physical table contains:

- `name`
- `owner`
- `created_at`
- `updated_at`
- `revision`
- `docstatus`
- typed user fields

Physical CRUD is implemented in `platform/documents/crud.go`.

Physical updates perform optimistic revision checking.

## Generic fallback

`platform/documents/storage.go` selects generic storage when a DocType contains a `Table` field.

The generic path uses the Ent `documents` table with JSON `values`.

This fallback is still reachable and is not merely legacy dead code.

## Single DocTypes

The source implementation treats Single DocTypes as physical storage.

However, `platform/metadata/planner.go` labels Single DocTypes as `"generic"` for metadata migration planning. That conflicts with the actual physical storage resolver and `platform/documents/PHYSICAL_STORAGE.md`.

## Naming series

Series allocation and document insertion occur in one SQL transaction in `platform/documents/naming_series.go`.

It uses `name_series` and an atomic `ON CONFLICT ... RETURNING` increment.

## Raw job storage

The active job engine uses raw SQL tables:

- `nodra_jobs`
- `nodra_job_schedules`

The Ent `Job` schema is not used by the active job engine.

---

# 8. Authentication

## Passwords

`platform/auth/password.go` uses Argon2id.

Hash parameters are parsed and bounded before verification.

## Session tokens

`platform/auth/service.go`:

- 32 random bytes
- base64url token returned to the client
- SHA-256 token hash stored in the database

Session policy:

- 30-minute idle timeout
- 24-hour absolute lifetime

The service deletes expired sessions during authentication.

## Roles

Roles are loaded from the database/session, not supplied by the frontend.

The HTTP and Wails adapters both server-resolve roles before Runtime invocation.

## Profile/password changes

Password changes update the password hash and revoke all sessions in one transaction at `platform/auth/repository.go`.

---

# 9. Authorization

## Runtime authorization

`platform/runtime/runtime.go` checks published DocType permissions first.

Permission actions:

- read
- create
- update
- delete
- submit
- cancel

For a user with multiple roles, Runtime grants if **any** assigned role is allowed.

The fallback `permissions.Service` is used for application-owned resources, not published DocTypes.

## Administrative authorization

Administrator role checks are applied to:

- DocType publication
- validation
- migration-plan preview
- background job administration

## Authorization gaps

- Runtime requests carry roles, not a stable actor/user ID.
- No actor is propagated into document ownership or audit records.
- There is no record-level authorization.
- There is no field-level read/write authorization.
- No explicit deny or deterministic role precedence exists.
- Method permission declarations are not modeled separately from DocType action permissions.
- Background jobs do not carry an authenticated principal into execution.

---

# 10. Frontend architecture

## Stack

The frontend is:

- React 19
- TanStack Router
- TanStack Query
- Vite
- TypeScript
- Tailwind CSS
- Wails generated bindings

The root entrypoint is `frontend/src/main.tsx`. It configures QueryClient retry behavior and mounts the RouterProvider.

## Routing

`frontend/src/router.tsx` uses the generated route tree.

The root route `frontend/src/routes/__root.tsx` performs:

- session validation
- login redirect
- account menu
- navigation
- workspace tabs
- sidebar state

## API abstraction

Focused modules exist for:

- auth
- metadata
- documents
- links
- shared HTTP/Wails client

The API modules select:

- browser fetch for HTTP mode
- generated Wails bindings for desktop mode

Desktop session tokens are module-memory only. Browser tokens use `sessionStorage`.

## Metadata-driven UI

`frontend/src/components/documents/document-workspace.tsx` renders:

- DocType selector
- generated fields
- create/load/update
- submit/cancel/delete
- Single DocType behavior
- child-table validation

`frontend/src/components/documents/document-list.tsx` renders:

- metadata-aware columns
- search
- filtering
- sorting
- pagination
- field formatting

`frontend/src/components/fields/field-renderer.tsx` dispatches to field-specific components.

## Frontend gaps

- No frontend unit, component or E2E test suite.
- No frontend test script exists.
- `pnpm typecheck` passes, but behavior is not exercised by automated frontend tests.
- Session tokens remain in browser sessionStorage, which remains exposed to XSS.
- Error handling is inconsistent across routes.

---

# 11. Architectural inconsistencies and incomplete implementations

## 1. MCP design documents diverge from source

### Field IDs

The framework plan says fields have immutable internal IDs and physical columns like `f_<id>`.

The current source uses field names as permanent identity:

- `platform/metadata/planner.go`
- `platform/metadata/definition.go`

The `Field` structure has no `field_id`.

### DocType extensions

The MCP `doctype-extensions.md` describes `extended: true`, core/extension merging and one physical table.

The current `Definition` has no `extended` property and there is no extension merge in metadata snapshots.

### Historical phase-one document

The MCP `phase1.md` says runtime documents and publishing are future work. The current source already implements document CRUD, lifecycle, HTTP/Wails adapters, and publication.

## 2. Single storage mismatch

Actual storage resolver:

- Table field → generic
- otherwise → physical

The metadata migration planner labels `IsSingle` as generic.

This can produce a metadata migration plan that does not match the runtime storage backend.

## 3. Lifecycle status mismatch in frontend

Backend statuses:

- Submitted `51`
- Cancelled `98`

Frontend document-list status labels compare against `1` and `2`:

`frontend/src/components/documents/document-list.tsx`

Therefore submitted/cancelled backend records are displayed as Draft.

## 4. Workflow and submittable metadata are not enforced

`is_submittable` is present in the metadata definition but is not used by Runtime.

`Workflow` is structurally validated but no runtime workflow transition evaluator exists.

Runtime submit/cancel therefore relies on:

- permission
- generic document status
- lifecycle method

It does not enforce declared workflow transitions or `is_submittable`.

## 5. Child-table persistence is incomplete

A DocType containing a `Table` field uses generic JSON storage.

The schema mapper records child relationship metadata, but physical child-table creation and ownership columns are not implemented.

The generic fallback still stores child rows in the parent JSON value.

## 6. Mutation transactions and hooks are incomplete

Before-hooks run before persistence, and after-hooks run after persistence.

There is no transaction spanning:

- validation
- hooks
- persistence
- revision/status update
- audit

Post-commit hook failure is reported after the mutation has succeeded.

## 7. Optimistic concurrency is not exposed consistently

Physical repositories perform revision checks, but runtime requests have no expected revision field.

The runtime reloads the current document before update, so a stale frontend version can overwrite current values. A concurrent update after the runtime read will produce `ErrRevisionConflict`, but HTTP currently maps that to a generic 500.

## 8. Actor, owner and audit identity are incomplete

Runtime requests contain roles only.

There is no:

- stable actor ID
- credential/client identity
- owner assignment
- created-by identity
- audit actor

The document `owner` field remains empty in normal runtime creation.

## 9. Migration approval is only a boolean

The schema migration service persists preview/approved/executed/failed state, but no authenticated actor or persisted approval identity is bound to execution.

The CLI passes `MigrationApproval{Approved: true}` directly.

## 10. Background jobs are not fully wired

The application creates a job engine with an empty registry.

`ModuleContext` does not expose the job engine to modules, and server bootstrap passes no application modules.

Consequently, the HTTP job API can list/cancel jobs but cannot enqueue a handler unless some external path registers it.

## 11. Audit and artifact implementations are incomplete

- `platform/audit` has no persistent repository.
- No audit service is wired into application bootstrap.
- Ent has an Artifact schema but no artifact service/repository.
- Storage configuration exists, but no artifact operations are implemented.

## 12. Settings/module wiring is incomplete

`internal/modules/settings` defines a settings service but is not used.

`internal/modules/system` is an empty package.

The application module mechanism exists, but normal server and desktop bootstrap pass no modules.

---

# 12. Test coverage

## Validation results

- `go test ./...` — passed
- `go test -cover ./...` — passed
- `pnpm typecheck` — passed

The repository contains 197 test functions across 49 test files.

## Statement coverage observed

Selected package coverage:

| Package           | Coverage |
| ----------------- | -------- |
| audit             | 100%     |
| methods           | 100%     |
| permissions       | 100%     |
| hooks             | 95.8%    |
| registry          | 95.7%    |
| seed              | 89.3%    |
| query             | 80.4%    |
| metadata          | 65%      |
| migrations        | 64.2%    |
| schema            | 59.5%    |
| job               | 58.2%    |
| runtime           | 53%      |
| documents         | 42.7%    |
| config            | 41.3%    |
| CLI               | 32.3%    |
| app               | 25.2%    |
| HTTP transport    | 23.5%    |
| desktop transport | 20%      |
| auth              | 13.2%    |
| database          | 23.8%    |

## Coverage limitations

- The local run skipped PostgreSQL integration because `NODRA_TEST_POSTGRES_DSN` was absent.
- CI has a PostgreSQL service and sets that variable.
- No frontend tests exist.
- No tests exist for `internal/modules/settings` or `internal/modules/system`.
- Entrypoint packages have no tests.
- HTTP and desktop adapter coverage is relatively low.
- Auth statement coverage is low despite session-policy tests.
- No E2E test crosses frontend → Wails/HTTP → runtime → database.
- No concurrency test demonstrates simultaneous update/submit/cancel/delete behavior.
- No test demonstrates full child-table persistence.
- No test demonstrates actor/owner propagation.

---

# 13. Overall assessment

The repository has a strong foundational architecture:

- shared runtime
- metadata snapshots
- HTTP/Wails parity
- physical typed document tables
- SQLite/PostgreSQL schema abstractions
- database-backed authentication
- immutable metadata revisions
- substantial Go test coverage

The most important remaining risks are:

1. actor/owner identity and record-level authorization
2. workflow/submittable enforcement
3. generic child-table fallback and incomplete physical child storage
4. frontend/backend lifecycle status mismatch
5. transaction-bound hooks and audit
6. migration approval actor/lock/recovery
7. background job registration/wiring
8. stale revision conflict handling
9. frontend behavior tests and E2E coverage

The current source is substantially beyond the historical MCP Phase 1 document, but it is not yet the complete framework described by the broader metadata-framework plan.
