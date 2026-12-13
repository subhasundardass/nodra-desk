package migrations

import (
	"time"

	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// MigrationStatus represents the lifecycle state of a migration record.
type MigrationStatus string

const (
	MigrationStatusPreview  MigrationStatus = "preview"
	MigrationStatusApproved MigrationStatus = "approved"
	MigrationStatusExecuted MigrationStatus = "executed"
	MigrationStatusFailed   MigrationStatus = "failed"
)

// MigrationRecord stores the migration plan and its execution history.
type MigrationRecord struct {
	ID         string
	DocType    string
	Table      string
	Status     MigrationStatus
	Plan       schema.MigrationPlan
	CreatedAt  time.Time
	ApprovedAt *time.Time
	ExecutedAt *time.Time
	Error      string
}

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
