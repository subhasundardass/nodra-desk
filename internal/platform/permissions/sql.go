package permissions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type RolePermission struct {
	Role string `json:"role"`
	DocType string `json:"doctype"`
	Read bool `json:"read"`
	Create bool `json:"create"`
	Write bool `json:"write"`
	Delete bool `json:"delete"`
	Submit bool `json:"submit"`
	Cancel bool `json:"cancel"`
}

type WorkflowPermission struct {
	Role string `json:"role"`
	DocType string `json:"doctype"`
	Transition string `json:"transition"`
}

type SQLRepository struct { db *sql.DB; postgres bool }

func NewSQLRepository(db *sql.DB, postgres bool) *SQLRepository { return &SQLRepository{db: db, postgres: postgres} }

func (r *SQLRepository) bind(query string) string {
	if !r.postgres { return query }
	var b strings.Builder
	n := 1
	for _, ch := range query {
		if ch == '?' { fmt.Fprintf(&b, "$%d", n); n++ } else { b.WriteRune(ch) }
	}
	return b.String()
}

func (r *SQLRepository) RoleExists(ctx context.Context, role string) bool {
	if r == nil || r.db == nil { return false }
	var exists bool
	err := r.db.QueryRowContext(ctx, r.bind("SELECT EXISTS(SELECT 1 FROM roles WHERE name = ?)"), strings.TrimSpace(role)).Scan(&exists)
	return err == nil && exists
}

func (r *SQLRepository) Can(ctx context.Context, role, doctype, action string) bool {
	if r == nil || r.db == nil { return false }
	column := map[string]string{"read":"can_read","create":"can_create","update":"can_write","write":"can_write","delete":"can_delete","submit":"can_submit","cancel":"can_cancel"}[strings.ToLower(strings.TrimSpace(action))]
	if column == "" { return false }
	query := r.bind("SELECT "+column+" FROM nodra_role_permissions WHERE role_name = ? AND doctype = ?")
	var allowed bool
	if err := r.db.QueryRowContext(ctx, query, strings.TrimSpace(role), strings.TrimSpace(doctype)).Scan(&allowed); err != nil { return false }
	return allowed
}

func (r *SQLRepository) CanTransition(ctx context.Context, role, doctype, transition string) bool {
	if r == nil || r.db == nil { return false }
	var exists bool
	err := r.db.QueryRowContext(ctx, r.bind("SELECT EXISTS(SELECT 1 FROM nodra_workflow_permissions WHERE role_name = ? AND doctype = ? AND transition = ?)"), strings.TrimSpace(role), strings.TrimSpace(doctype), strings.TrimSpace(transition)).Scan(&exists)
	return err == nil && exists
}

func (r *SQLRepository) ListRolePermissions(ctx context.Context, role string) ([]RolePermission, error) {
	rows, err := r.db.QueryContext(ctx, r.bind("SELECT role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel FROM nodra_role_permissions WHERE role_name = ? ORDER BY doctype"), strings.TrimSpace(role))
	if err != nil { return nil, err }
	defer rows.Close()
	result := make([]RolePermission, 0)
	for rows.Next() {
		var p RolePermission
		if err := rows.Scan(&p.Role, &p.DocType, &p.Read, &p.Create, &p.Write, &p.Delete, &p.Submit, &p.Cancel); err != nil { return nil, err }
		result = append(result, p)
	}
	return result, rows.Err()
}

func (r *SQLRepository) ReplaceRolePermissions(ctx context.Context, role string, records []RolePermission) error {
	role = strings.TrimSpace(role)
	if role == "" { return errors.New("role is required") }
	tx, err := r.db.BeginTx(ctx, nil); if err != nil { return err }
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, r.bind("DELETE FROM nodra_role_permissions WHERE role_name = ?"), role); err != nil { return err }
	stmt, err := tx.PrepareContext(ctx, r.bind("INSERT INTO nodra_role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"))
	if err != nil { return err }; defer stmt.Close()
	seen := make(map[string]bool)
	for _, p := range records {
		doctype := strings.TrimSpace(p.DocType)
		if doctype == "" { return errors.New("doctype is required") }
		if seen[doctype] { return fmt.Errorf("duplicate permission for doctype %q", doctype) }; seen[doctype] = true
		if _, err := stmt.ExecContext(ctx, role, doctype, p.Read, p.Create, p.Write, p.Delete, p.Submit, p.Cancel); err != nil { return err }
	}
	return tx.Commit()
}

func (r *SQLRepository) ListWorkflowPermissions(ctx context.Context, doctype string) ([]WorkflowPermission, error) {
	rows, err := r.db.QueryContext(ctx, r.bind("SELECT role_name, doctype, transition FROM nodra_workflow_permissions WHERE doctype = ? ORDER BY transition, role_name"), strings.TrimSpace(doctype))
	if err != nil { return nil, err }; defer rows.Close()
	result := make([]WorkflowPermission, 0)
	for rows.Next() { var p WorkflowPermission; if err := rows.Scan(&p.Role, &p.DocType, &p.Transition); err != nil { return nil, err }; result = append(result, p) }
	return result, rows.Err()
}

func (r *SQLRepository) ReplaceWorkflowPermissions(ctx context.Context, doctype string, records []WorkflowPermission) error {
	doctype = strings.TrimSpace(doctype); if doctype == "" { return errors.New("doctype is required") }
	tx, err := r.db.BeginTx(ctx, nil); if err != nil { return err }; defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, r.bind("DELETE FROM nodra_workflow_permissions WHERE doctype = ?"), doctype); err != nil { return err }
	stmt, err := tx.PrepareContext(ctx, r.bind("INSERT INTO nodra_workflow_permissions (role_name, doctype, transition) VALUES (?, ?, ?)"))
	if err != nil { return err }; defer stmt.Close()
	seen := make(map[string]bool)
	for _, p := range records {
		role, transition := strings.TrimSpace(p.Role), strings.TrimSpace(p.Transition)
		if role == "" || transition == "" { return errors.New("role and transition are required") }
		key := role+"\x00"+transition; if seen[key] { return errors.New("duplicate workflow permission") }; seen[key] = true
		if _, err := stmt.ExecContext(ctx, role, doctype, transition); err != nil { return err }
	}
	return tx.Commit()
}

func (r *SQLRepository) beginLegacySeed(ctx context.Context, key string) (*sql.Tx, bool, error) {
	if r == nil || r.db == nil { return nil, false, errors.New("permission database is required") }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return nil, false, err }
	result, err := tx.ExecContext(ctx, r.bind("INSERT INTO nodra_permission_migrations (migration_key) VALUES (?) ON CONFLICT (migration_key) DO NOTHING"), key)
	if err != nil { _ = tx.Rollback(); return nil, false, err }
	inserted, err := result.RowsAffected()
	if err != nil { _ = tx.Rollback(); return nil, false, err }
	if inserted == 0 { _ = tx.Rollback(); return nil, false, nil }
	return tx, true, nil
}

func (r *SQLRepository) SeedLegacyRolePermissions(ctx context.Context, doctype string, records []RolePermission) error {
	tx, shouldSeed, err := r.beginLegacySeed(ctx, "legacy-role-permissions:v1:"+strings.TrimSpace(doctype))
	if err != nil || !shouldSeed { return err }
	defer tx.Rollback()
	query := r.bind("INSERT INTO nodra_role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (role_name, doctype) DO NOTHING")
	for _, p := range records {
		if strings.TrimSpace(p.Role) == "" { continue }
		if _, err := tx.ExecContext(ctx, query, strings.TrimSpace(p.Role), strings.TrimSpace(doctype), p.Read, p.Create, p.Write, p.Delete, p.Submit, p.Cancel); err != nil { return err }
	}
	return tx.Commit()
}

func (r *SQLRepository) SeedLegacyWorkflowPermissions(ctx context.Context, doctype string, records []WorkflowPermission) error {
	tx, shouldSeed, err := r.beginLegacySeed(ctx, "legacy-workflow-permissions:v1:"+strings.TrimSpace(doctype))
	if err != nil || !shouldSeed { return err }
	defer tx.Rollback()
	query := r.bind("INSERT INTO nodra_workflow_permissions (role_name, doctype, transition) VALUES (?, ?, ?) ON CONFLICT (role_name, doctype, transition) DO NOTHING")
	for _, p := range records {
		if strings.TrimSpace(p.Role) == "" || strings.TrimSpace(p.Transition) == "" { continue }
		if _, err := tx.ExecContext(ctx, query, strings.TrimSpace(p.Role), strings.TrimSpace(doctype), strings.TrimSpace(p.Transition)); err != nil { return err }
	}
	return tx.Commit()
}
