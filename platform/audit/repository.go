package audit

import (
	"context"
	"time"
)

// Repository defines audit entry persistence operations.
type Repository interface {
	Create(ctx context.Context, entry Entry) error
}

type Filter struct {
	Actor string
	Action string
	Resource string
	Document string
	From time.Time
	To time.Time
	Limit int
	Offset int
}

type QueryRepository interface {
	List(ctx context.Context, filter Filter) ([]Entry, int, error)
}
