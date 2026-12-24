package audit

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

type SQLRepository struct {
	db *sql.DB
	dialect string
}

func NewSQLRepository(db *sql.DB, dialect string) (*SQLRepository, error) {
	if db == nil { return nil, errors.New("audit database is required") }
	return &SQLRepository{db: db, dialect: strings.ToLower(strings.TrimSpace(dialect))}, nil
}

func (r *SQLRepository) Migrate(ctx context.Context) error {
	if r == nil || r.db == nil { return errors.New("audit database is required") }
	statements := []string{
		`CREATE TABLE IF NOT EXISTS system_audit_log (
			id TEXT PRIMARY KEY,
			actor TEXT NOT NULL,
			action TEXT NOT NULL,
			resource TEXT NOT NULL,
			document TEXT NOT NULL DEFAULT '',
			changes TEXT NOT NULL DEFAULT '{}',
			created_at BIGINT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_system_audit_log_created_at ON system_audit_log(created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_system_audit_log_actor ON system_audit_log(actor)`,
		`CREATE INDEX IF NOT EXISTS idx_system_audit_log_resource ON system_audit_log(resource)`,
	}
	for _, statement := range statements {
		if _, err := r.db.ExecContext(ctx, statement); err != nil { return fmt.Errorf("migrate audit log: %w", err) }
	}
	return nil
}

func (r *SQLRepository) Create(ctx context.Context, entry Entry) error {
	if r == nil || r.db == nil { return errors.New("audit database is required") }
	if entry.ID == "" {
		id, err := newAuditID()
		if err != nil { return err }
		entry.ID = id
	}
	if entry.CreatedAt.IsZero() { entry.CreatedAt = time.Now().UTC() }
	changes, err := json.Marshal(entry.Changes)
	if err != nil { return fmt.Errorf("encode audit changes: %w", err) }
	query := "INSERT INTO system_audit_log (id, actor, action, resource, document, changes, created_at) VALUES (" +
		r.placeholder(1) + ", " + r.placeholder(2) + ", " + r.placeholder(3) + ", " + r.placeholder(4) + ", " +
		r.placeholder(5) + ", " + r.placeholder(6) + ", " + r.placeholder(7) + ")"
	_, err = r.db.ExecContext(ctx, query, entry.ID, entry.Actor, entry.Action, entry.Resource, entry.Document, string(changes), entry.CreatedAt.UnixNano())
	if err != nil { return fmt.Errorf("insert audit entry: %w", err) }
	return nil
}

func (r *SQLRepository) List(ctx context.Context, filter Filter) ([]Entry, int, error) {
	if r == nil || r.db == nil { return nil, 0, errors.New("audit database is required") }
	where, args := r.where(filter)
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM system_audit_log"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit entries: %w", err)
	}
	query := "SELECT id, actor, action, resource, document, changes, created_at FROM system_audit_log" + where +
		" ORDER BY created_at DESC, id DESC LIMIT " + r.placeholder(len(args)+1) + " OFFSET " + r.placeholder(len(args)+2)
	queryArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil { return nil, 0, fmt.Errorf("list audit entries: %w", err) }
	defer rows.Close()
	result := make([]Entry, 0, filter.Limit)
	for rows.Next() {
		var entry Entry
		var changes string
		var createdAt int64
		if err := rows.Scan(&entry.ID, &entry.Actor, &entry.Action, &entry.Resource, &entry.Document, &changes, &createdAt); err != nil {
			return nil, 0, fmt.Errorf("scan audit entry: %w", err)
		}
		if err := json.Unmarshal([]byte(changes), &entry.Changes); err != nil { return nil, 0, fmt.Errorf("decode audit changes: %w", err) }
		entry.CreatedAt = time.Unix(0, createdAt).UTC()
		result = append(result, entry)
	}
	if err := rows.Err(); err != nil { return nil, 0, fmt.Errorf("iterate audit entries: %w", err) }
	return result, total, nil
}

func (r *SQLRepository) where(filter Filter) (string, []any) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 6)
	add := func(column, value string) {
		if value == "" { return }
		args = append(args, "%"+value+"%")
		conditions = append(conditions, "LOWER("+column+") LIKE LOWER("+r.placeholder(len(args))+")")
	}
	add("actor", filter.Actor)
	add("action", filter.Action)
	add("resource", filter.Resource)
	add("document", filter.Document)
	if !filter.From.IsZero() {
		args = append(args, filter.From.UTC().UnixNano())
		conditions = append(conditions, "created_at >= "+r.placeholder(len(args)))
	}
	if !filter.To.IsZero() {
		args = append(args, filter.To.UTC().UnixNano())
		conditions = append(conditions, "created_at <= "+r.placeholder(len(args)))
	}
	if len(conditions) == 0 { return "", args }
	return " WHERE " + strings.Join(conditions, " AND "), args
}

func (r *SQLRepository) placeholder(position int) string {
	if strings.Contains(r.dialect, "postgres") || strings.Contains(r.dialect, "pgx") {
		return fmt.Sprintf("$%d", position)
	}
	return "?"
}

func newAuditID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil { return "", fmt.Errorf("generate audit ID: %w", err) }
	value[6] = (value[6] & 0x0f) | 0x40
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16]), nil
}
