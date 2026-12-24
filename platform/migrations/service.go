package migrations

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/schema"
)

// Service coordinates schema mapping, introspection, migration planning,
// persistence, approval and execution.
type Service struct {
	mapper       *schema.Mapper
	introspector schema.DatabaseIntrospector
	planner      *schema.Planner
	executor     SchemaExecutor
	repository   *Repository
	definitions  ChildDefinitionResolver
}

// ChildDefinitionResolver loads published child DocType definitions.
type ChildDefinitionResolver interface {
	GetPublished(ctx context.Context, name string) (metadata.VersionedDefinition, error)
}

// SchemaExecutor executes approved schema migration plans.
type SchemaExecutor interface {
	Execute(
		ctx context.Context,
		plan schema.MigrationPlan,
		approved bool,
		allowBreaking bool,
	) error
}

// NewService creates a migration service.
func NewService(
	introspector schema.DatabaseIntrospector,
	executor SchemaExecutor,
	repository *Repository,
	definitions ...ChildDefinitionResolver,
) *Service {
	service := &Service{
		mapper:       schema.NewMapper(),
		introspector: introspector,
		planner:      schema.NewPlanner(),
		executor:     executor,
		repository:   repository,
	}
	if len(definitions) > 0 {
		service.definitions = definitions[0]
	}
	return service
}

// Preview maps a DocType definition, inspects the current database schema,
// and saves a pending migration only when schema changes are required. It never
// changes the physical database.
func (s *Service) Preview(
	ctx context.Context,
	definition metadata.Definition,
) (MigrationPreview, error) {
	if s == nil {
		return MigrationPreview{}, errors.New("migration service is nil")
	}
	if s.mapper == nil {
		return MigrationPreview{}, errors.New("migration service: mapper is nil")
	}
	if s.introspector == nil {
		return MigrationPreview{}, errors.New("migration service: introspector is nil")
	}
	if s.planner == nil {
		return MigrationPreview{}, errors.New("migration service: planner is nil")
	}
	if s.repository == nil {
		return MigrationPreview{}, errors.New("migration service: repository is nil")
	}

	desired, err := s.mapper.Map(definition)
	if err != nil {
		return MigrationPreview{}, fmt.Errorf("map DocType schema: %w", err)
	}

	tables := []schema.TableSchema{desired.Table}
	includedChildTables := make(map[string]bool)
	for _, relation := range desired.ChildRelations {
		if s.definitions == nil {
			return MigrationPreview{}, fmt.Errorf("Table field %q references child DocType %q, but no child definition resolver is configured", relation.Fieldname, relation.ChildDocType)
		}
		child, err := s.definitions.GetPublished(ctx, relation.ChildDocType)
		if err != nil {
			return MigrationPreview{}, fmt.Errorf("load child DocType %q for field %q: %w", relation.ChildDocType, relation.Fieldname, err)
		}
		if !child.Definition.IsChild {
			return MigrationPreview{}, fmt.Errorf("DocType %q referenced by Table field %q is not a child DocType", relation.ChildDocType, relation.Fieldname)
		}
		childTable, err := s.mapper.MapChild(child.Definition)
		if err != nil {
			return MigrationPreview{}, fmt.Errorf("map child DocType %q: %w", relation.ChildDocType, err)
		}
		if !includedChildTables[childTable.Name] {
			tables = append(tables, childTable)
			includedChildTables[childTable.Name] = true
		}
	}

	existingSchemas := make(map[string]*schema.TableSchema, len(tables))
	for _, table := range tables {
		exists, err := s.introspector.TableExists(ctx, table.Name)
		if err != nil {
			return MigrationPreview{}, fmt.Errorf("check table %q: %w", table.Name, err)
		}
		if !exists {
			continue
		}
		current, err := s.introspector.InspectTable(ctx, table.Name)
		if err != nil {
			return MigrationPreview{}, fmt.Errorf("inspect table %q: %w", table.Name, err)
		}
		existingSchemas[table.Name] = &current
	}

	plan, err := s.planner.PlanTables(tables, existingSchemas)
	if err != nil {
		return MigrationPreview{}, fmt.Errorf("plan schema migration: %w", err)
	}
	var existing *schema.TableSchema
	if current := existingSchemas[desired.Table.Name]; current != nil {
		copy := *current
		existing = &copy
	}

	id, err := newMigrationID()
	if err != nil {
		return MigrationPreview{}, fmt.Errorf("generate migration ID: %w", err)
	}

	preview := MigrationPreview{
		ID:             id,
		DocType:        desired.DocType,
		DesiredSchema:  desired,
		ExistingSchema: existing,
		Plan:           plan,
	}

	record := MigrationRecord{
		ID:        preview.ID,
		Scope:     MigrationScopeDocType,
		DocType:   preview.DocType,
		Table:     preview.Plan.Table,
		Status:    MigrationStatusPreview,
		Plan:      preview.Plan,
		CreatedAt: time.Now(),
	}

	if len(plan.Operations) > 0 {
		if err := s.repository.Save(ctx, record); err != nil {
			return MigrationPreview{}, fmt.Errorf("save migration preview: %w", err)
		}
	}

	return preview, nil
}

// Execute validates approval, loads the persisted plan, executes it,
// and persists the final execution status.
func (s *Service) Execute(
	ctx context.Context,
	preview MigrationPreview,
	approval MigrationApproval,
) error {
	if s == nil {
		return errors.New("migration service is nil")
	}
	if s.executor == nil {
		return errors.New("migration service: executor is nil")
	}
	if s.repository == nil {
		return errors.New("migration service: repository is nil")
	}
	if preview.ID == "" {
		return errors.New("migration preview has no ID")
	}

	// Validate the supplied preview before accessing persistence.
	if err := ValidateApproval(preview, approval); err != nil {
		return err
	}

	record, err := s.repository.Get(ctx, preview.ID)
	if err != nil {
		return fmt.Errorf("load migration %q: %w", preview.ID, err)
	}

	// Ensure the supplied preview matches the persisted record.
	if record.ID != preview.ID ||
		record.DocType != preview.DocType ||
		record.Table != preview.Plan.Table {
		return errors.New("migration preview does not match its saved record")
	}

	same, err := samePlan(record.Plan, preview.Plan)
	if err != nil {
		return err
	}
	if !same {
		return errors.New("migration preview does not match its saved record")
	}

	// Validate approval against the persisted plan.
	savedPreview := preview
	savedPreview.Plan = record.Plan

	if err := ValidateApproval(savedPreview, approval); err != nil {
		return err
	}

	if record.Table != record.Plan.Table ||
		record.DocType != record.Plan.DocType {
		return errors.New("saved migration record does not match its plan")
	}

	if record.Status != MigrationStatusPreview &&
		record.Status != MigrationStatusApproved {
		return fmt.Errorf(
			"migration %q cannot execute from status %q",
			record.ID,
			record.Status,
		)
	}

	now := time.Now()
	record.Status = MigrationStatusApproved
	record.ApprovedAt = &now
	record.Error = ""

	if err := s.repository.Update(ctx, record); err != nil {
		return fmt.Errorf("record migration approval: %w", err)
	}

	// Execute only the plan loaded from persistence.
	if err := s.executor.Execute(
		ctx,
		record.Plan,
		approval.Approved,
		approval.AllowBreaking,
	); err != nil {
		record.Status = MigrationStatusFailed
		record.Error = err.Error()

		if updateErr := s.repository.Update(ctx, record); updateErr != nil {
			return fmt.Errorf(
				"execute migration: %v; additionally, record failure: %w",
				err,
				updateErr,
			)
		}

		return fmt.Errorf("execute migration %q: %w", record.ID, err)
	}

	executedAt := time.Now()
	record.Status = MigrationStatusExecuted
	record.ExecutedAt = &executedAt
	record.Error = ""

	if err := s.repository.Update(ctx, record); err != nil {
		return fmt.Errorf(
			"migration %q executed, but saving its final status failed: %w",
			record.ID,
			err,
		)
	}

	return nil
}

// Get retrieves a migration by ID.
func (s *Service) Get(ctx context.Context, id string) (MigrationRecord, error) {
	if s == nil || s.repository == nil {
		return MigrationRecord{}, errors.New("migration service: repository is required")
	}

	return s.repository.Get(ctx, id)
}

// ListByDocType retrieves migration history for a DocType.
func (s *Service) ListByDocType(
	ctx context.Context,
	docType string,
) ([]MigrationRecord, error) {
	if s == nil || s.repository == nil {
		return nil, errors.New("migration service: repository is required")
	}

	return s.repository.ListByDocType(ctx, docType)
}

// samePlan compares two migration plans using their JSON representations.
func samePlan(a, b schema.MigrationPlan) (bool, error) {
	left, err := json.Marshal(a)
	if err != nil {
		return false, fmt.Errorf("encode saved migration plan: %w", err)
	}

	right, err := json.Marshal(b)
	if err != nil {
		return false, fmt.Errorf("encode preview migration plan: %w", err)
	}

	return bytes.Equal(left, right), nil
}

// newMigrationID generates a unique migration identifier.
func newMigrationID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}
