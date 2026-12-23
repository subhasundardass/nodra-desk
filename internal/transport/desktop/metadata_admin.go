package desktop

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/platform/metadata"
)

type DocTypeValidationResult struct {
	Valid      bool               `json:"valid"`
	Definition metadata.Definition `json:"definition"`
}

func (s *Service) ValidateDocType(ctx context.Context, token string, definition metadata.Definition) (DocTypeValidationResult, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return DocTypeValidationResult{}, err
	}
	if s.metadata == nil {
		return DocTypeValidationResult{}, errors.New("metadata service is required")
	}
	validated, err := s.metadata.Validate(definition)
	if err != nil {
		return DocTypeValidationResult{}, err
	}
	return DocTypeValidationResult{Valid: true, Definition: validated}, nil
}

func (s *Service) PlanDocTypeMigration(ctx context.Context, token, name string, definition metadata.Definition) (metadata.MigrationPlan, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return metadata.MigrationPlan{}, err
	}
	if definition.Name != name {
		return metadata.MigrationPlan{}, errors.New("path name must match definition name")
	}
	if s.metadata == nil {
		return metadata.MigrationPlan{}, errors.New("metadata service is required")
	}
	return s.metadata.Plan(ctx, definition)
}
