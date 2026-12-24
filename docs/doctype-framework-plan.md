# DocType framework plan (historical design record)

> **Status:** This document records the original framework plan. It is not the authoritative description of the current implementation. For current behavior, use the [architecture overview](architecture/framework.md), [metadata guide](architecture/metadata.md), and [storage guide](architecture/storage.md).

## Original goal

Build a metadata-driven application framework where a DocType defines a business record and the framework validates, stores, queries, exposes, and renders those records without requiring a separate handwritten CRUD implementation for every type. The framework must support both Wails desktop and HTTP transports, with SQLite and PostgreSQL.

## Design principles retained

The following principles remain part of the current direction:

1. **One shared runtime.** Desktop and HTTP transports adapt requests to the same platform services.
2. **Metadata describes the DocType.** DocType metadata describes fields, naming, workflow hints, and UI configuration. Role.Permissions separately defines access. Executable business behavior is registered in Go.
3. **Relational persistence.** Published DocTypes map to relational database structures with dialect-aware schema management.
4. **Service-level authorization.** Permissions must be enforced by runtime/service operations, not only by UI visibility or transport middleware.
5. **Safe schema evolution.** Schema changes must be reviewed, validated, and executed deliberately. Destructive changes must never happen silently.
6. **No arbitrary user-supplied code or SQL.** Metadata must not become an execution surface for arbitrary scripts or SQL fragments.

## Current implementation references

The current source of truth for implementation details is:

- `platform/metadata`: DocType definition, validation, normalization, publication, and snapshots.
- `platform/schema`: physical schema mapping, dialect handling, introspection, planning, and execution.
- `platform/migrations`: migration preview/approval/execution contracts.
- `platform/documents`: document repositories, naming, validation helpers, and storage selection.
- `platform/runtime`: runtime request handling, authorization, document lifecycle, and hooks.
- `internal/app`: runtime composition and module lifecycle.

## Important differences from the original proposal

This original plan proposed immutable field IDs as physical column identifiers and described several capabilities before they existed. The implementation evolved. In particular:

- The current metadata `Field` contract does not include the proposed immutable `field_id` property.
- Current physical scalar columns are derived from validated field names; they are not named `f_<field-id>`.
- DocTypes containing a `Table` field still use a generic compatibility storage path. Physical child-row persistence is not complete.
- Workflow state/transition metadata is represented, but arbitrary custom workflow transition execution is not implied by that metadata.
- Runtime metadata publication and physical DocType schema synchronization are separate operations.
- Module context and job-engine ownership are defined by the current [application module contract](application-modules.md), not by the earlier proposal.

Do not implement against the superseded details above without first changing the implementation and its tests.

## Delivery themes

The original delivery phases grouped work into:

1. Metadata contracts and validation.
2. Published metadata catalog and snapshots.
3. Document service and storage.
4. Resource/method runtime and transport adapters.
5. Schema planning and migration safety.
6. Metadata-driven UI.
7. Lifecycle hooks and background processing.
8. Pilot application modules and integration coverage.

These themes remain useful for planning, but this list is not a statement that every capability is complete. Inspect current code and tests before describing a feature as implemented.

## Change policy

When implementation changes:

1. Update the current architecture document that owns the behavior.
2. Update package-level documentation if a public package contract changes.
3. Update this historical plan only if the original design rationale itself changes.
4. Keep proposals explicitly labelled as proposals and current behavior explicitly labelled as current behavior.
