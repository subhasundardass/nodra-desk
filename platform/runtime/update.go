package runtime

import (
	"context"
	"errors"
	"fmt"
)

// Update modifies only the supplied document fields.
func (r *Runtime) Update(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	publishedDefinition, documentName, err := r.resolveExistingDocumentName(request.Resource, request.Document)
	if err != nil {
		return err
	}

	if err := r.Validate(request, "update"); err != nil {
		return err
	}

	document, err := r.getDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	if document.Values == nil {
		document.Values = make(map[string]any)
	}

	// Merge only the fields supplied by the caller.
	for field, value := range request.Values {
		document.Values[field] = value
	}

	// Validate submitted fields, including read-only restrictions.
	if err := r.validateDocument(ctx, document, request.Values); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_update", &document); err != nil {
			return fmt.Errorf("before_update hook: %w", err)
		}
	}

	// Revalidate the final document after trusted hook modifications.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return err
	}

	if err := r.documents.UpdateForDefinition(ctx, publishedDefinition, document); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_update", &document); err != nil {
			return postCommitHookError("after_update", publishedDefinition.Name, document.Name, err)
		}
	}

	return nil
}
