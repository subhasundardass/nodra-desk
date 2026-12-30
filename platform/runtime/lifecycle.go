package runtime

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Submit submits a document after checking permission, metadata, and hooks.
func (r *Runtime) Submit(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	publishedDefinition, documentName, err := r.resolveExistingDocumentName(request.Resource, request.Document)
	if err != nil {
		return err
	}

	if err := r.Validate(request, "submit"); err != nil {
		return err
	}

	document, err := r.getDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	// Validate the document before running lifecycle hooks.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_submit", &document); err != nil {
			return fmt.Errorf("before_submit hook: %w", err)
		}
	}

	// Validate any changes made by the trusted hook.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return err
	}

	// Change the status on the same document modified by the hook.
	if err := document.Submit(); err != nil {
		return err
	}

	// Persist both hook changes and the new document status.
	if err := r.documents.UpdateForDefinitionWithTransaction(ctx, publishedDefinition, document, func(tx *sql.Tx) error {
		if r.hooks == nil {
			return nil
		}
		return r.hooks.RunTransactional(ctx, tx, "before_submit", &document)
	}); err != nil {
		return err
	}

	document, err = r.getDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_submit", &document); err != nil {
			return postCommitHookError("after_submit", publishedDefinition.Name, documentName, err)
		}
	}

	return nil
}

// Cancel cancels a submitted document after checking permission and running hooks.
func (r *Runtime) Cancel(ctx context.Context, request Request) error {
	if r == nil || r.documents == nil {
		return errors.New("runtime document service is required")
	}

	publishedDefinition, documentName, err := r.resolveExistingDocumentName(request.Resource, request.Document)
	if err != nil {
		return err
	}

	if err := r.Validate(request, "cancel"); err != nil {
		return err
	}

	document, err := r.getDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("before_cancel", &document); err != nil {
			return fmt.Errorf("before_cancel hook: %w", err)
		}
	}

	// Validate any changes made by the trusted hook.
	if err := r.validateDocument(ctx, document, nil); err != nil {
		return err
	}

	// Change the status on the same document modified by the hook.
	if err := document.Cancel(); err != nil {
		return err
	}

	// Persist both hook changes and the new document status.
	if err := r.documents.UpdateForDefinitionWithTransaction(ctx, publishedDefinition, document, func(tx *sql.Tx) error {
		if r.hooks == nil {
			return nil
		}
		return r.hooks.RunTransactional(ctx, tx, "before_cancel", &document)
	}); err != nil {
		return err
	}

	document, err = r.getDocument(ctx, request.Resource, documentName)
	if err != nil {
		return err
	}

	if r.hooks != nil {
		if err := r.hooks.Run("after_cancel", &document); err != nil {
			return postCommitHookError("after_cancel", publishedDefinition.Name, documentName, err)
		}
	}

	return nil
}
