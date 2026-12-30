package documents

import (
	"context"
	"database/sql"
	"errors"

	"github.com/incurl/nodra-desk/platform/metadata"
)

// Service coordinates metadata-backed physical document operations.
type ChildDefinitionResolver interface {
	GetPublished(name string) (metadata.VersionedDefinition, error)
}

type Service struct {
	repo *Repository
	childDefinitions ChildDefinitionResolver
}

func NewService(repo *Repository, resolver ...ChildDefinitionResolver) *Service {
	service := &Service{repo: repo}
	if len(resolver) > 0 { service.childDefinitions = resolver[0] }
	return service
}

func (s *Service) resolveChildDefinitions(definition metadata.Definition) (map[string]metadata.Definition, error) {
	result := make(map[string]metadata.Definition)
	for _, field := range definition.Fields {
		if field.Fieldtype != "Table" { continue }
		name, _ := field.Options.(string)
		if s.childDefinitions == nil { return nil, errors.New("child DocType resolver is not configured") }
		published, err := s.childDefinitions.GetPublished(name)
		if err != nil { return nil, err }
		if !published.Definition.IsChild { return nil, errors.New("Table field target is not a child DocType") }
		result[name] = published.Definition
	}
	return result, nil
}

var ErrNotConfigured = errors.New("physical document service is not configured")

func (s *Service) Create(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil { return err }
	return s.repo.Create(ctx, definition, document, children)
}

func (s *Service) Get(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	if s == nil || s.repo == nil {
		return Document{}, ErrNotConfigured
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil { return Document{}, err }
	return s.repo.Get(ctx, definition, name, children)
}

func (s *Service) Update(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil { return err }
	return s.repo.Update(ctx, definition, document, children)
}

func (s *Service) Delete(ctx context.Context, definition metadata.Definition, name string) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil { return err }
	return s.repo.Delete(ctx, definition, name, children)
}

func (s *Service) List(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, ErrNotConfigured
	}
	return s.repo.List(ctx, definition, options)
}

func (s *Service) SearchLinkOptions(ctx context.Context, definition metadata.Definition, search string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, ErrNotConfigured
	}
	return s.repo.SearchLinkOptions(ctx, definition, search, limit)
}

// Definition-based methods always use the physical table generated from metadata.
func (s *Service) CreateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	return s.Create(ctx, definition, doc)
}

func (s *Service) GetForDefinition(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	return s.Get(ctx, definition, name)
}

func (s *Service) UpdateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	return s.Update(ctx, definition, doc)
}

func (s *Service) DeleteForDefinition(ctx context.Context, definition metadata.Definition, name string) error {
	return s.Delete(ctx, definition, name)
}

func (s *Service) ListForDefinition(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	return s.List(ctx, definition, options)
}

func (s *Service) SearchLinkOptionsForDefinition(ctx context.Context, definition metadata.Definition, query string, limit int) ([]LinkOption, error) {
	return s.SearchLinkOptions(ctx, definition, query, limit)
}

// CreateWithNameSeries allocates a DocType series number and persists the
// document atomically. Non-series DocTypes use normal physical creation.
func (s *Service) CreateWithNameSeries(ctx context.Context, definition metadata.Definition, doc Document) (string, error) {
	if definition.IsSingle || definition.NamingRule != "series" {
		if err := s.CreateForDefinition(ctx, definition, doc); err != nil {
			return "", err
		}
		return doc.Name, nil
	}
	if s == nil || s.repo == nil {
		return "", ErrNotConfigured
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil { return "", err }
	return s.repo.CreateWithNameSeries(ctx, definition, doc, children)
}

// MigrateNameSeries ensures the framework-owned sequence table exists.
func (s *Service) MigrateNameSeries(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	return s.repo.MigrateNameSeries(ctx)
}


// UpdateForDefinitionWithTransaction persists a document and invokes callback
// with the active SQL transaction before the document update is written.
func (s *Service) UpdateForDefinitionWithTransaction(
	ctx context.Context,
	definition metadata.Definition,
	doc Document,
	beforePersist func(*sql.Tx) error,
) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(doc); err != nil {
		return err
	}
	children, err := s.resolveChildDefinitions(definition)
	if err != nil {
		return err
	}
	return s.repo.UpdateWithTransaction(ctx, definition, doc, beforePersist, children)
}
