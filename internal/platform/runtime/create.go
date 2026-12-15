package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// Create validates, authorizes, and persists a new document.
func (r *Runtime) Create(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	if err := r.Validate(request, "create"); err != nil {
		return err
	}

	document := documents.NewDocument(request.Resource, request.Values)
	document.Name = strings.TrimSpace(request.Document)
	if document.Name == "" {
		published, err := r.metadata.GetPublished(request.Resource)
		if err != nil { return err }
		if published.Definition.NamingRule != "series" {
			return errors.New("document name is required when no series naming rule is configured")
		}
		document.Name, err = r.documents.NextName(ctx, request.Resource)
		if err != nil { return err }
	}

	// Validate caller-supplied values, including read-only restrictions.
	if err := r.validateDocument(ctx, document, request.Values, requestRoles(request)); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_create", &document); err != nil {
			return fmt.Errorf("before_create hook: %w", err)
		}
	}

	// Revalidate the final document after trusted hook modifications.
	if err := r.validateDocument(ctx, document, nil, requestRoles(request)); err != nil {
		return err
	}

	if err := r.documents.Create(ctx, document); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_create", &document); err != nil {
			return fmt.Errorf("after_create hook: %w", err)
		}
	}

	return nil
}
