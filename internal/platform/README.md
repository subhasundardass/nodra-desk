# Nodra Platform

The platform contains reusable framework capabilities. Application-specific
business logic belongs in `internal/modules/<module>`; transports should call
the shared application services rather than reimplementing platform behavior.

## Package responsibilities

| Package | Responsibility |
| --- | --- |
| `auth` | Password verification, session creation, authentication, and revocation. |
| `audit` | Audit entry models and persistence/service contracts. |
| `documents` | Document validation, lifecycle operations, generic storage, and physical DocType CRUD/listing. |
| `hooks` | Registration and execution of document lifecycle hooks. |
| `metadata` | DocType definitions, field validation, metadata persistence, and publication. |
| `methods` | Registration of application method handlers. |
| `migrations` | Migration records, previews, approval, and execution coordination. |
| `permissions` | Role-based operation authorization. |
| `query` | Safe SQL query construction for metadata-defined fields. |
| `registry` | Runtime resource registration and published resource snapshots. |
| `runtime` | Shared request validation, authorization, method dispatch, and document operations. |
| `schema` | Database schema inspection, planning, and execution for supported dialects. |

## Document persistence

The document service supports two persistence paths:

- **Physical DocTypes** use metadata-derived database tables and the physical
  CRUD and listing methods.
- **Generic documents** retain JSON-backed storage for DocTypes that require
  it, including definitions with Table fields and Single DocTypes.

The runtime selects the appropriate path from the published DocType
definition. These paths are complementary; the generic implementation is not
a duplicate of physical DocType persistence.

## Application and transport boundaries

- Put application-specific features in `internal/modules/<module>`.
- Use platform services for metadata, documents, permissions, methods, and
  lifecycle hooks.
- Keep HTTP and Wails adapters thin. Both should invoke the same application
  runtime and services.
- Keep database-specific schema work in `schema` and persistence adapters,
  not in business modules.
