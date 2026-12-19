package audit

import (
	"context"
	"errors"
	"strings"
)

// Service handles audit entry creation.
type Service struct {
	repository Repository
}

// NewService creates an audit service.
func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// Record validates and stores an audit entry.
func (s *Service) Record(ctx context.Context, entry Entry) error {
	if s == nil || s.repository == nil {
		return errors.New("audit repository is required")
	}

	if strings.TrimSpace(entry.Actor) == "" {
		return errors.New("audit actor is required")
	}

	if strings.TrimSpace(entry.Action) == "" {
		return errors.New("audit action is required")
	}

	if strings.TrimSpace(entry.Resource) == "" {
		return errors.New("audit resource is required")
	}

	return s.repository.Create(ctx, entry)
}
