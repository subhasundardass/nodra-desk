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

## DocType persistence

DocType business records use physical tables named `tbl_<doctype>`. The framework does not use a generic document storage fallback. DocTypes containing unsupported child-table fields are rejected until physical child-row persistence is implemented.

## Uploaded-file storage

Uploaded binary files are managed by the dedicated `platform/files` service. File metadata is stored in the framework-owned `files` table; binary content is stored outside the database.

The local filesystem backend is configured with `storage.files_path` (default `./data/files`). S3-compatible object storage can be enabled with `storage.driver: s3` and the `storage.s3_endpoint`, `storage.s3_bucket`, `storage.s3_region`, `storage.s3_access_key`, and `storage.s3_secret_key` settings. Credentials can be supplied through the matching `NODRA_DESK_STORAGE_S3_*` environment variables. If the S3 driver is selected but any required S3 setting or credential is absent, startup selects local filesystem storage instead. Each file receives a generated storage key; the original filename is metadata only. Uploads are private by default, have a configurable service-level size limit, and record a SHA-256 checksum. The metadata includes the storage backend, MIME type, byte size, owner, optional DocType attachment reference, and timestamps.

The file subsystem is separate from DocType persistence and from the existing `artifacts` table used by background jobs. It does not introduce a generic document repository. S3-compatible storage is implemented behind the same storage interface without changing the metadata model; each file records the backend where its bytes were stored. The current S3 adapter uses path-style requests and AWS Signature Version 4. Object uploads are bounded by the service size limit before the request is sent.

The HTTP API exposes `POST /api/v1/files` for multipart uploads, `GET /api/v1/files/{name}` for downloads, and `DELETE /api/v1/files/{name}` for deletion. All three routes require an authenticated session. Private files are available to their owner or an Administrator; files attached to a DocType record may also be downloaded by users with read permission on that record. Uploading an attachment requires update and read permission on the target record. Only an Administrator can mark a file public; public files remain behind authenticated routes. Deletion is limited to the owner or an Administrator. A stored key is not a public URL. Local storage rejects traversal keys and symlinked storage directories.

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
