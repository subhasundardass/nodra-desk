package desktop

import (
	"context"
	"errors"

	"github.com/incurl/nodra-desk/internal/modules/jobs"
	platformruntime "github.com/incurl/nodra-desk/internal/platform/runtime"
)

type Service struct {
	jobs    *jobs.Service
	runtime *platformruntime.Runtime
}

func NewService(
	jobService *jobs.Service,
	runtimeService *platformruntime.Runtime,
) *Service {
	return &Service{
		jobs:    jobService,
		runtime: runtimeService,
	}
}

func (s *Service) GetJobs(ctx context.Context, limit, offset int) ([]jobs.DTO, error) {
	return s.jobs.List(ctx, limit, offset)
}

func (s *Service) CreateJob(ctx context.Context, name string, input map[string]any) (jobs.DTO, error) {
	return s.jobs.Create(ctx, name, input)
}

func (s *Service) CancelJob(ctx context.Context, id int) error {
	return s.jobs.Cancel(ctx, id)
}

func (s *Service) Call(
	ctx context.Context,
	request platformruntime.Request,
) (any, error) {
	if s.runtime == nil {
		return nil, errors.New("runtime is required")
	}

	return s.runtime.Call(ctx, request)
}
