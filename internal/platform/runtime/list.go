package runtime

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// List returns a permission-checked page of documents for a registered DocType.
func (r *Runtime) List(ctx context.Context, request Request) ([]documents.Document, int, error) {
	if r == nil || r.documents == nil {
		return nil, 0, errors.New("runtime document service is required")
	}
	if err := r.Validate(request, "read"); err != nil {
		return nil, 0, err
	}
	return r.documents.List(ctx, request.Resource, request.ListOptions)
}
