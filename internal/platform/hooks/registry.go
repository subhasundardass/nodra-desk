package hooks

// Hook defines an application lifecycle callback.
type Hook func(document any) error

import (
	"errors"
	"strings"
	"sync"
)

// Registry stores lifecycle hooks by event name.
type Registry struct {
	mu    sync.RWMutex
	hooks map[string][]Hook
}

// NewRegistry creates an empty hook registry.
func NewRegistry() *Registry {
	return &Registry{
		hooks: make(map[string][]Hook),
	}
}

// Register adds a hook to an event.
func (r *Registry) Register(event string, hook Hook) error {
	if r == nil {
		return errors.New("hook registry is required")
	}
	event = strings.TrimSpace(event)
	if event == "" {
		return errors.New("hook event is required")
	}
	if hook == nil {
		return errors.New("hook is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.hooks[event] = append(r.hooks[event], hook)
	return nil
}

// Run executes all hooks registered for an event in registration order.
func (r *Registry) Run(event string, document any) error {
	if r == nil {
		return errors.New("hook registry is required")
	}
	event = strings.TrimSpace(event)
	if event == "" {
		return errors.New("hook event is required")
	}
	r.mu.RLock()
	registeredHooks := append([]Hook(nil), r.hooks[event]...)
	r.mu.RUnlock()
	for _, hook := range registeredHooks {
		if err := hook(document); err != nil {
			return err
		}
	}
	return nil
}
