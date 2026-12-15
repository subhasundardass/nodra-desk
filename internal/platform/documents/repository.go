package documents

import (
	"context"
	"errors"
	"fmt"
	"strings"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/document"
)

var (
	ErrNotFound = errors.New("document not found")
	ErrConflict = errors.New("document was changed by another operation")
)

type Repository struct { client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (r *Repository) Create(ctx context.Context, doc Document) error {
	if r == nil || r.client == nil { return errors.New("document database is not configured") }
	if doc.Revision < 1 { doc.Revision = 1 }
	_, err := r.client.Document.Create().
		SetName(doc.Name).SetDoctype(doc.DocType).SetOwner(doc.Owner).
		SetValues(doc.Values).SetDocstatus(doc.DocStatus).SetRevision(doc.Revision).Save(ctx)
	if err != nil { return fmt.Errorf("create document: %w", err) }
	return nil
}

func (r *Repository) Get(ctx context.Context, docType, name string) (Document, error) {
	if r == nil || r.client == nil { return Document{}, errors.New("document database is not configured") }
	record, err := r.client.Document.Query().Where(document.DoctypeEQ(docType), document.NameEQ(name)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) { return Document{}, ErrNotFound }
		return Document{}, fmt.Errorf("get document: %w", err)
	}
	return mapDocument(record), nil
}

// List returns one bounded page and the total matching record count.
func (r *Repository) List(ctx context.Context, docType string, options ListOptions) ([]Document, int, error) {
	if r == nil || r.client == nil { return nil, 0, errors.New("document database is not configured") }
	if strings.TrimSpace(docType) == "" { return nil, 0, errors.New("doctype is required") }
	if options.Limit == 0 { options.Limit = 50 }
	if options.Limit < 1 || options.Limit > 500 || options.Offset < 0 {
		return nil, 0, errors.New("limit must be between 1 and 500 and offset cannot be negative")
	}
	if len(options.Search) > 120 { return nil, 0, errors.New("search term is too long") }

	predicates := []func() document.Predicate{}
	_ = predicates
	query := r.client.Document.Query().Where(document.DoctypeEQ(docType))
	if options.Search != "" { query = query.Where(document.NameContains(options.Search)) }
	if options.Owner != "" { query = query.Where(document.OwnerEQ(options.Owner)) }
	if options.DocStatus != nil { query = query.Where(document.DocstatusEQ(*options.DocStatus)) }

	total, err := query.Clone().Count(ctx)
	if err != nil { return nil, 0, fmt.Errorf("count documents: %w", err) }

	listQuery := query.Clone().Limit(options.Limit).Offset(options.Offset)
	desc := entsql.OrderAsc()
	if options.Descending { desc = entsql.OrderDesc() }
	switch options.SortBy {
	case "", "updated_at":
		listQuery = listQuery.Order(document.ByUpdatedAt(entsql.OrderDesc()))
	case "name":
		listQuery = listQuery.Order(document.ByName(desc))
	case "created_at":
		listQuery = listQuery.Order(document.ByCreatedAt(desc))
	case "docstatus":
		listQuery = listQuery.Order(document.ByDocstatus(desc))
	case "revision":
		listQuery = listQuery.Order(document.ByRevision(desc))
	default:
		return nil, 0, fmt.Errorf("unsupported document sort field %q", options.SortBy)
	}
	listQuery = listQuery.Order(document.ByName(entsql.OrderAsc()))
	records, err := listQuery.All(ctx)
	if err != nil { return nil, 0, fmt.Errorf("list documents: %w", err) }
	items := make([]Document, 0, len(records))
	for _, record := range records { items = append(items, mapDocument(record)) }
	return items, total, nil
}

// Update performs a compare-and-swap using the revision read by the caller.
// A stale writer cannot silently overwrite a newer document revision.
func (r *Repository) Update(ctx context.Context, doc Document) error {
	if r == nil || r.client == nil { return errors.New("document database is not configured") }
	if doc.Revision < 1 { return fmt.Errorf("document revision must be at least 1") }
	updated, err := r.client.Document.Update().
		Where(document.And(document.DoctypeEQ(doc.DocType), document.NameEQ(doc.Name), document.RevisionEQ(doc.Revision))).
		SetOwner(doc.Owner).SetValues(doc.Values).SetDocstatus(doc.DocStatus).
		SetRevision(doc.Revision + 1).Save(ctx)
	if err != nil { return fmt.Errorf("update document: %w", err) }
	if updated == 0 {
		exists, findErr := r.client.Document.Query().Where(document.DoctypeEQ(doc.DocType), document.NameEQ(doc.Name)).Exist(ctx)
		if findErr != nil { return fmt.Errorf("check document after revision conflict: %w", findErr) }
		if !exists { return ErrNotFound }
		return ErrConflict
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, docType, name string) error {
	if r == nil || r.client == nil { return errors.New("document database is not configured") }
	deleted, err := r.client.Document.Delete().Where(document.DoctypeEQ(docType), document.NameEQ(name)).Exec(ctx)
	if err != nil { return fmt.Errorf("delete document: %w", err) }
	if deleted == 0 { return ErrNotFound }
	return nil
}

func mapDocument(record *ent.Document) Document {
	return Document{Name:record.Name, DocType:record.Doctype, Owner:record.Owner, Values:record.Values,
		DocStatus:record.Docstatus, CreatedAt:record.CreatedAt, UpdatedAt:record.UpdatedAt, Revision:record.Revision}
}
