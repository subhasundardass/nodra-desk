package metadata

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
)

//go:embed examples/SalesInvoice.json
var exampleFiles embed.FS

// Service handles DocType metadata operations.
type Service struct {
	repo     *Repository
	registry *Registry
}

func NewService(ctx context.Context, repo *Repository) (*Service, error) {
	if repo == nil {
		return nil, errors.New("metadata repository is required")
	}

	seed, err := loadExampleDefinition()
	if err != nil {
		return nil, err
	}

	if _, err := repo.EnsurePublished(ctx, seed); err != nil {
		return nil, fmt.Errorf("seed example DocType: %w", err)
	}

	items, err := repo.ListPublished(ctx)
	if err != nil {
		return nil, fmt.Errorf("load published DocTypes: %w", err)
	}

	snapshot, err := NewSnapshot(items)
	if err != nil {
		return nil, err
	}

	return &Service{
		repo:     repo,
		registry: NewRegistry(snapshot),
	}, nil
}

func loadExampleDefinition() (Definition, error) {
	data, err := exampleFiles.ReadFile("examples/SalesInvoice.json")
	if err != nil {
		return Definition{}, fmt.Errorf("read SalesInvoice example: %w", err)
	}

	var def Definition
	if err := json.Unmarshal(data, &def); err != nil {
		return Definition{}, fmt.Errorf("decode SalesInvoice example: %w", err)
	}

	def = Normalize(def)
	if err := def.Validate(); err != nil {
		return Definition{}, fmt.Errorf("validate SalesInvoice example: %w", err)
	}

	return def, nil
}

// ListPublished returns all published DocTypes from the current snapshot.
func (s *Service) ListPublished() []VersionedDefinition {
	if s == nil || s.registry == nil {
		return nil
	}

	snapshot := s.registry.Snapshot()
	if snapshot == nil {
		return nil
	}

	return snapshot.List()
}

// GetPublished retrieves a published DocType from the current snapshot.
func (s *Service) GetPublished(name string) (VersionedDefinition, error) {
	if s == nil || s.registry == nil {
		return VersionedDefinition{}, errors.New("metadata service is not configured")
	}

	snapshot := s.registry.Snapshot()
	if snapshot == nil {
		return VersionedDefinition{}, ErrNotFound
	}

	item, ok := snapshot.Get(name)
	if !ok {
		return VersionedDefinition{}, ErrNotFound
	}

	return item, nil
}

// Validate normalizes and validates a DocType definition.
func (s *Service) Validate(def Definition) (Definition, error) {
	def = Normalize(def)

	if err := def.Validate(); err != nil {
		return Definition{}, err
	}

	return def, nil
}

// Plan creates a migration plan for a DocType definition.
func (s *Service) Plan(ctx context.Context, def Definition) (MigrationPlan, error) {
	if s == nil || s.repo == nil {
		return MigrationPlan{}, errors.New("metadata repository is required")
	}

	def, err := s.Validate(def)
	if err != nil {
		return MigrationPlan{}, err
	}

	current, err := s.repo.GetPublished(ctx, def.Name)
	if errors.Is(err, ErrNotFound) {
		return Plan(nil, def)
	}
	if err != nil {
		return MigrationPlan{}, err
	}

	return Plan(&current, def)
}

// ToJSONMap converts a Definition into a JSON-compatible map.
func ToJSONMap(def Definition) (map[string]any, error) {
	body, err := json.Marshal(Normalize(def))
	if err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// FromJSONMap converts a JSON-compatible map into a Definition.
func FromJSONMap(value map[string]any) (Definition, error) {
	body, err := json.Marshal(value)
	if err != nil {
		return Definition{}, err
	}

	var def Definition
	if err := json.Unmarshal(body, &def); err != nil {
		return Definition{}, err
	}

	return Normalize(def), nil
}
