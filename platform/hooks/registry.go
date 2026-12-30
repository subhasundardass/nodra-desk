package hooks

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
)

// Hook defines an application lifecycle callback.
type Hook func(document any) error

// TransactionalHook runs inside the SQL transaction that persists a document
// lifecycle transition.
type TransactionalHook func(context.Context, *sql.Tx, any) error

// Registry stores lifecycle hooks by event name.
type Registry struct {
	mu                  sync.RWMutex
	hooks               map[string][]Hook
	transactionalHooks map[string][]TransactionalHook
}

// NewRegistry creates an empty hook registry.
func NewRegistry() *Registry {
	return &Registry{
		hooks:               make(map[string][]Hook),
		transactionalHooks: make(map[string][]TransactionalHook),
	}
}

// Register adds a lifecycle hook to an event.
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
	if r.hooks == nil {
		r.hooks = make(map[string][]Hook)
	}
	r.hooks[event] = append(r.hooks[event], hook)
	return nil
}

// RegisterTransactional adds a hook that executes within the lifecycle
// transition's SQL transaction.
func (r *Registry) RegisterTransactional(event string, hook TransactionalHook) error {
	if r == nil {
		return errors.New("hook registry is required")
	}
	event = strings.TrimSpace(event)
	if event == "" {
		return errors.New("hook event is required")
	}
	if hook == nil {
		return errors.New("transactional hook is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.transactionalHooks == nil {
		r.transactionalHooks = make(map[string][]TransactionalHook)
	}
	r.transactionalHooks[event] = append(r.transactionalHooks[event], hook)
	return nil
}

// Run executes regular hooks in registration order.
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

// RunTransactional executes transactional hooks in registration order. Any
// error is returned to the caller so the surrounding SQL transaction rolls back.
func (r *Registry) RunTransactional(ctx context.Context, tx *sql.Tx, event string, document any) error {
	if r == nil {
		return errors.New("hook registry is required")
	}
	if tx == nil {
		return errors.New("SQL transaction is required")
	}
	event = strings.TrimSpace(event)
	if event == "" {
		return errors.New("hook event is required")
	}
	r.mu.RLock()
	registeredHooks := append([]TransactionalHook(nil), r.transactionalHooks[event]...)
	r.mu.RUnlock()
	for _, hook := range registeredHooks {
		if err := hook(ctx, tx, document); err != nil {
			return err
		}
	}
	return nil
}
