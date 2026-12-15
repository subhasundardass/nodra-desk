package permissions

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/role"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

var DefaultRoles = []string{
	"Administrator",
	"System Manager",
	"Employee",
}

// SeedDefaultRoles creates the standard roles without changing existing role
// records or permission assignments. New Administrator permissions are granted
// only for published DocTypes and transitions that do not already have a row.
func SeedDefaultRoles(ctx context.Context, client *ent.Client, db *sql.DB, postgres bool, definitions []metadata.VersionedDefinition) error {
	if client == nil || db == nil {
		return fmt.Errorf("role seed requires an initialized database")
	}

	for _, name := range DefaultRoles {
		_, err := client.Role.Query().Where(role.NameEQ(name)).Only(ctx)
		if err == nil {
			continue
		}
		if !ent.IsNotFound(err) {
			return fmt.Errorf("check role %q: %w", name, err)
		}
		if _, err := client.Role.Create().SetName(name).Save(ctx); err != nil {
			return fmt.Errorf("create role %q: %w", name, err)
		}
	}

	repository := NewSQLRepository(db, postgres)
	for _, item := range definitions {
		definition := item.Definition
		if definition.IsChild || definition.IsVirtual {
			continue
		}

		query := "INSERT INTO nodra_role_permissions (role_name, doctype, can_read, can_create, can_write, can_delete, can_submit, can_cancel) VALUES (?, ?, TRUE, TRUE, TRUE, TRUE, TRUE, TRUE) ON CONFLICT (role_name, doctype) DO NOTHING"
		if postgres {
			query = strings.ReplaceAll(query, "?", "$1")
			// Keep the two placeholders distinct for PostgreSQL.
			query = strings.Replace(query, "$1, $1", "$1, $2", 1)
		}
		if _, err := db.ExecContext(ctx, query, "Administrator", definition.Name); err != nil {
			return fmt.Errorf("seed Administrator permissions for %s: %w", definition.Name, err)
		}

		if definition.Workflow != nil {
			for _, transition := range definition.Workflow.Transitions {
				if transition.ID == "" {
					continue
				}
				if err := repository.seedAdministratorTransition(ctx, definition.Name, transition.ID); err != nil {
					return fmt.Errorf("seed Administrator workflow permission for %s: %w", definition.Name, err)
				}
			}
		}
	}

	return nil
}

func (r *SQLRepository) seedAdministratorTransition(ctx context.Context, doctype, transition string) error {
	query := "INSERT INTO nodra_workflow_permissions (role_name, doctype, transition) VALUES (?, ?, ?) ON CONFLICT (role_name, doctype, transition) DO NOTHING"
	if r.postgres {
		query = "INSERT INTO nodra_workflow_permissions (role_name, doctype, transition) VALUES ($1, $2, $3) ON CONFLICT (role_name, doctype, transition) DO NOTHING"
	}
	_, err := r.db.ExecContext(ctx, query, "Administrator", doctype, transition)
	return err
}
