package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// Delete removes a document after checking delete permission.
func (r *Runtime) Delete(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	if strings.TrimSpace(request.Document) == "" {
		return errors.New("document name is required")
	}

	if err := r.Validate(request, "delete"); err != nil {
		return err
	}

	document, err := r.documents.Get(
		ctx,
		request.Resource,
		request.Document,
	)
	if err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_delete", &document); err != nil {
			return fmt.Errorf("before_delete hook: %w", err)
		}
	}

	if err := r.documents.Delete(
		ctx,
		request.Resource,
		request.Document,
	); err != nil {
		return err
	}

	// The deleted document is passed to after_delete hooks.
	if r.hooks != nil {
		if err := r.hooks.Run("after_delete", &document); err != nil {
			return fmt.Errorf("after_delete hook: %w", err)
		}
	}

	return nil
}

// Keep the documents package referenced for the document lifecycle contract.
var _ documents.Document
