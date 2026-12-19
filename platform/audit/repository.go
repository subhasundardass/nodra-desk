package audit

import "context"

// Repository defines audit entry persistence operations.
type Repository interface {
	Create(ctx context.Context, entry Entry) error
}
