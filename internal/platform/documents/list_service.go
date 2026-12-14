package documents

import (
	"context"
	"errors"
)

func (s *Service) List(ctx context.Context, docType string, options ListOptions) (ListResult, error) {
	if s == nil || s.repo == nil {
		return ListResult{}, errors.New("document repository is required")
	}
	return s.repo.List(ctx, docType, options)
}
