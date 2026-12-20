# Document and schema storage architecture

## Database layers

Nodra Desk has two related schema responsibilities:

1. **Framework/catalog schema** — stable system tables managed through Ent and application startup/migration facilities.
2. **DocType schema** — physical tables generated from published DocType metadata by `platform/schema`.

These are separate. Application DocType tables use the `tbl_<doctype>` naming convention. Framework/system tables do not receive that prefix.

## Physical DocType tables

The schema mapper converts a validated DocType definition into a dialect-neutral schema. The physical table name is `tbl_` followed by the lower-case DocType name. Scalar field columns use the lower-case field name.

A physical DocType table currently includes framework-managed columns:

| Column | Purpose |
| --- | --- |
| `id` | Database primary key |
| `name` | Stable document name, unique within the DocType |
| `owner` | Document owner |
| `created_at` | Creation timestamp |
| `updated_at` | Last update timestamp |
| `revision` | Optimistic concurrency revision |
| `docstatus` | Generic lifecycle status |

Metadata fields are mapped to dialect-aware scalar columns. Link and standard-filter fields receive indexes where planned by the schema mapper. Database-specific type mapping is handled by the schema dialect layer.

## Storage backend selection

The current storage resolver selects physical storage for DocTypes without a `Table` field, including Single DocTypes. A DocType containing a `Table` field uses the generic compatibility storage path.

This is an implementation constraint, not a recommendation for new storage designs. Physical parent/child table persistence is not complete yet. Do not claim all DocTypes currently use physical storage.

### Physical storage behavior

For eligible scalar DocTypes, the runtime supports create, get, update, delete, submit, cancel, list, count, filters, search, sorting, pagination, and Link-option lookup, subject to the relevant DocType kind and runtime checks.

Single DocTypes use their own `tbl_<doctype>` table and a fixed record name equal to the DocType name. They are not normal list resources.

### Child-table compatibility behavior

DocTypes with a `Table` field use the generic compatibility path for document CRUD/list/link operations. The schema mapper can describe child relations, but physical child-row ownership, ordering, and persistence are not yet implemented as the normal runtime backend.

Do not add new assumptions about child table columns or transaction semantics without implementing and testing the corresponding storage behavior.

## Query safety

The runtime must validate requested fields, filters, sort keys, and operators against published metadata before querying. SQL values are bound parameters. Identifiers are generated from validated metadata and quoted by the persistence/schema layer.

The query builder in `platform/query` is a SQL construction utility, not an authorization layer. A safely compiled query can still disclose data if the caller fails to apply metadata allow-lists and permissions.

## Schema synchronization

The CLI's `nodra db migrate` synchronizes published DocType schemas. This is distinct from Ent schema generation/framework-table creation and from Atlas-managed, versioned SQL migrations under `migrations/`.

Publishing metadata and synchronizing its physical schema are separate operations. Review schema changes and ensure the correct database is configured before running migrations.

## SQLite and PostgreSQL

The schema subsystem has dialect-specific mapping, introspection, and execution paths for SQLite and PostgreSQL. Keep schema plans database-neutral where possible and test generated behavior on both dialects.

SQLite and PostgreSQL differ in DDL support and type behavior. Do not assume a migration is portable merely because it compiles; verify planner and executor behavior against both database engines.

## Safety rules

- Never derive SQL identifiers from unvalidated request input.
- Never interpolate request values into SQL.
- Never silently drop tables or columns as a side effect of metadata publication.
- Preserve existing data when altering schema; destructive changes need explicit review/approval.
- Keep framework/system tables separate from `tbl_*` application DocType tables.
- Update this document when storage selection or child-table support changes.
