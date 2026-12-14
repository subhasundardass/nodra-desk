package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"entgo.io/ent/dialect"

	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/document"
)

var ErrNotFound = errors.New("document not found")

type Repository struct {
	client  *ent.Client
	sqlDB   *sql.DB
	dialect string
}

func NewRepository(client *ent.Client) *Repository {
	return &Repository{client: client}
}

// NewRepositoryWithDB enables indexed SQL-backed search for Link fields.
func NewRepositoryWithDB(client *ent.Client, db *sql.DB, dialectName string) *Repository {
	return &Repository{client: client, sqlDB: db, dialect: dialectName}
}

func (r *Repository) SearchLinkOptions(ctx context.Context, docType, query string, searchFields []string, titleField string, limit int) ([]LinkOption, error) {
	if r == nil || r.sqlDB == nil { return nil, errors.New("document lookup database is not configured") }
	if limit < 1 || limit > 100 { return nil, errors.New("lookup limit must be between 1 and 100") }
	fields := make([]string, 0, len(searchFields)+1)
	seen := map[string]bool{"name": true}
	if titleField != "" && titleField != "name" { fields = append(fields, titleField); seen[titleField] = true }
	for _, field := range searchFields { field = strings.TrimSpace(field); if field != "" && !seen[field] { fields = append(fields, field); seen[field] = true } }
	pattern := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.TrimSpace(query)) + "%"
	args := []any{docType}
	conditions := []string{}
	if r.dialect == dialect.Postgres {
		args = append(args, pattern); conditions = append(conditions, fmt.Sprintf("name ILIKE $%d ESCAPE E'\\\\'", len(args)))
		for _, field := range fields { args = append(args, field, pattern); conditions = append(conditions, fmt.Sprintf("COALESCE(\"values\" ->> $%d, '') ILIKE $%d ESCAPE E'\\\\'", len(args)-1, len(args))) }
		args = append(args, limit)
		querySQL := fmt.Sprintf("SELECT name, \"values\" FROM documents WHERE doctype = $1 AND (%s) ORDER BY name LIMIT $%d", strings.Join(conditions, " OR "), len(args))
		return r.scanLinkOptions(ctx, querySQL, args, titleField)
	}
	args = append(args, pattern); conditions = append(conditions, "name LIKE ? ESCAPE '\\' COLLATE NOCASE")
	for _, field := range fields { args = append(args, "$."+field, pattern); conditions = append(conditions, "COALESCE(json_extract(\"values\", ?), '') LIKE ? ESCAPE '\\' COLLATE NOCASE") }
	args = append(args, limit)
	querySQL := fmt.Sprintf("SELECT name, \"values\" FROM documents WHERE doctype = ? AND (%s) ORDER BY name LIMIT ?", strings.Join(conditions, " OR "))
	return r.scanLinkOptions(ctx, querySQL, args, titleField)
}

func (r *Repository) scanLinkOptions(ctx context.Context, query string, args []any, titleField string) ([]LinkOption, error) {
	rows, err := r.sqlDB.QueryContext(ctx, query, args...)
	if err != nil { return nil, fmt.Errorf("search linked documents: %w", err) }
	defer rows.Close()
	result := make([]LinkOption, 0)
	for rows.Next() {
		var name string; var raw []byte
		if err := rows.Scan(&name, &raw); err != nil { return nil, err }
		values := map[string]any{}
		if len(raw) > 0 { if err := json.Unmarshal(raw, &values); err != nil { return nil, err } }
		label := name
		if title, ok := values[titleField].(string); titleField != "" && ok && strings.TrimSpace(title) != "" { label = title }
		option := LinkOption{Value:name, Label:label}; if label != name { option.Description = name }
		result = append(result, option)
	}
	if err := rows.Err(); err != nil { return nil, err }
	return result, nil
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
