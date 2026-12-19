package runtime

import (
	"errors"
	"fmt"
)

var ErrPostCommitHook = errors.New("post-commit hook failed")

// PostCommitHookError means the database operation succeeded, but an after_*
// hook failed. Callers must not retry the original mutation blindly.
type PostCommitHookError struct {
	Event    string
	DocType  string
	Document string
	Err      error
}

func (e *PostCommitHookError) Error() string {
	return fmt.Sprintf("%s (%s) for %s %s: %v", ErrPostCommitHook, e.Event, e.DocType, e.Document, e.Err)
}

func (e *PostCommitHookError) Unwrap() error { return e.Err }

func (e *PostCommitHookError) Is(target error) bool {
	return target == ErrPostCommitHook
}

func postCommitHookError(event, docType, name string, err error) error {
	if err == nil {
		return nil
	}
	return &PostCommitHookError{Event: event, DocType: docType, Document: name, Err: err}
}
