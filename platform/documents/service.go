package documents

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/platform/metadata"
)

// Service coordinates metadata-backed physical document operations.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

var ErrNotConfigured = errors.New("physical document service is not configured")

func (s *Service) CreatePhysical(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.CreatePhysical(ctx, definition, document)
}

func (s *Service) GetPhysical(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	if s == nil || s.repo == nil {
		return Document{}, ErrNotConfigured
	}
	return s.repo.GetPhysical(ctx, definition, name)
}

func (s *Service) UpdatePhysical(ctx context.Context, definition metadata.Definition, document Document) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.UpdatePhysical(ctx, definition, document)
}

func (s *Service) DeletePhysical(ctx context.Context, definition metadata.Definition, name string) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	return s.repo.DeletePhysical(ctx, definition, name)
}

func (s *Service) ListPhysical(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, ErrNotConfigured
	}
	return s.repo.ListPhysical(ctx, definition, options)
}

func (s *Service) SearchLinkOptionsPhysical(ctx context.Context, definition metadata.Definition, search string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, ErrNotConfigured
	}
	return s.repo.SearchLinkOptionsPhysical(ctx, definition, search, limit)
}

// Definition-based methods always use the physical table generated from metadata.
func (s *Service) CreateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	return s.CreatePhysical(ctx, definition, doc)
}

func (s *Service) GetForDefinition(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	return s.GetPhysical(ctx, definition, name)
}

func (s *Service) UpdateForDefinition(ctx context.Context, definition metadata.Definition, doc Document) error {
	return s.UpdatePhysical(ctx, definition, doc)
}

func (s *Service) DeleteForDefinition(ctx context.Context, definition metadata.Definition, name string) error {
	return s.DeletePhysical(ctx, definition, name)
}

func (s *Service) ListForDefinition(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	return s.ListPhysical(ctx, definition, options)
}

func (s *Service) SearchLinkOptionsForDefinition(ctx context.Context, definition metadata.Definition, query string, limit int) ([]LinkOption, error) {
	return s.SearchLinkOptionsPhysical(ctx, definition, query, limit)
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
	return s.repo.CreateWithNameSeries(ctx, definition, doc)
}

// MigrateNameSeries ensures the framework-owned sequence table exists.
func (s *Service) MigrateNameSeries(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return ErrNotConfigured
	}
	return s.repo.MigrateNameSeries(ctx)
}
