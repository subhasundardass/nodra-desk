package documents

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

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

func (s *Service) SearchLinkOptionsPhysical(ctx context.Context, definition metadata.Definition, search string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, ErrNotConfigured
	}
	return s.repo.SearchLinkOptionsPhysical(ctx, definition, search, limit)
}
