# Nodra Platform

The platform is the core metadata-driven application framework.

## Packages

- metadata: DocType JSON definitions and validation.
- registry: Published metadata snapshots.
- schema: SQLite and PostgreSQL schema management.
- documents: Generic document operations.
- resources: Generic resource/API layer.
- methods: Registered Go method dispatch.
- hooks: Document lifecycle hooks.
- permissions: Authorization.
- migrations: Schema and metadata migrations.
- audit: Audit records.

Business modules must use platform services rather than implementing
their own generic document infrastructure.

HTTP and Wails adapters must call the same application services.
