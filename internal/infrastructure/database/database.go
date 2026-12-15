package database

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/incurl/nodra-desk/ent"
	"github.com/incurl/nodra-desk/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

type Database struct {
	client *ent.Client
	sqlDB  *sql.DB
	dialectName string
}

func Open(ctx context.Context, cfg config.Config) (*Database, error) {
	var driverName, dialectName, dsn string
	switch cfg.Database.Driver {
	case "sqlite":
		driverName, dialectName = "sqlite", dialect.SQLite
		dsn = sqliteDSN(cfg.Database.DSN)
	case "postgres":
		driverName, dialectName, dsn = "pgx", dialect.Postgres, cfg.Database.DSN
	default:
		return nil, fmt.Errorf("unsupported database driver %q", cfg.Database.Driver)
	}
	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s database: %w", cfg.Database.Driver, err)
	}
	db.SetMaxOpenConns(cfg.Database.MaxOpenConnections)
	db.SetMaxIdleConns(cfg.Database.MaxIdleConnections)
	if cfg.Database.Driver == "sqlite" {
		db.SetMaxIdleConns(1)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to %s database: %w", cfg.Database.Driver, err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialectName, db)))
	if cfg.Database.AutoMigrate {
		if err := client.Schema.Create(ctx); err != nil {
			client.Close()
			return nil, fmt.Errorf("apply development schema: %w", err)
		}
	}
	return &Database{client: client, sqlDB: db, dialectName: dialectName}, nil
}

func (d *Database) Client() *ent.Client { return d.client }
<<<<<<< HEAD
func (d *Database) SQLDB() *sql.DB { return d.sqlDB }
func (d *Database) Dialect() string { return d.dialectName }
=======

// SQLDB returns the underlying database/sql connection pool.
// It is intended for infrastructure services such as schema inspection.
func (d *Database) SQLDB() *sql.DB {
	if d == nil {
		return nil
	}
	return d.sqlDB
}
>>>>>>> origin/feat/cli-generate-doctype
func (d *Database) Close() error {
	if d == nil || d.client == nil {
		return nil
	}
	return d.client.Close()
}

func sqliteDSN(name string) string {
	if name == ":memory:" {
		return "file:nodra-desk?mode=memory&cache=shared&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	if !strings.HasPrefix(name, "file:") {
		abs, err := filepath.Abs(name)
		if err == nil {
			name = abs
		}
		name = url.PathEscape(name)
		name = strings.ReplaceAll(name, "%2F", "/")
		return "file:" + name + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	if strings.Contains(name, "?") {
		return name + "&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	}
	return name + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
}

func EnsureSQLiteDirectory(path string) error {
	if path == ":memory:" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create sqlite directory: %w", err)
	}
	return nil
}
