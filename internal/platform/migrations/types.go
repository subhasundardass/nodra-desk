package migrations

import (
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// MigrationPreview contains the migration ID, desired schema, existing
// schema, and proposed operations. It is saved before execution.
type MigrationPreview struct {
	ID             string
	DocType        string
	DesiredSchema  schema.DocTypeSchema
	ExistingSchema *schema.TableSchema
	Plan           schema.MigrationPlan
}

// MigrationApproval records the explicit authorization required to execute
// a migration. Breaking changes require the additional AllowBreaking flag.
type MigrationApproval struct {
	Approved      bool
	AllowBreaking bool
}
