package runtime

import (
	"context"

	"github.com/incurl/nodra-desk/internal/platform/documents"
)

// Request represents an operation requested against a registered resource.
type Request struct {
	Resource         string
	Method           string
	Role             string
	Roles            []string
	Document         string
	Values           map[string]any
	ExpectedRevision int
	ListOptions      documents.ListOptions
}

// Context returns the request context used by runtime operations.
type Context struct { Context context.Context }
