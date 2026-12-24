# Production database and backup operations

This guide defines the minimum operational controls for a production Nodra Desk deployment. Nodra Desk does not currently provide a built-in backup scheduler, backup encryption, restore command, or production migration runner. Operators must supply and test those controls.

## Database configuration

Set the environment explicitly:

```sh
NODRA_DESK_APP_ENVIRONMENT=production
NODRA_DESK_DATABASE_AUTO_MIGRATE=false
```

Production startup rejects automatic framework SQL schema creation. Keep `database.auto_migrate: false` in production and run `nodra db migrate` as an explicit deployment step after reviewing the plan and verifying a backup. The application must not run as a database owner or superuser.

### PostgreSQL

- Use a dedicated application role with only the privileges needed by the running application. Keep schema ownership and migration privileges in a separate deployment role.
- For TCP connections, configure `sslmode=verify-full`; this validates both the certificate chain and server hostname. Install the correct CA certificate in the application environment when using a private CA.
- Do not use `sslmode=disable`, `allow`, `prefer`, or `require` as a substitute for hostname verification in production.
- Keep the DSN and passwords out of source control, logs, command-line arguments, and support bundles. Prefer a secret manager or protected environment injection.
- Restrict database ingress to the application and migration hosts. Do not expose PostgreSQL directly to the public internet.
- Enable the database provider's encryption-at-rest feature and protect its snapshots independently.

### SQLite

- Use a persistent local file, not `:memory:`.
- Keep the database, WAL/SHM files, and artifact directory on storage accessible only to the dedicated Nodra service account. The parent directory should be owner-only (mode `0700`) and database/backup files owner-only (mode `0600`).
- Do not place a live SQLite database on a network filesystem unless that filesystem's locking behavior is explicitly supported and tested.
- Keep enough free disk space for the database, WAL growth, temporary migration work, and backups.
- Do not back up a live database by copying only the main `.db` file: active WAL data may not be included.

## Backup procedures

Back up both the database and `storage.path` (the local artifact directory). Database-only backups may not contain uploaded or generated files referenced by documents. Use a consistent snapshot or pause writes while coordinating the database and artifact backup.

### SQLite online backup

Use the SQLite backup command, which reads a consistent database snapshot and handles WAL databases:

```sh
umask 077
mkdir -p /secure-backups
sqlite3 /var/lib/nodra/nodra.db ".backup '/secure-backups/nodra.db'"
sqlite3 /secure-backups/nodra.db "PRAGMA integrity_check;"
```

The integrity check must return `ok`. Encrypt the backup before transferring it off-host; for example, with an approved age recipient:

```sh
age -r "$BACKUP_AGE_RECIPIENT" -o /secure-backups/nodra.db.age /secure-backups/nodra.db
```

Only remove the plaintext copy after encryption has succeeded and the encrypted file has been verified. Apply the same encrypted-backup process to the artifact directory, preserving file metadata.

### PostgreSQL logical backup

Use a dedicated backup identity with the minimum read privileges needed:

```sh
umask 077
pg_dump --format=custom --no-owner --file=/secure-backups/nodra.dump "$NODRA_BACKUP_DSN"
pg_restore --list /secure-backups/nodra.dump
age -r "$BACKUP_AGE_RECIPIENT" -o /secure-backups/nodra.dump.age /secure-backups/nodra.dump
```

Use TLS with certificate verification for remote database connections. Back up the artifact directory as part of the same recovery point. For larger installations, consider managed continuous archiving/PITR in addition to periodic logical dumps.

## Restore and recovery verification

A backup is not considered valid until it has been restored successfully.

- Restore into an isolated, access-restricted environment; never test by overwriting production.
- Decrypt using a separately protected recovery key.
- For SQLite, restore the database file while the application is stopped, then run `PRAGMA integrity_check;` and verify the artifact files.
- For PostgreSQL, create a clean test database and restore with `pg_restore`; verify schema, row counts, indexes, and application login/document workflows.
- Restore the matching artifact snapshot and verify representative files can be opened by the application.
- Record the backup timestamp, database version, application version, migration revision, restore duration, and test result.
- Test recovery on a schedule and after significant schema changes. Keep recovery keys separate from the backup destination.

## Operational policy to define before launch

The deployment owner must set and document:

- Recovery Point Objective (maximum acceptable data loss).
- Recovery Time Objective (maximum acceptable service downtime).
- Backup frequency and retention periods.
- Off-site storage location, encryption-key ownership, and access review.
- Alerting for missed backups, failed encryption, low disk space, and failed restore drills.
- Who can approve and execute production migrations and restores.

Do not claim production backup readiness until an isolated restore drill has succeeded and its result is recorded.
