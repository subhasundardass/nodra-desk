package desktop

import (
	"context"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
)

type Service struct{ jobs *jobs.Service }

func NewService(j *jobs.Service) *Service { return &Service{jobs: j} }
func (s *Service) GetJobs(ctx context.Context, limit, offset int) ([]jobs.DTO, error) {
	return s.jobs.List(ctx, limit, offset)
}
func (s *Service) CreateJob(ctx context.Context, name string, input map[string]any) (jobs.DTO, error) {
	return s.jobs.Create(ctx, name, input)
}
func (s *Service) CancelJob(ctx context.Context, id int) error { return s.jobs.Cancel(ctx, id) }
