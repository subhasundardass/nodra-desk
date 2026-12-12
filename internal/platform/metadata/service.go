package metadata

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("DocType not found")

//go:embed examples/SalesInvoice.json
var exampleFiles embed.FS

type Catalog interface {
	EnsurePublished(context.Context, Definition) (VersionedDefinition, error)
	ListPublished(context.Context) ([]VersionedDefinition, error)
	GetPublished(context.Context, string) (VersionedDefinition, error)
}

type Service struct {
	catalog  Catalog
	registry *Registry
}

func NewService(ctx context.Context, catalog Catalog) (*Service, error) {
	if catalog == nil {
		return nil, errors.New("metadata catalog is required")
	}
	seed, err := loadExampleDefinition()
	if err != nil {
		return nil, err
	}
	if _, err := catalog.EnsurePublished(ctx, seed); err != nil {
		return nil, fmt.Errorf("seed example DocType: %w", err)
	}
	items, err := catalog.ListPublished(ctx)
	if err != nil {
		return nil, fmt.Errorf("load published DocTypes: %w", err)
	}
	snapshot, err := NewSnapshot(items)
	if err != nil {
		return nil, err
	}
	return &Service{catalog: catalog, registry: NewRegistry(snapshot)}, nil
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

func (s *Service) ListPublished() []VersionedDefinition { return s.registry.Snapshot().List() }

func (s *Service) GetPublished(name string) (VersionedDefinition, error) {
	item, ok := s.registry.Snapshot().Get(name)
	if !ok {
		return VersionedDefinition{}, ErrNotFound
	}
	return item, nil
}

func (s *Service) Validate(def Definition) (Definition, error) {
	def = Normalize(def)
	if err := def.Validate(); err != nil {
		return Definition{}, err
	}
	return def, nil
}

func (s *Service) Plan(ctx context.Context, def Definition) (MigrationPlan, error) {
	def, err := s.Validate(def)
	if err != nil {
		return MigrationPlan{}, err
	}
	current, err := s.catalog.GetPublished(ctx, def.Name)
	if errors.Is(err, ErrNotFound) {
		return Plan(nil, def)
	}
	if err != nil {
		return MigrationPlan{}, err
	}
	return Plan(&current, def)
}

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
