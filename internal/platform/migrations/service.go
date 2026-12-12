package migrations

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// Service coordinates metadata mapping, database introspection,
// migration planning, persistence, and approved migration execution.
type Service struct {
	mapper       *schema.Mapper
	introspector schema.DatabaseIntrospector
	planner      *schema.Planner
	executor     SchemaExecutor
	repository   Repository
}

// SchemaExecutor defines the contract for executing approved schema plans.
type SchemaExecutor interface {
	Execute(
		ctx context.Context,
		plan schema.MigrationPlan,
		approved bool,
		allowBreaking bool,
	) error
}

// NewService creates a migration service with its database dependencies.
func NewService(
	introspector schema.DatabaseIntrospector,
	executor SchemaExecutor,
	repository Repository,
) *Service {
	return &Service{
		mapper:       schema.NewMapper(),
		introspector: introspector,
		planner:      schema.NewPlanner(),
		executor:     executor,
		repository:   repository,
	}
}

// Preview maps a DocType definition, inspects the current database schema,
// generates a plan, and saves the preview without changing the database.
func (s *Service) Preview(
	ctx context.Context,
	definition metadata.Definition,
) (MigrationPreview, error) {
	if s.mapper == nil {
		return MigrationPreview{}, fmt.Errorf("migration service: mapper is nil")
	}
	if s.introspector == nil {
		return MigrationPreview{}, fmt.Errorf("migration service: introspector is nil")
	}
	if s.planner == nil {
		return MigrationPreview{}, fmt.Errorf("migration service: planner is nil")
	}
	if s.repository == nil {
		return MigrationPreview{}, fmt.Errorf("migration service: repository is nil")
	}

	desired, err := s.mapper.Map(definition)
	if err != nil {
		return MigrationPreview{}, fmt.Errorf("map DocType schema: %w", err)
	}

	exists, err := s.introspector.TableExists(ctx, desired.Table.Name)
	if err != nil {
		return MigrationPreview{}, fmt.Errorf(
			"check table %q: %w",
			desired.Table.Name,
			err,
		)
	}

	var existing *schema.TableSchema

	if exists {
		current, err := s.introspector.InspectTable(ctx, desired.Table.Name)
		if err != nil {
			return MigrationPreview{}, fmt.Errorf(
				"inspect table %q: %w",
				desired.Table.Name,
				err,
			)
		}
		existing = &current
	}

	plan, err := s.planner.Plan(desired.Table, existing)
	if err != nil {
		return MigrationPreview{}, fmt.Errorf("plan schema migration: %w", err)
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
		DocType:   preview.DocType,
		Table:     preview.Plan.Table,
		Status:    MigrationStatusPreview,
		Plan:      preview.Plan,
		CreatedAt: time.Now(),
	}

	if err := s.repository.Save(ctx, record); err != nil {
		return MigrationPreview{}, fmt.Errorf("save migration preview: %w", err)
	}

	return preview, nil
}

// Execute validates approval, loads the saved plan, executes it,
// and persists the final execution status.
func (s *Service) Execute(
	ctx context.Context,
	preview MigrationPreview,
	approval MigrationApproval,
) error {
	if s.executor == nil {
		return fmt.Errorf("migration service: executor is nil")
	}
	if s.repository == nil {
		return fmt.Errorf("migration service: repository is nil")
	}
	if preview.ID == "" {
		return fmt.Errorf("migration preview has no ID")
	}

	// Reject unapproved requests before accessing the repository.
	if err := ValidateApproval(preview, approval); err != nil {
		return err
	}

	record, err := s.repository.Get(ctx, preview.ID)
	if err != nil {
		return fmt.Errorf("load migration %q: %w", preview.ID, err)
	}

	// Ensure the supplied preview matches the persisted migration.
	if record.ID != preview.ID ||
		record.DocType != preview.DocType ||
		record.Table != preview.Plan.Table {
		return fmt.Errorf("migration preview does not match its saved record")
	}

	same, err := samePlan(record.Plan, preview.Plan)
	if err != nil {
		return err
	}
	if !same {
		return fmt.Errorf("migration preview does not match its saved record")
	}

	// Validate approval again using the authoritative saved plan.
	savedPreview := preview
	savedPreview.Plan = record.Plan

	if err := ValidateApproval(savedPreview, approval); err != nil {
		return err
	}

	// Verify the saved record is internally consistent.
	if record.Table != record.Plan.Table ||
		record.DocType != record.Plan.DocType {
		return fmt.Errorf("saved migration record does not match its plan")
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

	// Execute only the plan retrieved from the repository.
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

// newMigrationID generates a unique identifier using the standard library.
func newMigrationID() (string, error) {
	value := make([]byte, 16)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}

	return hex.EncodeToString(value), nil
}
