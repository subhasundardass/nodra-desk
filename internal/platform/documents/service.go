package documents

import (
	"context"
	"errors"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
)

// Service handles document operations.
type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Create creates a new document.
func (s *Service) Create(ctx context.Context, document Document) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	return s.repo.Create(ctx, document)
}

// Get retrieves a document by DocType and name.
func (s *Service) Get(ctx context.Context, docType, name string) (Document, error) {
	if s == nil || s.repo == nil {
		return Document{}, errors.New("document repository is required")
	}
	if docType == "" || name == "" {
		return Document{}, errors.New("doctype and document name are required")
	}
	return s.repo.Get(ctx, docType, name)
}

// Submit submits an existing document and persists its new status.
func (s *Service) Submit(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}
	if err := document.Submit(); err != nil {
		return err
	}
	return s.repo.Update(ctx, document)
}

// Cancel cancels an existing document and persists its new status.
func (s *Service) Cancel(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}
	if err := document.Cancel(); err != nil {
		return err
	}
	return s.repo.Update(ctx, document)
}

// Update saves changes to an existing document.
func (s *Service) Update(ctx context.Context, document Document) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	if document.Name == "" {
		return errors.New("document name is required for update")
	}
	return s.repo.Update(ctx, document)
}

// Delete removes a document.
func (s *Service) Delete(ctx context.Context, docType, name string) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if docType == "" || name == "" {
		return errors.New("doctype and document name are required")
	}
	return s.repo.Delete(ctx, docType, name)
}

// ListPhysical returns records from the physical table generated for the
// published DocType definition.
func (s *Service) ListPhysical(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, errors.New("document repository is required")
	}
	return s.repo.ListPhysical(ctx, definition, options)
}

// SearchLinkOptions searches documents for a Link field.
func (s *Service) SearchLinkOptions(ctx context.Context, docType, query string, searchFields []string, titleField string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("document repository is required")
	}
	return s.repo.SearchLinkOptions(ctx, docType, query, searchFields, titleField, limit)
}

func (s *Service) ListGeneric(ctx context.Context, docType string, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, errors.New("document repository is required")
	}
	return s.repo.ListGeneric(ctx, docType, options)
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

func (s *Service) SearchLinkOptionsPhysical(ctx context.Context, definition metadata.Definition, search string, limit int) ([]LinkOption, error) {
	if s == nil || s.repo == nil {
		return nil, ErrNotConfigured
	}
	return s.repo.SearchLinkOptionsPhysical(ctx, definition, search, limit)
}
