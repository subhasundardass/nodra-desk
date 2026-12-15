package database

import (
	"context"
	"database/sql"
	"fmt"
)

func initializePermissionSchema(ctx context.Context, db *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS nodra_role_permissions (
			role_name TEXT NOT NULL,
			doctype TEXT NOT NULL,
			can_read BOOLEAN NOT NULL DEFAULT FALSE,
			can_create BOOLEAN NOT NULL DEFAULT FALSE,
			can_write BOOLEAN NOT NULL DEFAULT FALSE,
			can_delete BOOLEAN NOT NULL DEFAULT FALSE,
			can_submit BOOLEAN NOT NULL DEFAULT FALSE,
			can_cancel BOOLEAN NOT NULL DEFAULT FALSE,
			PRIMARY KEY (role_name, doctype)
		)`,
		`CREATE TABLE IF NOT EXISTS nodra_workflow_permissions (
			role_name TEXT NOT NULL,
			doctype TEXT NOT NULL,
			transition TEXT NOT NULL,
			PRIMARY KEY (role_name, doctype, transition)
		)`,
		`CREATE TABLE IF NOT EXISTS nodra_permission_migrations (
			migration_key TEXT PRIMARY KEY
		)`,
		`CREATE INDEX IF NOT EXISTS nodra_workflow_permissions_doctype_idx ON nodra_workflow_permissions (doctype, transition)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize permission schema: %w", err)
		}
	}
	return nil
}
