package documents

import (
	"context"
	"fmt"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/document"
	"github.com/incurl/nodra-desk/internal/platform/documents"
)

type Repository struct {
	client *ent.Client
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) Create(ctx context.Context, doc documents.Document) error {
	_, err := r.client.Document.Create().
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

func (r *Repository) Get(ctx context.Context, docType, name string) (documents.Document, error) {
	row, err := r.client.Document.Query().
		Where(
			document.DoctypeEQ(docType),
			document.NameEQ(name),
		).
		Only(ctx)
	if err != nil {
		return documents.Document{}, fmt.Errorf("get document: %w", err)
	}

	return toDocument(row), nil
}

func (r *Repository) Update(ctx context.Context, doc documents.Document) error {
	_, err := r.client.Document.Update().
		Where(
			document.DoctypeEQ(doc.DocType),
			document.NameEQ(doc.Name),
		).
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

func (r *Repository) Delete(ctx context.Context, docType, name string) error {
	_, err := r.client.Document.Delete().
		Where(
			document.DoctypeEQ(docType),
			document.NameEQ(name),
		).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}

	return nil
}

func toDocument(row *ent.Document) documents.Document {
	return documents.Document{
		Name:      row.Name,
		DocType:   row.Doctype,
		Owner:     row.Owner,
		Values:    row.Values,
		DocStatus: row.Docstatus,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
		Revision:  row.Revision,
	}
}

var _ documents.Repository = (*Repository)(nil)
