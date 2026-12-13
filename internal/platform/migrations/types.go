package migrations

import (
	"time"

	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// MigrationScope identifies the type of migration.
type MigrationScope string

const (
	MigrationScopeFramework MigrationScope = "framework"
	MigrationScopeDocType   MigrationScope = "doctype"
)

// MigrationStatus represents the lifecycle state of a migration.
type MigrationStatus string

const (
	MigrationStatusPreview  MigrationStatus = "preview"
	MigrationStatusApproved MigrationStatus = "approved"
	MigrationStatusExecuted MigrationStatus = "executed"
	MigrationStatusFailed   MigrationStatus = "failed"
)

// MigrationRecord stores migration details and execution history.
type MigrationRecord struct {
	ID         string
	Scope      MigrationScope
	DocType    string
	Table      string
	Checksum   string
	Status     MigrationStatus
	Plan       schema.MigrationPlan
	CreatedAt  time.Time
	StartedAt  *time.Time
	ApprovedAt *time.Time
	ExecutedAt *time.Time
	Error      string
}

// MigrationPreview contains the proposed DocType schema changes.
type MigrationPreview struct {
	ID             string
	DocType        string
	DesiredSchema  schema.DocTypeSchema
	ExistingSchema *schema.TableSchema
	Plan           schema.MigrationPlan
}

// MigrationApproval records explicit authorization to execute
// a DocType migration. Breaking changes require AllowBreaking.
type MigrationApproval struct {
	Approved      bool
	AllowBreaking bool
}
