package migrations

import (
	"context"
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

// Repository defines persistence operations for migration history.
//
// Implementations are responsible for storing migration records and
// updating their lifecycle status.
type Repository interface {
	Save(ctx context.Context, record MigrationRecord) error
	Get(ctx context.Context, id string) (MigrationRecord, error)
	Update(ctx context.Context, record MigrationRecord) error
	ListByDocType(ctx context.Context, docType string) ([]MigrationRecord, error)
}
