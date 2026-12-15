package reports

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	platformquery "github.com/incurl/nodra-desk/internal/platform/query"
)

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,62}$`)

var (
	ErrNotFound = errors.New("report not found")
	ErrForbidden = errors.New("report access denied")
	ErrConflict = errors.New("report already exists")
	ErrInvalidDefinition = errors.New("invalid report definition")
)

type Definition struct {
	Name string `json:"name"`
	Title string `json:"title"`
	DocType string `json:"doctype"`
	Query platformquery.Request `json:"query"`
	Shared bool `json:"shared"`
	Owner string `json:"owner,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type Repository struct {
	db *sql.DB
	postgres bool
}

func NewRepository(db *sql.DB, postgres bool) (*Repository, error) {
	if db == nil { return nil, errors.New("report database is required") }
	r := &Repository{db: db, postgres: postgres}
	if err := r.EnsureSchema(context.Background()); err != nil { return nil, err }
	return r, nil
}

func (r *Repository) EnsureSchema(ctx context.Context) error {
	if r == nil || r.db == nil { return errors.New("report repository is not configured") }
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS tbl_report_definition (
		name TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		doctype TEXT NOT NULL,
		query_json TEXT NOT NULL,
		owner TEXT NOT NULL,
		is_shared BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	)`)
	if err != nil { return fmt.Errorf("create report definition table: %w", err) }
	_, err = r.db.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS idx_report_definition_owner ON tbl_report_definition (owner, name)")
	if err != nil { return fmt.Errorf("index report definitions: %w", err) }
	return nil
}

func (r *Repository) bind(index int) string {
	if r.postgres { return fmt.Sprintf("$%d", index) }
	return "?"
}

func validate(def Definition) error {
	def.Name = strings.TrimSpace(def.Name)
	def.Title = strings.TrimSpace(def.Title)
	def.DocType = strings.TrimSpace(def.DocType)
	if !namePattern.MatchString(def.Name) { return fmt.Errorf("%w: name must be lowercase and use letters, numbers, hyphens or underscores", ErrInvalidDefinition) }
	if def.Title == "" || len(def.Title) > 120 { return fmt.Errorf("%w: title is required and must be at most 120 characters", ErrInvalidDefinition) }
	if def.DocType == "" { return fmt.Errorf("%w: DocType is required", ErrInvalidDefinition) }
	if len(def.Query.Fields)+len(def.Query.GroupBy)+len(def.Query.Aggregates) == 0 { return fmt.Errorf("%w: select fields or define an aggregate", ErrInvalidDefinition) }
	if def.Query.Limit < 0 || def.Query.Limit > 500 { return fmt.Errorf("%w: limit must be between 0 and 500", ErrInvalidDefinition) }
	if def.Query.Offset < 0 { return fmt.Errorf("%w: offset cannot be negative", ErrInvalidDefinition) }
	return nil
}

func (r *Repository) Save(ctx context.Context, owner string, def Definition, canManage bool) (Definition, error) {
	if r == nil || r.db == nil { return Definition{}, errors.New("report repository is not configured") }
	def.Name, def.Title, def.DocType = strings.TrimSpace(def.Name), strings.TrimSpace(def.Title), strings.TrimSpace(def.DocType)
	if err := validate(def); err != nil { return Definition{}, err }
	if strings.TrimSpace(owner) == "" { return Definition{}, fmt.Errorf("%w: owner is required", ErrInvalidDefinition) }
	body, err := json.Marshal(def.Query)
	if err != nil { return Definition{}, fmt.Errorf("encode report query: %w", err) }
	now := time.Now().UTC()
	var existingOwner string
	err = r.db.QueryRowContext(ctx, "SELECT owner FROM tbl_report_definition WHERE name = "+r.bind(1), def.Name).Scan(&existingOwner)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = r.db.ExecContext(ctx, "INSERT INTO tbl_report_definition (name,title,doctype,query_json,owner,is_shared,created_at,updated_at) VALUES ("+
			r.bind(1)+","+r.bind(2)+","+r.bind(3)+","+r.bind(4)+","+r.bind(5)+","+r.bind(6)+","+r.bind(7)+","+r.bind(8)+")",
			def.Name, def.Title, def.DocType, string(body), owner, def.Shared, now, now)
		if err != nil { return Definition{}, fmt.Errorf("create report: %w", err) }
		def.Owner, def.CreatedAt = owner, now
	case err != nil:
		return Definition{}, fmt.Errorf("check report owner: %w", err)
	default:
		if existingOwner != owner && !canManage { return Definition{}, ErrForbidden }
		_, err = r.db.ExecContext(ctx, "UPDATE tbl_report_definition SET title="+r.bind(1)+", doctype="+r.bind(2)+", query_json="+r.bind(3)+", is_shared="+r.bind(4)+", updated_at="+r.bind(5)+" WHERE name="+r.bind(6),
			def.Title, def.DocType, string(body), def.Shared, now, def.Name)
		if err != nil { return Definition{}, fmt.Errorf("update report: %w", err) }
		def.Owner = existingOwner
		var created time.Time
		if e := r.db.QueryRowContext(ctx, "SELECT created_at FROM tbl_report_definition WHERE name="+r.bind(1), def.Name).Scan(&created); e == nil { def.CreatedAt = created }
	}
	def.UpdatedAt = now
	return def, nil
}

func (r *Repository) Get(ctx context.Context, name, owner string, canManage bool) (Definition, error) {
	if r == nil || r.db == nil { return Definition{}, errors.New("report repository is not configured") }
	query := "SELECT name,title,doctype,query_json,owner,is_shared,created_at,updated_at FROM tbl_report_definition WHERE name="+r.bind(1)
	args := []any{name}
	if !canManage { query += " AND (owner="+r.bind(2)+" OR is_shared=TRUE)"; args = append(args, owner) }
	var def Definition
	var raw string
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&def.Name,&def.Title,&def.DocType,&raw,&def.Owner,&def.Shared,&def.CreatedAt,&def.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) { return Definition{}, ErrNotFound }
		return Definition{}, fmt.Errorf("load report: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &def.Query); err != nil { return Definition{}, fmt.Errorf("decode saved report query: %w", err) }
	return def, nil
}

func (r *Repository) List(ctx context.Context, owner string, canManage bool) ([]Definition, error) {
	if r == nil || r.db == nil { return nil, errors.New("report repository is not configured") }
	query := "SELECT name,title,doctype,query_json,owner,is_shared,created_at,updated_at FROM tbl_report_definition"
	args := []any{}
	if !canManage { query += " WHERE owner="+r.bind(1)+" OR is_shared=TRUE"; args = append(args, owner) }
	query += " ORDER BY title ASC, name ASC"
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil { return nil, fmt.Errorf("list reports: %w", err) }
	defer rows.Close()
	result := make([]Definition, 0)
	for rows.Next() {
		var def Definition
		var raw string
		if err := rows.Scan(&def.Name,&def.Title,&def.DocType,&raw,&def.Owner,&def.Shared,&def.CreatedAt,&def.UpdatedAt); err != nil { return nil, err }
		if err := json.Unmarshal([]byte(raw), &def.Query); err != nil { return nil, fmt.Errorf("decode report %q: %w", def.Name, err) }
		result = append(result, def)
	}
	if err := rows.Err(); err != nil { return nil, err }
	return result, nil
}

func (r *Repository) Delete(ctx context.Context, name, owner string, canManage bool) error {
	if r == nil || r.db == nil { return errors.New("report repository is not configured") }
	query := "DELETE FROM tbl_report_definition WHERE name="+r.bind(1)
	args := []any{name}
	if !canManage { query += " AND owner="+r.bind(2); args = append(args, owner) }
	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil { return fmt.Errorf("delete report: %w", err) }
	count, err := result.RowsAffected()
	if err != nil { return err }
	if count == 0 { return ErrNotFound }
	return nil
}
