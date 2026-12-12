package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Update modifies only the supplied document fields.
func (r *Runtime) Update(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	if strings.TrimSpace(request.Document) == "" {
		return errors.New("document name is required")
	}

	if err := r.Validate(request, "update"); err != nil {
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

	if document.Values == nil {
		document.Values = make(map[string]any)
	}

	for field, value := range request.Values {
		document.Values[field] = value
	}

	if err := r.validateDocument(document, false); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_update", &document); err != nil {
			return fmt.Errorf("before_update hook: %w", err)
		}
	}

	if err := r.validateDocument(document, false); err != nil {
		return err
	}

	if err := r.documents.Update(ctx, document); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_update", &document); err != nil {
			return fmt.Errorf("after_update hook: %w", err)
		}
	}

	return nil
}
