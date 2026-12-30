package documents

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/incurl/nodra-desk/platform/metadata"
)

// UpdateWithTransaction updates a document and runs beforePersist inside the
// same SQL transaction. Any callback or persistence error rolls back both.
func (r *Repository) UpdateWithTransaction(
	ctx context.Context,
	definition metadata.Definition,
	doc Document,
	beforePersist func(*sql.Tx) error,
	childDefinitions ...map[string]metadata.Definition,
) error {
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
	if err != nil {
		return fmt.Errorf("begin transactional document update: %w", err)
	}
	defer tx.Rollback()

	if beforePersist != nil {
		if err := beforePersist(tx); err != nil {
			return fmt.Errorf("transactional document callback: %w", err)
		}
	}

	assignments := []string{
		"owner = " + r.placeholder(1),
		"updated_at = " + r.currentTimestamp(),
		"revision = revision + 1",
		"docstatus = " + r.placeholder(2),
	}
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
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("check document after revision conflict: %w", err)
		}
		return ErrRevisionConflict
	}

	if len(childDefinitions) > 0 {
		var parentID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), doc.Name).Scan(&parentID); err != nil {
			return fmt.Errorf("resolve parent row id: %w", err)
		}
		if err := r.replaceChildRows(ctx, tx, definition, parentID, doc.Values, childDefinitions[0]); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transactional document update: %w", err)
	}
	return nil
}
