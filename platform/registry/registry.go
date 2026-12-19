package registry

import (
	"errors"
	"strings"
	"sync"
)

// Resource represents a registered application resource.
type Resource struct {
	Name        string
	Description string
	Methods     []string
}

// Registry stores registered application resources.
type Registry struct {
	mu        sync.RWMutex
	resources map[string]Resource
}

// NewRegistry creates an empty resource registry.
func NewRegistry() *Registry {
	return &Registry{
		resources: make(map[string]Resource),
	}
}

// Register adds a resource to the registry.
func (r *Registry) Register(resource Resource) error {
	if r == nil {
		return errors.New("resource registry is required")
	}
	resource.Name = strings.TrimSpace(resource.Name)
	if resource.Name == "" {
		return errors.New("resource name is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.resources[resource.Name]; exists {
		return errors.New("resource is already registered")
	}
	resource.Methods = append([]string(nil), resource.Methods...)
	r.resources[resource.Name] = resource
	return nil
}

// Get retrieves a resource by name.
func (r *Registry) Get(name string) (Resource, bool) {
	if r == nil {
		return Resource{}, false
	}
	name = strings.TrimSpace(name)
	r.mu.RLock()
	defer r.mu.RUnlock()
	resource, exists := r.resources[name]
	if !exists {
		return Resource{}, false
	}
	resource.Methods = append([]string(nil), resource.Methods...)
	return resource, true
}
