package entjobs

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/job"
	"github.com/incurl/nodra-desk/internal/modules/jobs"
)

type Repository struct{ client *ent.Client }

func New(client *ent.Client) *Repository { return &Repository{client: client} }
func (r *Repository) List(ctx context.Context, limit, offset int) ([]jobs.DTO, error) {
	rows, err := r.client.Job.Query().Order(ent.Desc(job.FieldCreatedAt)).Limit(limit).Offset(offset).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	out := make([]jobs.DTO, 0, len(rows))
	for _, j := range rows {
		out = append(out, toDTO(j))
	}
	return out, nil
}
func (r *Repository) Get(ctx context.Context, id int) (jobs.DTO, error) {
	j, err := r.client.Job.Get(ctx, id)
	if ent.IsNotFound(err) {
		return jobs.DTO{}, jobs.ErrNotFound
	}
	if err != nil {
		return jobs.DTO{}, fmt.Errorf("get job: %w", err)
	}
	return toDTO(j), nil
}
func (r *Repository) Create(ctx context.Context, name string, input map[string]any) (jobs.DTO, error) {
	j, err := r.client.Job.Create().SetName(name).SetStatus("queued").SetInput(input).Save(ctx)
	if err != nil {
		return jobs.DTO{}, fmt.Errorf("create job: %w", err)
	}
	return toDTO(j), nil
}
func (r *Repository) Cancel(ctx context.Context, id int) error {
	j, err := r.client.Job.Get(ctx, id)
	if ent.IsNotFound(err) {
		return jobs.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("get job before cancel: %w", err)
	}
	if j.Status != "queued" && j.Status != "running" {
		return nil
	}
	if _, err = r.client.Job.UpdateOneID(id).SetStatus("cancelled").Save(ctx); err != nil {
		return fmt.Errorf("cancel job: %w", err)
	}
	return nil
}
func toDTO(j *ent.Job) jobs.DTO {
	return jobs.DTO{ID: j.ID, Name: j.Name, Status: j.Status, Input: j.Input, Result: j.Result, Error: j.Error, CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt}
}
