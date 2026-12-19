package job

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusCancelled Status = "cancelled"
)

var (
	ErrNotFound       = errors.New("job not found")
	ErrNoHandler      = errors.New("job handler is not registered")
	ErrAlreadyStarted = errors.New("job engine is already started")
)

type Payload map[string]any
type Result map[string]any
type Handler func(context.Context, Payload) (Result, error)

type Job struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Queue       string        `json:"queue"`
	Status      Status        `json:"status"`
	Payload     Payload       `json:"payload"`
	Result      Result        `json:"result,omitempty"`
	LastError   string        `json:"last_error,omitempty"`
	Priority    int           `json:"priority"`
	Attempts    int           `json:"attempts"`
	MaxAttempts int           `json:"max_attempts"`
	Timeout     time.Duration `json:"timeout"`
	RunAt       time.Time     `json:"run_at"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	StartedAt   *time.Time    `json:"started_at,omitempty"`
	FinishedAt  *time.Time    `json:"finished_at,omitempty"`
}

type EnqueueOptions struct {
	Queue       string
	Priority    int
	RunAt       time.Time
	MaxAttempts int
	Timeout     time.Duration
}

type Config struct {
	Concurrency     int
	PollInterval    time.Duration
	LeaseDuration   time.Duration
	RetryBaseDelay  time.Duration
	RetryMaxDelay   time.Duration
	DefaultQueue    string
	DefaultAttempts int
	DefaultTimeout  time.Duration
}

func (c Config) withDefaults() Config {
	if c.Concurrency < 1 {
		c.Concurrency = 1
	}
	if c.PollInterval <= 0 {
		c.PollInterval = time.Second
	}
	if c.LeaseDuration < 3*time.Second {
		c.LeaseDuration = 30 * time.Second
	}
	if c.RetryBaseDelay <= 0 {
		c.RetryBaseDelay = time.Second
	}
	if c.RetryMaxDelay <= 0 {
		c.RetryMaxDelay = time.Minute
	}
	if c.RetryMaxDelay < c.RetryBaseDelay {
		c.RetryMaxDelay = c.RetryBaseDelay
	}
	if c.DefaultQueue == "" {
		c.DefaultQueue = "default"
	}
	if c.DefaultAttempts < 1 {
		c.DefaultAttempts = 5
	}
	if c.DefaultTimeout <= 0 {
		c.DefaultTimeout = 5 * time.Minute
	}
	return c
}

func encode(v any) (string, error) {
	if v == nil {
		v = map[string]any{}
	}
	b, err := json.Marshal(v)
	return string(b), err
}
