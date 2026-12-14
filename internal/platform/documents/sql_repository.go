package documents

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"database/sql"

	"github.com/incurl/nodra-desk/internal/platform/metadata"
	"github.com/incurl/nodra-desk/internal/platform/schema"
)

// SQLRepository stores documents in metadata-defined tbl_<doctype> tables.
// The tables must have been created by the schema migration service first.
type SQLRepository struct {
	db       *sql.DB
	metadata *metadata.Service
	dialect  schema.SQLDialect
	mapper   *schema.Mapper
}

// NewSQLRepository creates a physical-table document repository.
func NewSQLRepository(db *sql.DB, metadataService *metadata.Service, dialect schema.SQLDialect) (*SQLRepository, error) {
	if db == nil {
		return nil, errors.New("document SQL database is required")
	}
	if metadataService == nil {
		return nil, errors.New("document metadata service is required")
	}
	if dialect == nil {
		return nil, errors.New("document SQL dialect is required")
	}
	return &SQLRepository{db: db, metadata: metadataService, dialect: dialect, mapper: schema.NewMapper()}, nil
}

func (r *SQLRepository) Create(ctx context.Context, doc Document) error {
	def, mapped, err := r.definition(doc.DocType)
	if err != nil { return err }
	if def.IsVirtual || def.IsSingle { return fmt.Errorf("DocType %q does not support physical document records", doc.DocType) }
	if def.IsChild { return fmt.Errorf("child DocType %q cannot be created as a top-level document", doc.DocType) }
	if err := validateStorageValues(def, doc.Values); err != nil { return err }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin document transaction: %w", err) }
	defer tx.Rollback()
	now := time.Now().UTC()
	id, err := r.insertRecord(ctx, tx, mapped.Table, doc.Name, doc.Owner, now, now, 1, doc.DocStatus, doc.Values, nil)
	if err != nil { return fmt.Errorf("insert %s: %w", doc.DocType, err) }
	for _, relation := range mapped.ChildRelations {
		rows, present := doc.Values[relation.Fieldname]
		if !present { continue }
		if err := r.replaceChildren(ctx, tx, doc.DocType, id, doc.Owner, relation, rows); err != nil {
			return fmt.Errorf("insert child rows for %s.%s: %w", doc.DocType, relation.Fieldname, err)
		}
	}
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit document transaction: %w", err) }
	return nil
}

func (r *SQLRepository) Get(ctx context.Context, docType, name string) (Document, error) {
	def, mapped, err := r.definition(docType)
	if err != nil { return Document{}, err }
	if def.IsVirtual || def.IsSingle { return Document{}, fmt.Errorf("DocType %q does not support physical document records", docType) }
	row, err := r.selectRecord(ctx, r.db, mapped.Table, name)
	if err != nil { return Document{}, err }
	for _, relation := range mapped.ChildRelations {
		rows, err := r.loadChildren(ctx, r.db, relation, row.id)
		if err != nil { return Document{}, fmt.Errorf("load child rows for %s.%s: %w", docType, relation.Fieldname, err) }
		row.values[relation.Fieldname] = rows
	}
	return Document{Name: row.name, DocType: docType, Owner: row.owner, Values: row.values, DocStatus: row.docStatus, CreatedAt: row.createdAt, UpdatedAt: row.updatedAt, Revision: row.revision}, nil
}

func (r *SQLRepository) Update(ctx context.Context, doc Document) error {
	def, mapped, err := r.definition(doc.DocType)
	if err != nil { return err }
	if err := validateStorageValues(def, doc.Values); err != nil { return err }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin document transaction: %w", err) }
	defer tx.Rollback()
	current, err := r.selectRecord(ctx, tx, mapped.Table, doc.Name)
	if err != nil { return err }
	now := time.Now().UTC()
	if err := r.updateRecord(ctx, tx, mapped.Table, doc, current.revision, now); err != nil { return err }
	for _, relation := range mapped.ChildRelations {
		rows, present := doc.Values[relation.Fieldname]
		if !present { continue }
		if err := r.deleteChildren(ctx, tx, relation, current.id); err != nil { return err }
		if err := r.replaceChildren(ctx, tx, doc.DocType, current.id, doc.Owner, relation, rows); err != nil {
			return fmt.Errorf("replace child rows for %s.%s: %w", doc.DocType, relation.Fieldname, err)
		}
	}
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit document transaction: %w", err) }
	return nil
}

func (r *SQLRepository) Delete(ctx context.Context, docType, name string) error {
	_, mapped, err := r.definition(docType)
	if err != nil { return err }
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil { return fmt.Errorf("begin document transaction: %w", err) }
	defer tx.Rollback()
	current, err := r.selectRecord(ctx, tx, mapped.Table, name)
	if err != nil { return err }
	for _, relation := range mapped.ChildRelations {
		if err := r.deleteChildren(ctx, tx, relation, current.id); err != nil { return err }
	}
	table, _ := r.quote(mapped.Table.Name)
	qname, _ := r.quote("name")
	query := "DELETE FROM " + table + " WHERE " + qname + " = " + r.placeholder(1)
	result, err := tx.ExecContext(ctx, query, name)
	if err != nil { return fmt.Errorf("delete document: %w", err) }
	count, err := result.RowsAffected()
	if err != nil { return err }
	if count == 0 { return ErrNotFound }
	if err := tx.Commit(); err != nil { return fmt.Errorf("commit document deletion: %w", err) }
	return nil
}

type sqlQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

type storedRecord struct {
	id int64
	name, owner string
	createdAt, updatedAt time.Time
	revision, docStatus int
	values map[string]any
}

func (r *SQLRepository) definition(name string) (metadata.Definition, schema.DocTypeSchema, error) {
	item, err := r.metadata.GetPublished(name)
	if err != nil { return metadata.Definition{}, schema.DocTypeSchema{}, err }
	def := metadata.Normalize(item.Definition)
	mapped, err := r.mapper.Map(def)
	if err != nil { return metadata.Definition{}, schema.DocTypeSchema{}, err }
	return def, mapped, nil
}

func (r *SQLRepository) insertRecord(ctx context.Context, tx *sql.Tx, table schema.TableSchema, name, owner string, created, updated time.Time, revision, status int, values map[string]any, systemValues map[string]any) (int64, error) {
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	args := []any{name, nullableString(owner), created, updated, revision, status}
	for _, col := range table.Columns {
        if col.Name == "id" { continue }
        if col.System {
            if value, ok := systemValues[col.Name]; ok { columns = append(columns, col.Name); args = append(args, value) }
            continue
        }
		value, ok := values[col.Fieldname]
		if !ok { continue }
		columns = append(columns, col.Name)
		encoded, err := encodeStorageValue(col.DataType, value)
		if err != nil { return 0, fmt.Errorf("field %s: %w", col.Fieldname, err) }
		args = append(args, encoded)
	}
	quoted := make([]string, len(columns))
	for i, col := range columns { q, err := r.quote(col); if err != nil { return 0, err }; quoted[i] = q }
	marks := make([]string, len(args))
	for i := range args { marks[i] = r.placeholder(i+1) }
	tbl, err := r.quote(table.Name); if err != nil { return 0, err }
	query := "INSERT INTO " + tbl + " (" + strings.Join(quoted, ", ") + ") VALUES (" + strings.Join(marks, ", ") + ")"
	if r.dialect.Name() == schema.DialectPostgres {
		var id int64
		err := tx.QueryRowContext(ctx, query+" RETURNING "+mustQuote(r, "id"), args...).Scan(&id)
		return id, err
	}
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil { return 0, err }
	return result.LastInsertId()
}

func (r *SQLRepository) updateRecord(ctx context.Context, tx *sql.Tx, table schema.TableSchema, doc Document, currentRevision int, now time.Time) error {
	sets := []string{}
	args := []any{}
	add := func(column string, value any) error {
		q, err := r.quote(column); if err != nil { return err }
		args = append(args, value)
		sets = append(sets, q+" = "+r.placeholder(len(args)))
		return nil
	}
	if err := add("owner", nullableString(doc.Owner)); err != nil { return err }
	if err := add("updated_at", now); err != nil { return err }
	if err := add("revision", currentRevision+1); err != nil { return err }
	if err := add("docstatus", doc.DocStatus); err != nil { return err }
	for _, col := range table.Columns {
		if col.System || col.Name == "id" { continue }
		value, ok := doc.Values[col.Fieldname]; if !ok { continue }
		encoded, err := encodeStorageValue(col.DataType, value); if err != nil { return fmt.Errorf("field %s: %w", col.Fieldname, err) }
		if err := add(col.Name, encoded); err != nil { return err }
	}
	tbl, err := r.quote(table.Name); if err != nil { return err }
	qname, err := r.quote("name"); if err != nil { return err }
	args = append(args, doc.Name)
	query := "UPDATE "+tbl+" SET "+strings.Join(sets, ", ")+" WHERE "+qname+" = "+r.placeholder(len(args))
	result, err := tx.ExecContext(ctx, query, args...)
	if err != nil { return fmt.Errorf("update document: %w", err) }
	count, err := result.RowsAffected(); if err != nil { return err }
	if count == 0 { return ErrNotFound }
	return nil
}

func (r *SQLRepository) selectRecord(ctx context.Context, q sqlQueryer, table schema.TableSchema, name string) (storedRecord, error) {
	columns := []string{"id", "name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	for _, col := range table.Columns { if !col.System && col.Name != "id" { columns = append(columns, col.Name) } }
	quoted := make([]string, len(columns))
	for i, col := range columns { v, err := r.quote(col); if err != nil { return storedRecord{}, err }; quoted[i] = v }
	tbl, err := r.quote(table.Name); if err != nil { return storedRecord{}, err }
	qname, err := r.quote("name"); if err != nil { return storedRecord{}, err }
	query := "SELECT "+strings.Join(quoted, ", ")+" FROM "+tbl+" WHERE "+qname+" = "+r.placeholder(1)
	row := q.QueryRowContext(ctx, query, name)
	raw := make([]any, len(columns)); dest := make([]any, len(columns))
	for i := range raw { dest[i] = &raw[i] }
	if err := row.Scan(dest...); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return storedRecord{}, ErrNotFound }
		return storedRecord{}, fmt.Errorf("read document: %w", err)
	}
	record := storedRecord{values: make(map[string]any)}
	record.id = asInt64(raw[0]); record.name = asString(raw[1]); record.owner = asString(raw[2])
	record.createdAt = asTime(raw[3]); record.updatedAt = asTime(raw[4]); record.revision = int(asInt64(raw[5])); record.docStatus = int(asInt64(raw[6]))
	for i, col := range table.Columns {
		if col.System || col.Name == "id" { continue }
		record.values[col.Fieldname] = decodeStorageValue(col.DataType, raw[columnPosition(table, col.Name)])
		_ = i
	}
	return record, nil
}

func columnPosition(table schema.TableSchema, name string) int {
	pos := 7
	for _, col := range table.Columns { if col.System || col.Name == "id" { continue }; if col.Name == name { return pos }; pos++ }
	return pos
}

func (r *SQLRepository) replaceChildren(ctx context.Context, tx *sql.Tx, parentType string, parentID int64, owner string, relation schema.ChildRelationSchema, raw any) error {
	items, err := childItems(raw); if err != nil { return err }
	childDef, childSchema, err := r.definition(relation.ChildDocType); if err != nil { return fmt.Errorf("load child DocType %q: %w", relation.ChildDocType, err) }
	if !childDef.IsChild { return fmt.Errorf("DocType %q used by Table field %q is not marked is_child", childDef.Name, relation.Fieldname) }
	if len(childSchema.ChildRelations) > 0 { return fmt.Errorf("nested Table fields are not supported for child DocType %q", childDef.Name) }
	for idx, values := range items {
		if err := validateStorageValues(childDef, values); err != nil { return fmt.Errorf("row %d: %w", idx, err) }
		childName, err := newChildName(); if err != nil { return err }
		_, err = r.insertRecord(ctx, tx, childSchema.Table, childName, owner, time.Now().UTC(), time.Now().UTC(), 1, 0, values, map[string]any{"parent_id": parentID, "parent_doctype": parentType, "parent_field": relation.Fieldname, "idx": idx})
		if err != nil { return fmt.Errorf("insert child row %d: %w", idx, err) }
	}
	return nil
}

func (r *SQLRepository) loadChildren(ctx context.Context, q sqlQueryer, relation schema.ChildRelationSchema, parentID int64) ([]map[string]any, error) {
	_, childSchema, err := r.definition(relation.ChildDocType); if err != nil { return nil, err }
	table, _ := r.quote(childSchema.Table.Name)
	parentIDCol, _ := r.quote("parent_id"); parentTypeCol, _ := r.quote("parent_doctype"); parentFieldCol, _ := r.quote("parent_field"); orderCol, _ := r.quote("idx")
	query := "SELECT "+parentColumns(r, childSchema.Table)+" FROM "+table+" WHERE "+parentIDCol+" = "+r.placeholder(1)+" AND "+parentTypeCol+" = "+r.placeholder(2)+" AND "+parentFieldCol+" = "+r.placeholder(3)+" ORDER BY "+orderCol
	rows, err := q.QueryContext(ctx, query, parentID, relation.ParentDocType, relation.Fieldname); if err != nil { return nil, err }
	defer rows.Close()
	var result []map[string]any
	for rows.Next() {
		values, err := scanChildRow(rows, childSchema.Table); if err != nil { return nil, err }
		result = append(result, values)
	}
	if err := rows.Err(); err != nil { return nil, err }
	if result == nil { result = []map[string]any{} }
	return result, nil
}

func scanChildRow(rows *sql.Rows, table schema.TableSchema) (map[string]any, error) {
	cols := []schema.ColumnSchema{}
	for _, col := range table.Columns { if !col.System && col.Name != "id" { cols = append(cols, col) } }
	raw := make([]any, len(cols)); dest := make([]any, len(cols)); for i := range raw { dest[i] = &raw[i] }
	if err := rows.Scan(dest...); err != nil { return nil, err }
	values := make(map[string]any, len(cols)); for i, col := range cols { values[col.Fieldname] = decodeStorageValue(col.DataType, raw[i]) }
	return values, nil
}

func parentColumns(r *SQLRepository, table schema.TableSchema) string {
	cols := []string{}
	for _, col := range table.Columns { if !col.System && col.Name != "id" { q, _ := r.quote(col.Name); cols = append(cols, q) } }
	return strings.Join(cols, ", ")
}

func (r *SQLRepository) deleteChildren(ctx context.Context, tx *sql.Tx, relation schema.ChildRelationSchema, parentID int64) error {
	_, childSchema, err := r.definition(relation.ChildDocType); if err != nil { return err }
	table, err := r.quote(childSchema.Table.Name); if err != nil { return err }
	pid, _ := r.quote("parent_id"); ptype, _ := r.quote("parent_doctype"); pfield, _ := r.quote("parent_field")
	query := "DELETE FROM "+table+" WHERE "+pid+" = "+r.placeholder(1)+" AND "+ptype+" = "+r.placeholder(2)+" AND "+pfield+" = "+r.placeholder(3)
	_, err = tx.ExecContext(ctx, query, parentID, relation.ParentDocType, relation.Fieldname)
	return err
}

func (r *SQLRepository) quote(value string) (string, error) { return r.dialect.QuoteIdentifier(value) }
func (r *SQLRepository) placeholder(n int) string { if r.dialect.Name() == schema.DialectPostgres { return fmt.Sprintf("$%d", n) }; return "?" }
func mustQuote(r *SQLRepository, value string) string { q, _ := r.quote(value); return q }
func assignments(cols, marks []string) []string { out := make([]string, len(cols)); for i := range cols { out[i] = cols[i]+" = "+marks[i] }; return out }

func validateStorageValues(def metadata.Definition, values map[string]any) error {
	allowed := make(map[string]bool, len(def.Fields))
	for _, field := range def.Fields { allowed[field.Fieldname] = true }
	for key := range values {
		if !allowed[key] { return fmt.Errorf("DocType %q has no field %q", def.Name, key) }
	}
	return nil
}

func childItems(raw any) ([]map[string]any, error) {
	if raw == nil { return nil, nil }
	switch values := raw.(type) {
	case []map[string]any: return values, nil
	case []any:
		out := make([]map[string]any, 0, len(values))
		for i, value := range values {
			item, ok := value.(map[string]any); if !ok { return nil, fmt.Errorf("child row %d must be an object", i) }
			out = append(out, item)
		}
		return out, nil
	default: return nil, fmt.Errorf("Table value must be an array of objects, got %T", raw)
	}
}

func encodeStorageValue(kind schema.DataType, value any) (any, error) {
	if value == nil { return nil, nil }
	if kind == schema.TypeJSON { body, err := json.Marshal(value); if err != nil { return nil, err }; return string(body), nil }
	switch value.(type) {
	case map[string]any, []any, []map[string]any:
		body, err := json.Marshal(value); if err != nil { return nil, err }; return string(body), nil
	}
	return value, nil
}

func decodeStorageValue(kind schema.DataType, value any) any {
	if value == nil { return nil }
	if kind == schema.TypeBoolean {
		switch v := value.(type) { case bool: return v; case int64: return v != 0; case int: return v != 0; case []byte: return string(v) == "1" || strings.EqualFold(string(v), "true"); case string: return v == "1" || strings.EqualFold(v, "true") }
	}
	if kind == schema.TypeJSON {
		var raw []byte
		switch v := value.(type) { case []byte: raw = v; case string: raw = []byte(v) }
		if kind == schema.TypeJSON { var out any; if json.Unmarshal(raw, &out) == nil { return out }; return string(raw) }
	}
	if b, ok := value.([]byte); ok { return string(b) }
	return value
}
func nullableString(v string) any { if v == "" { return nil }; return v }
func asString(v any) string { if v == nil { return "" }; if b, ok := v.([]byte); ok { return string(b) }; return fmt.Sprint(v) }
func asInt64(v any) int64 { switch n := v.(type) { case int64: return n; case int: return int64(n); case []byte: var x int64; fmt.Sscan(string(n), &x); return x; case string: var x int64; fmt.Sscan(n, &x); return x }; return 0 }
func asTime(v any) time.Time { switch x := v.(type) { case time.Time: return x; case string: t, _ := time.Parse(time.RFC3339Nano, x); if t.IsZero() { t, _ = time.Parse("2006-01-02 15:04:05", x) }; return t; case []byte: return asTime(string(x)) }; return time.Time{} }
func newChildName() (string, error) { var b [12]byte; if _, err := rand.Read(b[:]); err != nil { return "", err }; return "ROW-"+hex.EncodeToString(b[:]), nil }


var _ Store = (*SQLRepository)(nil)
