package documents

import (
	"errors"
	"time"
)

// DocStatus represents the lifecycle status of a document.
type DocStatus int

const (
	DocStatusDraft     = 0
	DocStatusSubmitted = 51
	DocStatusCancelled = 98
)

// Submit marks a saved draft document as submitted.
func (d *Document) Submit() error {
	if d == nil {
		return errors.New("document is required")
	}

	if d.Name == "" {
		return errors.New("document must be saved before submission")
	}

	if d.DocStatus != int(DocStatusDraft) {
		return errors.New("only draft documents can be submitted")
	}

	d.DocStatus = int(DocStatusSubmitted)
	d.UpdatedAt = time.Now()

	return nil
}

// Cancel marks a submitted document as cancelled.
func (d *Document) Cancel() error {
	if d == nil {
		return errors.New("document is required")
	}

	if d.Name == "" {
		return errors.New("document must be saved before cancellation")
	}

	if d.DocStatus != int(DocStatusSubmitted) {
		return errors.New("only submitted documents can be cancelled")
	}

	d.DocStatus = int(DocStatusCancelled)
	d.UpdatedAt = time.Now()

	return nil
}

// IsDraft reports whether the document is in draft state.
func (d Document) IsDraft() bool {
	return d.DocStatus == int(DocStatusDraft)
}

// IsSubmitted reports whether the document is submitted.
func (d Document) IsSubmitted() bool {
	return d.DocStatus == int(DocStatusSubmitted)
}

// IsCancelled reports whether the document is cancelled.
func (d Document) IsCancelled() bool {
	return d.DocStatus == int(DocStatusCancelled)
}
