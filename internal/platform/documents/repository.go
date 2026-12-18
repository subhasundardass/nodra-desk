package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"entgo.io/ent/dialect"
	"errors"
	"fmt"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/ent/document"
	"sort"
	"strings"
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
	if r == nil || r.sqlDB == nil {
		return nil, errors.New("document lookup database is not configured")
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("lookup limit must be between 1 and 100")
	}
	fields := make([]string, 0, len(searchFields)+1)
	seen := map[string]bool{"name": true}
	if titleField != "" && titleField != "name" {
		fields = append(fields, titleField)
		seen[titleField] = true
	}
	for _, field := range searchFields {
		field = strings.TrimSpace(field)
		if field != "" && !seen[field] {
			fields = append(fields, field)
			seen[field] = true
		}
	}
	pattern := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.TrimSpace(query)) + "%"
	args := []any{docType}
	conditions := []string{}
	if r.dialect == dialect.Postgres {
		args = append(args, pattern)
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d ESCAPE E'\\\\'", len(args)))
		for _, field := range fields {
			args = append(args, field, pattern)
			conditions = append(conditions, fmt.Sprintf("COALESCE(\"values\" ->> $%d, '') ILIKE $%d ESCAPE E'\\\\'", len(args)-1, len(args)))
		}
		args = append(args, limit)
		querySQL := fmt.Sprintf("SELECT name, \"values\" FROM documents WHERE doctype = $1 AND (%s) ORDER BY name LIMIT $%d", strings.Join(conditions, " OR "), len(args))
		return r.scanLinkOptions(ctx, querySQL, args, titleField)
	}
	args = append(args, pattern)
	conditions = append(conditions, "name COLLATE NOCASE LIKE ? ESCAPE '\\'")
	for _, field := range fields {
		args = append(args, "$."+field, pattern)
		conditions = append(conditions, "COALESCE(json_extract(\"values\", ?), '') COLLATE NOCASE LIKE ? ESCAPE '\\'")
	}
	args = append(args, limit)
	querySQL := fmt.Sprintf("SELECT name, \"values\" FROM documents WHERE doctype = ? AND (%s) ORDER BY name LIMIT ?", strings.Join(conditions, " OR "))
	return r.scanLinkOptions(ctx, querySQL, args, titleField)
}

func (r *Repository) scanLinkOptions(ctx context.Context, query string, args []any, titleField string) ([]LinkOption, error) {
	rows, err := r.sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search linked documents: %w", err)
	}
	defer rows.Close()
	result := make([]LinkOption, 0)
	for rows.Next() {
		var name string
		var raw []byte
		if err := rows.Scan(&name, &raw); err != nil {
			return nil, err
		}
		values := map[string]any{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &values); err != nil {
				return nil, err
			}
		}
		label := name
		if title, ok := values[titleField].(string); titleField != "" && ok && strings.TrimSpace(title) != "" {
			label = title
		}
		option := LinkOption{Value: name, Label: label}
		if label != name {
			option.Description = name
		}
		result = append(result, option)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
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
		SetRevision(maxRevision(doc.Revision)).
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

	if doc.Revision < 1 {
		return ErrRevisionConflict
	}

	updated, err := r.client.Document.
		Update().
		Where(
			document.DoctypeEQ(doc.DocType),
			document.NameEQ(doc.Name),
			document.RevisionEQ(doc.Revision),
		).
		SetOwner(doc.Owner).
		SetValues(doc.Values).
		SetDocstatus(doc.DocStatus).
		SetRevision(doc.Revision + 1).
		Save(ctx)
	if err != nil {
		return fmt.Errorf("update document: %w", err)
	}
	if updated == 0 {
		if _, err := r.Get(ctx, doc.DocType, doc.Name); errors.Is(err, ErrNotFound) {
			return ErrNotFound
		} else if err != nil {
			return fmt.Errorf("check document after update conflict: %w", err)
		}
		return ErrRevisionConflict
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

// List returns a filtered, sorted page of documents from the generic document store.
// Sort/filter field names are validated against published metadata by Runtime before
// this method is called.
func (r *Repository) ListGeneric(ctx context.Context, docType string, options ListOptions) (ListResult, error) {
	if r == nil || r.sqlDB == nil {
		return ListResult{}, errors.New("document list database is not configured")
	}
	if options.Limit < 1 || options.Limit > 100 || options.Offset < 0 {
		return ListResult{}, errors.New("invalid document list pagination")
	}
	if options.SortBy == "" {
		options.SortBy = "name"
	}
	options.SortOrder = strings.ToUpper(options.SortOrder)
	if options.SortOrder != "ASC" && options.SortOrder != "DESC" {
		options.SortOrder = "ASC"
	}

	args := []any{docType}
	placeholder := func(index int) string {
		if r.dialect == dialect.Postgres {
			return fmt.Sprintf("$%d", index)
		}
		return "?"
	}
	where := []string{"doctype = " + placeholder(1)}
	addSearch := func() {
		query := strings.TrimSpace(options.Search)
		if query == "" {
			return
		}
		pattern := "%" + strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(query) + "%"
		parts := []string{}
		args = append(args, pattern)
		if r.dialect == dialect.Postgres {
			parts = append(parts, "name ILIKE "+placeholder(len(args))+" ESCAPE E'\\\\'")
		} else {
			parts = append(parts, "name COLLATE NOCASE LIKE "+placeholder(len(args))+" ESCAPE '\\'")
		}
		fields := append([]string(nil), options.SearchFields...)
		if options.TitleField != "" {
			fields = append(fields, options.TitleField)
		}
		seen := map[string]bool{}
		for _, field := range fields {
			if field == "" || seen[field] {
				continue
			}
			seen[field] = true
			if r.dialect == dialect.Postgres {
				args = append(args, field)
				key := placeholder(len(args))
				args = append(args, pattern)
				parts = append(parts, "COALESCE(\"values\" ->> "+key+", '') ILIKE "+placeholder(len(args))+" ESCAPE E'\\\\'")
			} else {
				args = append(args, "$."+field)
				path := placeholder(len(args))
				args = append(args, pattern)
				parts = append(parts, "COALESCE(json_extract(\"values\", "+path+"), '') COLLATE NOCASE LIKE "+placeholder(len(args))+" ESCAPE '\\'")
			}
		}
		where = append(where, "("+strings.Join(parts, " OR ")+")")
	}
	addSearch()

	filterKeys := make([]string, 0, len(options.Filters))
	for key, value := range options.Filters {
		if strings.TrimSpace(value) != "" {
			filterKeys = append(filterKeys, key)
		}
	}
	sort.Strings(filterKeys)
	for _, field := range filterKeys {
		value := options.Filters[field]
		if r.dialect == dialect.Postgres {
			args = append(args, field)
			key := placeholder(len(args))
			args = append(args, value)
			where = append(where, "COALESCE(\"values\" ->> "+key+", '') = "+placeholder(len(args)))
		} else {
			args = append(args, "$."+field)
			path := placeholder(len(args))
			args = append(args, value)
			where = append(where, "CAST(json_extract(\"values\", "+path+") AS TEXT) = "+placeholder(len(args)))
		}
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	countQuery := "SELECT COUNT(*) FROM documents WHERE " + whereSQL
	if err := r.sqlDB.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return ListResult{}, fmt.Errorf("count documents: %w", err)
	}

	sortExpression := ""
	switch options.SortBy {
	case "name", "owner", "created_at", "updated_at", "docstatus", "revision":
		sortExpression = options.SortBy
	default:
		if r.dialect == dialect.Postgres {
			args = append(args, options.SortBy)
			sortExpression = "\"values\" ->> " + placeholder(len(args))
		} else {
			args = append(args, "$."+options.SortBy)
			sortExpression = "json_extract(\"values\", " + placeholder(len(args)) + ")"
		}
	}

	args = append(args, options.Limit)
	limitPlaceholder := placeholder(len(args))
	args = append(args, options.Offset)
	offsetPlaceholder := placeholder(len(args))
	query := "SELECT name, owner, \"values\", docstatus, created_at, updated_at, revision FROM documents WHERE " +
		whereSQL + " ORDER BY " + sortExpression + " " + options.SortOrder + ", name ASC LIMIT " +
		limitPlaceholder + " OFFSET " + offsetPlaceholder

	rows, err := r.sqlDB.QueryContext(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("list documents: %w", err)
	}
	defer rows.Close()

	items := make([]Document, 0, options.Limit)
	for rows.Next() {
		var item Document
		var raw []byte
		var createdAt, updatedAt any
		if err := rows.Scan(&item.Name, &item.Owner, &raw, &item.DocStatus, &createdAt, &updatedAt, &item.Revision); err != nil {
			return ListResult{}, fmt.Errorf("scan document list row: %w", err)
		}
		item.DocType = docType
		item.CreatedAt = asTime(createdAt)
		item.UpdatedAt = asTime(updatedAt)
		item.Values = map[string]any{}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &item.Values); err != nil {
				return ListResult{}, fmt.Errorf("decode document values: %w", err)
			}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("iterate document list: %w", err)
	}

	return ListResult{Items: items, Total: total, Limit: options.Limit, Offset: options.Offset}, nil
}

// maxRevision ensures newly created generic documents start at revision one.
func maxRevision(revision int) int {
	if revision < 1 { return 1 }
	return revision
}
