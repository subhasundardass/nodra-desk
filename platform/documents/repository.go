package documents

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("document not found")

// Repository persists documents only in metadata-generated physical tables.
type Repository struct {
	sqlDB   *sql.DB
	dialect string
}

// NewRepository creates a SQL-backed physical document repository.
func NewRepository(db *sql.DB, dialectName string) *Repository {
	return &Repository{sqlDB: db, dialect: dialectName}
}

// maxRevision ensures newly created physical documents start at revision one.
func maxRevision(revision int) int {
	if revision < 1 {
		return 1
	}
	return revision
}
