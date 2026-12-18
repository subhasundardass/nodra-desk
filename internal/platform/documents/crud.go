package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"entgo.io/ent/dialect"
	"errors"
	"fmt"
	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/query"
	"strconv"
	"strings"
	"time"
)

// CreatePhysical writes a document to its generated DocType table.
func (r *Repository) CreatePhysical(ctx context.Context, definition metadata.Definition, doc Document) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validatePhysicalDefinition(definition); err != nil {
		return err
	}
	if err := validatePhysicalDocument(definition, doc); err != nil {
		return err
	}
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	values := []any{doc.Name, nullableString(doc.Owner), time.Now().UTC(), time.Now().UTC(), 1, doc.DocStatus}
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		value, ok := doc.Values[field.Fieldname]
		if !ok {
			value = field.Default
		}
		encoded, err := encodePhysicalValue(field, value)
		if err != nil {
			return fmt.Errorf("encode %s: %w", field.Fieldname, err)
		}
		columns = append(columns, physicalColumn(field.Fieldname))
		values = append(values, encoded)
	}
	marks := make([]string, len(values))
	for i := range values {
		marks[i] = r.placeholder(i + 1)
	}
	statement := "INSERT INTO " + quotePhysicalTable(definition.Name) + " (" + quotePhysicalColumns(columns) + ") VALUES (" + strings.Join(marks, ", ") + ")"
	if _, err := r.sqlDB.ExecContext(ctx, statement, values...); err != nil {
		return fmt.Errorf("create physical %s %q: %w", definition.Name, doc.Name, err)
	}
	return nil
}

// GetPhysical reads a document and its scalar fields from the generated table.
func (r *Repository) GetPhysical(ctx context.Context, definition metadata.Definition, name string) (Document, error) {
	if r == nil || r.sqlDB == nil {
		return Document{}, errors.New("physical document database is not configured")
	}
	if err := validatePhysicalDefinition(definition); err != nil {
		return Document{}, err
	}
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	for _, field := range definition.Fields {
		if field.Fieldtype != "Table" {
			columns = append(columns, physicalColumn(field.Fieldname))
		}
	}
	statement := "SELECT " + quotePhysicalColumns(columns) + " FROM " + quotePhysicalTable(definition.Name) + " WHERE name = " + r.placeholder(1)
	row := r.sqlDB.QueryRowContext(ctx, statement, name)
	raw := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range raw {
		dest[i] = &raw[i]
	}
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Document{}, ErrNotFound
		}
		return Document{}, fmt.Errorf("get physical %s %q: %w", definition.Name, name, err)
	}
	doc := Document{DocType: definition.Name, Name: asString(raw[0]), Owner: asString(raw[1]), CreatedAt: asTime(raw[2]), UpdatedAt: asTime(raw[3]), Revision: asInt(raw[4]), DocStatus: asInt(raw[5]), Values: make(map[string]any)}
	index := 6
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		value, err := decodePhysicalValue(field, raw[index])
		if err != nil {
			return Document{}, fmt.Errorf("decode %s.%s: %w", definition.Name, field.Fieldname, err)
		}
		if value != nil {
			doc.Values[field.Fieldname] = value
		}
		index++
	}
	return doc, nil
}

// UpdatePhysical updates a document with optimistic revision checking.
func (r *Repository) UpdatePhysical(ctx context.Context, definition metadata.Definition, doc Document) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validatePhysicalDefinition(definition); err != nil {
		return err
	}
	if err := validatePhysicalDocument(definition, doc); err != nil {
		return err
	}
	assignments := []string{"owner = " + r.placeholder(1), "updated_at = " + r.currentTimestamp(), "revision = revision + 1", "docstatus = " + r.placeholder(2)}
	args := []any{nullableString(doc.Owner), doc.DocStatus}
	position := 3
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		encoded, err := encodePhysicalValue(field, doc.Values[field.Fieldname])
		if err != nil {
			return fmt.Errorf("encode %s: %w", field.Fieldname, err)
		}
		assignments = append(assignments, quotePhysicalColumn(physicalColumn(field.Fieldname))+" = "+r.placeholder(position))
		args = append(args, encoded)
		position++
	}
	args = append(args, doc.Name, doc.Revision)
	statement := "UPDATE " + quotePhysicalTable(definition.Name) + " SET " + strings.Join(assignments, ", ") +
		" WHERE name = " + r.placeholder(position) + " AND revision = " + r.placeholder(position+1)
	result, err := r.sqlDB.ExecContext(ctx, statement, args...)
	if err != nil {
		return fmt.Errorf("update physical %s %q: %w", definition.Name, doc.Name, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		_, err := r.GetPhysical(ctx, definition, doc.Name)
		if errors.Is(err, ErrNotFound) {
			return ErrNotFound
		}
		return ErrRevisionConflict
	}
	doc.Revision++
	return nil
}

// DeletePhysical removes a document from its generated table.
func (r *Repository) DeletePhysical(ctx context.Context, definition metadata.Definition, name string) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validatePhysicalDefinition(definition); err != nil {
		return err
	}
	result, err := r.sqlDB.ExecContext(ctx, "DELETE FROM "+quotePhysicalTable(definition.Name)+" WHERE name = "+r.placeholder(1), name)
	if err != nil {
		return fmt.Errorf("delete physical %s %q: %w", definition.Name, name, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// SearchLinkOptionsPhysical searches the target DocType's physical table.
func (r *Repository) SearchLinkOptionsPhysical(ctx context.Context, definition metadata.Definition, queryText string, limit int) ([]LinkOption, error) {
	if r == nil || r.sqlDB == nil {
		return nil, errors.New("physical document database is not configured")
	}
	if err := validatePhysicalDefinition(definition); err != nil {
		return nil, err
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("lookup limit must be between 1 and 100")
	}
	fields := []string{"name"}
	if definition.TitleField != "" && definition.TitleField != "name" {
		fields = append(fields, definition.TitleField)
	}
	fields = append(fields, definition.SearchFields...)
	seen := map[string]bool{"name": true}
	valid := make([]string, 0, len(fields))
	for _, field := range fields {
		if seen[field] {
			continue
		}
		if !isPhysicalField(definition, field) {
			return nil, fmt.Errorf("unknown lookup field %q", field)
		}
		seen[field] = true
		fieldDef := findPhysicalField(definition, field)
		if isTextSearchField(fieldDef) {
			valid = append(valid, field)
		}
	}
	pattern := "%" + escapeLike(strings.TrimSpace(queryText)) + "%"
	dialectName := query.SQLite
	if r.dialect == dialect.Postgres {
		dialectName = query.Postgres
	}
	builder := query.New(dialectName).From(physicalTable(definition.Name)).Select("name")
	if definition.TitleField != "" && definition.TitleField != "name" {
		builder.Select("name", physicalColumn(definition.TitleField))
	}
	builder.WhereGroup(func(group *query.Builder) {
		group.Where("name", query.ILike, pattern)
		for _, field := range valid {
			group.OrWhere(physicalColumn(field), query.ILike, pattern)
		}
	})
	result, err := builder.OrderBy("name", query.Asc).Limit(limit).Compile()
	if err != nil {
		return nil, err
	}
	rows, err := r.sqlDB.QueryContext(ctx, result.SQL, result.Args...)
	if err != nil {
		return nil, fmt.Errorf("search physical link options: %w", err)
	}
	defer rows.Close()
	options := make([]LinkOption, 0)
	for rows.Next() {
		var name string
		var label sql.NullString
		if definition.TitleField != "" && definition.TitleField != "name" {
			if err := rows.Scan(&name, &label); err != nil {
				return nil, err
			}
		} else {
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}
		}
		option := LinkOption{Value: name, Label: name}
		if label.Valid && strings.TrimSpace(label.String) != "" {
			option.Label = label.String
			option.Description = name
		}
		options = append(options, option)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return options, nil
}

var ErrRevisionConflict = errors.New("document was modified by another operation")

func validatePhysicalDefinition(def metadata.Definition) error {
	if err := def.Validate(); err != nil {
		return fmt.Errorf("invalid physical DocType definition: %w", err)
	}
	if strings.TrimSpace(def.Name) == "" || def.IsChild || def.IsVirtual || def.IsSingle {
		return errors.New("a stored, non-child, non-single DocType is required")
	}
	for _, field := range def.Fields {
		if field.Fieldtype == "Table" {
			return fmt.Errorf("DocType %q contains Table field %q; physical child-row storage must be enabled before using physical CRUD", def.Name, field.Fieldname)
		}
	}
	return nil
}
func isPhysicalField(def metadata.Definition, name string) bool {
	for _, field := range def.Fields {
		if field.Fieldname == name && field.Fieldtype != "Table" {
			return true
		}
	}
	return false
}
func findPhysicalField(def metadata.Definition, name string) metadata.Field {
	for _, field := range def.Fields {
		if field.Fieldname == name {
			return field
		}
	}
	return metadata.Field{}
}
func isTextSearchField(field metadata.Field) bool {
	switch field.Fieldtype {
	case "Data", "SmallText", "Text", "Link", "Select":
		return true
	default:
		return false
	}
}
func physicalTable(name string) string      { return "tbl_" + strings.ToLower(name) }
func physicalColumn(name string) string     { return strings.ToLower(name) }
func quotePhysicalTable(name string) string { return quotePhysicalColumn(physicalTable(name)) }
func quotePhysicalColumns(columns []string) string {
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quotePhysicalColumn(column)
	}
	return strings.Join(quoted, ", ")
}
func quotePhysicalColumn(name string) string { return "\"" + strings.ToLower(name) + "\"" }
func (r *Repository) placeholder(index int) string {
	if r.dialect == dialect.Postgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}
func (r *Repository) currentTimestamp() string {
	if r.dialect == dialect.Postgres {
		return "CURRENT_TIMESTAMP"
	}
	return "CURRENT_TIMESTAMP"
}
func nullableString(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
func escapeLike(value string) string {
	return strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(value)
}
func encodePhysicalValue(field metadata.Field, value any) (any, error) {
	if value == nil { return nil, nil }
	if info, ok := metadata.LookupFieldType(field.Fieldtype); ok && info.EncodeValue != nil {
		return info.EncodeValue(field, value)
	}
	if field.Fieldtype == "JSON" {
		return json.Marshal(value)
	}
	switch field.Fieldtype {
	case "Int":
		switch v := value.(type) {
		case int:
			return int64(v), nil
		case int8:
			return int64(v), nil
		case int16:
			return int64(v), nil
		case int32:
			return int64(v), nil
		case int64:
			return v, nil
		case uint:
			return int64(v), nil
		case uint8:
			return int64(v), nil
		case uint16:
			return int64(v), nil
		case uint32:
			return int64(v), nil
		case uint64:
			return int64(v), nil
		case float32:
			return int64(v), nil
		case float64:
			return int64(v), nil
		case json.Number:
			return v.Int64()
		default:
			parsed, err := strconv.ParseInt(fmt.Sprint(v), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("expected integer, got %T", value)
			}
			return parsed, nil
		}
	case "Float", "Currency":
		switch v := value.(type) {
		case float32:
			return float64(v), nil
		case float64:
			return v, nil
		case int:
			return float64(v), nil
		case int8:
			return float64(v), nil
		case int16:
			return float64(v), nil
		case int32:
			return float64(v), nil
		case int64:
			return float64(v), nil
		case uint:
			return float64(v), nil
		case uint8:
			return float64(v), nil
		case uint16:
			return float64(v), nil
		case uint32:
			return float64(v), nil
		case uint64:
			return float64(v), nil
		case json.Number:
			return v.Float64()
		default:
			parsed, err := strconv.ParseFloat(fmt.Sprint(v), 64)
			if err != nil {
				return nil, fmt.Errorf("expected number, got %T", value)
			}
			return parsed, nil
		}
	case "Date":
		if text, ok := value.(string); ok {
			if _, err := time.Parse("2006-01-02", text); err != nil {
				return nil, err
			}
			return text, nil
		}
	case "Datetime":
		if text, ok := value.(string); ok {
			if _, err := time.Parse(time.RFC3339, text); err != nil {
				return nil, err
			}
			return text, nil
		}
	case "Check":
		if _, ok := value.(bool); !ok {
			return nil, fmt.Errorf("expected boolean, got %T", value)
		}
	}
	if v, ok := value.(time.Time); ok {
		return v.UTC(), nil
	}
	return value, nil
}
func decodePhysicalValue(field metadata.Field, value any) (any, error) {
	if value == nil { return nil, nil }
	if info, ok := metadata.LookupFieldType(field.Fieldtype); ok && info.DecodeValue != nil {
		return info.DecodeValue(field, value)
	}
	switch field.Fieldtype {
	case "JSON":
		var decoded any
		if err := json.Unmarshal(rawBytes(value), &decoded); err != nil {
			return nil, err
		}
		return decoded, nil
	case "Int":
		return asInt(value), nil
	case "Float", "Currency":
		switch v := value.(type) {
		case float64:
			return v, nil
		case float32:
			return float64(v), nil
		case int64:
			return float64(v), nil
		case int:
			return float64(v), nil
		default:
			parsed, err := strconv.ParseFloat(fmt.Sprint(normalizeSQLValue(value)), 64)
			if err != nil {
				return nil, err
			}
			return parsed, nil
		}
	case "Check":
		switch v := value.(type) {
		case bool:
			return v, nil
		case int64:
			return v != 0, nil
		case int:
			return v != 0, nil
		case []byte:
			return len(v) > 0 && (v[0] == '1' || strings.EqualFold(string(v), "true")), nil
		case string:
			return v == "1" || strings.EqualFold(v, "true"), nil
		default:
			return nil, fmt.Errorf("unsupported boolean value %T", value)
		}
	default:
		return normalizeSQLValue(value), nil
	}
}

func validatePhysicalDocument(definition metadata.Definition, doc Document) error {
	if doc.DocType != definition.Name {
		return fmt.Errorf("document DocType %q does not match physical table %q", doc.DocType, definition.Name)
	}
	if strings.TrimSpace(doc.Name) == "" {
		return errors.New("document name is required")
	}
	for field := range doc.Values {
		if !isPhysicalField(definition, field) {
			return fmt.Errorf("unknown physical field %q for DocType %q", field, definition.Name)
		}
	}
	return nil
}
