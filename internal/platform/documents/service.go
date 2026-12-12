package documents

import (
	"context"
	"errors"
)

// Service handles document operations.
type Service struct {
	repository Repository
}

// NewService creates a document service.
func NewService(repository Repository) *Service {
	return &Service{
		repository: repository,
	}
}

// Create creates a new document.
func (s *Service) Create(ctx context.Context, document Document) error {
	if s == nil || s.repository == nil {
		return errors.New("document repository is required")
	}

	if err := ValidateDocument(document); err != nil {
		return err
	}

	return s.repository.Create(ctx, document)
}

// Get retrieves a document by DocType and name.
func (s *Service) Get(ctx context.Context, docType, name string) (Document, error) {
	if s == nil || s.repository == nil {
		return Document{}, errors.New("document repository is required")
	}

	if docType == "" || name == "" {
		return Document{}, errors.New("doctype and document name are required")
	}

	return s.repository.Get(ctx, docType, name)
}

// Submit submits an existing document and persists its new status.
func (s *Service) Submit(ctx context.Context, docType, name string) error {
	if s == nil || s.repository == nil {
		return errors.New("document repository is required")
	}

	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}

	if err := document.Submit(); err != nil {
		return err
	}

	return s.repository.Update(ctx, document)
}

// Cancel cancels an existing document and persists its new status.
func (s *Service) Cancel(ctx context.Context, docType, name string) error {
	if s == nil || s.repository == nil {
		return errors.New("document repository is required")
	}

	document, err := s.Get(ctx, docType, name)
	if err != nil {
		return err
	}

	if err := document.Cancel(); err != nil {
		return err
	}

	return s.repository.Update(ctx, document)
}

// Update saves changes to an existing document.
func (s *Service) Update(ctx context.Context, document Document) error {
	if s == nil || s.repository == nil {
		return errors.New("document repository is required")
	}

	if err := ValidateDocument(document); err != nil {
		return err
	}

	if document.Name == "" {
		return errors.New("document name is required for update")
	}

	return s.repository.Update(ctx, document)
}

// Delete removes a document.
func (s *Service) Delete(ctx context.Context, docType, name string) error {
	if s == nil || s.repository == nil {
		return errors.New("document repository is required")
	}

	if docType == "" || name == "" {
		return errors.New("doctype and document name are required")
	}

	return s.repository.Delete(ctx, docType, name)
}
