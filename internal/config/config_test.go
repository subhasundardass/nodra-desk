package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func testConfig() Config {
	var cfg Config
	cfg.App.Environment = "production"
	cfg.Database.Driver = "sqlite"
	cfg.Database.DSN = "/var/lib/nodra/nodra.db"
	cfg.Database.MaxOpenConnections = 1
	cfg.Database.MaxIdleConnections = 1
	cfg.Storage.Driver = "local"
	cfg.Storage.Path = "/var/lib/nodra/artifacts"
	cfg.Storage.FilesPath = "/var/lib/nodra/files"
	return cfg
}

func TestValidateProductionDatabaseSafety(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name:    "reject automatic schema migration",
			mutate:  func(c *Config) { c.Database.AutoMigrate = true },
			wantErr: true,
		},
		{
			name:   "allow persistent SQLite without auto migration",
			mutate: func(c *Config) {},
		},
		{
			name:    "reject in-memory SQLite",
			mutate:  func(c *Config) { c.Database.DSN = ":memory:" },
			wantErr: true,
		},
		{
			name: "reject PostgreSQL without verified TLS",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "postgres://nodra:secret@db.example.com/nodra?sslmode=require"
			},
			wantErr: true,
		},
		{
			name: "allow PostgreSQL with hostname verification",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "postgres://nodra:secret@db.example.com/nodra?sslmode=verify-full"
			},
		},
		{
			name: "allow PostgreSQL Unix socket",
			mutate: func(c *Config) {
				c.Database.Driver = "postgres"
				c.Database.DSN = "host=/var/run/postgresql dbname=nodra user=nodra"
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			tt.mutate(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateDevelopmentKeepsAutoMigrationAvailable(t *testing.T) {
	cfg := testConfig()
	cfg.App.Environment = "development"
	cfg.Database.AutoMigrate = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("development configuration should allow auto migration: %v", err)
	}
}

func TestSecureDirectoryRejectsPermissiveDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file permission bits are not supported on Windows")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := secureDirectory(dir, "test storage"); err == nil {
		t.Fatal("secureDirectory() expected an error for group/other permissions")
	}
}

func TestSecureDirectoryRejectsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation requires platform-specific privileges on Windows")
	}
	root := t.TempDir()
	target := filepath.Join(root, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := secureDirectory(link, "test storage"); err == nil {
		t.Fatal("secureDirectory() expected an error for a symlink")
	}
}
