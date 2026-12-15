package permissions

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func newPermissionTestRepository(t *testing.T) *SQLRepository {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+t.Name()+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil { t.Fatal(err) }
	t.Cleanup(func(){ _ = db.Close() })
	for _, statement := range []string{
		`CREATE TABLE nodra_role_permissions (role_name TEXT NOT NULL, doctype TEXT NOT NULL, can_read BOOLEAN NOT NULL DEFAULT FALSE, can_create BOOLEAN NOT NULL DEFAULT FALSE, can_write BOOLEAN NOT NULL DEFAULT FALSE, can_delete BOOLEAN NOT NULL DEFAULT FALSE, can_submit BOOLEAN NOT NULL DEFAULT FALSE, can_cancel BOOLEAN NOT NULL DEFAULT FALSE, PRIMARY KEY(role_name, doctype))`,
		`CREATE TABLE nodra_workflow_permissions (role_name TEXT NOT NULL, doctype TEXT NOT NULL, transition TEXT NOT NULL, PRIMARY KEY(role_name, doctype, transition))`,
	} {
		if _, err := db.Exec(statement); err != nil { t.Fatal(err) }
	}
	return NewSQLRepository(db, false)
}

func TestSQLRepositoryRolePermissionsArePersistentAndDefaultDeny(t *testing.T) {
	repo := newPermissionTestRepository(t)
	ctx := context.Background()
	if repo.Can(ctx, "Clerk", "Invoice", "read") { t.Fatal("missing permission must be denied") }
	records := []RolePermission{{Role:"Clerk", DocType:"Invoice", Read:true, Create:true}}
	if err := repo.ReplaceRolePermissions(ctx, "Clerk", records); err != nil { t.Fatal(err) }
	if !repo.Can(ctx, "Clerk", "Invoice", "read") { t.Fatal("read grant was not persisted") }
	if repo.Can(ctx, "Clerk", "Invoice", "delete") { t.Fatal("ungranted delete must remain denied") }
	got, err := repo.ListRolePermissions(ctx, "Clerk")
	if err != nil { t.Fatal(err) }
	if len(got) != 1 || !got[0].Read || !got[0].Create { t.Fatalf("unexpected permissions: %#v", got) }
}

func TestSQLRepositoryWorkflowPermissionsAreSeparate(t *testing.T) {
	repo := newPermissionTestRepository(t)
	ctx := context.Background()
	if repo.CanTransition(ctx, "Manager", "Invoice", "approve") { t.Fatal("workflow permission must default deny") }
	if err := repo.ReplaceWorkflowPermissions(ctx, "Invoice", []WorkflowPermission{{Role:"Manager", DocType:"Invoice", Transition:"approve"}}); err != nil { t.Fatal(err) }
	if !repo.CanTransition(ctx, "Manager", "Invoice", "approve") { t.Fatal("workflow grant was not persisted") }
	if repo.Can(ctx, "Manager", "Invoice", "write") { t.Fatal("workflow grant must not imply write") }
}
