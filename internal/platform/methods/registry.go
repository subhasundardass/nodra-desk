package methods

import (
	"errors"
	"strings"
	"sync"
)

// Registry stores registered application methods.
type Registry struct {
	mu      sync.RWMutex
	methods map[string]Method
}

// NewRegistry creates an empty method registry.
func NewRegistry() *Registry {
	return &Registry{
		methods: make(map[string]Method),
	}
}

// Register adds a method to the registry.
func (r *Registry) Register(method Method) error {
	if r == nil {
		return errors.New("method registry is required")
	}

	if strings.TrimSpace(method.Name) == "" {
		return errors.New("method name is required")
	}

	if method.Resource == "" {
		return errors.New("method resource is required")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.methods[method.Name]; exists {
		return errors.New("method is already registered")
	}

	r.methods[method.Name] = method
	return nil
}

// Get retrieves a registered method by name.
func (r *Registry) Get(name string) (Method, bool) {
	if r == nil {
		return Method{}, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	method, exists := r.methods[name]
	return method, exists
}
