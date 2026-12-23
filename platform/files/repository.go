package files

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

type Repository struct {
	db      *sql.DB
	dialect string
}

func NewRepository(db *sql.DB, dialect string) (*Repository, error) {
	if db == nil {
		return nil, errors.New("file metadata database is required")
	}
	if dialect != "sqlite" && dialect != "sqlite3" && dialect != "postgres" {
		return nil, fmt.Errorf("unsupported file metadata database dialect %q", dialect)
	}
	if dialect == "sqlite3" {
		dialect = "sqlite"
	}
	return &Repository{db: db, dialect: dialect}, nil
}

func (r *Repository) bind(query string) string {
	if r.dialect != "postgres" {
		return query
	}
	var b strings.Builder
	n := 1
	for _, ch := range query {
		if ch == '?' {
			fmt.Fprintf(&b, "$%d", n)
			n++
		} else {
			b.WriteRune(ch)
		}
	}
	return b.String()
}

func (r *Repository) Migrate(ctx context.Context) error {
	stamp := "TIMESTAMP"
	boolean := "BOOLEAN"
	if r.dialect == "postgres" {
		stamp = "TIMESTAMPTZ"
	}
	statements := []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS files (
			name TEXT PRIMARY KEY, file_name TEXT NOT NULL, storage_key TEXT NOT NULL UNIQUE,
			storage_backend TEXT NOT NULL, mime_type TEXT NOT NULL, file_size BIGINT NOT NULL,
			content_hash TEXT NOT NULL, is_private %s NOT NULL DEFAULT TRUE, owner TEXT NOT NULL DEFAULT '',
			attached_to_doctype TEXT, attached_to_name TEXT, created_at %s NOT NULL, updated_at %s NOT NULL
		)`, boolean, stamp, stamp),
		`CREATE INDEX IF NOT EXISTS files_owner_created_idx ON files (owner, created_at)`,
		`CREATE INDEX IF NOT EXISTS files_attachment_idx ON files (attached_to_doctype, attached_to_name)`,
		`CREATE INDEX IF NOT EXISTS files_created_idx ON files (created_at)`,
	}
	for _, statement := range statements {
		if _, err := r.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate file metadata: %w", err)
		}
	}
	return nil
}

func (r *Repository) Create(ctx context.Context, f File) error {
	_, err := r.db.ExecContext(ctx, r.bind(`INSERT INTO files
		(name,file_name,storage_key,storage_backend,mime_type,file_size,content_hash,is_private,owner,attached_to_doctype,attached_to_name,created_at,updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`),
		f.Name, f.FileName, f.StorageKey, f.StorageBackend, f.MIMEType, f.Size, f.Checksum, f.Private, f.Owner, nullIfEmpty(f.AttachedToDocType), nullIfEmpty(f.AttachedToName), f.CreatedAt, f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create file metadata: %w", err)
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, name string) (File, error) {
	var f File
	var doctype, attached sql.NullString
	err := r.db.QueryRowContext(ctx, r.bind(`SELECT name,file_name,storage_key,storage_backend,mime_type,file_size,content_hash,is_private,owner,attached_to_doctype,attached_to_name,created_at,updated_at FROM files WHERE name=?`), name).
		Scan(&f.Name, &f.FileName, &f.StorageKey, &f.StorageBackend, &f.MIMEType, &f.Size, &f.Checksum, &f.Private, &f.Owner, &doctype, &attached, &f.CreatedAt, &f.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return File{}, ErrNotFound
	}
	if err != nil {
		return File{}, fmt.Errorf("get file metadata: %w", err)
	}
	if doctype.Valid {
		f.AttachedToDocType = doctype.String
	}
	if attached.Valid {
		f.AttachedToName = attached.String
	}
	return f, nil
}

func (r *Repository) Delete(ctx context.Context, name string) error {
	result, err := r.db.ExecContext(ctx, r.bind(`DELETE FROM files WHERE name=?`), name)
	if err != nil {
		return fmt.Errorf("delete file metadata: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
