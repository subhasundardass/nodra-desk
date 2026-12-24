# Nodra Platform

The platform is the shared runtime and infrastructure used by every Nodra Desk application module.

## Packages

- `auth`: users, password hashing, and database-backed sessions.
- `audit`: append-only audit records and queries.
- `documents`: document validation, naming, lifecycle, repositories, and physical DocType storage.
- `files`: file metadata and local/S3-compatible storage.
- `hooks`: document and runtime lifecycle hook registry.
- `job`: durable background jobs, handlers, and scheduling.
- `metadata`: DocType definitions, field validation, and publication.
- `methods`: registered method contracts and handlers.
- `migrations`: metadata/schema migration planning and execution records.
- `permissions`: resource/action permission evaluation.
- `query`: parameterized SQL query builder.
- `registry`: shared resource registry.
- `runtime`: request dispatch, authentication, authorization, document operations, hooks, and audit integration.
- `schema`: dialect-aware physical schema planning, mapping, and execution.

## Ownership

Platform packages own reusable application infrastructure. Business modules own their workflows, domain validation, repositories, and screens.

Modules must use the shared runtime and database handle. HTTP and Wails adapters must dispatch to the same registered methods and services.

Every DocType is stored in its own physical `tbl_<DocType>` table; child DocTypes also use physical tables. Do not introduce a generic document table, generic repository, or JSON document fallback.

See [Platform and module standard](../docs/platform-standard.md) and [Application modules](../docs/application-modules.md).
