package runtime

import (
	"context"
	"strings"
)

// Request represents an operation requested against a registered resource.
type Request struct {
	Resource string
	Method   string
	Role     string
	Roles    []string
	Document string
	Values   map[string]any
}

// QualifiedMethod returns the canonical method name for a resource operation.
// Resource and operation are trimmed so transports construct identical registry keys.
func QualifiedMethod(resource, operation string) string {
	resource = strings.TrimSpace(resource)
	operation = strings.TrimSpace(operation)
	if resource == "" || operation == "" {
		return ""
	}
	return resource + "." + operation
}

// Context returns the request context used by runtime operations.
type Context struct {
	Context context.Context
}
