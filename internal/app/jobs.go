package app

import (
	"context"
	"errors"

	modulejobs "github.com/incurl/nodra-desk/internal/modules/jobs"
	transportjobs "github.com/incurl/nodra-desk/internal/transport/jobs"
)

type jobServiceAdapter struct { service *modulejobs.Service }

func NewJobService(service *modulejobs.Service) transportjobs.Service {
	return &jobServiceAdapter{service: service}
}
func (a *jobServiceAdapter) List(ctx context.Context, limit, offset int) ([]transportjobs.DTO, error) {
	rows, err := a.service.List(ctx, limit, offset)
	if err != nil { return nil, mapJobError(err) }
	result := make([]transportjobs.DTO, 0, len(rows))
	for _, row := range rows { result = append(result, toTransportJob(row)) }
	return result, nil
}
func (a *jobServiceAdapter) Get(ctx context.Context, id int) (transportjobs.DTO, error) {
	row, err := a.service.Get(ctx, id)
	if err != nil { return transportjobs.DTO{}, mapJobError(err) }
	return toTransportJob(row), nil
}
func (a *jobServiceAdapter) Create(ctx context.Context, name string, input map[string]any) (transportjobs.DTO, error) {
	row, err := a.service.Create(ctx, name, input)
	if err != nil { return transportjobs.DTO{}, mapJobError(err) }
	return toTransportJob(row), nil
}
func (a *jobServiceAdapter) Cancel(ctx context.Context, id int) error { return mapJobError(a.service.Cancel(ctx, id)) }
func mapJobError(err error) error {
	if errors.Is(err, modulejobs.ErrNotFound) { return errors.Join(transportjobs.ErrNotFound, err) }
	return err
}
func toTransportJob(row modulejobs.DTO) transportjobs.DTO {
	return transportjobs.DTO{ID: row.ID, Name: row.Name, Status: row.Status, Input: row.Input,
		Result: row.Result, Error: row.Error, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}
}
