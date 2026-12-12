package migration

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	nodraent "github.com/incurl/nodra-desk/ent"
	migrationenum "github.com/incurl/nodra-desk/ent/migration"
	"github.com/incurl/nodra-desk/internal/platform/migrations"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// Repository persists metadata migration history using the Ent client.
type Repository struct {
	client *nodraent.Client
}

// NewRepository creates the Ent-backed migration repository.
func NewRepository(client *nodraent.Client) *Repository {
	return &Repository{
		client: client,
	}
}

// Save creates a migration history record.
func (r *Repository) Save(
	ctx context.Context,
	record migrations.MigrationRecord,
) error {
	plan, err := encodePlan(record.Plan)
	if err != nil {
		return err
	}

	builder := r.client.Migration.
		Create().
		SetMigrationID(record.ID).
		SetDoctype(record.DocType).
		SetTableName(record.Table).
		SetStatus(migrationenum.Status(record.Status)).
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

// Get retrieves a migration history record by its migration ID.
func (r *Repository) Get(
	ctx context.Context,
	id string,
) (migrations.MigrationRecord, error) {
	entity, err := r.client.Migration.
		Query().
		Where(migrationenum.MigrationID(id)).
		Only(ctx)
	if err != nil {
		return migrations.MigrationRecord{}, fmt.Errorf(
			"get migration %q: %w",
			id,
			err,
		)
	}

	return mapRecord(entity)
}

// Update modifies an existing migration history record.
func (r *Repository) Update(
	ctx context.Context,
	record migrations.MigrationRecord,
) error {
	entity, err := r.client.Migration.
		Query().
		Where(migrationenum.MigrationID(record.ID)).
		Only(ctx)
	if err != nil {
		return fmt.Errorf(
			"find migration %q for update: %w",
			record.ID,
			err,
		)
	}

	plan, err := encodePlan(record.Plan)
	if err != nil {
		return err
	}

	builder := entity.Update().
		SetDoctype(record.DocType).
		SetTableName(record.Table).
		SetStatus(migrationenum.Status(record.Status)).
		SetPlan(plan)

	if record.Error != "" {
		builder.SetError(record.Error)
	} else {
		builder.ClearError()
	}

	if record.ApprovedAt != nil {
		builder.SetApprovedAt(*record.ApprovedAt)
	} else {
		builder.ClearApprovedAt()
	}

	if record.ExecutedAt != nil {
		builder.SetExecutedAt(*record.ExecutedAt)
	} else {
		builder.ClearExecutedAt()
	}

	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf(
			"update migration %q: %w",
			record.ID,
			err,
		)
	}

	return nil
}

// ListByDocType returns migration history for a DocType, newest first.
func (r *Repository) ListByDocType(
	ctx context.Context,
	docType string,
) ([]migrations.MigrationRecord, error) {
	entities, err := r.client.Migration.
		Query().
		Where(migrationenum.Doctype(docType)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"list migrations for DocType %q: %w",
			docType,
			err,
		)
	}

	records := make([]migrations.MigrationRecord, 0, len(entities))

	for _, entity := range entities {
		record, err := mapRecord(entity)
		if err != nil {
			return nil, err
		}

		records = append(records, record)
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].CreatedAt.After(records[j].CreatedAt)
	})

	return records, nil
}

// encodePlan converts a migration plan into the map stored by Ent's JSON field.
func encodePlan(plan schema.MigrationPlan) (map[string]any, error) {
	data, err := json.Marshal(plan)
	if err != nil {
		return nil, fmt.Errorf("encode migration plan: %w", err)
	}

	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("convert migration plan: %w", err)
	}

	return result, nil
}

// mapRecord converts a generated Ent entity into a platform migration record.
func mapRecord(
	entity *nodraent.Migration,
) (migrations.MigrationRecord, error) {
	data, err := json.Marshal(entity.Plan)
	if err != nil {
		return migrations.MigrationRecord{}, fmt.Errorf(
			"encode stored migration plan: %w",
			err,
		)
	}

	var plan schema.MigrationPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return migrations.MigrationRecord{}, fmt.Errorf(
			"decode stored migration plan: %w",
			err,
		)
	}

	record := migrations.MigrationRecord{
		ID:         entity.MigrationID,
		DocType:    entity.Doctype,
		Table:      entity.TableName,
		Status:     migrations.MigrationStatus(entity.Status),
		Plan:       plan,
		CreatedAt:  entity.CreatedAt,
		ApprovedAt: entity.ApprovedAt,
		ExecutedAt: entity.ExecutedAt,
	}

	if entity.Error != nil {
		record.Error = *entity.Error
	}

	return record, nil
}

// Ensure Repository implements the platform migration repository.
var _ migrations.Repository = (*Repository)(nil)
