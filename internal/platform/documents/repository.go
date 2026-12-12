package documents

import "context"

// Repository defines document persistence operations.
type Repository interface {
	Create(ctx context.Context, document Document) error
	Get(ctx context.Context, docType, name string) (Document, error)
	Update(ctx context.Context, document Document) error
	Delete(ctx context.Context, docType, name string) error
}
