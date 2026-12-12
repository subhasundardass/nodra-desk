# Nodra Desk metadata framework plan

## Goal

Build a metadata-driven application framework where a DocType defines a business record, and the framework can validate, store, query, expose, and render those records without a hand-written CRUD implementation for every type. The framework must work in both the Wails desktop app and the HTTP server, and support SQLite for local use and PostgreSQL for shared deployments.

## Design choices

1. **Hybrid metadata ownership.** Core DocTypes ship as reviewed Go definitions and versioned migrations. Administrators can create custom DocTypes and fields at runtime. Published definitions are immutable revisions; edits create drafts and are published through a migration plan. Definitions can be exported/imported for promotion between environments.
2. **Metadata controls structure and policy; Go controls executable behavior.** Metadata may describe fields, validation rules, permissions, resources, and method signatures. Methods and hooks are registered Go handlers. Do not evaluate arbitrary Go, JavaScript, shell, or SQL supplied as metadata.
3. **Relational storage for records.** Keep framework/catalog tables in Ent. Create a physical table per published DocType through a dialect-aware schema manager. Each table has stable framework columns (`id`, owner, timestamps, revision/status) and typed columns keyed by immutable field IDs. Labels and API names may change without renaming storage columns. This preserves useful database types, indexes, and query performance.
4. **One application service layer.** HTTP and Wails adapters both call the same metadata/document/method services; neither adapter owns business rules.
5. **Safe schema evolution.** Every publish produces a reviewable, checksummed migration plan. Destructive changes require explicit confirmation, backup guidance, and a compatible data transformation.

## Core concepts

| Concept | Responsibility |
| --- | --- |
| DocType | Versioned record schema: fields, naming, status, permissions, indexes, and UI hints. |
| Document | One record belonging to a DocType, with validation, revision, ownership, and lifecycle. |
| Resource | A published API surface for a DocType: list/read/create/update/delete and declared actions. |
| Method | A named, registered Go operation with input/output schemas, permission requirements, and optional document context. |
| Hook | A registered Go handler at a documented lifecycle point, executed in a defined order and transaction. |
| Migration | A versioned framework or DocType schema/data change with checksum, status, and audit record. |

## Metadata model

Each DocType definition should include a stable key, label, module, definition version, naming strategy, lifecycle/status options, permissions, and ordered fields. Each field has an immutable ID plus an API name, label, type, required/default rules, validation constraints, visibility/read-only hints, and optional index or relationship configuration.

Initial field types: text, long text, integer, decimal, boolean, date, timestamp, JSON, and Link to another DocType. Metadata validation must reject duplicate names, unsupported types, invalid defaults, unsafe identifiers, invalid relationship targets, and incompatible changes before any DDL runs.

Use immutable internal field IDs for physical column names (for example `f_<id>`); use API names for JSON and display labels for the UI. This makes label changes harmless and lets explicit migration steps handle API-name changes.

## Runtime architecture

Add these boundaries under `internal/platform/metadata` and `internal/platform/documents` (names can be adjusted to match final package conventions):

- **Catalog/repository:** reads and writes DocType definitions, revisions, publication state, methods, resources, and migrations.
- **Registry:** loads published metadata into an immutable, validated snapshot; swaps the snapshot after a successful publish and invalidates caches safely.
- **Schema manager:** converts validated DocType revisions into SQLite/PostgreSQL DDL using dialect-specific builders and quoted identifiers. Never concatenate untrusted metadata into SQL.
- **Document service:** create, validate, load, list, update, delete, and transition records. Enforces permissions, optimistic revision checks, and lifecycle hooks.
- **Method registry/dispatcher:** exposes only registered handlers and checks declared permissions and argument schemas before invocation.
- **Hook registry/runner:** invokes registered handlers in stable order with a context that includes actor, document, transaction, and cancellation.
- **Resource layer:** maps generic REST and Wails calls to the same services and applies authentication, authorization, pagination, filtering, and response shaping.
- **Metadata UI:** renders DocType editor, forms, lists, filters, and method actions from metadata. Keep platform-specific UI details out of the storage model.

Ent remains useful for stable catalog tables and existing application-owned models. The dynamic document tables are managed through a narrow SQL boundary because Ent code generation cannot model arbitrary runtime schemas. Existing jobs continue to work during the first framework phases; migrate a suitable module only after the generic document path is proven.

## Resource and Method behavior

Start with a generic API shape such as:

- `GET /api/v1/resources/{doctype}` — list with bounded pagination and allow-listed filters/sorts.
- `POST /api/v1/resources/{doctype}` — create.
- `GET /api/v1/resources/{doctype}/{id}` — read.
- `PATCH /api/v1/resources/{doctype}/{id}` — update with an expected revision.
- `DELETE /api/v1/resources/{doctype}/{id}` — delete if policy allows.
- `POST /api/v1/methods/{method}` — invoke a registered global or DocType method.
- `POST /api/v1/resources/{doctype}/{id}/methods/{method}` — invoke a registered document action.

Do not permit metadata to expose arbitrary database queries or arbitrary Go methods. Resource publication is explicit; method descriptors declare argument/result schemas, scope, and permission requirements. The Wails adapter exposes equivalent service operations through generated bindings.

## Document lifecycle and hooks

Define and document a deterministic sequence. Initial points: `before_validate`, `validate`, `before_insert`, `after_insert`, `before_update`, `after_update`, `before_delete`, `after_delete`, `before_submit`, `after_submit`, `before_cancel`, and `after_cancel`.

Validation and `before_*` hooks run inside the document transaction and may reject or modify allowed values. Database writes and state changes are atomic. External side effects must not run inside a transaction: `after_commit` work is written to a transactional outbox and delivered asynchronously with retry and idempotency. Hooks are registered by stable Go identifiers, ordered explicitly, and covered by tests for error and transaction behavior.

## Migration and publication flow

1. Save an editable draft revision; current published behavior remains active.
2. Validate metadata and compare it with the published revision.
3. Produce a plan listing DDL, data backfills, indexes, and any destructive operations.
4. Show the plan and require elevated permission for publication; require explicit acknowledgement for data loss.
5. Acquire a database migration lock, re-check the source revision/checksum, apply changes transactionally where supported, and record each step.
6. Mark the new revision published and atomically refresh the runtime registry only after successful storage changes.
7. On failure, keep the old revision active and record enough state for a safe retry or repair.

Framework migrations (code upgrades) are separate from runtime DocType migrations. Keep ordered migration IDs, checksums, start/completion state, and logs. Never silently drop a field or table. A required field on existing data needs a default or explicit backfill. Type conversion needs a declared transformation. Prefer deprecation then removal over immediate destructive change. SQLite operations that cannot be performed in place use create-copy-validate-swap with a backup/rollback strategy.

## Permissions, validation, and audit

- Model roles and actions (`create`, `read`, `write`, `delete`, `submit`, `cancel`, method invocation) at DocType level; add field-level read/write controls after the first vertical slice.
- Apply permission checks in services, not only HTTP middleware or UI visibility.
- Validate payload size, field allow-lists, type/range/length constraints, required fields, link targets, and record revision.
- Audit metadata publication and document mutations with actor, operation, time, DocType, record ID, and revision. Avoid logging secret field values.
- Keep authorization deny-by-default for new DocTypes/resources and new methods.

## Delivery phases

### Phase 0 — Framework contracts

Document field types, naming, versioning, lifecycle order, permission rules, API envelope/errors, storage mapping, and SQLite/PostgreSQL migration guarantees. Add architecture decisions before committing to compatibility-sensitive behavior.

### Phase 1 — Catalog and first published DocType

Create framework catalog/migration tables, metadata structs and validators, immutable registry snapshots, migration planner, and the first system DocType. Prove fresh install and upgrade paths on both databases.

### Phase 2 — Document service vertical slice

Implement typed storage mapping, create/read/list/update/delete, filtering and pagination allow-lists, optimistic concurrency, validation, permissions, audit, and transactional hooks. Add service-level tests for SQLite and PostgreSQL integration tests where available.

### Phase 3 — Resource and Method adapters

Expose generic HTTP resources and method dispatch; expose equivalent Wails bindings. Test that both adapters enforce the same validation and authorization behavior.

### Phase 4 — Runtime DocType editor and publisher

Add draft editing, migration preview, permission-gated publish, revision history, export/import, and safe migration execution. Keep the editor useful without allowing executable code entry.

### Phase 5 — Hooks and reliable async work

Complete hook registration and lifecycle semantics, then add the transactional outbox for post-commit work, retries, observability, and idempotency.

### Phase 6 — Metadata-driven UI and pilot migration

Generate forms/lists/actions from metadata, add relation and child-table experiences as validated field kinds, and migrate one existing business module only after parity tests. Keep jobs and other existing features operational until then.

## Initial non-goals

- Arbitrary scripting or plugins loaded from user metadata.
- Arbitrary SQL filters, joins, or query expressions supplied by clients.
- Automatic destructive schema changes.
- Replacing every existing Ent model in the first release.
- Distributed multi-tenant schema-per-customer operation before single-database semantics are stable.

## Definition of a first usable release

A developer can declare a DocType, migrate a fresh or existing SQLite/PostgreSQL database, create and query records through both HTTP and desktop service adapters, enforce declared permissions, run tested lifecycle hooks, publish a compatible metadata change with a preview, and see the same metadata rendered as a basic form and list. Failures leave the previous published revision usable and are diagnosable from migration/audit records.

## Decisions to confirm before implementation

1. Confirm runtime-editable custom DocTypes plus code-owned core DocTypes as the ownership model.
2. Confirm physical typed tables per DocType as the initial storage model, with the framework handling DDL.
3. Choose the first pilot DocType; prefer a new simple type so existing Jobs behavior is not disrupted.
4. Decide whether multi-tenant isolation is required in the first release or can follow single-workspace support.
