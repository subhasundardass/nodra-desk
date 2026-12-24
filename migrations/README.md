# Database schema management

Nodra uses plain SQL for framework tables and its metadata-driven schema planner for physical DocType tables.

## Framework tables

The framework schema is defined in `internal/infrastructure/database/framework_schema.go`. It creates framework tables using `CREATE TABLE IF NOT EXISTS` for SQLite and PostgreSQL. It does not drop tables, rename columns, or recreate existing tables. Existing data remains in place.

For a new database, enable `database.auto_migrate` for local development or run the explicit database migration command:

```bash
go run ./cmd/nodra db migrate
```

For production, keep `database.auto_migrate: false` and run the explicit migration step during deployment after reviewing the target database and taking a backup.

## DocType tables

DocType metadata is stored in `doc_types` and `doc_type_revisions`. Publishing a definition stores an immutable revision; it does not immediately alter the physical database schema.

After publishing, run:

```bash
go run ./cmd/nodra db migrate
```

The schema planner compares each published definition with the existing physical schema. Supported safe changes are applied. Breaking or unsupported changes are reported for manual review. Physical DocType tables use the `tbl_<doctype>` naming convention.

## Data safety

- Never reset a production database to apply a schema change.
- Review the migration plan before applying schema changes.
- Take and verify a database backup before production migrations.
- Existing framework tables and their data are preserved by the SQL migration.
