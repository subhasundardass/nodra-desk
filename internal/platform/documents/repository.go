package documents

import (
	"context"
	"errors"
	"fmt"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/document"
)

var ErrNotFound = errors.New("document not found")

type Repository struct {
	client *ent.Client
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{
		client: client,
	}
}

func (r *Repository) Create(ctx context.Context, doc Document) error {
	if r == nil || r.client == nil {
		return errors.New("document database is not configured")
	}

	_, err := r.client.Document.
		Create().
		SetName(doc.Name).
		SetDoctype(doc.DocType).
		SetOwner(doc.Owner).
		SetValues(doc.Values).
		SetDocstatus(doc.DocStatus).
		SetRevision(doc.Revision).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("create document: %w", err)
	}

	return nil
}

func (r *Repository) Get(
	ctx context.Context,
	docType string,
	name string,
) (Document, error) {
	if r == nil || r.client == nil {
		return Document{}, errors.New("document database is not configured")
	}

	record, err := r.client.Document.
		Query().
		Where(
			document.DoctypeEQ(docType),
			document.NameEQ(name),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return Document{}, ErrNotFound
		}
		return Document{}, fmt.Errorf("get document: %w", err)
	}

	return mapDocument(record), nil
}

func (r *Repository) Update(ctx context.Context, doc Document) error {
	if r == nil || r.client == nil {
		return errors.New("document database is not configured")
	}

	record, err := r.client.Document.
		Query().
		Where(
			document.DoctypeEQ(doc.DocType),
			document.NameEQ(doc.Name),
		).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ErrNotFound
		}
		return fmt.Errorf("find document for update: %w", err)
	}

	_, err = r.client.Document.
		UpdateOneID(record.ID).
		SetOwner(doc.Owner).
		SetValues(doc.Values).
		SetDocstatus(doc.DocStatus).
		SetRevision(doc.Revision).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update document: %w", err)
	}

	return nil
}

func (r *Repository) Delete(
	ctx context.Context,
	docType string,
	name string,
) error {
	if r == nil || r.client == nil {
		return errors.New("document database is not configured")
	}

	deleted, err := r.client.Document.
		Delete().
		Where(
			document.DoctypeEQ(docType),
			document.NameEQ(name),
		).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	if deleted == 0 {
		return ErrNotFound
	}

	return nil
}

func mapDocument(record *ent.Document) Document {
	return Document{
		Name:      record.Name,
		DocType:   record.Doctype,
		Owner:     record.Owner,
		Values:    record.Values,
		DocStatus: record.Docstatus,
		CreatedAt: record.CreatedAt,
		UpdatedAt: record.UpdatedAt,
		Revision:  record.Revision,
	}
}
