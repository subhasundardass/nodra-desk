package database

import (
	"context"
	"database/sql"
	"fmt"
)

func initializePermissionSchema(ctx context.Context, db *sql.DB, postgres bool) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS role_permissions (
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
		`CREATE TABLE IF NOT EXISTS workflow_permissions (
			role_name TEXT NOT NULL,
			doctype TEXT NOT NULL,
			transition TEXT NOT NULL,
			PRIMARY KEY (role_name, doctype, transition)
		)`,
		`CREATE TABLE IF NOT EXISTS permission_migrations (
			migration_key TEXT PRIMARY KEY
		)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("initialize permission schema: %w", err)
		}
	}

	// Upgrade databases created by earlier versions. If both names exist,
	// merge rows into the canonical table before dropping the legacy table.
	legacyTables := []struct {
		oldName string
		newName string
		columns string
		key string
	}{
		{"nodra_role_permissions", "role_permissions", "role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel", "role_name, doctype"},
		{"nodra_workflow_permissions", "workflow_permissions", "role_name, doctype, transition", "role_name, doctype, transition"},
		{"nodra_permission_migrations", "permission_migrations", "migration_key", "migration_key"},
		{"nodra_permission_mifration", "permission_migrations", "migration_key", "migration_key"},
	}
	for _, table := range legacyTables {
		if err := migrateLegacyPermissionTable(ctx, db, postgres, table.oldName, table.newName, table.columns, table.key); err != nil {
			return fmt.Errorf("migrate legacy permission table %q: %w", table.oldName, err)
		}
	}

	if _, err := db.ExecContext(ctx, `DROP INDEX IF EXISTS nodra_workflow_permissions_doctype_idx`); err != nil {
		return fmt.Errorf("remove legacy workflow permission index: %w", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS workflow_permissions_doctype_idx ON workflow_permissions (doctype, transition)`); err != nil {
		return fmt.Errorf("create workflow permission index: %w", err)
	}
	return nil
}

func migrateLegacyPermissionTable(
	ctx context.Context,
	db *sql.DB,
	postgres bool,
	oldName, newName, columns, conflictKey string,
) error {
	var oldExists, newExists bool
	var err error
	if postgres {
		err = db.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1)`,
			oldName,
		).Scan(&oldExists)
		if err == nil {
			err = db.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1)`,
				newName,
			).Scan(&newExists)
		}
	} else {
		err = db.QueryRowContext(ctx,
			`SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`,
			oldName,
		).Scan(&oldExists)
		if err == nil {
			err = db.QueryRowContext(ctx,
				`SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`,
				newName,
			).Scan(&newExists)
		}
	}
	if err != nil || !oldExists {
		return err
	}

	if !newExists {
		_, err = db.ExecContext(ctx, "ALTER TABLE "+oldName+" RENAME TO "+newName)
		return err
	}

	copyQuery := "INSERT INTO " + newName + " (" + columns + ") SELECT " + columns +
		" FROM " + oldName + " WHERE 1 = 1 ON CONFLICT (" + conflictKey + ") DO NOTHING"
	if _, err := db.ExecContext(ctx, copyQuery); err != nil {
		return fmt.Errorf("copy legacy rows: %w", err)
	}
	_, err = db.ExecContext(ctx, "DROP TABLE "+oldName)
	return err
}
