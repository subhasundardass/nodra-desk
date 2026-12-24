package documents

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/incurl/nodra-desk/platform/metadata"
)

// FormatNameSeries renders date tokens and a single numeric placeholder group.
// The series key includes the rendered date portion, so counters reset naturally
// when a year, month, or day token changes.
func FormatNameSeries(pattern string, at time.Time, number int64) (name, key string, err error) {
	if number < 1 {
		return "", "", errors.New("series number must be positive")
	}
	rendered := strings.NewReplacer(
		"YYYY", at.Format("2006"),
		"YY", at.Format("06"),
		"MM", at.Format("01"),
		"DD", at.Format("02"),
	).Replace(pattern)

	start, end := -1, -1
	for i := 0; i < len(rendered); i++ {
		if rendered[i] != '#' {
			continue
		}
		if start >= 0 && i == end {
			end++
			continue
		}
		if start >= 0 {
			return "", "", errors.New("naming series must contain exactly one consecutive # group")
		}
		start, end = i, i+1
	}
	if start < 0 {
		return "", "", errors.New("naming series must contain a # placeholder")
	}
	width := end - start
	key = rendered
	name = rendered[:start] + fmt.Sprintf("%0*d", width, number) + rendered[end:]
	return name, key, nil
}

// MigrateNameSeries creates the framework-owned sequence table.
func (r *Repository) MigrateNameSeries(ctx context.Context) error {
	if r == nil || r.sqlDB == nil {
		return errors.New("name series database is not configured")
	}
	statement := `CREATE TABLE IF NOT EXISTS name_series (
		doctype TEXT NOT NULL,
		series_key TEXT NOT NULL,
		current_value BIGINT NOT NULL,
		PRIMARY KEY (doctype, series_key)
	)`
	if _, err := r.sqlDB.ExecContext(ctx, statement); err != nil {
		return fmt.Errorf("create name series table: %w", err)
	}
	return nil
}

// CreateWithNameSeries allocates a number and inserts the document in one
// database transaction using its metadata-generated physical table.
func (r *Repository) CreateWithNameSeries(ctx context.Context, definition metadata.Definition, doc Document, childDefinitions ...map[string]metadata.Definition) (string, error) {
	if r == nil || r.sqlDB == nil {
		return "", errors.New("name series database is not configured")
	}
	if definition.NamingRule != "series" {
		return "", errors.New("DocType does not use series naming")
	}
	if strings.TrimSpace(doc.Name) != "" {
		return "", errors.New("document name is generated automatically for this DocType")
	}
	if err := ValidateDocument(doc); err != nil {
		return "", err
	}

	tx, err := r.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("begin name series transaction: %w", err)
	}
	defer tx.Rollback()

	now := time.Now()
	_, key, err := FormatNameSeries(definition.NamingSeries, now, 1)
	if err != nil {
		return "", fmt.Errorf("invalid naming series: %w", err)
	}
	var next int64
	statement := "INSERT INTO name_series (doctype, series_key, current_value) VALUES (" +
		r.placeholder(1) + ", " + r.placeholder(2) + ", 1) " +
		"ON CONFLICT (doctype, series_key) DO UPDATE SET current_value = name_series.current_value + 1 " +
		"RETURNING current_value"
	if err := tx.QueryRowContext(ctx, statement, definition.Name, key).Scan(&next); err != nil {
		return "", fmt.Errorf("allocate %s name series: %w", definition.Name, err)
	}
	doc.Name, _, err = FormatNameSeries(definition.NamingSeries, now, next)
	if err != nil {
		return "", err
	}

	err = insertDocument(ctx, tx, definition, doc, r)
	if err != nil { return "", err }
	if len(childDefinitions) > 0 {
		var parentID int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM "+quoteTable(definition.Name)+" WHERE name = "+r.placeholder(1), doc.Name).Scan(&parentID); err != nil {
			return "", fmt.Errorf("resolve parent row id: %w", err)
		}
		if err := r.replaceChildRows(ctx, tx, definition, parentID, doc.Values, childDefinitions[0]); err != nil { return "", err }
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit %s document creation: %w", definition.Name, err)
	}
	return doc.Name, nil
}

func insertDocument(ctx context.Context, tx *sql.Tx, definition metadata.Definition, doc Document, r *Repository) error {
	if err := validateDefinition(definition); err != nil {
		return err
	}
	if err := validateStoredDocument(definition, doc); err != nil {
		return err
	}
	columns := []string{"name", "owner", "created_at", "updated_at", "revision", "docstatus"}
	now := time.Now().UTC()
	values := []any{doc.Name, nullableString(doc.Owner), now, now, maxRevision(doc.Revision), doc.DocStatus}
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
	return nil
}
