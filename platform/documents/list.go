package documents

import (
	"context"
	"errors"
	"fmt"
	"github.com/incurl/nodra-desk/platform/diagnostics"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/query"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ListOptions controls a paginated document query.
type ListOptions struct {
	Search       string
	Filters      map[string]string
	SortBy       string
	SortOrder    string
	SearchFields []string
	TitleField   string
	Limit        int
	Offset       int
}

// ListResult contains one page of documents and the matching record count.
type ListResult struct {
	Items  []Document `json:"items"`
	Total  int        `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

// List queries the metadata-defined physical table for a DocType.
// Field names are resolved exclusively from the published definition; SQL
// values are parameterized by the query builder.
func (r *Repository) List(ctx context.Context, definition metadata.Definition, options ListOptions) (ListResult, error) {
	if r == nil || r.sqlDB == nil {
		return ListResult{}, errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
		return ListResult{}, err
	}
	if options.Limit < 1 || options.Limit > 100 || options.Offset < 0 {
		return ListResult{}, errors.New("invalid document list pagination")
	}

	fields := make(map[string]metadata.Field, len(definition.Fields))
	selectFields := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		fields[field.Fieldname] = field
		selectFields = append(selectFields, strings.ToLower(field.Fieldname))
	}

	sortField := options.SortBy
	if sortField == "" {
		sortField = "name"
	}
	switch sortField {
	case "name", "owner", "created_at", "updated_at", "docstatus", "revision":
	default:
		if _, ok := fields[sortField]; !ok {
			return ListResult{}, fmt.Errorf("unknown sort field %q", sortField)
		}
	}
	direction := query.Asc
	if strings.EqualFold(options.SortOrder, "desc") {
		direction = query.Desc
	} else if options.SortOrder != "" && !strings.EqualFold(options.SortOrder, "asc") {
		return ListResult{}, fmt.Errorf("invalid sort direction %q", options.SortOrder)
	}

	dialectName := query.SQLite
	if r.dialect == "postgres" {
		dialectName = query.Postgres
	}
	table := "tbl_" + strings.ToLower(definition.Name)

	type filterClause struct {
		field    string
		operator query.Operator
		value    any
	}
	filterClauses := make([]filterClause, 0, len(options.Filters))
	for key, value := range options.Filters {
		if strings.TrimSpace(value) == "" {
			continue
		}
		field, operator, err := parseListFilterKey(key)
		if err != nil {
			return ListResult{}, err
		}
		fieldDef, ok := fields[field]
		if field == "name" {
			fieldDef = metadata.Field{Fieldname: "name", Fieldtype: "Data"}
			ok = true
		}
		if !ok {
			return ListResult{}, fmt.Errorf("unknown filter field %q", field)
		}
		if field != "name" {
			info, registered := metadata.LookupFieldType(fieldDef.Fieldtype)
			if !registered || !info.Filterable {
				return ListResult{}, fmt.Errorf("field %q does not support filtering", field)
			}
		}
		if err := validateFilterOperator(fieldDef.Fieldtype, operator); err != nil {
			return ListResult{}, err
		}
		parsed := any(value)
		if field != "name" {
			var err error
			parsed, err = parseListFilter(fieldDef, value, dialectName)
			if err != nil {
				return ListResult{}, err
			}
		}
		if operator == query.Like || operator == query.ILike {
			parsed = "%" + strings.TrimSpace(value) + "%"
		}
		filterClauses = append(filterClauses, filterClause{field: field, operator: operator, value: parsed})
	}
	sort.Slice(filterClauses, func(i, j int) bool {
		if filterClauses[i].field == filterClauses[j].field {
			return filterClauses[i].operator < filterClauses[j].operator
		}
		return filterClauses[i].field < filterClauses[j].field
	})

	buildBase := func() *query.Builder {
		builder := query.New(dialectName).From(table)
		for _, filter := range filterClauses {
			builder.Where(strings.ToLower(filter.field), filter.operator, filter.value)
		}
		if search := strings.TrimSpace(options.Search); search != "" {
			searchFields := append([]string(nil), definition.SearchFields...)
			if definition.TitleField != "" {
				searchFields = append(searchFields, definition.TitleField)
			}
			seen := map[string]bool{"name": true}
			builder.WhereGroup(func(group *query.Builder) {
				group.Where("name", query.ILike, "%"+search+"%")
				for _, field := range searchFields {
					if fieldDef, ok := fields[field]; !ok || !isTextSearchField(fieldDef) || seen[field] {
						continue
					}
					seen[field] = true
					group.OrWhere(strings.ToLower(field), query.ILike, "%"+search+"%")
				}
			})
		}
		return builder
	}

	countQuery, err := buildBase().CountAll("total").Compile()
	if err != nil {
		return ListResult{}, diagnostics.Capture(fmt.Errorf("compile physical document count: %w", err))
	}
	var total int
	if err := r.sqlDB.QueryRowContext(ctx, countQuery.SQL, countQuery.Args...).Scan(&total); err != nil {
		return ListResult{}, diagnostics.Capture(fmt.Errorf("count physical documents: %w", err))
	}

	listBuilder := buildBase().Select(selectFields...).OrderBy(strings.ToLower(sortField), direction).OrderBy("name", query.Asc).Limit(options.Limit).Offset(options.Offset)
	listQuery, err := listBuilder.Compile()
	if err != nil {
		return ListResult{}, diagnostics.Capture(fmt.Errorf("compile physical document list: %w", err))
	}
	rows, err := r.sqlDB.QueryContext(ctx, listQuery.SQL, listQuery.Args...)
	if err != nil {
		return ListResult{}, diagnostics.Capture(fmt.Errorf("query physical documents: %w", err))
	}
	defer rows.Close()

	items := make([]Document, 0, options.Limit)
	for rows.Next() {
		values := make([]any, len(selectFields))
		dest := make([]any, len(selectFields))
		for i := range values {
			dest[i] = &values[i]
		}
		if err := rows.Scan(dest...); err != nil {
			return ListResult{}, diagnostics.Capture(fmt.Errorf("scan physical document: %w", err))
		}
		item := Document{DocType: definition.Name, Values: make(map[string]any, len(fields))}
		item.Name = asString(values[0])
		item.Owner = asString(values[1])
		item.CreatedAt = asTime(values[2])
		item.UpdatedAt = asTime(values[3])
		item.Revision = asInt(values[4])
		item.DocStatus = asInt(values[5])
		for i, field := range definition.Fields {
			if field.Fieldtype == "Table" {
				continue
			}
			columnIndex := 6
			for j := 0; j < i; j++ {
				if definition.Fields[j].Fieldtype != "Table" {
					columnIndex++
				}
			}
			decoded, err := decodeValue(field, values[columnIndex])
			if err != nil {
				return ListResult{}, diagnostics.Capture(fmt.Errorf("decode %s.%s: %w", definition.Name, field.Fieldname, err))
			}
			if decoded != nil {
				item.Values[field.Fieldname] = decoded
			}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, diagnostics.Capture(fmt.Errorf("iterate physical documents: %w", err))
	}
	return ListResult{Items: items, Total: total, Limit: options.Limit, Offset: options.Offset}, nil
}

func asString(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(normalizeSQLValue(value))
}

func asInt(value any) int {
	if value == nil {
		return 0
	}
	switch v := value.(type) {
	case int64:
		return int(v)
	case int32:
		return int(v)
	case int:
		return v
	case []byte:
		var n int
		_, _ = fmt.Sscan(string(v), &n)
		return n
	default:
		var n int
		_, _ = fmt.Sscan(fmt.Sprint(v), &n)
		return n
	}
}

func rawBytes(value any) []byte {
	switch v := value.(type) {
	case []byte:
		return v
	case string:
		return []byte(v)
	default:
		return []byte(fmt.Sprint(v))
	}
}

func normalizeSQLValue(value any) any {
	if bytes, ok := value.([]byte); ok {
		return string(bytes)
	}
	return value
}

func parseListFilterKey(key string) (string, query.Operator, error) {
	parts := strings.SplitN(key, "__", 2)
	field := strings.TrimSpace(parts[0])
	if field == "" {
		return "", "", fmt.Errorf("filter field is required")
	}
	if len(parts) == 1 || parts[1] == "eq" {
		return field, query.Equal, nil
	}
	operators := map[string]query.Operator{
		"ne": query.NotEqual, "gt": query.GreaterThan, "gte": query.GreaterEqual,
		"lt": query.LessThan, "lte": query.LessEqual, "like": query.Like, "ilike": query.ILike,
	}
	operator, ok := operators[parts[1]]
	if !ok {
		return "", "", fmt.Errorf("unsupported filter operator %q", parts[1])
	}
	return field, operator, nil
}

func validateFilterOperator(fieldType string, operator query.Operator) error {
	textField := fieldType == "Data" || fieldType == "SmallText" || fieldType == "Text" || fieldType == "Link" || fieldType == "Select"
	numericField := fieldType == "Int" || fieldType == "Float" || fieldType == "Currency"
	orderedField := numericField || fieldType == "Date" || fieldType == "Datetime"
	switch operator {
	case query.Equal, query.NotEqual:
		return nil
	case query.GreaterThan, query.GreaterEqual, query.LessThan, query.LessEqual:
		if orderedField {
			return nil
		}
	case query.Like, query.ILike:
		if textField {
			return nil
		}
	}
	return fmt.Errorf("operator %q is not supported for field type %s", operator, fieldType)
}

func parseListFilter(field metadata.Field, value string, dialectName query.Dialect) (any, error) {
	switch field.Fieldtype {
	case "Int":
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("filter %s must be an integer", field.Fieldname)
		}
		return parsed, nil
	case "Float", "Currency":
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return nil, fmt.Errorf("filter %s must be numeric", field.Fieldname)
		}
		return parsed, nil
	case "Check":
		parsed, err := strconv.ParseBool(value)
		if err == nil {
			return parsed, nil
		}
		if value == "1" {
			return true, nil
		}
		if value == "0" {
			return false, nil
		}
		return nil, fmt.Errorf("filter %s must be boolean", field.Fieldname)
	case "Date":
		parsed, err := time.Parse("2006-01-02", value)
		if err != nil {
			return nil, fmt.Errorf("filter %s must be YYYY-MM-DD", field.Fieldname)
		}
		if dialectName == query.SQLite {
			return value, nil
		}
		return parsed, nil
	case "Datetime":
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			return nil, fmt.Errorf("filter %s must be RFC3339", field.Fieldname)
		}
		if dialectName == query.SQLite {
			return value, nil
		}
		return parsed, nil
	default:
		return value, nil
	}
}
