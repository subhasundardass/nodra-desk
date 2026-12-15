package runtime

import "errors"

var (
	ErrPermissionDenied      = errors.New("permission denied")
	ErrResourceNotRegistered = errors.New("resource is not registered")
	ErrMethodNotRegistered   = errors.New("method is not registered")
	ErrInvalidRequest        = errors.New("invalid runtime request")
	ErrValidation            = errors.New("document validation failed")
	ErrInfrastructure        = errors.New("infrastructure operation failed")
	ErrDocumentNotEditable   = errors.New("only draft documents can be edited")
	ErrDocumentNotDeletable  = errors.New("only draft documents can be deleted")
)
