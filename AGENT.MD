# Nodra Desk — Architecture and Development Guide

> Working contract for developers and coding agents. Read before changing architecture, persistence, runtime behavior, APIs, or shared UI.

## 1. Purpose and principles

Nodra Desk is a Go framework for metadata-driven ERP and business applications. It supports desktop-first installations and shared server deployments from the same application code.

Stack:
- Go backend.
- Wails v3 desktop shell.
- React 19, TypeScript, TanStack Router, TanStack Query, Vite and pnpm.
- Ent for framework-owned relational entities.
- database/sql for canonical metadata-defined business document tables and the SQL query engine.
- SQLite for standalone installations; PostgreSQL for shared deployments.
- Wails desktop bindings and HTTP transports.

Core principles:

1. One application runtime shared by desktop and HTTP.
2. One server-side authorization model.
3. One canonical persistence system for metadata-defined business documents.
4. Metadata defines document structure; the Runtime enforces behavior.
5. Shared ERP UI components and patterns are the default.
6. Keep the design simple. Do not add abstractions without a real need.

## 2. Architecture overview

    React + TypeScript UI
             |
       frontend/src/api.ts
          /       \
      Wails       HTTP
          \       /
      Authentication / Session
               |
        Shared Runtime
      /       |       \
 Metadata  Permissions  Documents
    |          |           |
  Ent       SQL repo     database/sql
    |          |           |
    +----------+-----------+
               |
         SQLite / PostgreSQL

The Runtime also coordinates resource/method registries, lifecycle hooks, Query Engine and saved report definitions.

### Request lifecycle

1. A page calls a typed function in frontend/src/api.ts.
2. The API adapter chooses Wails bindings in desktop mode or HTTP in browser mode.
3. The transport authenticates the session token and derives the user's roles from server-side session data.
4. The transport builds a runtime request and invokes the shared Runtime or a focused application service.
5. Runtime validates the operation, authorization, metadata, document state and lifecycle rules.
6. Platform services persist or query data through their repositories.
7. The transport returns a DTO/result and the frontend updates TanStack Query state.

A transport is an adapter, not a business-logic layer. Desktop and HTTP must not implement different business rules.

## 3. Repository map

    cmd/
      desktop/                 Wails desktop entry point
      server/                  HTTP server entry point
      nodra/                   CLI and administrative commands

    ent/
      schema/                  Ent schemas for framework-owned entities
      ...                      Generated Ent code; never hand-edit

    internal/
      app/                     Composition root and runtime/service wiring
      config/                  Configuration loading
      infrastructure/
        database/              Database opening, Ent client, SQL handle, dialect
      modules/
        <module>/              Application-specific business capabilities
      platform/
        auth/                  Passwords, sessions, authentication
        audit/                 Audit records and service
        documents/             Canonical typed-document model/repository/service
        hooks/                 Lifecycle hook contracts and registry
        metadata/              DocType definitions, validation, revisions, registry
        methods/               Registered method catalog
        migrations/            Metadata/schema migration planning and approval
        permissions/           Role and workflow authorization
        query/                 Safe SQL query compiler and executor
        registry/              Runtime resource registry
        reports/               Saved report definition persistence
        resources/             Resource abstractions
        runtime/               Shared execution and business-operation boundary
        schema/                Physical schema mapping, dialects, introspection, DDL
      transport/
        desktop/               Wails adapter
        http/                  HTTP handlers, middleware and routes

    frontend/
      src/
        components/fields/     Metadata field renderer and field controls
        components/layout/     Application shell and workspace navigation
        components/ui/         Shared ERP UI primitives
        routes/                TanStack file-based route pages
        api.ts                 Single frontend API/service boundary
        navigation.ts          Navigation definition
        style.css              Shared application styles
      bindings/                Generated Wails TypeScript bindings; do not hand-edit

    migrations/                Reviewed versioned Ent/Atlas migrations
    docs/                      Architecture and engineering documentation

## 4. Backend boundaries

Follow this direction:

    Transport → Runtime → Platform service → Repository / infrastructure

| Layer | Responsibility |
|---|---|
| Transport | Protocol decoding, session authentication, DTO mapping, response/error mapping |
| Runtime | Operation orchestration, authorization boundary, validation and lifecycle orchestration |
| Platform service | Focused capability: documents, metadata, permissions, reports, authentication, etc. |
| Repository | Persistence for its domain |
| Infrastructure | Database connections, SQL dialect, Ent client and low-level adapters |
| Application module | Domain-specific business workflows using platform capabilities |

Rules:
- Wire dependencies in internal/app. Keep constructors explicit.
- Do not initialize global registries or database connections inside handlers.
- Platform packages must not import application modules.
- Application-specific behavior belongs in internal/modules/<module>, not in platform merely for convenience.
- Use the existing platform services instead of implementing duplicate generic document infrastructure.
- Avoid speculative interfaces, managers, factories or packages. Add one only when a real boundary or multiple implementations justify it.

### Go conventions

- Use idiomatic Go, gofmt, clear package names and focused functions.
- Pass context.Context as the first argument to I/O and long-running operations.
- Return errors and wrap them with context using %w.
- Do not panic for expected validation, database or user-input failures.
- Parameterize SQL values. Never concatenate user values into SQL.
- Validate and quote identifiers through existing schema/query abstractions; SQL parameters cannot bind table or column names.
- Use transactions for multi-record changes that must be atomic.
- Close rows, check rows.Err(), and propagate errors.
- Never log passwords, session tokens or secrets.
- Preserve public API contracts unless the task explicitly changes them.

## 5. Metadata and DocTypes

A DocType is the declarative definition of a business resource. Definitions are normalized, validated, versioned, checksummed and published through the metadata service.

A definition describes:
- Name, module, description, naming rule and naming series.
- Fields: stable field_id, fieldname, label, fieldtype, options, required/read-only/list/filter flags, precision and defaults.
- Document behavior such as child, single, tree, virtual and submittable.
- Search/title metadata.
- Workflow states and declarative transitions.
- Legacy compatibility fields where required for migration.

### Metadata rules

1. Fieldnames should be lowercase snake_case and stable.
2. Field IDs are storage identities; fieldnames are application-facing names. Do not casually regenerate or change field IDs.
3. Use supported field types and validate Link/Table options against target DocTypes.
4. A Table field points to a child DocType. Child DocTypes are not ordinary top-level resources.
5. Workflow transitions describe from/action/to. Authorization grants live in permission records, not new DocType metadata.
6. Do not put user-specific access rules or role grants into new definitions.
7. Use internal/platform/metadata for parsing, normalization, validation and revision flow. Do not create another metadata parser.
8. Published definitions are immutable runtime snapshots. Update through the metadata service.

### Published metadata and schema safety

- Metadata and revisions are persisted using Ent.
- The registry exposes validated immutable snapshots.
- A checksum mismatch is a startup error. Do not bypass checksum validation.
- The schema synchronizer creates missing tables for published persisted DocTypes. It deliberately does not silently mutate existing tables.
- Metadata migration planning is advisory/non-executable in the current phase unless an explicit reviewed migration implementation is added.
- Changing JSON metadata does not automatically alter an existing SQL table.
- Schema changes require a migration plan, compatibility/backfill behavior, data-safety review and tests.

## 6. Canonical document persistence — critical invariant

Nodra Desk has one canonical persistent system for metadata-defined business documents.

### Physical storage

- Each persisted top-level DocType has its own physical SQL table.
- Physical DocType tables use the tbl_* naming convention.
- Field columns are derived centrally from stable field IDs by internal/platform/schema (for example, schema.ColumnName(fieldID)).
- System columns include id, name, owner, created_at, updated_at, revision and docstatus.
- Child DocType rows have their own typed tables and link to parents through parent_doctype, parent_id, parent_field and idx.
- Naming-series counters use the shared tbl_naming_series infrastructure table.

There is no generic documents table as the canonical store. Do not reintroduce a generic documents/JSON document table or a second document persistence path. Do not use dt_* for new tables. Legacy table-name and legacy document migration code exists for compatibility, not as a pattern for new features.

### Document operations

Use internal/platform/documents through Runtime for standard operations:
- Get and list.
- Create and update.
- Delete.
- Submit and cancel.
- Workflow transition.

Runtime owns authorization, validation and lifecycle orchestration. The document repository owns SQL persistence details.

### Child rows and transactions

- Parent and child writes must be atomic.
- Updating a parent and replacing its child rows must happen in one transaction.
- Preserve child row order through idx.
- Child rows must be linked to the correct parent and table field.
- Do not split one logical parent save into unrelated frontend writes.
- Test rollback: a failed child write must not leave a partially updated parent.

### SQL dialects

Support SQLite and PostgreSQL through the existing dialect abstractions.
- Use the platform dialect for identifier quoting, bind placeholders and schema inspection.
- PostgreSQL uses numbered bind parameters; SQLite uses its supported placeholder style.
- Do not hardcode one dialect's SQL syntax into shared repositories/compiler.
- Test dialect-specific behavior where semantics differ.

### Ent usage

Ent remains appropriate for framework-owned relational entities such as users, roles, sessions, metadata/revisions, settings, jobs and other explicitly typed records.

Use the typed SQL document repository for metadata-defined DocType business documents. Do not route those documents through a generic Ent Document entity or an alternative JSON store.

## 7. Runtime, resources, methods and lifecycle

Runtime in internal/platform/runtime is the central execution boundary.

- Published non-child, non-virtual DocTypes can be registered as resources.
- Resource and method registries expose supported operations.
- Standard document operations are orchestrated by Runtime.
- Application-defined methods are registered/dispatched through the method system.
- Lifecycle hooks are registered through the hook registry.

For a new operation, define authorization, validation, transaction boundary, hook behavior, audit behavior and transport contract before implementation.

Lifecycle rules:
- Validate incoming values before persistence.
- Enforce read-only and required-field rules on the server, not only in UI.
- Enforce permissions in Runtime.
- Run before-hooks at the documented stage and revalidate trusted hook changes where applicable.
- Persist state changes through Runtime.
- Run after-hooks only after core operation success; define failure behavior if an after-hook can fail after commit.
- Never let a client set protected system fields or bypass workflow rules.

## 8. Authentication and authorization

### Authentication

- Authentication and sessions are server-side.
- Passwords are hashed; never store or log plaintext passwords.
- A session token identifies a session; it does not prove roles or permissions.
- Desktop and HTTP transports authenticate the token and derive roles from server-side session data.
- Never trust a role, user ID or permission list supplied by the frontend.

### Role permissions

The database-backed permission model is default-deny. Current document actions:
- Read
- Create
- Write
- Delete
- Submit
- Cancel

A grant for one action does not imply another. Write does not imply Submit or Cancel.

### Workflow permissions

Workflow definitions describe valid transitions. Database-backed workflow permissions grant roles access to named transition IDs.

A transition is allowed only when:
1. Current document state matches the transition's source state.
2. An authenticated assigned role is granted that exact transition.
3. The user is authorized to access and change the target document.
4. Runtime validates and persists the resulting state.

Workflow authorization is separate from ordinary Write permission.

### Security rules

- Enforce permissions in backend services/Runtime, never only in React.
- Apply identical authorization to Wails and HTTP.
- Keep default-deny behavior.
- Validate role names, DocType names and transition identifiers server-side.
- Keep permission changes transactional.
- Test allowed and denied paths, including direct API access.
- Do not approximate record-level Company/Branch/Owner scopes by hiding rows in frontend. Such scopes need a server-side authorization/query design.

## 9. Query Engine and Report Builder

internal/platform/query compiles validated metadata-aware requests into parameterized SQLite/PostgreSQL SQL and executes them.

Current capabilities include:
- Field selection and metadata-based field resolution.
- Validated filters, including nested AND/OR groups.
- Link-field joins for related DocType fields.
- Multiple sort keys and deterministic document-name tie-breaking for stable offset pagination.
- Grouping and COUNT, SUM, AVG, MIN and MAX aggregates.
- Bounded page execution.
- Separate page-only execution for export workloads and list execution with total count.

### Query safety

- Never accept arbitrary SQL from frontend or saved reports.
- Validate every field, operator, filter group, sort expression, join and aggregate against published metadata.
- Parameterize all values.
- Bound page size, filter count/depth, sort count, group count and aggregate count.
- Validate aliases and identifiers before SQL generation.
- Keep SQL generation in the compiler, not React or HTTP handlers.
- Ensure count and result queries use equivalent filter semantics.
- Keep deterministic ordering for offset pagination.
- Test valid and invalid queries, malicious identifiers and invalid operators.

### Saved reports and CSV

- Saved report definitions are stored through the reports repository.
- Execution uses the Query Engine and caller's permissions.
- Export is server-side and permission-checked.
- CSV export processes bounded pages and is currently capped at 10,000 rows per request.
- Protect exported text against spreadsheet formula injection.
- Keep CSV encoding and header behavior consistent.
- Do not claim unlimited exports or arbitrary SQL report support.

Performance changes should include benchmarks in internal/platform/query/benchmark_test.go and document dataset/index assumptions. A benchmark harness is not measured benchmark results. Report timings only after actually running it.

## 10. Transports: HTTP and Wails

### HTTP

Handlers live in internal/transport/http.
- Decode and validate request shape, authenticate, call Runtime/services and map errors to HTTP responses.
- Keep handlers thin.
- Use strict JSON decoding for mutation/query bodies where appropriate.
- Do not put business validation or permission policy exclusively in handlers.
- Register routes through the existing route setup and authentication middleware.
- Add tests for authentication, malformed input, authorization and success behavior.

### Wails

Exposed methods live on internal/transport/desktop.Service.
- Keep methods thin adapters to the same services and Runtime used by HTTP.
- Authenticate supplied session tokens server-side.
- Derive roles from authenticated sessions; clear or ignore client-provided roles.
- Keep DTOs and signatures compatible with Wails binding generation.
- When adding/removing/renaming an exposed Go method, regenerate TypeScript bindings. Never edit generated binding files by hand.

Generate bindings and build frontend:

    make bindings
    cd frontend && pnpm build

Or use a Makefile target that generates bindings before frontend build, such as make frontend-build or make desktop-build.

## 11. Frontend architecture

### Technology and data flow

- React + TypeScript.
- TanStack Router for routes.
- TanStack Query for server state, caching, invalidation and mutations.
- frontend/src/api.ts is the API boundary.
- frontend/src/navigation.ts is the navigation definition.
- Shared components live in frontend/src/components/ui and frontend/src/components/fields.

Rules:
- Do not call fetch directly from page components. Add typed functions to api.ts that support Wails and HTTP.
- Do not call generated Wails bindings directly from route components.
- Do not duplicate API paths, session handling or desktop detection in pages.
- Use TanStack Query for remote data, stable query keys and invalidation after successful mutations.
- Keep transient UI state local unless genuinely shared.
- Keep API types explicit; avoid any and unsafe casts.
- If Wails types are stale, regenerate bindings instead of masking type mismatches.

### Standard ERP workspace UI

Every normal application page follows the shared Nodra Desk ERP visual language. Do not design an unrelated page style.

Use:
- WorkspaceHeader for page title, description and page actions.
- Toolbar for page-level actions.
- WorkspaceSection for bordered content panels.
- WorkspaceViewSwitcher for List/Form/Kanban/Report view selection when applicable.
- DataTable for standard data grids.
- FormField for conventional stacked form labels.
- InlineFormField for dense ERP forms with labels aligned beside controls.
- FieldRenderer for metadata-driven fields.
- Badge for status and compact state labels.

Typical page structure:

    return (
      <div className="workspace-page">
        <WorkspaceHeader
          eyebrow="MODULE / AREA"
          title="Page title"
          description="Short explanation."
          actions={
            <Toolbar actions={[
              {
                id: "refresh", label: "Refresh", icon: RefreshCw,
                group: "common", onClick: () => void query.refetch(),
                enabled: !query.isFetching,
              },
              {
                id: "new", label: "New", icon: Plus,
                group: "view", onClick: openCreate,
              },
            ]} />
          }
        />
        <WorkspaceSection>
          {/* Page content */}
        </WorkspaceSection>
      </div>
    );

Use the actual current component types/props. The snippet illustrates layout, not a complete route.

### Toolbar conventions

Toolbar groups:
- common: refresh, search, export, print and common operations.
- view: new/create and view-specific operations.
- document: save, submit, cancel, delete and document actions.

Use Lucide icons and concise labels. Hide actions that do not apply; disable actions while pending or unavailable. Do not add a separate row of unrelated buttons when Toolbar can represent the actions.

### ERP visual language

Follow frontend/src/style.css and frontend/src/workspace-responsive.css:
- Compact, information-dense layouts suitable for ERP work.
- Consistent page header, toolbar, bordered panels and panel headings.
- Neutral surfaces, subtle separators and restrained status colors.
- Small readable labels and consistent control heights.
- Square/minimal-radius corners consistent with existing ERP components.
- Aligned form labels and controls.
- Tables with clear headers, compact rows, hover feedback and horizontal overflow when needed.
- Consistent spacing and typography.

Avoid:
- A separate dashboard/card aesthetic for ordinary data-entry and list pages.
- Oversized headings, excessive whitespace or large decorative cards.
- Gradients, heavy shadows, pill-shaped controls or bright colors that conflict with the ERP interface.
- Raw HTML controls with custom styling when a shared component provides the same behavior.
- Duplicating CSS for shared components.

### Forms and field rendering

- Use FieldRenderer for metadata-driven DocType fields.
- Add new field controls under frontend/src/components/fields/<type>/ and register them in field-renderer.tsx.
- Keep field controls reusable and controlled through props.
- Use InlineFormField for dense document forms; FormField for stacked forms.
- Show required, read-only, hint and validation-error states.
- Backend validation remains mandatory; browser validation is not a security/business rule.
- Use Table field controls for child rows and preserve order.
- Make forms responsive; stack labels/controls and hide/collapse secondary panels on small screens according to shared responsive behavior.
- Preserve keyboard navigation, focus visibility and tab order.

### Tables and CSS

- Prefer DataTable and TanStack Table for standard grids.
- Use stable row IDs.
- Make sorting/filtering/pagination semantics explicit; do not imply client-side sorting is server-side.
- Avoid loading unbounded data for a grid.
- Add page-specific CSS only when necessary and scope it with a clear page prefix.
- Do not redefine shared workspace, toolbar, button, input or table styles in page CSS.
- Test desktop and narrow layouts; avoid fixed widths that overflow the workspace.
- Keep document form and activity panel alignment consistent with the existing responsive layout.

## 12. Adding a DocType-backed feature

Use this sequence:

1. Define business behavior: DocTypes, fields, links, child tables, naming, statuses, transitions and validation.
2. Define authorization: CRUD/submit/cancel actions and roles for each named transition.
3. Add/update metadata through metadata validation and revision flow. Keep field IDs stable.
4. Review physical schema impact and migration plan. Metadata changes do not alter existing tables automatically.
5. Implement backend behavior through Runtime/document services. Add a focused module/service for domain-specific orchestration.
6. Define lifecycle hooks, transaction boundaries, duplicate prevention, concurrency and failure behavior.
7. Add thin HTTP and Wails adapter methods/routes as required; both call the same underlying behavior.
8. Add typed frontend API functions in api.ts for desktop and browser modes.
9. Build UI with shared workspace, toolbar, form, field and table components.
10. Add tests for validation, allow/deny permissions, persistence, child rows, workflow and APIs.
11. Regenerate bindings and run Go/frontend checks.
12. Update relevant docs when contracts or invariants change.

## 13. Adding a page

1. Add a TanStack file route under frontend/src/routes.
2. Add navigation in frontend/src/navigation.ts when appropriate.
3. Add typed API functions in frontend/src/api.ts; do not put transport selection in the page.
4. Use TanStack Query for reads/mutations.
5. Use shared ERP workspace components and toolbar groups.
6. Reuse field/table components before creating new ones.
7. Keep CSS scoped and responsive.
8. Handle loading, empty, error and permission-denied states.
9. Verify both desktop and HTTP modes when backend functionality is involved.

## 14. Testing and verification

Run focused tests while developing, then full checks before declaring completion.

Backend:

    go test ./...
    go vet ./...

Frontend (regenerate bindings first when exposed Wails methods changed):

    make bindings
    cd frontend
    pnpm build

pnpm build runs Vite production build followed by TypeScript checking. A Vite chunk-size warning is not necessarily a failure; TypeScript errors are failures.

Build targets:

    make desktop-build
    make server-build

Desktop builds require native Wails dependencies for the target OS. Missing GTK/WebKit packages are environment prerequisites, not proof of a Go source failure.

Test expectations:
- Success and failure paths.
- Invalid and missing inputs.
- Permission allowed and denied.
- Authenticated identity and role derivation.
- Transaction rollback and concurrency where relevant.
- SQLite and PostgreSQL behavior for dialect-sensitive code.
- Query safety and bounded execution for query/report changes.
- Frontend TypeScript, loading/error/empty states, pending actions, query invalidation, desktop bindings, HTTP mode and responsive UI.

Never claim a command passed unless it was run and its result observed. Distinguish local verification, CI verification and code merely committed.

## 15. Migrations and data safety

- Ent schema changes belong in ent/schema. Regenerate Ent code using the repository workflow; never hand-edit generated files.
- Production schema changes require reviewed versioned Atlas migrations under migrations/.
- Development auto-migration is not a substitute for reviewed production migrations.
- Back up production data before migrations.
- Do not drop, rename or repurpose columns/tables without a migration and compatibility plan.
- The typed document schema synchronizer currently creates missing published DocType tables; it does not automatically apply arbitrary changes to existing tables.
- Legacy migrations must be idempotent and fail safely on data conflicts. Never silently delete data to resolve a conflict.
- New physical DocType tables use tbl_* naming.

## 16. Things coding agents must never do

- Do not reintroduce a generic documents table or parallel document persistence system.
- Do not use dt_* for new tables; use centralized tbl_* schema mapping.
- Do not bypass Runtime for normal document CRUD, submit/cancel or workflow transitions.
- Do not implement business rules only in HTTP, Wails or React.
- Do not trust frontend roles, user IDs or permission claims.
- Do not put new role grants inside DocType metadata; use the permission system.
- Do not concatenate user-controlled values into SQL or accept arbitrary SQL from reports.
- Do not hand-edit generated Ent code or Wails bindings.
- Do not add a second frontend API client or call Wails bindings directly from route pages.
- Do not invent a one-off UI style when a shared ERP component exists.
- Do not add a UI component without checking frontend/src/components/ui and frontend/src/components/fields first.
- Do not weaken validation, authorization, checksum checks, migration safeguards or query limits just to make a test pass.
- Do not over-engineer small features.
- Do not claim tests, builds, benchmarks or migrations succeeded without running them.
- Do not make unrelated changes or merge a feature branch unless explicitly requested.

## 17. Definition of done

A feature is complete only when:
- It follows the existing architecture and canonical persistence model.
- Backend logic is in the correct service/runtime/module layer.
- Desktop and HTTP use the same underlying behavior.
- Authentication and authorization are enforced server-side.
- Metadata/schema compatibility and migration impact are considered.
- Tests cover normal, invalid and unauthorized behavior.
- Frontend uses the shared API boundary and standard ERP UI.
- Responsive behavior and loading/error/empty/pending states are handled.
- Wails bindings are regenerated when exposed methods change.
- Relevant Go and frontend checks passed, or remaining failures are reported honestly.
- Documentation is updated when architecture, contracts or development workflow changes.

## 18. Useful commands

    # Local configuration
    cp config.example.yaml config.yaml

    # Install frontend dependencies
    make frontend-install

    # HTTP API + frontend development
    make dev

    # Wails desktop development (native prerequisites required)
    make desktop-dev

    # Generate Ent code and Wails bindings
    make generate

    # Generate Wails bindings only
    make bindings

    # Build frontend (regenerates Wails bindings)
    make frontend-build

    # Backend tests and static analysis
    go test ./...
    go vet ./...

    # Build desktop/server
    make desktop-build
    make server-build

    # Frontend production build + TypeScript check
    cd frontend && pnpm build

## Final rule

When uncertain, inspect the existing implementation and follow established package and UI patterns. Preserve architecture invariants first. Introduce a new pattern only with a clear reason, documentation and tests.
