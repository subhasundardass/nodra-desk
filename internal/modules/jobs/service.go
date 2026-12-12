package jobs

import (
	"context"
	"errors"
	"time"
)

var ErrNotFound = errors.New("job not found")

type DTO struct {
	ID        int            `json:"id"`
	Name      string         `json:"name"`
	Status    string         `json:"status"`
	Input     map[string]any `json:"input"`
	Result    map[string]any `json:"result,omitempty"`
	Error     string         `json:"error,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo: repo} }
func (s *Service) List(ctx context.Context, limit, offset int) ([]DTO, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.List(ctx, limit, offset)
}
func (s *Service) Get(ctx context.Context, id int) (DTO, error) { return s.repo.Get(ctx, id) }
func (s *Service) Create(ctx context.Context, name string, input map[string]any) (DTO, error) {
	if name == "" {
		return DTO{}, errors.New("job name is required")
	}
	if input == nil {
		input = map[string]any{}
	}
	return s.repo.Create(ctx, name, input)
}
func (s *Service) Cancel(ctx context.Context, id int) error { return s.repo.Cancel(ctx, id) }
