package runtime

import (
	"context"
	"errors"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// Get retrieves a document after checking read permission.
func (r *Runtime) Get(
	ctx context.Context,
	request Request,
) (documents.Document, error) {
	if r == nil || r.documents == nil {
		return documents.Document{}, errors.New("runtime document service is required")
	}

	if strings.TrimSpace(request.Document) == "" {
		return documents.Document{}, errors.New("document name is required")
	}

	if err := r.Validate(request, "read"); err != nil {
		return documents.Document{}, err
	}

	return r.documents.Get(ctx, request.Resource, request.Document)
}
