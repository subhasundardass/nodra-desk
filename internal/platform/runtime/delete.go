package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Delete removes a draft document after checking delete permission.
func (r *Runtime) Delete(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil { return errors.New("runtime document service is required") }
	if strings.TrimSpace(request.Document) == "" { return errors.New("document name is required") }
	if err := r.Validate(request, "delete"); err != nil { return err }
	documentName := strings.TrimSpace(request.Document)
	document, err := r.documents.Get(ctx, request.Resource, documentName)
	if err != nil { return err }
	if !document.IsDraft() { return ErrDocumentNotDeletable }
	if r.hooks != nil {
		if err := r.hooks.Run("before_delete", &document); err != nil { return fmt.Errorf("before_delete hook: %w", err) }
	}
	if err := r.documents.DeleteDraft(ctx, request.Resource, documentName, document.Revision); err != nil { return err }
	if r.hooks != nil {
		if err := r.hooks.Run("after_delete", &document); err != nil { return err }
	}
	return nil
}
