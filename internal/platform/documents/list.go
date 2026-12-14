package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"entgo.io/ent/dialect"
)

// ListOptions controls a paginated document query.
type ListOptions struct {
	Search     string
	Filters    map[string]string
	SortBy     string
	SortOrder  string
	SearchFields []string
	TitleField string
	Limit      int
	Offset     int
}

// ListResult contains one page of documents and the matching record count.
type ListResult struct {
	Items  []Document `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

// List returns a filtered, sorted page of documents from the generic document store.
// Sort/filter field names are validated against published metadata by Runtime before
// this method is called.
func (r *Repository) List(ctx context.Context, docType string, options ListOptions) (ListResult, error) {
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

var _ = sql.ErrNoRows
