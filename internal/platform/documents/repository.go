package documents

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

var (
	ErrNotFound = errors.New("document not found")
	ErrConflict = errors.New("document was changed by another operation")
)

type publishedMetadata interface {
	GetPublished(name string) (metadata.VersionedDefinition, error)
	ListPublished() []metadata.VersionedDefinition
}

// Repository persists each DocType in its own metadata-defined SQL table.
type Repository struct {
	db       *sql.DB
	metadata publishedMetadata
	dialect  schema.SQLDialect
}

func NewRepository(db *sql.DB, metadataService publishedMetadata, dialect schema.SQLDialect) *Repository {
	return &Repository{db: db, metadata: metadataService, dialect: dialect}
}

type sqlExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type fieldBinding struct {
	field  metadata.Field
	column string
}

func (r *Repository) check() error {
	if r == nil || r.db == nil || r.metadata == nil || r.dialect == nil {
		return errors.New("typed document repository is not configured")
	}
	return nil
}

func (r *Repository) definition(docType string) (metadata.Definition, []fieldBinding, []fieldBinding, error) {
	if err := r.check(); err != nil {
		return metadata.Definition{}, nil, nil, err
	}
	published, err := r.metadata.GetPublished(docType)
	if err != nil {
		return metadata.Definition{}, nil, nil, fmt.Errorf("load DocType %q metadata: %w", docType, err)
	}
	definition := metadata.Normalize(published.Definition)
	if definition.Name != docType || definition.IsVirtual || definition.IsSingle {
		return metadata.Definition{}, nil, nil, fmt.Errorf("DocType %q is not a persisted document type", docType)
	}
	var scalar, children []fieldBinding
	for _, field := range definition.Fields {
		binding := fieldBinding{field: field, column: schema.ColumnName(field.FieldID)}
		if field.Fieldtype == "Table" {
			children = append(children, binding)
		} else {
			scalar = append(scalar, binding)
		}
	}
	return definition, scalar, children, nil
}

func (r *Repository) quote(identifier string) (string, error) {
	return r.dialect.QuoteIdentifier(identifier)
}

func (r *Repository) bind(index int) string {
	if r.dialect.Name() == schema.DialectPostgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// EnsureNamingSeriesTable creates the shared counter table used for atomic
// naming-series allocation. It is framework infrastructure, not a DocType table.
func (r *Repository) EnsureNamingSeriesTable(ctx context.Context) error {
	if err := r.check(); err != nil { return err }
	_, err := r.db.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tbl_naming_series (series TEXT PRIMARY KEY, current_value BIGINT NOT NULL)")
	if err != nil { return fmt.Errorf("initialize naming series counters: %w", err) }
	return nil
}

// NextName allocates the next identifier for a published series. The counter
// increment is a single database upsert, safe across concurrent processes.
func (r *Repository) NextName(ctx context.Context, docType string) (string, error) {
	definition, _, _, err := r.definition(docType)
	if err != nil { return "", err }
	if definition.NamingRule != "series" || strings.Count(definition.NamingSeries, "#") == 0 {
		return "", fmt.Errorf("DocType %q does not define series naming", docType)
	}
	pattern := definition.NamingSeries
	var sequence int64
	query := "INSERT INTO tbl_naming_series (series, current_value) VALUES ("+r.bind(1)+", 1) " +
		"ON CONFLICT (series) DO UPDATE SET current_value = current_value + 1 RETURNING current_value"
	if err := r.db.QueryRowContext(ctx, query, pattern).Scan(&sequence); err != nil {
		return "", fmt.Errorf("allocate naming series for %s: %w", docType, err)
	}
	width := strings.Count(pattern, "#")
	number := fmt.Sprintf("%0*d", width, sequence)
	return strings.ReplaceAll(pattern, strings.Repeat("#", width), number), nil
}

func (r *Repository) Create(ctx context.Context, doc Document) error {
	if err := r.check(); err != nil { return err }
	definition, fields, children, err := r.definition(doc.DocType)
	if err != nil { return err }
	if doc.Revision < 1 { doc.Revision = 1 }
	now := time.Now().UTC()
	if doc.CreatedAt.IsZero() { doc.CreatedAt = now }
	if doc.UpdatedAt.IsZero() { doc.UpdatedAt = now }
	if doc.Name == "" { return errors.New("document name is required") }

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin document create: %w", err) }
	defer tx.Rollback()
	id, err := r.insert(ctx, tx, definition, fields, doc, nil)
	if err != nil { return err }
	if err := r.writeChildren(ctx, tx, doc.DocType, id, doc.Name, children, doc.Values); err != nil { return err }
	return tx.Commit()
}

func (r *Repository) insert(ctx context.Context, exec sqlExecutor, definition metadata.Definition, fields []fieldBinding, doc Document, parent *childParent) (int64, error) {
	table, err := r.quote(schema.TableName(doc.DocType))
	if err != nil { return 0, err }
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	values := []any{doc.Name, doc.Owner, doc.CreatedAt, doc.UpdatedAt, doc.Revision, doc.DocStatus}
	for _, field := range fields {
		columns = append(columns, field.column)
		values = append(values, fieldValue(doc.Values, field.field))
	}
	if parent != nil {
		columns = append(columns, "parent_doctype", "parent_id", "parent_field", "idx")
		values = append(values, parent.docType, parent.id, parent.field, parent.index)
	}
	quoted := make([]string, len(columns))
	marks := make([]string, len(columns))
	for i, column := range columns {
		quoted[i], err = r.quote(column); if err != nil { return 0, err }
		marks[i] = r.bind(i+1)
		values[i], err = encodeFieldValue(values[i], fieldTypeForColumn(fields, column))
		if err != nil { return 0, fmt.Errorf("encode %s.%s: %w", doc.DocType, column, err) }
	}
	query := "INSERT INTO " + table + " (" + strings.Join(quoted, ",") + ") VALUES (" + strings.Join(marks, ",") + ")"
	if _, err := exec.ExecContext(ctx, query, values...); err != nil {
		return 0, fmt.Errorf("insert %s %q: %w", doc.DocType, doc.Name, err)
	}
	nameColumn, _ := r.quote("name")
	var id int64
	if err := exec.QueryRowContext(ctx, "SELECT id FROM "+table+" WHERE "+nameColumn+" = "+r.bind(1), doc.Name).Scan(&id); err != nil {
		return 0, fmt.Errorf("resolve inserted %s ID: %w", doc.DocType, err)
	}
	return id, nil
}

type childParent struct {
	docType string
	id      int64
	field   string
	index   int
}

func fieldTypeForColumn(fields []fieldBinding, column string) string {
	for _, field := range fields { if field.column == column { return field.field.Fieldtype } }
	return ""
}

func fieldValue(values map[string]any, field metadata.Field) any {
	if values == nil { return field.Default }
	value, ok := values[field.Fieldname]
	if !ok { return field.Default }
	return value
}

func encodeFieldValue(value any, fieldType string) (any, error) {
	if value == nil { return nil, nil }
	switch fieldType {
	case "JSON":
		data, err := json.Marshal(value)
		return string(data), err
	case "Check":
		switch v := value.(type) {
		case bool: return v, nil
		case float64: return v != 0, nil
		case int: return v != 0, nil
		}
	}
	return value, nil
}

func decodeFieldValue(value any, fieldType string) any {
	if value == nil { return nil }
	switch raw := value.(type) {
	case []byte:
		return decodeFieldValue(string(raw), fieldType)
	case string:
		if fieldType == "JSON" {
			var decoded any
			if json.Unmarshal([]byte(raw), &decoded) == nil { return decoded }
		}
		if fieldType == "Check" { return raw == "1" || strings.EqualFold(raw, "true") }
		return raw
	case int64:
		if fieldType == "Check" { return raw != 0 }
		if fieldType == "Float" || fieldType == "Currency" { return float64(raw) }
		return raw
	case bool:
		return raw
	case float64:
		return raw
	default:
		return value
	}
}

func (r *Repository) Get(ctx context.Context, docType, name string) (Document, error) {
	definition, fields, children, err := r.definition(docType)
	if err != nil { return Document{}, err }
	table, err := r.quote(schema.TableName(docType)); if err != nil { return Document{}, err }
	columns := []string{"id", "name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	for _, field := range fields { columns = append(columns, field.column) }
	quoted := make([]string, len(columns))
	for i, column := range columns { quoted[i], err = r.quote(column); if err != nil { return Document{}, err } }
	query := "SELECT "+strings.Join(quoted, ",")+" FROM "+table+" WHERE "+quoted[1]+" = "+r.bind(1)
	row := r.db.QueryRowContext(ctx, query, name)
	values := make([]any, len(columns))
	dest := make([]any, len(columns))
	for i := range values { dest[i] = &values[i] }
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return Document{}, ErrNotFound }
		return Document{}, fmt.Errorf("get %s %q: %w", docType, name, err)
	}
	doc := Document{DocType: docType, Values: make(map[string]any), Revision: 1}
	doc.Name = asString(values[1]); doc.Owner = asString(values[2])
	doc.CreatedAt = asTime(values[3]); doc.UpdatedAt = asTime(values[4])
	doc.Revision = asInt(values[5]); doc.DocStatus = asInt(values[6])
	id := asInt64(values[0])
	for i, field := range fields { doc.Values[field.field.Fieldname] = decodeFieldValue(values[7+i], field.field.Fieldtype) }
	if err := r.readChildren(ctx, docType, id, children, doc.Values); err != nil { return Document{}, err }
	_ = definition
	return doc, nil
}

func (r *Repository) readChildren(ctx context.Context, parentType string, parentID int64, relations []fieldBinding, values map[string]any) error {
	for _, relation := range relations {
		childType, _ := relation.field.Options.(string)
		childDef, childFields, nested, err := r.definition(childType)
		if err != nil { return err }
		table, err := r.quote(schema.TableName(childType)); if err != nil { return err }
		columns := []string{"id", "name", "owner", "created_at", "updated_at", "revision", "docstatus"}
		for _, field := range childFields { columns = append(columns, field.column) }
		quoted := make([]string, len(columns))
		for i, column := range columns { quoted[i], err = r.quote(column); if err != nil { return err } }
		parentCol, _ := r.quote("parent_id"); parentTypeCol, _ := r.quote("parent_doctype"); parentFieldCol, _ := r.quote("parent_field"); idxCol, _ := r.quote("idx")
		query := "SELECT "+strings.Join(quoted, ",")+" FROM "+table+" WHERE "+parentTypeCol+" = "+r.bind(1)+" AND "+parentCol+" = "+r.bind(2)+" AND "+parentFieldCol+" = "+r.bind(3)+" ORDER BY "+idxCol+" ASC"
		rows, err := r.db.QueryContext(ctx, query, parentType, parentID, relation.field.Fieldname)
		if err != nil { return fmt.Errorf("read child rows for %s.%s: %w", parentType, relation.field.Fieldname, err) }
		items := make([]any, 0)
		childIDs := make([]int64, 0)
		for rows.Next() {
			raw := make([]any, len(columns)); dest := make([]any, len(columns))
			for i := range raw { dest[i] = &raw[i] }
			if err := rows.Scan(dest...); err != nil { rows.Close(); return err }
			item := map[string]any{"name": asString(raw[1])}
			for i, field := range childFields { item[field.field.Fieldname] = decodeFieldValue(raw[7+i], field.field.Fieldtype) }
			items = append(items, item)
			childIDs = append(childIDs, asInt64(raw[0]))
		}
		if err := rows.Err(); err != nil { rows.Close(); return err }
		rows.Close()
		for i, childID := range childIDs {
			if len(nested) > 0 { if err := r.readChildren(ctx, childType, childID, nested, items[i].(map[string]any)); err != nil { return err } }
		}
		values[relation.field.Fieldname] = items
		_ = childDef; _ = nested
	}
	return nil
}

func (r *Repository) writeChildren(ctx context.Context, tx *sql.Tx, parentType string, parentID int64, parentName string, relations []fieldBinding, values map[string]any) error {
	for _, relation := range relations {
		childType, ok := relation.field.Options.(string)
		if !ok || strings.TrimSpace(childType) == "" { return fmt.Errorf("Table field %s has no child DocType", relation.field.Fieldname) }
		childDef, childFields, childRelations, err := r.definition(childType)
		if err != nil { return err }
		table, err := r.quote(schema.TableName(childType)); if err != nil { return err }
		parentCol, _ := r.quote("parent_id"); parentTypeCol, _ := r.quote("parent_doctype"); parentFieldCol, _ := r.quote("parent_field")
		nameCol, _ := r.quote("name")
		existingRows, err := tx.QueryContext(ctx, "SELECT "+nameCol+" FROM "+table+" WHERE "+parentTypeCol+" = "+r.bind(1)+" AND "+parentCol+" = "+r.bind(2)+" AND "+parentFieldCol+" = "+r.bind(3), parentType, parentID, relation.field.Fieldname)
		if err != nil { return fmt.Errorf("load existing child identities for %s.%s: %w", parentType, relation.field.Fieldname, err) }
		existingNames := make(map[string]bool)
		for existingRows.Next() {
			var existingName string
			if err := existingRows.Scan(&existingName); err != nil { existingRows.Close(); return err }
			existingNames[existingName] = true
		}
		if err := existingRows.Err(); err != nil { existingRows.Close(); return err }
		existingRows.Close()
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+parentTypeCol+" = "+r.bind(1)+" AND "+parentCol+" = "+r.bind(2)+" AND "+parentFieldCol+" = "+r.bind(3), parentType, parentID, relation.field.Fieldname); err != nil {
			return fmt.Errorf("replace child rows for %s.%s: %w", parentType, relation.field.Fieldname, err)
		}
		rawItems, _ := values[relation.field.Fieldname].([]any)
		if rawItems == nil {
			if typed, ok := values[relation.field.Fieldname].([]map[string]any); ok { rawItems = make([]any, len(typed)); for i := range typed { rawItems[i] = typed[i] } }
		}
		seenNames := make(map[string]bool, len(rawItems))
		for index, raw := range rawItems {
			item, ok := raw.(map[string]any)
			if !ok { return fmt.Errorf("%s.%s[%d] must be an object", parentType, relation.field.Fieldname, index) }
			name := asString(item["name"])
			if name != "" {
				if !existingNames[name] {
					return fmt.Errorf("%s.%s[%d]: child identity %q does not belong to this parent", parentType, relation.field.Fieldname, index, name)
				}
				if seenNames[name] {
					return fmt.Errorf("%s.%s[%d]: duplicate child identity %q", parentType, relation.field.Fieldname, index, name)
				}
				seenNames[name] = true
			} else {
				name = fmt.Sprintf("%s:%s:%d", parentName, relation.field.Fieldname, index+1)
			}
			childValues := make(map[string]any, len(item))
			for key, value := range item {
				if key != "name" { childValues[key] = value }
			}
			child := Document{DocType: childType, Name: name, Owner: "", Values: childValues, Revision: 1, DocStatus: 0, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
			parent := &childParent{docType: parentType, id: parentID, field: relation.field.Fieldname, index: index+1}
			childID, err := r.insert(ctx, tx, childDef, childFields, child, parent)
			if err != nil { return err }
			if len(childRelations) > 0 {
				if err := r.writeChildren(ctx, tx, childType, childID, child.Name, childRelations, child.Values); err != nil { return err }
			}
		}
	}
	return nil
}

func (r *Repository) List(ctx context.Context, docType string, options ListOptions) ([]Document, int, error) {
	if _, _, _, err := r.definition(docType); err != nil { return nil, 0, err }
	if options.Limit == 0 { options.Limit = 50 }
	if options.Limit < 1 || options.Limit > 500 || options.Offset < 0 { return nil, 0, errors.New("limit must be between 1 and 500 and offset cannot be negative") }
	if len(options.Search) > 120 { return nil, 0, errors.New("search term is too long") }
	table, err := r.quote(schema.TableName(docType)); if err != nil { return nil, 0, err }
	nameCol, _ := r.quote("name"); ownerCol, _ := r.quote("owner"); statusCol, _ := r.quote("docstatus")
	where := []string{}; args := []any{}
	add := func(column, value string) { args = append(args, value); where = append(where, column+" = "+r.bind(len(args))) }
	if options.Search != "" { args = append(args, "%"+options.Search+"%"); where = append(where, nameCol+" LIKE "+r.bind(len(args))) }
	if options.Owner != "" { add(ownerCol, options.Owner) }
	if options.DocStatus != nil { args = append(args, *options.DocStatus); where = append(where, statusCol+" = "+r.bind(len(args))) }
	clause := ""; if len(where)>0 { clause = " WHERE "+strings.Join(where, " AND ") }
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+clause, args...).Scan(&total); err != nil { return nil, 0, fmt.Errorf("count %s documents: %w", docType, err) }
	sortColumns := map[string]string{"":"updated_at","updated_at":"updated_at","name":"name","created_at":"created_at","docstatus":"docstatus","revision":"revision"}
	sortName, ok := sortColumns[options.SortBy]; if !ok { return nil, 0, fmt.Errorf("unsupported document sort field %q", options.SortBy) }
	sortCol, _ := r.quote(sortName)
	direction := "ASC"; if options.Descending || options.SortBy == "" { direction = "DESC" }
	args = append(args, options.Limit); limitMark := r.bind(len(args))
	args = append(args, options.Offset); offsetMark := r.bind(len(args))
	query := "SELECT "+nameCol+" FROM "+table+clause+" ORDER BY "+sortCol+" "+direction+", "+nameCol+" ASC LIMIT "+limitMark+" OFFSET "+offsetMark
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil { return nil, 0, fmt.Errorf("list %s documents: %w", docType, err) }
	names := []string{}
	for rows.Next() { var name string; if err := rows.Scan(&name); err != nil { rows.Close(); return nil, 0, err }; names = append(names, name) }
	if err := rows.Err(); err != nil { rows.Close(); return nil, 0, err }; rows.Close()
	items := make([]Document, 0, len(names))
	for _, name := range names { doc, err := r.Get(ctx, docType, name); if err != nil { return nil, 0, err }; items = append(items, doc) }
	return items, total, nil
}

func (r *Repository) Update(ctx context.Context, doc Document) error {
	_, fields, children, err := r.definition(doc.DocType)
	if err != nil { return err }
	if doc.Revision < 1 { return errors.New("document revision must be at least 1") }
	table, err := r.quote(schema.TableName(doc.DocType)); if err != nil { return err }
	tx, err := r.db.BeginTx(ctx, nil); if err != nil { return err }; defer tx.Rollback()
	sets := []string{}; args := []any{}
	add := func(column string, value any) error {
		quoted, err := r.quote(column); if err != nil { return err }
		args = append(args, value); sets = append(sets, quoted+" = "+r.bind(len(args))); return nil
	}
	if err := add("owner", doc.Owner); err != nil { return err }
	if err := add("updated_at", time.Now().UTC()); err != nil { return err }
	if err := add("docstatus", doc.DocStatus); err != nil { return err }
	for _, field := range fields {
		value, err := encodeFieldValue(fieldValue(doc.Values, field.field), field.field.Fieldtype); if err != nil { return err }
		if err := add(field.column, value); err != nil { return err }
	}
	args = append(args, doc.Revision+1)
	revisionCol, _ := r.quote("revision")
	sets = append(sets, revisionCol+" = "+r.bind(len(args)))
	nameCol, _ := r.quote("name"); args = append(args, doc.Name); nameMark := r.bind(len(args))
	args = append(args, doc.Revision); revisionMark := r.bind(len(args))
	result, err := tx.ExecContext(ctx, "UPDATE "+table+" SET "+strings.Join(sets, ",")+" WHERE "+nameCol+" = "+nameMark+" AND "+revisionCol+" = "+revisionMark, args...)
	if err != nil { return fmt.Errorf("update %s %q: %w", doc.DocType, doc.Name, err) }
	affected, err := result.RowsAffected(); if err != nil { return err }
	if affected == 0 {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+nameCol+" = "+r.bind(1)+")", doc.Name).Scan(&exists); err != nil { return err }
		if !exists { return ErrNotFound }; return ErrConflict
	}
	var id int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM "+table+" WHERE "+nameCol+" = "+r.bind(1), doc.Name).Scan(&id); err != nil { return err }
	if err := r.writeChildren(ctx, tx, doc.DocType, id, doc.Name, children, doc.Values); err != nil { return err }
	return tx.Commit()
}

func (r *Repository) Delete(ctx context.Context, docType, name string) error {
	return r.delete(ctx, docType, name, nil, nil)
}

// DeleteDraft deletes a draft only if the stored revision still matches the
// revision read by the caller. The revision and docstatus predicates are
// enforced by the DELETE itself, closing the read/check/delete race.
func (r *Repository) DeleteDraft(ctx context.Context, docType, name string, revision int) error {
	if revision < 1 {
		return errors.New("document revision must be at least 1")
	}
	draft := 0
	return r.delete(ctx, docType, name, &revision, &draft)
}

func (r *Repository) delete(ctx context.Context, docType, name string, revision, status *int) error {
	_, _, _, err := r.definition(docType)
	if err != nil { return err }
	table, err := r.quote(schema.TableName(docType)); if err != nil { return err }
	nameCol, _ := r.quote("name")
	revisionCol, _ := r.quote("revision")
	statusCol, _ := r.quote("docstatus")
	tx, err := r.db.BeginTx(ctx, nil); if err != nil { return err }; defer tx.Rollback()
	var id int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM "+table+" WHERE "+nameCol+" = "+r.bind(1), name).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return ErrNotFound }; return err
	}
	if err := r.deleteChildren(ctx, tx, docType, id); err != nil { return err }
	query := "DELETE FROM "+table+" WHERE "+nameCol+" = "+r.bind(1)
	args := []any{name}
	if revision != nil {
		args = append(args, *revision)
		query += " AND "+revisionCol+" = "+r.bind(len(args))
	}
	if status != nil {
		args = append(args, *status)
		query += " AND "+statusCol+" = "+r.bind(len(args))
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil { return fmt.Errorf("delete %s %q: %w", docType, name, err) }
	affected, err := result.RowsAffected(); if err != nil { return err }
	if affected == 0 {
		if revision != nil || status != nil {
			var exists bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+nameCol+" = "+r.bind(1)+")", name).Scan(&exists); err != nil { return err }
			if !exists { return ErrNotFound }
			return ErrConflict
		}
		return ErrNotFound
	}
	return tx.Commit()
}

func (r *Repository) deleteChildren(ctx context.Context, tx *sql.Tx, parentType string, parentID int64) error {
	_, _, relations, err := r.definition(parentType)
	if err != nil { return err }
	for _, relation := range relations {
		childType, ok := relation.field.Options.(string)
		if !ok || strings.TrimSpace(childType) == "" { return fmt.Errorf("Table field %s has no child DocType", relation.field.Fieldname) }
		table, err := r.quote(schema.TableName(childType)); if err != nil { return err }
		parentTypeCol, _ := r.quote("parent_doctype"); parentIDCol, _ := r.quote("parent_id"); parentFieldCol, _ := r.quote("parent_field")
		query := "SELECT id FROM "+table+" WHERE "+parentTypeCol+" = "+r.bind(1)+" AND "+parentIDCol+" = "+r.bind(2)+" AND "+parentFieldCol+" = "+r.bind(3)
		rows, err := tx.QueryContext(ctx, query, parentType, parentID, relation.field.Fieldname)
		if err != nil { return fmt.Errorf("find child rows for %s.%s: %w", parentType, relation.field.Fieldname, err) }
		ids := []int64{}
		for rows.Next() { var id int64; if err := rows.Scan(&id); err != nil { rows.Close(); return err }; ids = append(ids,id) }
		if err := rows.Err(); err != nil { rows.Close(); return err }; rows.Close()
		for _, id := range ids { if err := r.deleteChildren(ctx, tx, childType, id); err != nil { return err } }
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+parentTypeCol+" = "+r.bind(1)+" AND "+parentIDCol+" = "+r.bind(2)+" AND "+parentFieldCol+" = "+r.bind(3), parentType, parentID, relation.field.Fieldname); err != nil {
			return fmt.Errorf("delete child rows for %s.%s: %w", parentType, relation.field.Fieldname, err)
		}
	}
	return nil
}

func asString(value any) string {
	switch v := value.(type) { case nil: return ""; case string: return v; case []byte: return string(v); default: return fmt.Sprint(v) }
}
func asInt(value any) int { return int(asInt64(value)) }
func asInt64(value any) int64 {
	switch v := value.(type) { case int64: return v; case int: return int64(v); case []byte: var n int64; _,_ = fmt.Sscan(string(v), &n); return n; case string: var n int64; _,_ = fmt.Sscan(v, &n); return n; case float64: return int64(v); default: return 0 }
}
func asTime(value any) time.Time {
	switch v := value.(type) {
	case time.Time:
		return v
	case []byte:
		return asTime(string(v))
	case string:
		layouts := []string{
			time.RFC3339Nano,
			"2006-01-02 15:04:05.999999999 -0700 MST",
			"2006-01-02 15:04:05 -0700 MST",
			"2006-01-02 15:04:05.999999999 -07:00",
			"2006-01-02 15:04:05 -07:00",
			"2006-01-02 15:04:05.999999999",
			"2006-01-02 15:04:05",
		}
		for _, layout := range layouts {
			if parsed, err := time.Parse(layout, v); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}

type legacyDocument struct {
	name, docType, owner string
	values map[string]any
	docStatus, revision int
	createdAt, updatedAt time.Time
}

// MigrateLegacyDocuments moves every row from the former generic documents
// table into its metadata-defined tbl_* table. The legacy table is dropped
// only after all destination rows have been verified in the same transaction.
func (r *Repository) MigrateLegacyDocuments(ctx context.Context) error {
	if err := r.check(); err != nil { return err }
	var exists bool
	var err error
	if r.dialect.Name() == schema.DialectPostgres {
		err = r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = 'documents')").Scan(&exists)
	} else {
		err = r.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'documents')").Scan(&exists)
	}
	if err != nil { return fmt.Errorf("inspect legacy documents table: %w", err) }
	if !exists { return nil }

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin legacy document migration: %w", err) }
	defer tx.Rollback()
	valuesColumn, _ := r.quote("values")
	rows, err := tx.QueryContext(ctx, "SELECT name, doctype, owner, "+valuesColumn+", docstatus, created_at, updated_at, revision FROM documents ORDER BY id")
	if err != nil { return fmt.Errorf("read legacy documents: %w", err) }
	legacy := make([]legacyDocument, 0)
	for rows.Next() {
		var item legacyDocument
		var rawValues, rawCreatedAt, rawUpdatedAt any
		if err := rows.Scan(&item.name, &item.docType, &item.owner, &rawValues, &item.docStatus, &rawCreatedAt, &rawUpdatedAt, &item.revision); err != nil {
			rows.Close(); return fmt.Errorf("scan legacy document: %w", err)
		}
		item.createdAt, item.updatedAt = asTime(rawCreatedAt), asTime(rawUpdatedAt)
		item.values = map[string]any{}
		if rawValues != nil {
			var data []byte
			switch v := rawValues.(type) { case []byte: data = v; case string: data = []byte(v); default: data, err = json.Marshal(v) }
			if err != nil { rows.Close(); return fmt.Errorf("encode legacy document %q values: %w", item.name, err) }
			if len(data) > 0 {
				if err := json.Unmarshal(data, &item.values); err != nil { rows.Close(); return fmt.Errorf("decode legacy document %q values: %w", item.name, err) }
			}
		}
		legacy = append(legacy, item)
	}
	if err := rows.Err(); err != nil { rows.Close(); return err }
	rows.Close()

	for _, old := range legacy {
		definition, fields, children, err := r.definition(old.docType)
		if err != nil { return fmt.Errorf("migrate legacy %s %q: %w", old.docType, old.name, err) }
		table, err := r.quote(schema.TableName(old.docType)); if err != nil { return err }
		nameCol, _ := r.quote("name")
		var alreadyExists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+nameCol+" = "+r.bind(1)+")", old.name).Scan(&alreadyExists); err != nil {
			return fmt.Errorf("check migrated %s %q: %w", old.docType, old.name, err)
		}
		if alreadyExists {
			return fmt.Errorf("cannot safely migrate legacy %s %q: destination row already exists", old.docType, old.name)
		}
		doc := Document{Name: old.name, DocType: old.docType, Owner: old.owner, Values: old.values, DocStatus: old.docStatus, Revision: old.revision, CreatedAt: old.createdAt, UpdatedAt: old.updatedAt}
		if doc.Revision < 1 { doc.Revision = 1 }
		if doc.CreatedAt.IsZero() { doc.CreatedAt = time.Now().UTC() }
		if doc.UpdatedAt.IsZero() { doc.UpdatedAt = doc.CreatedAt }
		id, err := r.insert(ctx, tx, definition, fields, doc, nil)
		if err != nil { return err }
		if err := r.writeChildren(ctx, tx, old.docType, id, old.name, children, old.values); err != nil { return err }
	}
	// Verify every source identity has a corresponding typed destination row.
	for _, old := range legacy {
		table, err := r.quote(schema.TableName(old.docType)); if err != nil { return err }
		nameCol, _ := r.quote("name")
		var found bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM "+table+" WHERE "+nameCol+" = "+r.bind(1)+")", old.name).Scan(&found); err != nil { return err }
		if !found { return fmt.Errorf("legacy migration verification failed for %s %q", old.docType, old.name) }
	}
	if _, err := tx.ExecContext(ctx, "DROP TABLE documents"); err != nil {
		return fmt.Errorf("drop verified legacy documents table: %w", err)
	}
	return tx.Commit()
}
