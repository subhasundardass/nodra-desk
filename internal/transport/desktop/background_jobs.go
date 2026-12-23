package desktop

import (
	"context"
	"errors"
	"time"

	platformauth "github.com/incurl/nodra-desk/platform/auth"
	platformjob "github.com/incurl/nodra-desk/platform/job"
)

type EnqueueJobRequest struct {
	Name           string              `json:"name"`
	Payload        platformjob.Payload `json:"payload"`
	Queue          string              `json:"queue"`
	Priority       int                 `json:"priority"`
	RunAt          time.Time           `json:"run_at"`
	MaxAttempts    int                 `json:"max_attempts"`
	TimeoutSeconds int                 `json:"timeout_seconds"`
}

type ScheduleJobRequest struct {
	Name            string              `json:"name"`
	Payload         platformjob.Payload `json:"payload"`
	Queue           string              `json:"queue"`
	Priority        int                 `json:"priority"`
	IntervalSeconds int                 `json:"interval_seconds"`
	MaxAttempts     int                 `json:"max_attempts"`
	TimeoutSeconds  int                 `json:"timeout_seconds"`
}

func (s *Service) ListBackgroundJobs(ctx context.Context, token string, limit, offset int, status string) ([]platformjob.Job, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return nil, err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return nil, errors.New("background job engine is unavailable")
	}
	return engine.List(ctx, limit, offset, platformjob.Status(status))
}

func (s *Service) EnqueueBackgroundJob(ctx context.Context, token string, request EnqueueJobRequest) (platformjob.Job, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return platformjob.Job{}, err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return platformjob.Job{}, errors.New("background job engine is unavailable")
	}
	id, err := engine.Enqueue(ctx, request.Name, request.Payload, platformjob.EnqueueOptions{
		Queue: request.Queue, Priority: request.Priority, RunAt: request.RunAt,
		MaxAttempts: request.MaxAttempts, Timeout: time.Duration(request.TimeoutSeconds) * time.Second})
	if err != nil {
		return platformjob.Job{}, err
	}
	return engine.Get(ctx, id)
}

func (s *Service) GetBackgroundJob(ctx context.Context, token, id string) (platformjob.Job, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return platformjob.Job{}, err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return platformjob.Job{}, errors.New("background job engine is unavailable")
	}
	return engine.Get(ctx, id)
}

func (s *Service) CancelBackgroundJob(ctx context.Context, token, id string) error {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return errors.New("background job engine is unavailable")
	}
	return engine.Cancel(ctx, id)
}

func (s *Service) CreateBackgroundSchedule(ctx context.Context, token string, request ScheduleJobRequest) (string, error) {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return "", err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return "", errors.New("background job engine is unavailable")
	}
	return engine.ScheduleEvery(ctx, request.Name, request.Payload, time.Duration(request.IntervalSeconds)*time.Second,
		platformjob.EnqueueOptions{Queue: request.Queue, Priority: request.Priority,
			MaxAttempts: request.MaxAttempts, Timeout: time.Duration(request.TimeoutSeconds) * time.Second})
}

func (s *Service) CancelBackgroundSchedule(ctx context.Context, token, id string) error {
	if _, err := s.requireAdministrator(ctx, token); err != nil {
		return err
	}
	engine := s.runtime.JobEngine()
	if engine == nil {
		return errors.New("background job engine is unavailable")
	}
	return engine.CancelSchedule(ctx, id)
}

func (s *Service) requireAdministrator(ctx context.Context, token string) (platformauth.User, error) {
	user, err := s.authenticatedUser(ctx, token)
	if err != nil {
		return platformauth.User{}, err
	}
	if !isAdministrator(user) {
		return platformauth.User{}, errors.New("Administrator role is required")
	}
	return user, nil
}
