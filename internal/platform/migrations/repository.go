package migrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/ent"
	entmigration "github.com/incurl/nodra-desk/ent/migration"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

var ErrNotFound = errors.New("migration not found")

// Repository persists metadata migration records using Ent.
type Repository struct {
	client *ent.Client
}

// NewRepository creates a migration repository.
func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// Save creates a migration record.
func (r *Repository) Save(ctx context.Context, record MigrationRecord) error {
	if r == nil || r.client == nil {
		return errors.New("migration repository: Ent client is required")
	}

	if record.ID == "" {
		return errors.New("migration ID is required")
	}

	if record.DocType == "" {
		return errors.New("migration DocType is required")
	}

	if record.Table == "" {
		return errors.New("migration table is required")
	}

	plan, err := encodePlan(record.Plan)
	if err != nil {
		return fmt.Errorf("encode migration plan: %w", err)
	}

	builder := r.client.Migration.Create().
		SetMigrationID(record.ID).
		SetDoctype(record.DocType).
		SetTableName(record.Table).
		SetStatus(entmigration.Status(record.Status)).
		SetPlan(plan)

	if !record.CreatedAt.IsZero() {
		builder.SetCreatedAt(record.CreatedAt)
	}

	if record.ApprovedAt != nil {
		builder.SetApprovedAt(*record.ApprovedAt)
	}

	if record.ExecutedAt != nil {
		builder.SetExecutedAt(*record.ExecutedAt)
	}

	if record.Error != "" {
		builder.SetError(record.Error)
	}

	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf("save migration %q: %w", record.ID, err)
	}

	return nil
}

// Get retrieves a migration record by its migration ID.
func (r *Repository) Get(ctx context.Context, id string) (MigrationRecord, error) {
	if r == nil || r.client == nil {
		return MigrationRecord{}, errors.New("migration repository: Ent client is required")
	}

	if id == "" {
		return MigrationRecord{}, errors.New("migration ID is required")
	}

	entity, err := r.client.Migration.Query().
		Where(entmigration.MigrationIDEQ(id)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return MigrationRecord{}, ErrNotFound
		}
		return MigrationRecord{}, fmt.Errorf("get migration %q: %w", id, err)
	}

	return mapMigrationRecord(entity)
}

// Update updates an existing migration record.
func (r *Repository) Update(ctx context.Context, record MigrationRecord) error {
	if r == nil || r.client == nil {
		return errors.New("migration repository: Ent client is required")
	}

	if record.ID == "" {
		return errors.New("migration ID is required")
	}

	plan, err := encodePlan(record.Plan)
	if err != nil {
		return fmt.Errorf("encode migration plan: %w", err)
	}

	existing, err := r.client.Migration.Query().
		Where(entmigration.MigrationIDEQ(record.ID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		return fmt.Errorf("find migration %q for update: %w", record.ID, err)
	}

	builder := r.client.Migration.UpdateOne(existing).
		SetDoctype(record.DocType).
		SetTableName(record.Table).
		SetStatus(entmigration.Status(record.Status)).
		SetPlan(plan).
		ClearError().
		ClearApprovedAt().
		ClearExecutedAt()

	if record.ApprovedAt != nil {
		builder.SetApprovedAt(*record.ApprovedAt)
	}

	if record.ExecutedAt != nil {
		builder.SetExecutedAt(*record.ExecutedAt)
	}

	if record.Error != "" {
		builder.SetError(record.Error)
	}

	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf("update migration %q: %w", record.ID, err)
	}

	return nil
}

// ListByDocType returns migration history for a DocType,
// ordered from newest to oldest.
func (r *Repository) ListByDocType(
	ctx context.Context,
	docType string,
) ([]MigrationRecord, error) {
	if r == nil || r.client == nil {
		return nil, errors.New("migration repository: Ent client is required")
	}

	if docType == "" {
		return nil, errors.New("migration DocType is required")
	}

	entities, err := r.client.Migration.Query().
		Where(entmigration.DoctypeEQ(docType)).
		Order(ent.Desc(entmigration.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list migrations for DocType %q: %w", docType, err)
	}

	records := make([]MigrationRecord, 0, len(entities))
	for _, entity := range entities {
		record, err := mapMigrationRecord(entity)
		if err != nil {
			return nil, fmt.Errorf("map migration %q: %w", entity.MigrationID, err)
		}
		records = append(records, record)
	}

	return records, nil
}

func mapMigrationRecord(entity *ent.Migration) (MigrationRecord, error) {
	if entity == nil {
		return MigrationRecord{}, errors.New("migration entity is nil")
	}

	plan, err := decodePlan(entity.Plan)
	if err != nil {
		return MigrationRecord{}, fmt.Errorf("decode migration %q plan: %w", entity.MigrationID, err)
	}

	record := MigrationRecord{
		ID:        entity.MigrationID,
		DocType:   entity.Doctype,
		Table:     entity.TableName,
		Status:    MigrationStatus(entity.Status),
		Plan:      plan,
		CreatedAt: entity.CreatedAt,
	}

	if entity.ApprovedAt != nil {
		approvedAt := *entity.ApprovedAt
		record.ApprovedAt = &approvedAt
	}

	if entity.ExecutedAt != nil {
		executedAt := *entity.ExecutedAt
		record.ExecutedAt = &executedAt
	}

	if entity.Error != nil {
		record.Error = *entity.Error
	}

	return record, nil
}

func encodePlan(plan schema.MigrationPlan) (map[string]any, error) {
	data, err := json.Marshal(plan)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result, nil
}

func decodePlan(value map[string]any) (schema.MigrationPlan, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return schema.MigrationPlan{}, err
	}

	var plan schema.MigrationPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return schema.MigrationPlan{}, err
	}

	return plan, nil
}

// Keep time imported for compile-time compatibility with time-based records.
var _ time.Time
