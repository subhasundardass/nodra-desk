package jobs

import "context"

type Repository interface {
	List(context.Context, int, int) ([]DTO, error)
	Get(context.Context, int) (DTO, error)
	Create(context.Context, string, map[string]any) (DTO, error)
	Cancel(context.Context, int) error
}
