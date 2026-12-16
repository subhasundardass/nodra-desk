package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Delete removes a document after checking delete permission.
func (r *Runtime) Delete(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	if strings.TrimSpace(request.Document) == "" {
		return errors.New("document name is required")
	}

	
	publishedDefinition, err := r.physicalDefinition(request.Resource)
	if err != nil { return err }

if err := r.Validate(request, "delete"); err != nil {
		return err
	}

	documentName := strings.TrimSpace(request.Document)

	document, err := r.getPhysicalDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_delete", &document); err != nil {
			return fmt.Errorf("before_delete hook: %w", err)
		}
	}

	if hasTableFields(publishedDefinition) {
		if err := r.documents.Delete(ctx, request.Resource, documentName); err != nil {
			return err
		}
	} else if err := r.documents.DeletePhysical(ctx, publishedDefinition, documentName); err != nil {
		return err
	}

	// The deleted document is passed to after_delete hooks.
	if r.hooks != nil {
		if err := r.hooks.Run("after_delete", &document); err != nil {
			return err
		}
	}

	return nil
}
