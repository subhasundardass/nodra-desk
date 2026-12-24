package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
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

func TestLoadUsesDatabaseSpecificPoolDefaults(t *testing.T) {
	for _, tc := range []struct {
		name       string
		driver     string
		dsn        string
		wantOpen   int
		wantIdle   int
		wantLife   time.Duration
		wantIdleTT time.Duration
	}{
		{name: "SQLite", driver: "sqlite", dsn: "./data/test.db", wantOpen: 1, wantIdle: 1},
		{name: "PostgreSQL", driver: "postgres", dsn: "postgres://localhost/nodra", wantOpen: 15, wantIdle: 5, wantLife: 30 * time.Minute, wantIdleTT: 5 * time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			configPath := filepath.Join(root, "config.yaml")
			content := "app:\n  environment: development\ndatabase:\n  driver: " + tc.driver + "\n  dsn: " + tc.dsn + "\nstorage:\n  driver: local\n  path: " + filepath.Join(root, "artifacts") + "\n  files_path: " + filepath.Join(root, "files") + "\n"
			if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(configPath)
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			if cfg.Database.MaxOpenConnections != tc.wantOpen || cfg.Database.MaxIdleConnections != tc.wantIdle {
				t.Fatalf("pool limits = %d/%d, want %d/%d", cfg.Database.MaxOpenConnections, cfg.Database.MaxIdleConnections, tc.wantOpen, tc.wantIdle)
			}
			if cfg.Database.MaxConnectionLifetime != tc.wantLife || cfg.Database.MaxConnectionIdleTime != tc.wantIdleTT {
				t.Fatalf("connection durations = %s/%s, want %s/%s", cfg.Database.MaxConnectionLifetime, cfg.Database.MaxConnectionIdleTime, tc.wantLife, tc.wantIdleTT)
			}
		})
	}
}

func TestLoadAllowsPostgreSQLPoolOverrides(t *testing.T) {
	root := t.TempDir()
	configPath := filepath.Join(root, "config.yaml")
	content := "app:\n  environment: development\ndatabase:\n  driver: postgres\n  dsn: postgres://localhost/nodra\n  max_open_connections: 24\n  max_idle_connections: 8\n  max_connection_lifetime: 45m\n  max_connection_idle_time: 7m\nstorage:\n  driver: local\n  path: " + filepath.Join(root, "artifacts") + "\n  files_path: " + filepath.Join(root, "files") + "\n"
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Database.MaxOpenConnections != 24 || cfg.Database.MaxIdleConnections != 8 {
		t.Fatalf("pool limits = %d/%d, want 24/8", cfg.Database.MaxOpenConnections, cfg.Database.MaxIdleConnections)
	}
	if cfg.Database.MaxConnectionLifetime != 45*time.Minute || cfg.Database.MaxConnectionIdleTime != 7*time.Minute {
		t.Fatalf("connection durations = %s/%s, want 45m/7m", cfg.Database.MaxConnectionLifetime, cfg.Database.MaxConnectionIdleTime)
	}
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

func TestValidateRejectsNegativeConnectionDurations(t *testing.T) {
	cfg := testConfig()
	cfg.Database.MaxConnectionLifetime = -time.Second
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() expected an error for a negative connection lifetime")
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
