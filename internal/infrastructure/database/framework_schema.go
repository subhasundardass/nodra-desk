package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// MigrateFramework creates Nodra's framework tables without altering or
// dropping existing tables. DocType-owned tables are managed separately by
// the metadata schema planner.
func MigrateFramework(ctx context.Context, db *sql.DB, dialect string) error {
	if db == nil {
		return fmt.Errorf("framework migration database is required")
	}
	dialect = strings.ToLower(strings.TrimSpace(dialect))
	if dialect != "sqlite" && dialect != "sqlite3" && dialect != "postgres" {
		return fmt.Errorf("unsupported framework database dialect %q", dialect)
	}
	id := "INTEGER PRIMARY KEY AUTOINCREMENT"
	stamp := "DATETIME"
	jsonType := "TEXT"
	if dialect == "postgres" {
		id = "BIGSERIAL PRIMARY KEY"
		stamp = "TIMESTAMPTZ"
		jsonType = "JSONB"
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS users (
			id %s, name TEXT NOT NULL DEFAULT '', email TEXT NOT NULL UNIQUE,
			phone TEXT NOT NULL DEFAULT '', timezone TEXT NOT NULL DEFAULT 'UTC',
			language TEXT NOT NULL DEFAULT 'en', profile_image TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL, active BOOLEAN NOT NULL DEFAULT TRUE,
			created_at %s NOT NULL
		)`, id, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS roles (
			id %s, name TEXT NOT NULL UNIQUE, permissions %s NOT NULL
		)`, id, jsonType),
		`CREATE TABLE IF NOT EXISTS user_roles (
			user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role_id BIGINT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, role_id)
		)`,
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS sessions (
			id %s, token_hash TEXT NOT NULL UNIQUE, expires_at %s NOT NULL,
			created_at %s NOT NULL, user_sessions BIGINT NOT NULL REFERENCES users(id)
		)`, id, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS doc_types (
			id %s, name TEXT NOT NULL UNIQUE, module TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '', published_version BIGINT NOT NULL DEFAULT 0,
			created_at %s NOT NULL, updated_at %s NOT NULL
		)`, id, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS doc_type_revisions (
			id %s, version BIGINT NOT NULL, state TEXT NOT NULL, checksum TEXT NOT NULL,
			definition %s NOT NULL, created_at %s NOT NULL, published_at %s NULL,
			doc_type_revisions BIGINT NOT NULL REFERENCES doc_types(id),
			CONSTRAINT doctyperevision_version_doc_type_revisions UNIQUE (version, doc_type_revisions)
		)`, id, jsonType, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS migrations (
			id %s, migration_id TEXT NOT NULL UNIQUE, scope TEXT NOT NULL DEFAULT 'doctype',
			doctype TEXT NULL, table_name TEXT NULL, checksum TEXT NULL,
			status TEXT NOT NULL DEFAULT 'preview', plan %s NOT NULL,
			created_at %s NOT NULL, started_at %s NULL, approved_at %s NULL,
			executed_at %s NULL, error TEXT NULL
		)`, id, jsonType, stamp, stamp, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS jobs (
			id %s, name TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'queued',
			input %s NOT NULL, result %s NULL, error TEXT NULL,
			created_at %s NOT NULL, updated_at %s NOT NULL
		)`, id, jsonType, jsonType, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS artifacts (
			id %s, name TEXT NOT NULL, media_type TEXT NOT NULL DEFAULT 'application/octet-stream',
			storage_key TEXT NOT NULL UNIQUE, size BIGINT NOT NULL, checksum TEXT NULL,
			created_at %s NOT NULL, job_artifacts BIGINT NULL REFERENCES jobs(id) ON DELETE SET NULL
		)`, id, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS documents (
			id %s, name TEXT NOT NULL, doctype TEXT NOT NULL, owner TEXT NOT NULL DEFAULT '',
			values %s NOT NULL, docstatus BIGINT NOT NULL DEFAULT 0, created_at %s NOT NULL,
			updated_at %s NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
			CONSTRAINT document_doctype_name UNIQUE (doctype, name)
		)`, id, jsonType, stamp, stamp),
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS app_settings (
			id %s, key TEXT NOT NULL UNIQUE, value TEXT NOT NULL,
			secret BOOLEAN NOT NULL DEFAULT FALSE, updated_at %s NOT NULL
		)`, id, stamp),
		`CREATE INDEX IF NOT EXISTS artifact_created_at ON artifacts(created_at)`,
		`CREATE INDEX IF NOT EXISTS doctyperevision_version_doc_type_revisions ON doc_type_revisions(version, doc_type_revisions)`,
		`CREATE INDEX IF NOT EXISTS migration_scope_created_at ON migrations(scope, created_at)`,
		`CREATE INDEX IF NOT EXISTS migration_doctype_created_at ON migrations(doctype, created_at)`,
		`CREATE INDEX IF NOT EXISTS migration_status_created_at ON migrations(status, created_at)`,
		`CREATE INDEX IF NOT EXISTS job_status_created_at ON jobs(status, created_at)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply framework schema: %w", err)
		}
	}
	return nil
}
