package runtime

import (
	"context"
	"errors"
	"fmt"

	"github.com/incurl/nodra-desk/platform/documents"
	"github.com/incurl/nodra-desk/platform/metadata"
)

// Create validates, authorizes, and persists a new document.
func (r *Runtime) Create(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	publishedDefinition, documentName, err := r.resolveDocumentName(request.Resource, request.Document)
	if err != nil {
		return err
	}

	if err := r.Validate(request, "create"); err != nil {
		return err
	}

	document := documents.NewDocument(request.Resource, request.Values)
	document.Name = documentName
	if document.Values == nil {
		document.Values = make(map[string]any)
	}
	for _, field := range publishedDefinition.Fields {
		if _, exists := document.Values[field.Fieldname]; !exists && field.Default != nil {
			document.Values[field.Fieldname] = metadata.CloneFieldDefault(field.Default)
		}
	}

	// Validate caller-supplied values, including read-only restrictions.
	if err := r.validateDocument(ctx, document, request.Values); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_create", &document); err != nil {
			return fmt.Errorf("before_create hook: %w", err)
		}
	}

	// Revalidate the final document after trusted hook modifications.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return err
	}

	if err := r.documents.CreateForDefinition(ctx, publishedDefinition, document); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_create", &document); err != nil {
			return postCommitHookError("after_create", publishedDefinition.Name, document.Name, err)
		}
	}

	return nil
}
