package documents

import (
	"context"
	"errors"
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

// NextName allocates the next identifier for a DocType naming series.
func (s *Service) NextName(ctx context.Context, docType string) (string, error) {
	if s == nil || s.repo == nil {
		return "", errors.New("document repository is required")
	}
	return s.repo.NextName(ctx, docType)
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

// List returns a bounded page of documents and the total number of matches.
func (s *Service) List(ctx context.Context, docType string, options ListOptions) ([]Document, int, error) {
	if s == nil || s.repo == nil {
		return nil, 0, errors.New("document repository is required")
	}
	return s.repo.List(ctx, docType, options)
}

// Submit submits an existing document using its loaded revision as a compare-and-swap
// precondition. A concurrent update or lifecycle operation therefore cannot be lost.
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

// Cancel cancels an existing document using its loaded revision as a compare-and-swap
// precondition. A concurrent update or lifecycle operation therefore cannot be lost.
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

// Update saves field values without allowing callers to alter framework-managed
// ownership, creation time, or lifecycle status. The repository still enforces
// revision compare-and-swap so stale writes return ErrConflict.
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

	current, err := s.repo.Get(ctx, document.DocType, document.Name)
	if err != nil {
		return err
	}
	// These values are authoritative in storage, not in the update payload.
	document.Owner = current.Owner
	document.CreatedAt = current.CreatedAt
	document.DocStatus = current.DocStatus
	return s.repo.Update(ctx, document)
}

// UpdateLifecycle persists a trusted lifecycle or workflow operation. It protects
// storage-owned identity fields while allowing the caller to change DocStatus.
// The repository's revision compare-and-swap rejects stale lifecycle writes.
func (s *Service) UpdateLifecycle(ctx context.Context, document Document) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	if err := ValidateDocument(document); err != nil {
		return err
	}
	if document.Name == "" {
		return errors.New("document name is required for lifecycle update")
	}
	current, err := s.repo.Get(ctx, document.DocType, document.Name)
	if err != nil {
		return err
	}
	document.Owner = current.Owner
	document.CreatedAt = current.CreatedAt
	return s.repo.Update(ctx, document)
}

// DeleteDraft removes a draft only when its stored revision matches.
func (s *Service) DeleteDraft(ctx context.Context, docType, name string, revision int) error {
	if s == nil || s.repo == nil {
		return errors.New("document repository is required")
	}
	return s.repo.DeleteDraft(ctx, docType, name, revision)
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
