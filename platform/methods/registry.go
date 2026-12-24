package methods

import (
	"context"
	"errors"
	"strings"
	"sync"
)

// Call represents the input passed to a registered method.
type Call struct {
	SessionToken string
	Resource     string
	Method       string
	Roles        []string
	RolePermissions map[string][]string
	ActorID      int
	Document     string
	Values       map[string]any
}

// Handler executes a registered application method.
type Handler func(ctx context.Context, call Call) (any, error)

// Method represents a registered application method.
type Method struct {
	Public        bool
	Authenticated bool
	RequiredRole  string
	Name          string
	Resource      string
	Description   string
	// Action is the resource permission required by this method (read/create/update/delete/submit/cancel).
	// For authenticated methods, the runtime enforces it after loading trusted session roles.
	Action        string
	Handler       Handler
}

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
	method.Name = strings.TrimSpace(method.Name)
	method.Resource = strings.TrimSpace(method.Resource)
	if method.Name == "" {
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
	name = strings.TrimSpace(name)
	r.mu.RLock()
	defer r.mu.RUnlock()
	method, exists := r.methods[name]
	return method, exists
}
