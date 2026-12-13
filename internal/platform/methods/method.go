package methods

import "context"

// Call represents the input passed to a registered method.
type Call struct {
	Resource string
	Method   string
	Roles    []string
	Document string
	Values   map[string]any
}

// Handler executes a registered application method.
type Handler func(
	ctx context.Context,
	call Call,
) (any, error)

// Method represents a registered application method.
type Method struct {
	Name        string
	Resource    string
	Description string
	Action      string
	Handler     Handler
}
