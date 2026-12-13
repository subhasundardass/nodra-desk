package runtime

import "context"

// Request represents an operation requested against a registered resource.
type Request struct {
	Resource string
	Method   string
	Role     string
	Roles    []string
	Document string
	Values   map[string]any
}

// Context returns the request context used by runtime operations.
type Context struct {
	Context context.Context
}
