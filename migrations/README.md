# Database migrations

Ent's `client.Schema.Create` is enabled only when `database.auto_migrate` is true. Use that setting for local development and fresh desktop databases. Production configuration must set `app.environment: production` and `database.auto_migrate: false`; startup now rejects production configuration that enables automatic schema creation.

Production PostgreSQL deployments should apply reviewed, versioned Atlas SQL migrations as a separate deployment step using a restricted migration identity. The application runtime must not connect as a database owner or superuser.

Create a reviewed migration with Atlas after generating Ent:

```sh
atlas migrate diff add_feature \
  --dir "file://migrations" \
  --to "ent://ent/schema" \
  --dev-url "sqlite://file?mode=memory&_fk=1"
```

Apply migrations in a deployment job with the matching driver and a protected database URL. Do not run destructive migration files without reviewing them and preparing a verified backup. Migration execution is deliberately a separate deployment step; this project does not yet include a production migration runner or migration history service.

See [Production database and backup operations](../docs/operations/database-backups.md) for TLS, database roles, SQLite/PostgreSQL backup procedures, encryption, restore drills, and recovery planning.
