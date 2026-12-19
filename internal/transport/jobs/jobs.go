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

type Service interface {
	List(context.Context, int, int) ([]DTO, error)
	Get(context.Context, int) (DTO, error)
	Create(context.Context, string, map[string]any) (DTO, error)
	Cancel(context.Context, int) error
}
