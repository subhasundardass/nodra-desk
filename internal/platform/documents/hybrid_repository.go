package documents

import (
	"context"
	"errors"
	"fmt"
)

// HybridRepository writes new documents to physical DocType tables while
// keeping existing generic Document records readable and manageable.
// It never copies, deletes, or rewrites legacy records automatically.
type HybridRepository struct {
	physical Store
	legacy   Store
}

func NewHybridRepository(physical, legacy Store) (*HybridRepository, error) {
	if physical == nil {
		return nil, errors.New("physical document repository is required")
	}
	if legacy == nil {
		return nil, errors.New("legacy document repository is required")
	}
	return &HybridRepository{physical: physical, legacy: legacy}, nil
}

func (r *HybridRepository) Create(ctx context.Context, doc Document) error {
	// Avoid creating a second record with the same logical key while a legacy
	// record is still present in the generic table.
	_, err := r.legacy.Get(ctx, doc.DocType, doc.Name)
	switch {
	case err == nil:
		return fmt.Errorf("document %s/%s already exists in legacy storage; migrate it explicitly before recreating", doc.DocType, doc.Name)
	case !errors.Is(err, ErrNotFound):
		return fmt.Errorf("check legacy document before create: %w", err)
	}
	return r.physical.Create(ctx, doc)
}

func (r *HybridRepository) Get(ctx context.Context, docType, name string) (Document, error) {
	doc, err := r.physical.Get(ctx, docType, name)
	if !errors.Is(err, ErrNotFound) {
		return doc, err
	}
	return r.legacy.Get(ctx, docType, name)
}

func (r *HybridRepository) Update(ctx context.Context, doc Document) error {
	err := r.physical.Update(ctx, doc)
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	return r.legacy.Update(ctx, doc)
}

func (r *HybridRepository) Delete(ctx context.Context, docType, name string) error {
	err := r.physical.Delete(ctx, docType, name)
	if !errors.Is(err, ErrNotFound) {
		return err
	}
	return r.legacy.Delete(ctx, docType, name)
}

var _ Store = (*HybridRepository)(nil)
