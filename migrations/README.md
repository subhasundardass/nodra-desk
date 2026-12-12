# Database migrations

Ent's `client.Schema.Create` is enabled only when `database.auto_migrate` is true. Use that setting for local development and fresh desktop databases. Production PostgreSQL deployments should set it to false and apply reviewed, versioned Atlas SQL migrations before upgrading the application.

Create a reviewed migration with Atlas after generating Ent:

```sh
atlas migrate diff add_feature \
  --dir "file://migrations" \
  --to "ent://ent/schema" \
  --dev-url "sqlite://file?mode=memory&_fk=1"
```

Apply migrations in a deployment job with the matching driver and a protected database URL. Do not run destructive migration files without reviewing them and preparing a backup. Migration execution is deliberately a separate deployment step; this project does not yet include a production migration runner or migration history service.
