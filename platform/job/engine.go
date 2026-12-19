package job

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	store    *Store
	registry *Registry
	config   Config
	mu       sync.Mutex
	cancel   context.CancelFunc
	done     chan struct{}
}

func NewEngine(store *Store, registry *Registry, config Config) (*Engine, error) {
	if store == nil {
		return nil, errors.New("job store is required")
	}
	if registry == nil {
		registry = NewRegistry()
	}
	return &Engine{store: store, registry: registry, config: config.withDefaults()}, nil
}

func (e *Engine) Register(name string, handler Handler) error {
	return e.registry.Register(name, handler)
}

func (e *Engine) Enqueue(ctx context.Context, name string, payload Payload, options EnqueueOptions) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("job name is required")
	}
	if _, ok := e.registry.Resolve(name); !ok {
		return "", fmt.Errorf("%w: %s", ErrNoHandler, name)
	}
	if options.Queue == "" {
		options.Queue = e.config.DefaultQueue
	}
	if options.MaxAttempts < 1 {
		options.MaxAttempts = e.config.DefaultAttempts
	}
	if options.Timeout <= 0 {
		options.Timeout = e.config.DefaultTimeout
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	j := Job{ID: id, Name: name, Queue: options.Queue, Payload: payload, Priority: options.Priority,
		MaxAttempts: options.MaxAttempts, Timeout: options.Timeout, RunAt: options.RunAt}
	if err := e.store.Enqueue(ctx, j); err != nil {
		return "", err
	}
	return id, nil
}

func (e *Engine) ScheduleEvery(ctx context.Context, name string, payload Payload, interval time.Duration, options EnqueueOptions) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("job name is required")
	}
	if _, ok := e.registry.Resolve(name); !ok {
		return "", fmt.Errorf("%w: %s", ErrNoHandler, name)
	}
	if interval < time.Second {
		return "", errors.New("schedule interval must be at least one second")
	}
	if options.Queue == "" {
		options.Queue = e.config.DefaultQueue
	}
	if options.MaxAttempts < 1 {
		options.MaxAttempts = e.config.DefaultAttempts
	}
	if options.Timeout <= 0 {
		options.Timeout = e.config.DefaultTimeout
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	err = e.store.AddSchedule(ctx, Schedule{ID: id, Name: name, Queue: options.Queue, Payload: payload,
		Priority: options.Priority, Attempts: options.MaxAttempts, Timeout: options.Timeout, Interval: interval})
	if err != nil {
		return "", err
	}
	return id, nil
}

func (e *Engine) CancelSchedule(ctx context.Context, id string) error {
	return e.store.RemoveSchedule(ctx, id)
}
func (e *Engine) Get(ctx context.Context, id string) (Job, error) { return e.store.Get(ctx, id) }
func (e *Engine) List(ctx context.Context, limit, offset int, status Status) ([]Job, error) {
	return e.store.List(ctx, limit, offset, status)
}
func (e *Engine) Cancel(ctx context.Context, id string) error { return e.store.Cancel(ctx, id) }

func (e *Engine) Start(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.cancel != nil {
		return ErrAlreadyStarted
	}
	runCtx, cancel := context.WithCancel(ctx)
	e.cancel = cancel
	e.done = make(chan struct{})
	go func() {
		defer close(e.done)
		var workers sync.WaitGroup
		for i := 0; i < e.config.Concurrency; i++ {
			workers.Add(1)
			go func() { defer workers.Done(); e.worker(runCtx) }()
		}
		workers.Add(1)
		go func() { defer workers.Done(); e.scheduler(runCtx) }()
		workers.Wait()
	}()
	return nil
}

func (e *Engine) Shutdown(ctx context.Context) error {
	e.mu.Lock()
	cancel, done := e.cancel, e.done
	e.mu.Unlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-done:
		e.mu.Lock()
		e.cancel = nil
		e.done = nil
		e.mu.Unlock()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generate job id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func retryDelay(base, max time.Duration, attempt int) time.Duration {
	delay := base
	for i := 1; i < attempt && delay < max; i++ {
		if delay > max/2 {
			return max
		}
		delay *= 2
	}
	if delay > max {
		return max
	}
	return delay
}
