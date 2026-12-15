package database

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestInitializePermissionSchemaRenamesLegacyTablesWithoutLosingData(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()

	legacy := []string{
		`CREATE TABLE nodra_role_permissions (
			role_name TEXT NOT NULL, doctype TEXT NOT NULL,
			can_read BOOLEAN NOT NULL DEFAULT FALSE, can_create BOOLEAN NOT NULL DEFAULT FALSE,
			can_write BOOLEAN NOT NULL DEFAULT FALSE, can_delete BOOLEAN NOT NULL DEFAULT FALSE,
			can_submit BOOLEAN NOT NULL DEFAULT FALSE, can_cancel BOOLEAN NOT NULL DEFAULT FALSE,
			PRIMARY KEY (role_name, doctype))`,
		`CREATE TABLE nodra_workflow_permissions (
			role_name TEXT NOT NULL, doctype TEXT NOT NULL, transition TEXT NOT NULL,
			PRIMARY KEY (role_name, doctype, transition))`,
		`CREATE TABLE nodra_permission_mifration (migration_key TEXT PRIMARY KEY)`,
	}
	for _, statement := range legacy {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO nodra_role_permissions
		(role_name, doctype, can_read) VALUES ('Clerk', 'Invoice', TRUE)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO nodra_workflow_permissions
		(role_name, doctype, transition) VALUES ('Manager', 'Invoice', 'approve')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO nodra_permission_mifration
		(migration_key) VALUES ('legacy-role-permissions:v1:Invoice')`); err != nil {
		t.Fatal(err)
	}

	if err := initializePermissionSchema(ctx, db, false); err != nil {
		t.Fatal(err)
	}

	var allowed bool
	if err := db.QueryRowContext(ctx, `SELECT can_read FROM role_permissions
		WHERE role_name = 'Clerk' AND doctype = 'Invoice'`).Scan(&allowed); err != nil || !allowed {
		t.Fatalf("role permission was not preserved: allowed=%v err=%v", allowed, err)
	}
	var transition string
	if err := db.QueryRowContext(ctx, `SELECT transition FROM workflow_permissions
		WHERE role_name = 'Manager' AND doctype = 'Invoice'`).Scan(&transition); err != nil || transition != "approve" {
		t.Fatalf("workflow permission was not preserved: transition=%q err=%v", transition, err)
	}
	var migrationKey string
	if err := db.QueryRowContext(ctx, `SELECT migration_key FROM permission_migrations`).Scan(&migrationKey); err != nil ||
		migrationKey != "legacy-role-permissions:v1:Invoice" {
		t.Fatalf("migration marker was not preserved: key=%q err=%v", migrationKey, err)
	}

	for _, name := range []string{"nodra_role_permissions", "nodra_workflow_permissions", "nodra_permission_mifration"} {
		var exists bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`, name).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists {
			t.Errorf("legacy table %q still exists", name)
		}
	}
}
