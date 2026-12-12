package registry

// Resource represents a registered application resource.
type Resource struct {
	Name        string
	Description string
	Methods     []string
}
