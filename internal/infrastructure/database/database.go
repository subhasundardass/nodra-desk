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
	client        *ent.Client
	sqlDB         *sql.DB
	dialectName   string
	filesPath     string
	storageDriver string
	s3Endpoint    string
	s3Bucket      string
	s3Region      string
	s3AccessKey   string
	s3SecretKey   string
}

func Open(ctx context.Context, cfg config.Config) (*Database, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate database configuration: %w", err)
	}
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
	db.SetConnMaxLifetime(cfg.Database.MaxConnectionLifetime)
	db.SetConnMaxIdleTime(cfg.Database.MaxConnectionIdleTime)
	if cfg.Database.Driver == "sqlite" {
		// SQLite remains single-connection by default to avoid write contention.
		db.SetMaxIdleConns(1)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to %s database: %w", cfg.Database.Driver, err)
	}
	if cfg.Database.Driver == "sqlite" && strings.EqualFold(strings.TrimSpace(cfg.App.Environment), "production") {
		if err := secureSQLiteFile(cfg.Database.DSN); err != nil {
			db.Close()
			return nil, fmt.Errorf("secure production SQLite database: %w", err)
		}
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialectName, db)))
	if cfg.Database.AutoMigrate {
		if err := client.Schema.Create(ctx); err != nil {
			client.Close()
			return nil, fmt.Errorf("apply development schema: %w", err)
		}
	}
	filesPath := cfg.Storage.FilesPath
	if filesPath == "" {
		filesPath = "./data/files"
	}
	return &Database{client: client, sqlDB: db, dialectName: dialectName, filesPath: filesPath, storageDriver: cfg.Storage.Driver, s3Endpoint: cfg.Storage.S3Endpoint, s3Bucket: cfg.Storage.S3Bucket, s3Region: cfg.Storage.S3Region, s3AccessKey: cfg.Storage.S3AccessKey, s3SecretKey: cfg.Storage.S3SecretKey}, nil
}

func secureSQLiteFile(name string) error {
	if name == ":memory:" || strings.Contains(strings.ToLower(name), "mode=memory") {
		return fmt.Errorf("production SQLite must use a persistent database file")
	}
	path := name
	if strings.HasPrefix(name, "file:") {
		u, err := url.Parse(name)
		if err != nil {
			return fmt.Errorf("parse SQLite file URI: %w", err)
		}
		path = u.Path
	}
	if path == "" {
		return fmt.Errorf("SQLite database path is empty")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve SQLite database path: %w", err)
	}
	dir := filepath.Dir(absolute)
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("inspect SQLite database directory: %w", err)
	}
	if dirInfo.Mode()&os.ModeSymlink != 0 || !dirInfo.IsDir() {
		return fmt.Errorf("SQLite database parent must be a real directory, not a symlink or file")
	}
	if dirInfo.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("SQLite database directory %q must not grant group or other permissions (run chmod 700)", dir)
	}
	fileInfo, err := os.Lstat(absolute)
	if err != nil {
		return fmt.Errorf("inspect SQLite database file: %w", err)
	}
	if fileInfo.Mode()&os.ModeSymlink != 0 || !fileInfo.Mode().IsRegular() {
		return fmt.Errorf("SQLite database path must be a regular file, not a symlink or special file")
	}
	if err := os.Chmod(absolute, 0o600); err != nil {
		return fmt.Errorf("set SQLite database file permissions to 0600: %w", err)
	}
	return nil
}

func (d *Database) Client() *ent.Client   { return d.client }
func (d *Database) SQLDB() *sql.DB        { return d.sqlDB }
func (d *Database) Dialect() string       { return d.dialectName }
func (d *Database) FilesPath() string     { return d.filesPath }
func (d *Database) StorageDriver() string { return d.storageDriver }
func (d *Database) S3Endpoint() string    { return d.s3Endpoint }
func (d *Database) S3Bucket() string      { return d.s3Bucket }
func (d *Database) S3Region() string      { return d.s3Region }
func (d *Database) S3AccessKey() string   { return d.s3AccessKey }
func (d *Database) S3SecretKey() string   { return d.s3SecretKey }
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
