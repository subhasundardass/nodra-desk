package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"entgo.io/ent/dialect"
	"errors"
	"fmt"
	"github.com/incurl/nodra-desk/platform/metadata"
	"github.com/incurl/nodra-desk/platform/query"
	"strconv"
	"strings"
	"time"
)

// Create writes a document to its generated DocType table.
func (r *Repository) Create(ctx context.Context, definition metadata.Definition, doc Document, childDefinitions ...map[string]metadata.Definition) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
		return err
	}
	if err := validateStoredDocument(definition, doc); err != nil {
		return err
	}
	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin create transaction: %w", err) }
	defer tx.Rollback()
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
		encoded, err := encodeValue(field, value)
		if err != nil {
			return fmt.Errorf("encode %s: %w", field.Fieldname, err)
		}
		columns = append(columns, columnName(field.Fieldname))
		values = append(values, encoded)
	}
	marks := make([]string, len(values))
	for i := range values {
		marks[i] = r.placeholder(i + 1)
	}
	statement := "INSERT INTO " + quoteTable(definition.Name) + " (" + quoteColumns(columns) + ") VALUES (" + strings.Join(marks, ", ") + ")"
	if _, err := tx.ExecContext(ctx, statement, values...); err != nil {
		return fmt.Errorf("create physical %s %q: %w", definition.Name, doc.Name, err)
	}
	if len(childDefinitions) > 0 {
		var parentID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), doc.Name).Scan(&parentID); err != nil {
			return fmt.Errorf("resolve parent row id: %w", err)
		}
		if err := r.replaceChildRows(ctx, tx, definition, parentID, doc.Values, childDefinitions[0]); err != nil { return err }
	}
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit create transaction: %w", err) }
	return nil
}

// Get reads a document and its scalar fields from the generated table.
func (r *Repository) Get(ctx context.Context, definition metadata.Definition, name string, childDefinitions ...map[string]metadata.Definition) (Document, error) {
	if r == nil || r.sqlDB == nil {
		return Document{}, errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
		return Document{}, err
	}
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	for _, field := range definition.Fields {
		if field.Fieldtype != "Table" {
			columns = append(columns, columnName(field.Fieldname))
		}
	}
	statement := "SELECT " + quoteColumns(columns) + " FROM " + quoteTable(definition.Name) + " WHERE name = " + r.placeholder(1)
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
	var parentID int64
	if len(childDefinitions) > 0 {
		if err := r.sqlDB.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), name).Scan(&parentID); err != nil { return Document{}, fmt.Errorf("resolve parent row id: %w", err) }
	}
	index := 6
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		value, err := decodeValue(field, raw[index])
		if err != nil {
			return Document{}, fmt.Errorf("decode %s.%s: %w", definition.Name, field.Fieldname, err)
		}
		if value != nil {
			doc.Values[field.Fieldname] = value
		}
		index++
	}
	if len(childDefinitions) > 0 {
		if err := r.loadChildRows(ctx, definition, parentID, doc.Values, childDefinitions[0]); err != nil { return Document{}, err }
	}
	return doc, nil
}

// Update updates a document with optimistic revision checking.
func (r *Repository) Update(ctx context.Context, definition metadata.Definition, doc Document, childDefinitions ...map[string]metadata.Definition) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
		return err
	}
	if err := validateStoredDocument(definition, doc); err != nil {
		return err
	}
	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin update transaction: %w", err) }
	defer tx.Rollback()
	assignments := []string{"owner = " + r.placeholder(1), "updated_at = " + r.currentTimestamp(), "revision = revision + 1", "docstatus = " + r.placeholder(2)}
	args := []any{nullableString(doc.Owner), doc.DocStatus}
	position := 3
	for _, field := range definition.Fields {
		if field.Fieldtype == "Table" {
			continue
		}
		encoded, err := encodeValue(field, doc.Values[field.Fieldname])
		if err != nil {
			return fmt.Errorf("encode %s: %w", field.Fieldname, err)
		}
		assignments = append(assignments, quoteColumn(columnName(field.Fieldname))+" = "+r.placeholder(position))
		args = append(args, encoded)
		position++
	}
	args = append(args, doc.Name, doc.Revision)
	statement := "UPDATE " + quoteTable(definition.Name) + " SET " + strings.Join(assignments, ", ") +
		" WHERE name = " + r.placeholder(position) + " AND revision = " + r.placeholder(position+1)
	result, err := tx.ExecContext(ctx, statement, args...)
	if err != nil {
		return fmt.Errorf("update physical %s %q: %w", definition.Name, doc.Name, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT 1 FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), doc.Name).Scan(&exists); err != nil {
			if errors.Is(err, sql.ErrNoRows) { return ErrNotFound }
			return fmt.Errorf("check document after revision conflict: %w", err)
		}
		return ErrRevisionConflict
	}
	if len(childDefinitions) > 0 {
		var parentID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), doc.Name).Scan(&parentID); err != nil { return fmt.Errorf("resolve parent row id: %w", err) }
		if err := r.replaceChildRows(ctx, tx, definition, parentID, doc.Values, childDefinitions[0]); err != nil { return err }
	}
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit update transaction: %w", err) }
	doc.Revision++
	return nil
}

// Delete removes a document from its generated table.
func (r *Repository) Delete(ctx context.Context, definition metadata.Definition, name string, childDefinitions ...map[string]metadata.Definition) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
		return err
	}
	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin delete transaction: %w", err) }
	defer tx.Rollback()
	if len(childDefinitions) > 0 {
		var parentID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), name).Scan(&parentID); err != nil {
			if errors.Is(err, sql.ErrNoRows) { return ErrNotFound }
			return err
		}
		if err := r.deleteChildRows(ctx, tx, definition, parentID, childDefinitions[0]); err != nil { return err }
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), name)
	if err != nil {
		return fmt.Errorf("delete physical %s %q: %w", definition.Name, name, err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 { return ErrNotFound }
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit delete transaction: %w", err) }
	return nil
}

// SearchLinkOptions searches the target DocType's physical table.
func (r *Repository) SearchLinkOptions(ctx context.Context, definition metadata.Definition, queryText string, limit int) ([]LinkOption, error) {
	if r == nil || r.sqlDB == nil {
		return nil, errors.New("physical document database is not configured")
	}
	if err := validateDefinition(definition); err != nil {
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
		if !isStoredField(definition, field) {
			return nil, fmt.Errorf("unknown lookup field %q", field)
		}
		seen[field] = true
		fieldDef := findStoredField(definition, field)
		if isTextSearchField(fieldDef) {
			valid = append(valid, field)
		}
	}
	pattern := "%" + escapeLike(strings.TrimSpace(queryText)) + "%"
	dialectName := query.SQLite
	if r.dialect == dialect.Postgres {
		dialectName = query.Postgres
	}
	builder := query.New(dialectName).From(tableName(definition.Name)).Select("name")
	if definition.TitleField != "" && definition.TitleField != "name" {
		builder.Select("name", columnName(definition.TitleField))
	}
	builder.WhereGroup(func(group *query.Builder) {
		group.Where("name", query.ILike, pattern)
		for _, field := range valid {
			group.OrWhere(columnName(field), query.ILike, pattern)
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

func validateDefinition(def metadata.Definition) error {
	if err := def.Validate(); err != nil {
		return fmt.Errorf("invalid physical DocType definition: %w", err)
	}
	if strings.TrimSpace(def.Name) == "" || def.IsChild || def.IsVirtual {
		return errors.New("a stored, non-child DocType is required")
	}

	return nil
}
func isStoredField(def metadata.Definition, name string) bool {
	for _, field := range def.Fields {
		if field.Fieldname == name && field.Fieldtype != "Table" {
			return true
		}
	}
	return false
}
func findStoredField(def metadata.Definition, name string) metadata.Field {
	for _, field := range def.Fields {
		if field.Fieldname == name {
			return field
		}
	}
	return metadata.Field{}
}
func isTextSearchField(field metadata.Field) bool {
	info, ok := metadata.LookupFieldType(field.Fieldtype)
	return ok && info.Searchable
}
func tableName(name string) string  { return "tbl_" + strings.ToLower(name) }
func columnName(name string) string { return strings.ToLower(name) }
func quoteTable(name string) string { return quoteColumn(tableName(name)) }
func quoteColumns(columns []string) string {
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteColumn(column)
	}
	return strings.Join(quoted, ", ")
}
func quoteColumn(name string) string { return "\"" + strings.ToLower(name) + "\"" }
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
func encodeValue(field metadata.Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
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
func decodeValue(field metadata.Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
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

func validateStoredDocument(definition metadata.Definition, doc Document) error {
	if doc.DocType != definition.Name {
		return fmt.Errorf("document DocType %q does not match physical table %q", doc.DocType, definition.Name)
	}
	if strings.TrimSpace(doc.Name) == "" {
		return errors.New("document name is required")
	}
	for field := range doc.Values {
		if isStoredField(definition, field) { continue }
		isTable := false
		for _, definitionField := range definition.Fields {
			if definitionField.Fieldname == field && definitionField.Fieldtype == "Table" { isTable = true; break }
		}
		if !isTable { return fmt.Errorf("unknown physical field %q for DocType %q", field, definition.Name) }
	}
	return nil
}


// replaceChildRows atomically replaces all child rows for a parent document.
func (r *Repository) replaceChildRows(ctx context.Context, tx *sql.Tx, parent metadata.Definition, parentID int64, values map[string]any, children map[string]metadata.Definition) error {
	for _, field := range parent.Fields {
		if field.Fieldtype != "Table" { continue }
		childName, _ := field.Options.(string)
		child, ok := children[childName]
		if !ok || !child.IsChild { return fmt.Errorf("published child DocType %q is required for Table field %q", childName, field.Fieldname) }
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+quoteTable(child.Name)+" WHERE parent_id = "+r.placeholder(1)+" AND parent_field = "+r.placeholder(2), parentID, field.Fieldname); err != nil { return fmt.Errorf("replace child rows for %s: %w", field.Fieldname, err) }
		rows, err := normalizeChildRows(values[field.Fieldname])
		if err != nil { return fmt.Errorf("Table field %s: %w", field.Fieldname, err) }
		for index, row := range rows {
			allowed := make(map[string]metadata.Field, len(child.Fields))
			for _, childField := range child.Fields { allowed[childField.Fieldname] = childField }
			for key := range row {
				if _, exists := allowed[key]; !exists { return fmt.Errorf("unknown child field %q in %s row %d", key, field.Fieldname, index) }
			}
			for _, childField := range child.Fields {
				value, exists := row[childField.Fieldname]
				if !exists { value = childField.Default }
				if childField.Required && value == nil { return fmt.Errorf("child field %s is required in %s row %d", childField.Fieldname, field.Fieldname, index) }
			}
			columns := []string{"parent_id", "parent_field", "idx"}
			args := []any{parentID, field.Fieldname, index + 1}
			for _, childField := range child.Fields {
				value, exists := row[childField.Fieldname]
				if !exists { value = childField.Default }
				encoded, err := encodeValue(childField, value)
				if err != nil { return fmt.Errorf("encode child field %s: %w", childField.Fieldname, err) }
				columns = append(columns, columnName(childField.Fieldname)); args = append(args, encoded)
			}
			marks := make([]string, len(args))
			for i := range args { marks[i] = r.placeholder(i+1) }
			stmt := "INSERT INTO "+quoteTable(child.Name)+" ("+quoteColumns(columns)+") VALUES ("+strings.Join(marks, ", ")+")"
			if _, err := tx.ExecContext(ctx, stmt, args...); err != nil { return fmt.Errorf("insert child row %s[%d]: %w", field.Fieldname, index, err) }
		}
	}
	return nil
}

func (r *Repository) loadChildRows(ctx context.Context, parent metadata.Definition, parentID int64, values map[string]any, children map[string]metadata.Definition) error {
	for _, field := range parent.Fields {
		if field.Fieldtype != "Table" { continue }
		childName, _ := field.Options.(string)
		child, ok := children[childName]
		if !ok || !child.IsChild { return fmt.Errorf("published child DocType %q is required for Table field %q", childName, field.Fieldname) }
		columns := make([]string, 0, len(child.Fields))
		for _, f := range child.Fields { columns = append(columns, columnName(f.Fieldname)) }
		selectColumns := "id"
		if len(columns) > 0 { selectColumns = quoteColumns(columns) }
		rows, err := r.sqlDB.QueryContext(ctx, "SELECT "+selectColumns+" FROM "+quoteTable(child.Name)+" WHERE parent_id = "+r.placeholder(1)+" AND parent_field = "+r.placeholder(2)+" ORDER BY idx", parentID, field.Fieldname)
		if err != nil { return fmt.Errorf("load child rows for %s: %w", field.Fieldname, err) }
		items := make([]any, 0)
		for rows.Next() {
			raw := make([]any, len(child.Fields)); dest := make([]any, len(raw))
			for i := range raw { dest[i] = &raw[i] }
			if len(raw) > 0 { if err := rows.Scan(dest...); err != nil { rows.Close(); return err } } else { var ignored int64; if err := rows.Scan(&ignored); err != nil { rows.Close(); return err } }
			item := make(map[string]any, len(child.Fields))
			for i, f := range child.Fields { decoded, err := decodeValue(f, raw[i]); if err != nil { rows.Close(); return err }; if decoded != nil { item[f.Fieldname] = decoded } }
			items = append(items, item)
		}
		if err := rows.Err(); err != nil { rows.Close(); return err }; rows.Close()
		values[field.Fieldname] = items
	}
	return nil
}

func (r *Repository) deleteChildRows(ctx context.Context, tx *sql.Tx, parent metadata.Definition, parentID int64, children map[string]metadata.Definition) error {
	for _, field := range parent.Fields {
		if field.Fieldtype != "Table" { continue }
		childName, _ := field.Options.(string)
		child, ok := children[childName]
		if !ok || !child.IsChild { return fmt.Errorf("published child DocType %q is required for Table field %q", childName, field.Fieldname) }
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+quoteTable(child.Name)+" WHERE parent_id = "+r.placeholder(1)+" AND parent_field = "+r.placeholder(2), parentID, field.Fieldname); err != nil { return err }
	}
	return nil
}

func normalizeChildRows(value any) ([]map[string]any, error) {
	if value == nil { return nil, nil }
	switch rows := value.(type) {
	case []map[string]any:
		return rows, nil
	case []any:
		result := make([]map[string]any, 0, len(rows))
		for i, item := range rows {
			row, ok := item.(map[string]any)
			if !ok { return nil, fmt.Errorf("row %d must be an object", i) }
			result = append(result, row)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("expected an array of child rows, got %T", value)
	}
}
